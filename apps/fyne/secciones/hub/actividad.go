// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package hub

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/cifrado"
	"git.sytue.eu/sytue/one/apps/fyne/sesion"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/auth"
	privateBases "git.sytue.eu/sytue/one/apps/nucleo/bases"
	privateDrive "git.sytue.eu/sytue/one/apps/nucleo/drive"
	privateERP "git.sytue.eu/sytue/one/apps/nucleo/erp"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	mx "git.sytue.eu/sytue/one/apps/nucleo/matrix"
	privateNotes "git.sytue.eu/sytue/one/apps/nucleo/notes"
	"git.sytue.eu/sytue/one/apps/nucleo/recoverywrap"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/pqvault"
)

// # La actividad reciente de los productos que viven en el repositorio privado
//
// Con la fuente de Notes, Bases, el ERP o Drive fuera del servidor, el Hub no da su
// actividad (ADR 0078, enmienda del 2026-12-06): dice que es privada y no manda nada.
// One abre el repositorio de cada uno como abre el calendario para la agenda
// (calendarioDeLaCuenta): por la API si sigue `legacy`, y entonces no hay nada que leer
// aquí, porque la da el Hub; o el repositorio privado del producto, sin aviso de
// escritura. Montado, su lector se pone en `actividad` (api.HubConPrivados), que lo
// mezcla con lo del servidor.
//
// Solo se lee: los lectores reciben la interfaz de datos del repositorio, no una fachada
// que escriba. Y no se ve: si el repositorio pide configurar el dispositivo, eso se hace
// en la app del producto; aquí su actividad falta y la portada lo dice (Reciente.SinLeer).
//
// «Mi unidad» de Drive se abre en estricto solo lectura sobre una bóveda que YA existe
// (cifrado.AbrirDriveSoloLecturaDeSesion + api.RecientesDeDrive): nunca crea ni vacía la
// bóveda, nunca congela ni importa una fuente `legacy`, ni toca o reanuda el diario de
// subidas. Si la cuenta sigue en `legacy`, aún no tiene bóveda, está bloqueada o falla
// al abrir, se silencia y no se registra origen de Drive (en `legacy` la sigue dando el
// servidor; con la cuenta en bóveda, Drive sigue en el aviso «en dispositivo»). Al salir,
// cambiar de cuenta o desmontar se quita el lector y se cierra la bóveda de inmediato.

// lectorActividad es un lector de actividad reciente con arranque y cierre limpios.
type lectorActividad interface {
	Start()
	Close()
}

// lectoresDeLaCuenta prepara los repositorios de Notes, Bases, el ERP y Drive de la
// cuenta para la actividad de One. Lo que no se pueda preparar se queda fuera, y la
// actividad de ese producto falta; el resto sigue.
func lectoresDeLaCuenta(s *sesion.Suite, a fyne.App, w fyne.Window, t *i18n.Translator, actividad *api.HubConPrivados) ([]lectorActividad, *lectorDrive) {
	traducir := func(key string) string { return t.T(key, nil) }
	idioma := string(s.Idioma()) // el de los rótulos del ERP, como en su app
	var out []lectorActividad
	if notas, err := lectorDe(s, a, w, traducir, actividad, "notes", cifrado.ModoNotes(s),
		func(ctx context.Context, resources *cifrado.Resources[*mx.Client]) (cifrado.ApplicationPlan[*privateNotes.Repository], error) {
			return cifrado.NewNotesApplicationPlan(ctx, resources, s, nil, privateNotes.New)
		},
		func(repository *privateNotes.Repository) api.LectorReciente {
			return api.RecientesDeNotes(repository, s.Apex())
		}); err == nil {
		out = append(out, notas)
	}
	if bases, err := lectorDe(s, a, w, traducir, actividad, "bases", cifrado.ModoBases(s),
		func(ctx context.Context, resources *cifrado.Resources[*mx.Client]) (cifrado.ApplicationPlan[*privateBases.Repository], error) {
			return cifrado.NewBasesApplicationPlan(ctx, resources, s, nil)
		},
		func(repository *privateBases.Repository) api.LectorReciente {
			return api.RecientesDeBases(repository, s.Apex())
		}); err == nil {
		out = append(out, bases)
	}
	if erp, err := lectorDe(s, a, w, traducir, actividad, "erp", cifrado.ModoERP(s, idioma),
		func(ctx context.Context, resources *cifrado.Resources[*mx.Client]) (cifrado.ApplicationPlan[*privateERP.Repository], error) {
			return cifrado.NewERPApplicationPlan(ctx, resources, s, idioma, nil)
		},
		func(repository *privateERP.Repository) api.LectorReciente {
			return api.RecientesDeERP(repository, s.Apex())
		}); err == nil {
		out = append(out, erp)
	}
	drive := lectorDriveDe(s, actividad)
	if drive != nil {
		out = append(out, drive)
	}
	return out, drive
}

