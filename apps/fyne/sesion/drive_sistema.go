// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package sesion

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/ajustes"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/auth"
	"git.sytue.eu/sytue/one/apps/nucleo/documentos"
	"git.sytue.eu/sytue/one/apps/nucleo/nube"
	"git.sytue.eu/sytue/one/apps/nucleo/sistema/escritorio"
)

type estadoDriveSistema struct {
	identidad  auth.IdentitySnapshot
	habilitado bool
}

func (e estadoDriveSistema) dentro() bool {
	return e.habilitado && e.identidad.Subject != "" && e.identidad.Organization != ""
}

// controladorDriveSistema serializa el cambio de cuenta con la retirada anterior.
// No sondea ni inicia nuevas peticiones mientras no cambie la sesión/preferencia.
type controladorDriveSistema struct {
	leer       func() estadoDriveSistema
	conectar   func(context.Context, estadoDriveSistema) error
	retirar    func(context.Context, estadoDriveSistema) error
	inicio     func(estadoDriveSistema) error
	conservada func(estadoDriveSistema) bool
	// entrada es cuántos inicios de sesión ha completado la suite en este proceso
	// (compartida.entradas); nil, siempre el mismo. Es lo que dice si tiene sentido
	// repetir tras app_password_reauth (ver pideEntrar).
	entrada func() uint64
	// avisar se llama, fuera del cerrojo, cuando cambia pideEntrar: la interfaz
	// enseña u oculta «Volver a entrar».
	avisar          func()
	mu              sync.Mutex
	anterior        estadoDriveSistema
	iniciado, hecho bool
	cancelar        context.CancelFunc
	termino         chan struct{}
	// pideEntrar: Sytue ID contestó app_password_reauth al crear la contraseña de
	// aplicación de este equipo (api.PideVolverAEntrar), en el inicio de sesión
	// número entradaDelAviso. Hasta que haya otro, repetir da el mismo 403: no se
	// repite al volver al primer plano, y la interfaz ofrece volver a entrar
	// (Suite.DriveEnSistemaPideVolverAEntrar). Atómico para leerlo sin el cerrojo
	// desde la interfaz, que tiene el suyo.
	pideEntrar      atomic.Bool
	entradaDelAviso uint64
}

func (c *controladorDriveSistema) numeroDeEntrada() uint64 {
	if c.entrada == nil {
		return 0
	}
	return c.entrada()
}

// ponerPideEntrar cambia pideEntrar y dice si ha cambiado, para avisar fuera del
// cerrojo.
func (c *controladorDriveSistema) ponerPideEntrar(pide bool) bool {
	return c.pideEntrar.Swap(pide) != pide
}

func (c *controladorDriveSistema) avisarSi(cambio bool) {
	if cambio && c.avisar != nil {
		c.avisar()
	}
}

func (c *controladorDriveSistema) seguir(ctx context.Context) {
	cambio := false
	defer func() { c.avisarSi(cambio) }()
	c.mu.Lock()
	defer c.mu.Unlock()
	// Se lee AHORA: dos notificaciones de UI pueden llegar a estas goroutines
	// en distinto orden; ninguna lleva consigo una identidad que ya haya salido.
	e := c.leer()
	if c.iniciado && e == c.anterior {
		var atendido bool
		if atendido, cambio = c.yaAtendido(e); atendido {
			return
		}
	}
	if c.cancelar != nil {
		c.cancelar()
		<-c.termino
		c.cancelar, c.termino = nil, nil
	}
	if c.inicio != nil {
		if err := c.inicio(e); err != nil {
			slog.Warn("sesion: Drive no se ha podido actualizar en el inicio de Windows", "error", err)
		}
	}
	vieja := c.anterior
	c.anterior, c.iniciado, c.hecho = e, true, false
	if !e.dentro() {
		// Sin sesión no hay a quién pedirle que vuelva a entrar.
		cambio = c.ponerPideEntrar(false)
		plazo, parar := context.WithTimeout(ctx, time.Minute)
		defer parar()
		if err := c.retirar(plazo, vieja); err != nil && !errors.Is(err, documentos.ErrNoDisponible) {
			slog.Warn("sesion: Drive no se ha podido retirar del sistema", "error", err)
			return
		}
		c.hecho = true
		return
	}
	vida, cancelar := context.WithCancel(ctx)
	termino := make(chan struct{})
	c.cancelar, c.termino = cancelar, termino
	// La entrada se fija ANTES de intentarlo: si la persona vuelve a entrar mientras
	// tanto, el 403 de este intento no puede tapar ese inicio de sesión nuevo.
	go c.intentar(vida, cancelar, termino, e, c.numeroDeEntrada())
}

