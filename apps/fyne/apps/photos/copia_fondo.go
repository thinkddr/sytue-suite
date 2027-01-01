// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// La copia con la app cerrada es de la edición conectada: la lanza la sesión de la
// suite. Sytue Office no la registra, y así su binario no enlaza `sesion` (C-04).

//go:build !edicionlocal

package photos

import (
	"context"
	"errors"
	"runtime"
	"runtime/debug"
	"strings"
	"sync/atomic"
	"time"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/sesion"
	"git.sytue.eu/sytue/one/apps/nucleo/ajustes"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/carrete"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/sistema"
	"git.sytue.eu/sytue/one/apps/nucleo/sistema/escritorio"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

// # La copia de seguridad con la app cerrada
//
// La misma ronda que con la app abierta (copia.go), lanzada por el sistema: en Android,
// cuando hay fotos o vídeos nuevos en la galería y cada pocas horas (TareaFondo, con la
// red que pidan los ajustes); en iOS, en la tarea de refresco que el sistema da a la app.
// La registra este `init`: en Android ese trabajo carga la biblioteca de la app sin
// correr su `main`. Lo que la app abierta y esta comparten está en el registro de la
// copia (CopiaDe), así que una de las dos espera a la otra.
//
// Solo con el dispositivo desbloqueado: la sesión de la suite no se abre con la pantalla
// bloqueada (sesion, tareas_fondo.go).
//
// # Con el Drive en la bóveda (ADR 0086)
//
// Con el Drive de la persona en la bóveda post-cuántica, las fotos se suben cifradas al
// Drive privado, y para eso hay que abrir la bóveda existente. La clave de desbloqueo es
// la de Sytue ID: va con la sesión en el almacén seguro del sistema (Keystore, Keychain,
// Secret Service, Credential Manager) y nunca se copia ni se guarda en ningún otro sitio.
//
//   - **Con la App de esta cuenta ya abierta y su Drive cifrado abierto**, la ronda en
//     segundo plano lo reutiliza al momento (sin abrir una segunda bóveda ni tocar la UI).
//   - **Sin Drive cifrado abierto** (app cerrada en Android, lanzamiento sin escena en
//     iOS, tarea programada en macOS/Linux/Windows, o app en segundo plano sin haber
//     abierto Drive), el abridor registrado por `secciones/photos` ([RegistrarDriveFondo])
//     abre la bóveda existente sin ventana ni interfaz usando exactamente los mismos
//     controles que la app abierta: testigo de trabajo, arrendamiento compartido, HTTP
//     vinculado a ese testigo, diario cifrado de la bóveda, `pqvault.Open` con
//     `ExistingOnly: true` y la clave de desbloqueo borrada al terminar, y repositorio
//     Drive con `DirectImport: false` (nunca crea, vacía ni congela nada). Al acabar la
//     ronda se cierra la bóveda y se borran sus claves de memoria.
//   - **Sin la clave en el dispositivo, con otra clave o con la bóveda aún sin migrar**,
//     no se sube nada al Drive del servidor (que respondería 409) y, si hay fotos
//     esperando, AVISA una vez al día («Abre Sytue Fotos para terminar la copia cifrada»).
//     Al abrir la app y desbloquear Drive, la copia sigue al momento ([App.DriveCifradoAbierto]).

func init() { sesion.RegistrarTareaEnFondo("photos", copiaEnFondo) }

// AbridorDriveFondo abre el Drive cifrado de la bóveda para una ronda en segundo plano
// sin interfaz y devuelve su cliente y con qué cerrarlo al acabar la ronda. Devuelve
// [ErrCopiaEsperaBoveda] cuando no hay clave en el dispositivo, la clave no abre o la
// bóveda aún no está lista.
type AbridorDriveFondo func(ctx context.Context, f sesion.EnFondo, scope storage.Scope) (drive *api.Drive, cerrar func(), err error)

var driveFondo atomic.Pointer[AbridorDriveFondo]

// RegistrarDriveFondo registra el abridor sin ventana del Drive cifrado (lo llama el
// `init` de `secciones/photos` para mantener `apps/photos` libre de `cifrado`/`mautrix`).
func RegistrarDriveFondo(f AbridorDriveFondo) {
	if f == nil {
		driveFondo.Store(nil)
		return
	}
	driveFondo.Store(&f)
}

// galeriaFondo y rutaFondo son las de verdad; las pruebas las cambian.
var (
	galeriaFondo GaleriaSistema = CarreteDelSistema{}
	rutaFondo                   = RutaRegistroCopia
)

// fondoSinMiniatura: en iOS la ronda en fondo no descomprime la foto para la miniatura de
// la galería cifrada. Son cientos de megas por foto y el sistema cierra la app; la miniatura
// la hace la galería al abrirse. Las pruebas la cambian.
var fondoSinMiniatura = runtime.GOOS == "ios"

// copiaEnFondo es la TareaEnFondo de Photos.
func copiaEnFondo(ctx context.Context, f sesion.EnFondo) sesion.Resultado {
	ruta, err := rutaFondo()
	if err != nil {
		return sesion.Fallo
	}
	c := CopiaDe(galeriaFondo, ruta)
	if !c.Ajustes().Activa {
		return sesion.SinCambios
	}
	d, cerrar, err := destinoEnFondo(ctx, f)
	defer cerrar()
	if errors.Is(err, ErrCopiaEsperaBoveda) {
		if avisar, _ := c.EsperaBoveda(ctx, f.Cuenta); avisar {
			avisoEsperaBoveda()
		}
	}
	if err != nil {
		return resultadoDeCopia(ProgresoCopia{}, err)
	}
	if fondoSinMiniatura {
		d.sinMiniatura = func() bool { return true }
		defer debug.FreeOSMemory()
	}
	p, err := c.Ronda(ctx, f.Cuenta, d, nil)
	return resultadoDeCopia(p, err)
}

// ErrCopiaEsperaBoveda: el Drive de la persona está en la bóveda (ADR 0086) y no se ha
// podido abrir en segundo plano (sin clave en el dispositivo, clave distinta o bóveda sin
// recibo de migración). La ronda no sube nada al Drive del servidor —que lo rechazaría
// con 409 una y otra vez— y lo deja para cuando la persona abra la app y desbloquee Drive.
var ErrCopiaEsperaBoveda = errors.New("photos: la copia espera a que se abra el Drive cifrado")

// appEnFondo es la App de este proceso que sabe reutilizar el Drive de la bóveda si ya
// está abierto (la registra CambiarSesion).
var appEnFondo atomic.Pointer[App]

// destinoEnFondo es a dónde sube la ronda en fondo: el Drive del servidor mientras su
// fuente siga en `legacy`; con el Drive en la bóveda, el Drive privado ya abierto de la
// App viva, o abierto sin ventana con el testigo de trabajo y la clave del dispositivo
// ([RegistrarDriveFondo]); si no, [ErrCopiaEsperaBoveda] sin tocar nada.
func destinoEnFondo(ctx context.Context, f sesion.EnFondo) (*destinoDrive, func(), error) {
	nada := func() {}
	servidor := api.NewDrive(f.URL("drive"), f.Sesion, nil)
	fotos := api.NewPhotos(f.URL("photos"), f.Sesion, nil)
	scope, ok := scopeDeCuenta(f.Cuenta)
	if !ok {
		return nuevoDestinoDrive(servidor, fotos), nada, nil
	}
	c, fin := ctxCorto(ctx)
	state, err := servidor.PrivateStorageState(c, scope)
	fin()
	if err != nil || state.Mode == "legacy" {
		// Sin saberlo (un servidor anterior, sin red), como siempre: la ronda
		// cuenta sus fallos y los reintenta.
		return nuevoDestinoDrive(servidor, fotos), nada, nil //nolint:nilerr // ver arriba
	}
	return destinoBovedaEnFondo(ctx, f, scope, fotos)
}

func destinoBovedaEnFondo(ctx context.Context, f sesion.EnFondo, scope storage.Scope, fotos *api.Photos) (*destinoDrive, func(), error) {
	nada := func() {}
	a := appEnFondo.Load()
	mismaApp := a != nil && a.GaleriaCifrada != nil
	if mismaApp {
		if cuenta, _ := a.cuenta.Load().(string); cuenta != f.Cuenta {
			mismaApp = false
		}
	}
	// 1. Si el Drive cifrado de esta cuenta ya está abierto en la App viva, reutilizarlo sin
	//    abrir una segunda bóveda ni tocar la interfaz.
	if mismaApp {
		if privado, err := a.GaleriaCifrada(ctx, false); err == nil && privado != nil {
			return nuevoDestinoDrive(privado, fotos), nada, nil
		}
	}
	// 2. Abrir la bóveda existente en segundo plano, sin ventana ni interfaz, con el testigo
	//    de trabajo, el arrendamiento, el diario cifrado y la clave del dispositivo.
	if abrir := driveFondo.Load(); abrir != nil && *abrir != nil {
		privado, cerrar, err := (*abrir)(ctx, f, scope)
		if err == nil && privado != nil {
			if cerrar == nil {
				cerrar = nada
			}
			return nuevoDestinoDrive(privado, fotos), cerrar, nil
		}
		if err != nil && !errors.Is(err, ErrCopiaEsperaBoveda) {
			return nil, nada, err
		}
		if !mismaApp || f.Auth != nil {
			return nil, nada, ErrCopiaEsperaBoveda
		}
	}
	// 3. Respaldo (pruebas unitarias sin abridor registrado): la puerta de la App viva.
	if mismaApp {
		if privado := a.driveCifradoEnFondo(ctx); privado != nil {
			return nuevoDestinoDrive(privado, fotos), nada, nil
		}
	}
	return nil, nada, ErrCopiaEsperaBoveda
}

// Lo que la ronda en fondo espera a que la puerta abra el Drive cifrado: dentro del
// plazo de la tarea, y mirando cada [pasoBovedaFondo]. Las pruebas los acortan.
var (
	esperaBovedaFondo = time.Minute
	pasoBovedaFondo   = 500 * time.Millisecond
)

// driveCifradoEnFondo es el Drive privado de esta App para la ronda en fondo: el ya
// abierto o, si está cerrado y la clave de desbloqueo está en el dispositivo, el que
// abre su puerta con ella. nil: sigue cerrado (sin clave, la clave no abre, o no da
// tiempo). Nunca toca la clave: solo pregunta si está ([App.ClaveEnDispositivo]).
func (a *App) driveCifradoEnFondo(ctx context.Context) *api.Drive {
	privado, err := a.GaleriaCifrada(ctx, false)
	if err == nil && privado != nil {
		return privado
	}
	if !errors.Is(err, ErrDriveCifradoCerrado) || a.ClaveEnDispositivo == nil || !a.ClaveEnDispositivo() {
		return nil
	}
	// Pedirlo con `abrir` es lo mismo que hace la galería al entrar
	// ([App.entrarEnCifradas]): la puerta de la bóveda de la App lo abre con la clave de
	// la sesión, fuera de esta goroutine. Aquí se mira cada poco sin depender de
	// [App.DriveCifradoAbierto], que llega por el hilo de la interfaz (así espera la app
	// abierta, [App.abrirDriveCifrado]): en segundo plano, mejor no contar con él.
	if privado, err := a.GaleriaCifrada(ctx, true); err == nil && privado != nil {
		return privado
	} else if !errors.Is(err, ErrDriveCifradoCerrado) {
		return nil
	}
	c, fin := context.WithTimeout(ctx, esperaBovedaFondo)
	defer fin()
	t := time.NewTicker(pasoBovedaFondo)
	defer t.Stop()
	for {
		select {
		case <-c.Done():
			return nil
		case <-t.C:
		}
		privado, err := a.GaleriaCifrada(c, false)
		switch {
		case err == nil && privado != nil:
			return privado
		case !errors.Is(err, ErrDriveCifradoCerrado):
			return nil
		}
	}
}

// avisoEsperaBoveda avisa en el sistema de que la copia cifrada espera a que se abra
// la app. Las pruebas lo cambian.
var avisoEsperaBoveda = avisarEsperaBoveda

func avisarEsperaBoveda() {
	t, err := Traductor(i18n.Negotiate(sistema.Idioma(), ajustes.Leer().Idioma))
	if err != nil {
		return
	}
	titulo, cuerpo := t.T("backup.encryptedWaitTitle", nil), t.T("backup.encryptedWaitBody", nil)
	aviso := escritorio.Aviso{
		ID: "eu.sytue.photos", Nombre: "Sytue Photos", Esquema: "sytue-photos",
		Titulo: titulo, Cuerpo: cuerpo, Destino: escritorio.Destino{Origen: "photos", Ruta: "/"},
	}
	if app := fyne.CurrentApp(); app != nil {
		m := app.Metadata()
		if m.ID != "" {
			aviso.ID, aviso.Nombre = m.ID, m.Name
		}
		if e := m.Custom["esquema"]; e != "" {
			aviso.Esquema = e
		}
	}
	if escritorio.Avisar(aviso) != nil {
		if app := fyne.CurrentApp(); app != nil {
			sesion.AvisoDeRespaldo(app, titulo, cuerpo)
		}
	}
}

// scopeDeCuenta saca el ámbito del Drive de una identidad de cuenta
// ([sesion.IdentidadDeCuenta]: emisor, persona y organización).
func scopeDeCuenta(cuenta string) (storage.Scope, bool) {
	partes := strings.Split(cuenta, "\x00")
	if len(partes) != 3 || partes[1] == "" || partes[2] == "" {
		return storage.Scope{}, false
	}
	s := storage.Scope{Tenant: partes[2], Subject: partes[1], Product: "drive"}
	return s, s.Valid()
}

func ctxCorto(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(ctx, 30*time.Second)
}

// resultadoDeCopia traduce cómo acabó una ronda a lo que se le dice al sistema: lo que hay
// que reintentar pronto (sin Wi-Fi, sin tiempo) es Aplazado; lo que no se arregla
// reintentando (sin permiso, sin galería, apagada) es SinCambios.
func resultadoDeCopia(p ProgresoCopia, err error) sesion.Resultado {
	switch {
	case err == nil && p.Subidas > 0:
		return sesion.Nuevos
	case err == nil, errors.Is(err, ErrCopiaEnMarcha), errors.Is(err, ErrCopiaEsperaBoveda),
		errors.Is(err, carrete.ErrSinPermiso), errors.Is(err, carrete.ErrNoDisponible):
		return sesion.SinCambios
	case errors.Is(err, ErrCopiaEsperaWifi), errors.Is(err, ErrCopiaEsperaEnergia), errors.Is(err, context.DeadlineExceeded), errors.Is(err, context.Canceled):
		return sesion.Aplazado
	default:
		return sesion.Fallo
	}
}