// lectorDe es la aplicación de registros de `producto` que no se ve: al montar su
// repositorio pone su lector en la actividad, y al desmontarlo (otra cuenta, salir, el
// bloqueo) lo quita. Sin Soltar: devolver la fuente al servidor es una decisión de la app
// del producto, no algo que se ofrezca de paso desde One.
func lectorDe[R cifrado.RecordApplicationRepository](
	s *sesion.Suite, a fyne.App, w fyne.Window, traducir func(string) string, actividad *api.HubConPrivados,
	producto string, modo cifrado.ModoFuente,
	plan func(context.Context, *cifrado.Resources[*mx.Client]) (cifrado.ApplicationPlan[R], error),
	lector func(R) api.LectorReciente,
) (*cifrado.AplicacionRegistros[R], error) {
	app, err := cifrado.NuevaAplicacionRegistros(cifrado.AplicacionRegistrosConfig[R]{
		Matrix: cifrado.PrivateApplicationConfig[R]{
			Suite: s, Application: a, Window: w, Product: producto, Translate: traducir,
			Build: plan,
			Mount: func(_ context.Context, _ *cifrado.Resources[*mx.Client], repository R) (cifrado.ApplicationView, error) {
				quitar := actividad.Poner(producto, lector(repository))
				return cifrado.ApplicationView{Object: container.NewStack(), Detach: quitar}, nil
			},
		},
		Modo: modo,
		// Por la API la actividad la da el Hub: aquí no hay nada que leer.
		API: func(cifrado.Cuenta) (cifrado.ApplicationView, error) {
			return cifrado.ApplicationView{Object: container.NewStack()}, nil
		},
	})
	if err != nil {
		slog.Warn("hub: sin el repositorio de la cuenta; su actividad reciente no estará disponible", "producto", producto, "error", err)
		return nil, err
	}
	return app, nil
}

// sesionDrive resume lo que decide si la bóveda de Drive puede seguir abierta para la
// cuenta actual sin mezclar sesiones ni cuentas distintas. `epoca` es
// `sesion.Estado.EpocaSesion`: cambia al cambiar de cuenta o reentrar, no en cada
// renovación de token.
type sesionDrive struct {
	owner    auth.IdentitySnapshot
	dentro   bool
	epoca    string
	conClave bool
}

// driveAbierto es el repositorio de solo lectura ya inicializado y sus operaciones de
// refresco y cierre. Se sustituye en pruebas de ciclo de vida.
type driveAbierto struct {
	datos     api.DriveData
	refrescar func(context.Context) error
	cerrar    func()
}

type lectorDriveConfig struct {
	identidad    func() sesionDrive
	abrir        func(context.Context) (*driveAbierto, error)
	apex         func() string
	actividad    *api.HubConPrivados
	avisarWidget func()
}

// lectorDrive mantiene abierto en estricto solo lectura el Drive de la bóveda de la
// cuenta actual para la actividad reciente de One y su widget. Nunca muestra interfaz,
// nunca crea bóveda ni importa datos y libera su asa al salir, cambiar de cuenta o cerrar.
type lectorDrive struct {
	identidad    func() sesionDrive
	abrir        func(context.Context) (*driveAbierto, error)
	apex         func() string
	actividad    *api.HubConPrivados
	avisarWidget func()

	mu         sync.Mutex
	iniciado   bool
	cerrado    bool
	estado     sesionDrive
	turno      uint64
	life       context.Context
	cancel     context.CancelFunc
	abriendo   bool
	abierto    *driveAbierto
	quitar     func()
	cierrePrev <-chan struct{}

	wg sync.WaitGroup
}