// yaAtendido dice, con el cerrojo cogido y la misma identidad que la vez anterior,
// si no hay nada que hacer: hay un intento en marcha, ya está conectado, o espera a
// que la persona vuelva a entrar. `cambio` es si ha cambiado pideEntrar.
func (c *controladorDriveSistema) yaAtendido(e estadoDriveSistema) (atendido, cambio bool) {
	switch {
	case c.cancelar != nil:
		return true, false
	case c.hecho && (c.conservada == nil || c.conservada(e)):
		return true, false
	case c.pideEntrar.Load() && c.numeroDeEntrada() == c.entradaDelAviso:
		// Sytue ID ya dijo que falta volver a identificarse y nadie ha vuelto a
		// entrar: repetir daría el mismo 403 en cada vuelta al primer plano. Lo
		// único que cambia sin entrar es que otra app de la suite (en Linux hay
		// una por app abierta) haya vuelto a entrar y montado la credencial.
		if c.conservada != nil && c.conservada(e) {
			c.hecho = true
			return true, c.ponerPideEntrar(false)
		}
		return true, false
	}
	return false, false
}

// intentar conecta Drive en el sistema para `e` y apunta el resultado si sigue
// siendo el intento en curso. `entrada` es el inicio de sesión con el que se
// intentó: un app_password_reauth vale hasta que haya otro.
func (c *controladorDriveSistema) intentar(vida context.Context, cancelar context.CancelFunc, termino chan struct{}, e estadoDriveSistema, entrada uint64) {
	err := c.conectar(vida, e)
	close(termino) // antes del mutex: seguir espera con el cerrojo cogido
	pide := api.PideVolverAEntrar(err)
	cambio := false
	c.mu.Lock()
	if c.termino == termino {
		c.cancelar, c.termino = nil, nil
		c.hecho = err == nil
		if pide {
			c.entradaDelAviso = entrada
		}
		if err == nil || pide {
			// Otro fallo (la red) no dice nada de la identificación: el aviso
			// que hubiera se queda como estaba.
			cambio = c.ponerPideEntrar(pide)
		}
	}
	c.mu.Unlock()
	cancelar()
	c.avisarSi(cambio)
	switch {
	case pide:
		slog.Info("sesion: Drive en el sistema espera a que la persona vuelva a entrar en Sytue ID")
	case err != nil && !errors.Is(err, context.Canceled) && !errors.Is(err, documentos.ErrNoDisponible) && !errors.Is(err, nube.ErrNoDisponible):
		slog.Warn("sesion: Drive no se ha podido conectar al sistema", "error", err)
	}
}

func (s *Suite) iniciarDriveSistemaNoApple(ctx context.Context) {
	if s.app == nil {
		return
	}
	m := s.app.Metadata()
	if !strings.HasPrefix(m.ID, "eu.sytue.") || m.Name == "" || !api.EsProducto(strings.TrimPrefix(m.Custom["esquema"], "sytue-")) {
		return
	}
	switch runtime.GOOS {
	case "windows", "linux":
	case "android":
		// El proveedor y su almacén privado pertenecen al UID de Drive.
		if s.app.Metadata().Custom["esquema"] != "sytue-drive" {
			return
		}
	default:
		return
	}
	c := &controladorDriveSistema{
		leer:     func() estadoDriveSistema { return estadoDriveSistema{s.Sesion.SnapshotIdentity(), s.DriveEnSistema()} },
		conectar: s.conectarDriveSistema,
		inicio:   s.inicioDriveSistema,
		entrada:  s.entradas.Load,
		avisar:   s.avisar,
		conservada: func(e estadoDriveSistema) bool {
			if !e.dentro() || runtime.GOOS == "windows" {
				return true
			}
			return documentos.CredencialActiva(identidadDocumentos(e.identidad, s.almacen.Identificador()), s.URL("drive")+"/dav/")
		},
		retirar: func(ctx context.Context, anterior estadoDriveSistema) error {
			if runtime.GOOS != "windows" {
				if err := documentos.Habilitar(false); err != nil {
					return err
				}
				if anterior.identidad.Subject == "" {
					return documentos.OlvidarCon(ctx)
				}
				cuenta := api.NewAccount(s.URL("id"), s.autorizacionDriveSistema(anterior.identidad), nil)
				return documentos.RetirarIdentidad(ctx, cuenta, identidadDocumentos(anterior.identidad, s.almacen.Identificador()))
			}
			soltar, err := cerrojoDriveSistema(ctx)
			if err != nil {
				return err
			}
			defer soltar()
			i := anterior.identidad
			if dir, ok := nube.Conectada(nube.Cuenta{Emisor: i.Issuer, Sub: i.Subject, Org: i.Organization}); ok {
				return nube.Desconectar(dir)
			}
			return nil
		},
	}
	s.driveSistema.Store(c)
	s.AlCambiar(func(Estado) { go c.seguir(ctx) })
	s.AlVolver(func() { go c.seguir(ctx) })
	go c.seguir(ctx)
}