// lectorDriveDe conecta el lector de solo lectura de la bóveda de Drive con la sesión
// de la suite. No arranca ni abre nada hasta Start (respeta el arranque sin escena).
func lectorDriveDe(s *sesion.Suite, actividad *api.HubConPrivados) *lectorDrive {
	if s.SinSesion() || actividad == nil {
		return nil
	}
	l := nuevoLectorDrive(lectorDriveConfig{
		identidad: func() sesionDrive { return sesionDriveDe(s) },
		abrir: func(ctx context.Context) (*driveAbierto, error) {
			abierto, err := cifrado.AbrirDriveSoloLecturaDeSesion(ctx, s)
			if err != nil {
				return nil, err
			}
			return &driveAbierto{
				datos:     abierto.Repository,
				refrescar: abierto.Repository.Refresh,
				cerrar:    abierto.Close,
			}, nil
		},
		apex:         func() string { return s.Apex() },
		actividad:    actividad,
		avisarWidget: func() { s.AvisarWidget() },
	})
	s.AlCambiar(func(sesion.Estado) { l.adoptar() })
	s.AlVolver(func() { l.Revisar() })
	return l
}

func nuevoLectorDrive(cfg lectorDriveConfig) *lectorDrive {
	return &lectorDrive{
		identidad:    cfg.identidad,
		abrir:        cfg.abrir,
		apex:         cfg.apex,
		actividad:    cfg.actividad,
		avisarWidget: cfg.avisarWidget,
	}
}

func sesionDriveDe(s *sesion.Suite) sesionDrive {
	if s.SinSesion() {
		return sesionDrive{}
	}
	e := s.Estado()
	owner := s.Sesion.SnapshotIdentity()
	clave, _ := s.Sesion.Desbloqueo()
	conClave := len(clave) == recoverywrap.UnlockKeyLen
	clear(clave)
	return sesionDrive{
		owner:    owner,
		dentro:   e.Dentro() && owner.Subject != "" && owner.Organization != "",
		epoca:    e.EpocaSesion,
		conClave: conClave,
	}
}

// Start habilita el seguimiento de la sesión y lanza la apertura en diferido si hay
// sesión con clave de desbloqueo. Idempotente.
func (d *lectorDrive) Start() {
	if d == nil {
		return
	}
	d.mu.Lock()
	if d.cerrado || d.iniciado {
		d.mu.Unlock()
		return
	}
	d.iniciado = true
	d.mu.Unlock()
	d.adoptar()
}

// Activo dice si la bóveda de Drive está abierta y conectada a la actividad de One.
func (d *lectorDrive) Activo() bool {
	if d == nil {
		return false
	}
	d.mu.Lock()
	activo := !d.cerrado && d.abierto != nil
	d.mu.Unlock()
	return activo
}

// Revisar reintenta abrir en silencio si hay sesión con clave pero Drive aún no estaba
// montado (p. ej. al volver de la app Drive o de la web tras migrar la bóveda).
func (d *lectorDrive) Revisar() {
	if d == nil {
		return
	}
	est := d.identidad()
	d.mu.Lock()
	if d.cerrado || !d.iniciado {
		d.mu.Unlock()
		return
	}
	if d.estado != est {
		d.mu.Unlock()
		d.adoptar()
		return
	}
	if !est.dentro || !est.conClave || d.abierto != nil || d.abriendo {
		d.mu.Unlock()
		return
	}
	d.iniciarAperturaLocked(est)
	d.mu.Unlock()
}

// Close detiene cualquier apertura en vuelo, retira el lector de Drive de `actividad`,
// cierra la bóveda borrando sus claves de memoria y espera a que acaben sus rutinas.
func (d *lectorDrive) Close() {
	if d == nil {
		return
	}
	d.mu.Lock()
	if d.cerrado {
		d.mu.Unlock()
		return
	}
	d.cerrado = true
	retiro := d.soltarLocked()
	d.mu.Unlock()
	d.ejecutarRetiro(retiro, true)
	d.wg.Wait()
}

type retiroDrive struct {
	quitar      func()
	cerrar      func()
	cierreHecho chan struct{}
}

func (d *lectorDrive) adoptar() {
	est := d.identidad()
	d.mu.Lock()
	if d.cerrado || !d.iniciado {
		d.mu.Unlock()
		return
	}
	mismaCuenta := d.estado.dentro == est.dentro &&
		d.estado.owner == est.owner &&
		d.estado.epoca == est.epoca
	if mismaCuenta {
		if !est.dentro {
			d.estado = est
			d.mu.Unlock()
			return
		}
		if !est.conClave {
			retiro := d.soltarLocked()
			d.estado = est
			d.mu.Unlock()
			d.ejecutarRetiro(retiro, false)
			return
		}
		desbloqueada := !d.estado.conClave && est.conClave
		d.estado = est
		if !desbloqueada || d.abierto != nil || d.abriendo {
			d.mu.Unlock()
			return
		}
		d.iniciarAperturaLocked(est)
		d.mu.Unlock()
		return
	}
	retiro := d.soltarLocked()
	d.estado = est
	if est.dentro && est.conClave {
		d.iniciarAperturaLocked(est)
	}
	d.mu.Unlock()
	d.ejecutarRetiro(retiro, false)
}

func (d *lectorDrive) soltarLocked() retiroDrive {
	d.turno++
	if d.cancel != nil {
		d.cancel()
	}
	d.life, d.cancel = nil, nil
	d.abriendo = false
	quitar := d.quitar
	d.quitar = nil
	abierto := d.abierto
	d.abierto = nil
	if abierto == nil {
		return retiroDrive{quitar: quitar}
	}
	hecho := make(chan struct{})
	d.cierrePrev = hecho
	return retiroDrive{quitar: quitar, cerrar: abierto.cerrar, cierreHecho: hecho}
}

func (d *lectorDrive) ejecutarRetiro(r retiroDrive, sincrono bool) {
	if r.quitar != nil {
		r.quitar()
		if d.avisarWidget != nil {
			d.avisarWidget()
		}
	}
	if r.cerrar == nil {
		return
	}
	terminar := func() {
		defer close(r.cierreHecho)
		r.cerrar()
	}
	if sincrono {
		terminar()
		return
	}
	d.wg.Go(terminar)
}

func (d *lectorDrive) iniciarAperturaLocked(est sesionDrive) {
	if d.cancel != nil {
		d.cancel()
	}
	life, cancel := context.WithCancel(context.Background()) //nolint:gosec // G118: soltarLocked y Close llaman a cancel.
	d.turno++
	turno := d.turno
	d.life, d.cancel = life, cancel
	d.abriendo = true
	esperar := d.cierrePrev
	d.wg.Go(func() {
		d.abrirEnFondo(life, turno, est, esperar)
	})
}

func (d *lectorDrive) abrirEnFondo(life context.Context, turno uint64, est sesionDrive, esperar <-chan struct{}) {
	if !esperarCierrePrevio(life, esperar) {
		return
	}
	abierto, err := d.abrir(life)
	if err != nil || abierto == nil {
		d.fallarApertura(life, turno, abierto, err)
		return
	}
	d.publicarAbierto(life, turno, est, abierto)
}

func esperarCierrePrevio(life context.Context, esperar <-chan struct{}) bool {
	if esperar != nil {
		select {
		case <-esperar:
		case <-life.Done():
			return false
		}
	}
	return life.Err() == nil
}

func (d *lectorDrive) fallarApertura(life context.Context, turno uint64, abierto *driveAbierto, err error) {
	if abierto != nil && abierto.cerrar != nil {
		abierto.cerrar()
	}
	if err != nil && !errors.Is(err, context.Canceled) && !errors.Is(err, cifrado.ErrSinBoveda) && !errors.Is(err, pqvault.ErrSignin) {
		slog.Debug("hub: sin lectura de la bóveda de Drive; su actividad seguirá marcada en el dispositivo", "error", err)
	}
	d.mu.Lock()
	if d.turno == turno && d.life == life {
		d.abriendo = false
	}
	d.mu.Unlock()
}