// DriveEnSistemaPideVolverAEntrar dice si «Drive en el sistema» está esperando a que
// la persona vuelva a identificarse en Sytue ID: para crear la contraseña de
// aplicación de este equipo (el proveedor de Android y GVfs entran con ella), Sytue
// ID pide una identificación de hace menos de cinco minutos (D21), y la sesión con
// la que entró la app es más vieja —lo normal si reutilizó la sesión que el
// navegador abrió hace días—. No es un fallo ni se arregla solo: la interfaz ofrece
// «Volver a entrar» (Reidentificar) y, al volver, Drive se conecta sin más. Se avisa
// por AlCambiar cuando cambia.
//
// Con la credencial ya guardada no pasa: solo se crea la primera vez en este equipo,
// al cambiar de cuenta u organización o si se revocó en «Mi cuenta».
func (s *Suite) DriveEnSistemaPideVolverAEntrar() bool {
	c := s.driveSistema.Load()
	return c != nil && c.pideEntrar.Load()
}

func identidadDocumentos(i auth.IdentitySnapshot, cuenta string) documentos.Identidad {
	return documentos.Identidad{Emisor: i.Issuer, Cliente: i.Client, Sujeto: i.Subject, Organizacion: i.Organization, CuentaSesion: cuenta}
}

// sesionDriveSistema impide que una petición de la conexión anterior adopte el
// token de la cuenta nueva, incluso antes de que llegue la notificación de UI.
type sesionDriveSistema struct {
	sesion    *auth.Session
	identidad auth.IdentitySnapshot
	vigente   func(context.Context) bool
}

func (s sesionDriveSistema) AccessToken(ctx context.Context) (string, error) {
	token, _, err := s.AccessTokenScoped(ctx)
	return token, err
}

func (s sesionDriveSistema) AccessTokenScoped(ctx context.Context) (string, *auth.AuthorizationScope, error) {
	if !s.vigenteAhora(ctx) {
		return "", nil, nube.ErrOtraCuenta
	}
	token, alcance, err := s.sesion.AccessTokenScoped(ctx)
	if err != nil {
		return "", nil, err
	}
	if !s.vigenteAhora(ctx) || !alcance.Current("Bearer "+token) {
		return "", nil, nube.ErrOtraCuenta
	}
	return token, alcance, nil
}

func (s sesionDriveSistema) vigenteAhora(ctx context.Context) bool {
	return s.sesion != nil && s.sesion.SnapshotIdentity() == s.identidad && (s.vigente == nil || s.vigente(ctx))
}
func (s sesionDriveSistema) Invalidate(token string) { s.sesion.Invalidate(token) }

func (s *Suite) conectarDriveSistema(ctx context.Context, e estadoDriveSistema) error {
	fuente := s.autorizacionDriveSistema(e.identidad)
	if runtime.GOOS == "windows" {
		return conectarCarpetaDriveWindows(ctx, s, e, func(ctx context.Context, dir string, fuente sesionDriveSistema) error {
			return nube.Conectar(ctx, dir, api.NewDrive(s.URL("drive"), fuente, nil))
		})
	}
	if err := documentos.Habilitar(true); err != nil {
		return err
	}
	plazo, parar := context.WithTimeout(ctx, time.Minute)
	defer parar()
	return documentos.AsegurarIdentidad(plazo, api.NewAccount(s.URL("id"), fuente, nil), s.URL("drive")+"/dav/", "Sytue Drive · "+sistemaDriveEquipo(), identidadDocumentos(e.identidad, s.almacen.Identificador()))
}

func cuentaNube(i auth.IdentitySnapshot) nube.Cuenta {
	return nube.Cuenta{Emisor: i.Issuer, Sub: i.Subject, Org: i.Organization}
}

func conectarCarpetaDriveWindows(ctx context.Context, s *Suite, e estadoDriveSistema, conectar func(ctx context.Context, dir string, fuente sesionDriveSistema) error) error {
	// CFAPI admite una sola conexión por raíz. El mismo cerrojo permite
	// que otra app continúe al cerrar la que estaba atendiendo Windows.
	soltar, err := cerrojoDriveSistema(ctx)
	if err != nil {
		return err
	}
	defer soltar()
	if s.Sesion.SnapshotIdentity() != e.identidad || !s.DriveEnSistema() {
		return context.Canceled
	}
	dir, err := nube.CarpetaCon(ctx, cuentaNube(e.identidad))
	if err != nil {
		return err
	}
	return conectar(ctx, dir, s.autorizacionDriveSistema(e.identidad))
}