func (d *lectorDrive) publicarAbierto(life context.Context, turno uint64, est sesionDrive, abierto *driveAbierto) {
	actual := d.identidad()
	misma := actual.dentro && actual.conClave && actual.owner == est.owner && actual.epoca == est.epoca
	d.mu.Lock()
	vigente := misma && !d.cerrado && d.iniciado && d.turno == turno && d.life == life && life.Err() == nil
	if !vigente {
		d.mu.Unlock()
		if abierto.cerrar != nil {
			abierto.cerrar()
		}
		return
	}
	d.abriendo = false
	d.abierto = abierto
	d.mu.Unlock()

	quitar := d.actividad.Poner("drive", d.lectorPara(life, turno, est, abierto))
	d.mu.Lock()
	if d.cerrado || d.turno != turno || d.abierto != abierto {
		d.mu.Unlock()
		quitar()
		return
	}
	d.quitar = quitar
	d.mu.Unlock()

	if d.avisarWidget != nil {
		d.avisarWidget()
	}
}

func (d *lectorDrive) lectorPara(life context.Context, turno uint64, est sesionDrive, abierto *driveAbierto) api.LectorReciente {
	apex := api.ApexProd
	if d.apex != nil {
		apex = d.apex()
	}
	base := api.RecientesDeDrive(abierto.datos, apex)
	return func(ctx context.Context, limite int) ([]api.HubHit, error) {
		if !d.sigueVigente(life, turno, est, abierto) {
			return nil, auth.ErrAuthorizationChanged
		}
		if abierto.refrescar != nil {
			if err := abierto.refrescar(ctx); err != nil {
				if err := d.tratarErrorRefresco(ctx, turno, abierto, err); err != nil {
					return nil, err
				}
			}
		}
		if !d.sigueVigente(life, turno, est, abierto) {
			return nil, auth.ErrAuthorizationChanged
		}
		hits, err := base(ctx, limite)
		if err != nil {
			if falloTerminalDrive(err) {
				d.desmontarSi(turno, abierto)
			}
			return nil, err
		}
		if !d.sigueVigente(life, turno, est, abierto) {
			return nil, auth.ErrAuthorizationChanged
		}
		return hits, nil
	}
}

func (d *lectorDrive) tratarErrorRefresco(ctx context.Context, turno uint64, abierto *driveAbierto, err error) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if falloTerminalDrive(err) {
		d.desmontarSi(turno, abierto)
		return err
	}
	// Ante un fallo transitorio de red/servidor, Repository.Refresh conserva la última
	// proyección autenticada de esta cuenta y podemos leerla sin tirar la actividad.
	return nil
}

func (d *lectorDrive) sigueVigente(life context.Context, turno uint64, est sesionDrive, abierto *driveAbierto) bool {
	actual := d.identidad()
	if !actual.dentro || !actual.conClave || actual.owner != est.owner || actual.epoca != est.epoca {
		d.desmontarSi(turno, abierto)
		return false
	}
	d.mu.Lock()
	ok := !d.cerrado && d.iniciado && d.turno == turno && d.life == life && d.abierto == abierto && life.Err() == nil
	d.mu.Unlock()
	return ok
}

func (d *lectorDrive) desmontarSi(turno uint64, abierto *driveAbierto) {
	d.mu.Lock()
	if d.turno != turno || d.abierto != abierto {
		d.mu.Unlock()
		return
	}
	retiro := d.soltarLocked()
	d.mu.Unlock()
	d.ejecutarRetiro(retiro, false)
}

func falloTerminalDrive(err error) bool {
	if errors.Is(err, auth.ErrAuthorizationChanged) ||
		errors.Is(err, pqvault.ErrClosed) ||
		errors.Is(err, pqvault.ErrIdentity) ||
		errors.Is(err, pqvault.ErrWrong) ||
		errors.Is(err, pqvault.ErrChanged) ||
		errors.Is(err, cifrado.ErrSinBoveda) ||
		errors.Is(err, privateDrive.ErrClosed) ||
		errors.Is(err, privateDrive.ErrNotReady) ||
		errors.Is(err, privateDrive.ErrSource) {
		return true
	}
	if apiErr, ok := errors.AsType[*api.Error](err); ok {
		switch apiErr.Status {
		case http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound, http.StatusGone:
			return true
		}
	}
	return false
}