//nolint:unused // en Apple no la llama nadie: es de drive_sistema_abrir_noapple.go y de su prueba.
func prepararCarpetaDriveWindows(ctx context.Context, s *Suite, i auth.IdentitySnapshot) (string, error) {
	if _, err := s.autorizacionDriveSistema(i).AccessToken(ctx); err != nil {
		return "", err
	}
	dir, err := nube.CarpetaCon(ctx, cuentaNube(i))
	if err != nil {
		return "", err
	}
	if err := s.comprobarAperturaDrive(ctx); err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	if err := s.comprobarAperturaDrive(ctx); err != nil {
		return "", err
	}
	return dir, nil
}

func cerrojoDriveSistema(ctx context.Context) (func(), error) {
	dir, err := ajustes.Carpeta()
	if err != nil {
		return nil, err
	}
	f, err := os.OpenFile(filepath.Join(dir, "drive-sistema.cerrojo"), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	return ajustes.CerrojoFichero(ctx, f)
}

func sistemaDriveEquipo() string {
	if runtime.GOOS == "android" {
		return "Android"
	}
	nombre, _ := os.Hostname()
	if strings.TrimSpace(nombre) == "" {
		return runtime.GOOS
	}
	return nombre
}

// CuentaDriveEnSistema captura la autorización de esta cuenta para una operación
// del proveedor. El cliente no adoptará la identidad del siguiente inicio de sesión.
func (s *Suite) CuentaDriveEnSistema() *api.Account {
	return api.NewAccount(s.URL("id"), s.autorizacionDriveSistema(s.Sesion.SnapshotIdentity()), nil)
}

// SesionVinculada fixes one presenter to the current identity and its lifetime.
// Token renewal remains shared; a closed presenter cannot adopt a later login,
// including a new login to the same account.
func (s *Suite) SesionVinculada(vida context.Context) api.Session {
	bound := s.autorizacionDriveSistema(s.Sesion.SnapshotIdentity())
	current := bound.vigente
	bound.vigente = func(ctx context.Context) bool { return vida.Err() == nil && current(ctx) }
	return bound
}

// SesionVinculadaPrivada binds the shared HTTP adapter to one persistent device
// session witness. Its lifetime may span refresh; a later login cannot replace it.
func (s *Suite) SesionVinculadaPrivada(vida context.Context, witness auth.TestigoTrabajo) (api.Session, error) {
	if s == nil || s.Sesion == nil || s.almacen == nil || vida == nil || witness.Almacen != s.almacen.Identificador() {
		return nil, auth.ErrTrabajoSesion
	}
	if err := vida.Err(); err != nil {
		return nil, err
	}
	identity := s.Sesion.SnapshotIdentity()
	if identity.IdentidadSesion() != witness.Acceso.Identidad {
		return nil, auth.ErrTrabajoSesion
	}
	if err := witness.Validar(); err != nil {
		return nil, err
	}
	bound := s.autorizacionDriveSistema(identity)
	current := bound.vigente
	bound.vigente = func(ctx context.Context) bool { return vida.Err() == nil && witness.Validar() == nil && current(ctx) }
	return bound, nil
}

func (s *Suite) autorizacionDriveSistema(i auth.IdentitySnapshot) sesionDriveSistema {
	return sesionDriveSistema{s.Sesion, i, func(ctx context.Context) bool {
		e := s.Estado()
		if !e.Dentro() {
			return false
		}
		if e.GeneracionSesion != "" && e.GeneracionSesion == ajustes.Leer().Sesion {
			return true
		}
		// La primera renovación puede haber cambiado la marca antes de que el
		// vigilante repinte la UI. Consultar el almacén existente distingue esa
		// renovación de un cierre o cambio de cuenta, sin una petición nueva.
		if s.almacen == nil {
			return false
		}
		t, err := s.leerSesionCompartida(ctx)
		return err == nil && t.Refresh != "" && t.Issuer == i.Issuer && t.Cliente == i.Client && t.Subject == i.Subject && t.Organizacion == i.Organization
	}}
}

func (s *Suite) inicioDriveSistema(e estadoDriveSistema) error {
	if runtime.GOOS != "windows" {
		return nil
	}
	m := s.app.Metadata()
	if m.Custom["esquema"] != "sytue-drive" {
		// Otra app puede cerrar la sesión o desactivar Drive mientras el host
		// está cerrado: no debe volver a arrancar en el siguiente inicio del SO.
		if e.dentro() || !escritorio.ArrancaAlIniciarSesion("eu.sytue.drive") {
			return nil
		}
		m.ID = "eu.sytue.drive"
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	return escritorio.AlIniciarSesion(m.ID, "Sytue Drive", exe, e.dentro())
}
