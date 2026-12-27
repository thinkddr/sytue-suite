// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cifrado

// El Drive de la bóveda para las apps que lo usan DE PASO (ADR 0086): «Guardar en
// Drive» de Docus, Calcus y Diapos nativos, y «Guardar en Drive» y «Adjuntar de Drive»
// del buzón privado de Mail. Es lo que hacen Photos y PDF (AplicacionDrive), con tres
// diferencias:
//
//   - No se abre hasta que la persona pulsa una de esas acciones: nunca por su cuenta
//     al arrancar, al abrir un documento ni al leer un correo. Entonces, si este
//     dispositivo aún no tiene el Drive de la bóveda abierto, se enseña ENCIMA de la
//     app la puerta de la bóveda (PuertaBoveda: abrir con la clave de Sytue ID del
//     dispositivo, volver a entrar si no abre).
//   - La ofimática (Destinos) no espera a la puerta: dice que se guarde otra vez. Mail
//     (Abierto) SÍ espera y termina lo que la persona pulsó: con la clave en el
//     dispositivo la puerta abre sola, y pedirle que vuelva a pulsar era un paso de
//     desbloqueo que no le tocaba dar.
//   - Si la fuente del servidor está retenida (PuertaDriveDeSesion), la puerta enseña
//     la fuente retenida SIN su salida (SinSoltar): soltarla vacía la bóveda si quedan
//     restos, y eso se hace desde Sytue Drive, con el Drive entero a la vista, no al
//     guardar un adjunto. Quien espera deja de esperar y se le dice que el Drive aún no
//     está en la bóveda (ErrBovedaPendiente).
//
// Desde el 2026-12-06 las apps no usan Matrix para Drive: aquí ya no hay rama de
// Matrix que evitar, y nada prepara el dispositivo para Matrix.

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/sesion"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/auth"
	privateDrive "git.sytue.eu/sytue/one/apps/nucleo/drive"
	"git.sytue.eu/sytue/one/apps/nucleo/office/guardardrive"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

// DriveOficina es el Drive de la bóveda de una app que lo usa de paso (la ofimática y
// Mail). Sus métodos, salvo Destinos y Abierto, se llaman desde el hilo de la interfaz.
type DriveOficina struct {
	app      *AplicacionDrive
	fallo    error
	driveURL string
	slot     *fyne.Container
	acceso   atomic.Pointer[accesoOficina]
	// identidad es quien tiene la sesión ahora.
	identidad func() auth.IdentitySnapshot
	dispatch  func(func())
	// enBoveda dice, sin claves, si el Drive de una cuenta ya está en la bóveda (su
	// fuente del servidor no sigue en `legacy`), y clave, si la clave de desbloqueo de
	// Sytue ID está en este dispositivo. Los usa Abierto; las pruebas los cambian.
	enBoveda func(context.Context, Cuenta) (bool, error)
	clave    func() bool

	mu        sync.Mutex
	pedido    bool
	pedidoPor auth.IdentitySnapshot
	// esperando son los Abierto que esperan a que abra. cambio se cierra (y se cambia
	// por otro) cuando abre, cuando la puerta se para en la fuente retenida y cuando
	// falla; fallado es ese fallo, y retenida, esa parada.
	esperando int
	cambio    chan struct{}
	fallado   error
	retenida  bool
}

// accesoOficina es el repositorio de la bóveda montado y la cuenta que lo abrió: repo
// para guardar un documento (guardardrive) y datos, el mismo repositorio, para usarlo
// como un Drive más (Abierto).
type accesoOficina struct {
	repo   guardardrive.Repositorio
	datos  api.DriveData
	cuenta Cuenta
}

// NuevoDriveOficina prepara el Drive de la bóveda de una app que lo usa de paso. No abre
// nada. Si este dispositivo no puede tener Drive de la bóveda (sin almacén de claves,
// por ejemplo), lo recuerda: pedirlo con el Drive en la bóveda lo dice.
//
// La app y la ventana eran las de la app de Matrix, que ya no se construye: siguen en
// la firma porque los anfitriones (secciones/) las pasan.
func NuevoDriveOficina(suite *sesion.Suite, _ fyne.App, _ fyne.Window, translate func(string) string) *DriveOficina {
	d := &DriveOficina{slot: container.NewStack(), dispatch: fyne.Do}
	if suite.SinSesion() {
		d.fallo = ErrPrivateResources
		return d
	}
	d.driveURL = suite.URL("drive")
	d.identidad = suite.Sesion.SnapshotIdentity
	d.enBoveda = func(ctx context.Context, cuenta Cuenta) (bool, error) {
		return driveEnBoveda(ctx, api.NewDrive(d.driveURL, cuenta.HTTP(), nil), cuenta)
	}
	d.clave = func() bool { return claveEnDispositivo(suite.Sesion) }
	d.app, d.fallo = NuevaAplicacionDrive(AplicacionDriveConfig{
		Suite:     suite,
		Translate: translate,
		CanStart:  d.puedeEmpezar,
		State:     d.alEstado,
		MontarBoveda: func(_ context.Context, cuenta Cuenta, repo *privateDrive.Repository) (ApplicationView, error) {
			soltar := d.abierto(&accesoOficina{repo: repo, datos: repo, cuenta: cuenta})
			return ApplicationView{Object: ui.NuevoVacio(translate("matrix.title"), ""), Detach: soltar}, nil
		},
		SinSoltar: true,
		Franja:    true, // Envolver la pone encima del editor
		AlRetener: d.alRetener,
	})
	return d
}

// Objeto es la franja que va encima de la app: vacía hasta que hace falta
// desbloquear el Drive de la bóveda.
func (d *DriveOficina) Objeto() fyne.CanvasObject { return d.slot }

// Envolver pone la franja encima de `editor` (el editor de la ofimática, o el buzón). Con
// ui.Pila y no con NewBorder, que deja el relleno del tema aunque la franja esté vacía.
func (d *DriveOficina) Envolver(editor fyne.CanvasObject) fyne.CanvasObject {
	return container.New(ui.Pila{Elastico: 1}, d.slot, editor)
}

// CancelarEspera corta cualquier espera al navegador abierta en la puerta del Drive.
func (d *DriveOficina) CancelarEspera() {
	if d != nil && d.app != nil {
		d.app.CancelarEspera()
	}
}

// Close desmonta lo de la bóveda.
func (d *DriveOficina) Close() {
	if d.app != nil {
		d.app.Close()
	}
}

// puedeEmpezar es el CanStart de la app: solo tras pedirlo («Guardar en Drive»,
// «Adjuntar de Drive») y para quien lo pidió.
func (d *DriveOficina) puedeEmpezar() bool {
	d.mu.Lock()
	pedido, por := d.pedido, d.pedidoPor
	d.mu.Unlock()
	return pedido && d.identidad != nil && d.identidad() == por
}

// abierto guarda el Drive de la bóveda recién montado, quita la puerta y despierta a
// quien espera en Abierto. Devuelve lo que lo suelta al desmontarlo.
func (d *DriveOficina) abierto(acceso *accesoOficina) func() {
	d.acceso.Store(acceso)
	d.soltarPedido()
	d.avisarCambio(nil)
	return func() { d.acceso.CompareAndSwap(acceso, nil) }
}

// alRetener es el AlRetener de la app: la puerta se paró en la fuente retenida. Se
// queda a la vista (dice que se suelta desde Sytue Drive, y deja reintentar), y quien
// espera deja de esperar: no va a abrir hasta que alguien la suelte.
func (d *DriveOficina) alRetener() {
	d.mu.Lock()
	d.retenida = true
	d.mu.Unlock()
	d.avisarCambio(nil)
}

// alEstado es el State de la app: un fallo al abrir el Drive de la bóveda (no se pudo
// decidir, o la bóveda abrió y su Drive no cargó) despierta a quien espera. La puerta
// sigue arriba con el motivo y «Reintentar».
func (d *DriveOficina) alEstado(estado ApplicationState, err error) {
	if estado != ApplicationFailed {
		return
	}
	if err == nil {
		err = ErrPrivateResources
	}
	d.avisarCambio(err)
}

// avisarCambio despierta a los Abierto que esperan; con `fallo`, abrir falló.
func (d *DriveOficina) avisarCambio(fallo error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if fallo != nil {
		d.fallado = fallo
	}
	if d.cambio != nil {
		close(d.cambio)
		d.cambio = nil
	}
}

// vigilar es lo que Abierto mira en cada vuelta: el canal que se cerrará con el
// próximo cambio, el último fallo y si se paró en la fuente retenida. Se toma ANTES
// de mirar si ya abrió, para no perderse un cambio que llegue entre medias.
func (d *DriveOficina) vigilar() (cambio <-chan struct{}, retenida bool, fallado error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.cambio == nil {
		d.cambio = make(chan struct{})
	}
	return d.cambio, d.retenida, d.fallado
}

func (d *DriveOficina) soltarPedido() {
	d.mu.Lock()
	d.pedido = false
	d.mu.Unlock()
	d.render()
}

func (d *DriveOficina) render() {
	d.mu.Lock()
	pedido := d.pedido
	d.mu.Unlock()
	d.slot.Objects = nil
	if pedido && d.app != nil {
		d.slot.Objects = []fyne.CanvasObject{d.app.Objeto()}
	}
	d.slot.Refresh()
	ui.RecolocarBarraSuite(d.slot)
}

// pedir enseña la puerta y la (re)intenta, para la cuenta de ahora.
func (d *DriveOficina) pedir() {
	if d.app == nil || d.identidad == nil {
		return
	}
	d.mu.Lock()
	d.pedido, d.pedidoPor = true, d.identidad()
	d.mu.Unlock()
	d.render()
	d.app.Retry()
}

// mismaPersona: la bóveda montada es de la cuenta que guarda.
func mismaPersona(a, b storage.Scope) bool {
	return a.Tenant == b.Tenant && a.Subject == b.Subject
}

// abiertoPara es el Drive de la bóveda montado, si es de la persona de `cuenta` y su
// cuenta sigue vigente.
func (d *DriveOficina) abiertoPara(ctx context.Context, cuenta Cuenta) *accesoOficina {
	a := d.acceso.Load()
	if a == nil || !mismaPersona(a.cuenta.PrivateStorageScope(), cuenta.PrivateStorageScope()) || a.cuenta.Check(ctx) != nil {
		return nil
	}
	return a
}

// boveda es Destinos.Boveda para `cuenta`.
func (d *DriveOficina) boveda(cuenta Cuenta) func(context.Context) (guardardrive.Repositorio, error) {
	return func(ctx context.Context) (guardardrive.Repositorio, error) {
		if err := cuenta.Check(ctx); err != nil {
			return nil, err
		}
		if a := d.abiertoPara(ctx, cuenta); a != nil {
			return a.repo, nil
		}
		if d.fallo != nil || d.app == nil {
			return nil, guardardrive.ErrBovedaNoDisponible
		}
		// La puerta se pide también si se paró en la fuente retenida: así se mira otra
		// vez, por si Sytue Drive la soltó y ya importó.
		d.mu.Lock()
		retenida := d.retenida
		d.retenida = false
		d.mu.Unlock()
		//nolint:contextcheck // La puerta vive lo que la cuenta, no lo que esta petición.
		d.dispatch(func() {
			if cuenta.Check(cuenta.Context()) == nil {
				d.pedir()
			}
		})
		if retenida {
			return nil, guardardrive.ErrBovedaPendiente
		}
		return nil, guardardrive.ErrBovedaCerrada
	}
}

// esperaDriveBoveda es lo más que Abierto espera a que el Drive de la bóveda abra. Con
// la clave en el dispositivo la puerta abre sola en segundos; el resto del plazo es
// para cuando no abre y la persona responde a la puerta (volver a entrar en Sytue ID
// es ir al navegador y volver). Las pruebas lo acortan.
var esperaDriveBoveda = 2 * time.Minute

// Abierto es el Drive de la bóveda de `cuenta` ABIERTO, como un Drive más: un api.Drive
// sobre sus datos privados, así que lo que sube queda cifrado en este dispositivo y lo
// que baja llega descifrado. Es el de «Guardar en Drive» y «Adjuntar de Drive» del
// buzón privado de Mail.
//
// Si aún no está abierto, lo abre —la puerta, encima de la app, con la clave de Sytue
// ID del dispositivo— y ESPERA a que abra (como mucho esperaDriveBoveda): la acción que
// pulsó la persona se completa sola. Solo no lo intenta cuando de verdad no se puede, y
// el error dice por qué:
//
//   - ErrBovedaNoDisponible: este dispositivo no puede tener el Drive de la bóveda.
//   - ErrBovedaPendiente: el Drive de la persona aún no ha pasado a la bóveda: sigue en
//     el servidor (`legacy`), o su fuente está retenida. Con la fuente en `legacy` NO se
//     abre: la bóveda la importaría y dejaría congelado el Drive del servidor, y pasar
//     el Drive a la bóveda —o soltar la fuente retenida— es cosa de Sytue Drive, no de
//     guardar un adjunto.
//   - ErrBovedaSinClave: la clave de Sytue ID no está en este dispositivo. La puerta iría
//     sola al navegador a por ella; por un adjunto no se manda a nadie a entrar.
//   - ErrBovedaCerrada: no abrió a tiempo, o falló al abrir. La puerta sigue arriba con
//     el motivo y lo que se puede hacer (reintentar, volver a entrar).
//
// Se llama fuera del hilo de la interfaz: bloquea mientras espera.
func (d *DriveOficina) Abierto(ctx context.Context, cuenta Cuenta) (*api.Drive, error) {
	if d == nil || cuenta == nil {
		return nil, guardardrive.ErrBovedaNoDisponible
	}
	if err := cuenta.Check(ctx); err != nil {
		return nil, err
	}
	if a := d.abiertoPara(ctx, cuenta); a != nil {
		return d.comoDrive(cuenta, a)
	}
	if err := d.sePuedeAbrir(ctx, cuenta); err != nil {
		return nil, err
	}
	defer d.apuntarEspera(cuenta)() //nolint:contextcheck // La puerta vive lo que la cuenta, no lo que esta petición.
	return d.esperarAbierto(ctx, cuenta)
}

// sePuedeAbrir dice, ANTES de enseñar ninguna puerta, si abrir el Drive de la bóveda de
// `cuenta` tiene sentido, y si no, por qué (los errores de Abierto).
func (d *DriveOficina) sePuedeAbrir(ctx context.Context, cuenta Cuenta) error {
	if d.fallo != nil || d.app == nil || d.enBoveda == nil {
		return guardardrive.ErrBovedaNoDisponible
	}
	enBoveda, err := d.enBoveda(ctx, cuenta)
	switch {
	case err != nil:
		return err
	case !enBoveda:
		return guardardrive.ErrBovedaPendiente
	case d.clave == nil || !d.clave():
		return guardardrive.ErrBovedaSinClave
	}
	return nil
}

// apuntarEspera cuenta a quien va a esperar y, si es el primero, pide la puerta.
// Devuelve lo que lo descuenta.
func (d *DriveOficina) apuntarEspera(cuenta Cuenta) func() {
	d.mu.Lock()
	// Si ya hay quien espera, se espera con él: pedirlo otra vez cerraría la puerta que
	// está abriendo para empezar otra.
	primero := d.esperando == 0
	if primero {
		// La puerta se vuelve a mirar entera: lo de la vez anterior no cuenta.
		d.fallado, d.retenida = nil, false
	}
	d.esperando++
	d.mu.Unlock()
	if primero {
		//nolint:contextcheck // La puerta vive lo que la cuenta, no lo que esta petición.
		d.dispatch(func() {
			if cuenta.Check(cuenta.Context()) == nil {
				d.pedir()
			}
		})
	}
	return func() {
		d.mu.Lock()
		d.esperando--
		d.mu.Unlock()
	}
}

// esperarAbierto espera a que el Drive de la bóveda de `cuenta` abra, como mucho
// esperaDriveBoveda, y lo da; o dice por qué dejó de esperar.
func (d *DriveOficina) esperarAbierto(ctx context.Context, cuenta Cuenta) (*api.Drive, error) {
	plazo := time.NewTimer(esperaDriveBoveda)
	defer plazo.Stop()
	for {
		cambio, retenida, fallado := d.vigilar()
		if err := cuenta.Check(ctx); err != nil {
			return nil, err
		}
		if a := d.abiertoPara(ctx, cuenta); a != nil {
			return d.comoDrive(cuenta, a)
		}
		switch {
		case retenida:
			return nil, guardardrive.ErrBovedaPendiente
		case fallado != nil:
			return nil, errors.Join(guardardrive.ErrBovedaCerrada, fallado)
		}
		select {
		case <-cambio:
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-plazo.C:
			return nil, guardardrive.ErrBovedaCerrada
		}
	}
}

// MotivoDriveDePaso es, de un error de Abierto, la clave del catálogo común que dice
// por qué no abrió, para contárselo a la persona en vez de un «inténtalo de nuevo» que
// no lo arregla; "" si no es suyo (sin red, la sesión cambió…).
//
// ponytail: son textos que la web ya tiene, no unos de Mail: «vault.moveOffer» habla
// del «cifrado anterior» y también sale con el Drive aún en el servidor, sin cifrar.
func MotivoDriveDePaso(err error) string {
	switch {
	case errors.Is(err, guardardrive.ErrBovedaSinClave):
		return "matrix.signInBody"
	case errors.Is(err, guardardrive.ErrBovedaPendiente):
		return "vault.moveOffer"
	case errors.Is(err, guardardrive.ErrBovedaNoDisponible):
		return "matrix.failed"
	case errors.Is(err, guardardrive.ErrBovedaCerrada):
		return "vault.failed"
	}
	return ""
}

// comoDrive es el Drive de la bóveda montado como un api.Drive sobre sus datos
// privados: todo lo que no son sus datos falla cerrado, sin tocar el Drive del servidor.
func (d *DriveOficina) comoDrive(cuenta Cuenta, a *accesoOficina) (*api.Drive, error) {
	if a.datos == nil {
		return nil, guardardrive.ErrBovedaNoDisponible
	}
	return api.NewDrive(d.driveURL, cuenta.HTTP(), nil).WithPrivateData(a.datos)
}

// driveEnBoveda dice, SIN claves, si el Drive del servidor de `cuenta` ya no admite
// escrituras: su fuente no está en `legacy`, así que su Drive está (o está pasando) en
// la bóveda.
func driveEnBoveda(ctx context.Context, servidor *api.Drive, cuenta Cuenta) (bool, error) {
	if err := cuenta.Check(ctx); err != nil {
		return false, err
	}
	scope := cuenta.PrivateStorageScope()
	scope.Product = "drive"
	state, err := servidor.PrivateStorageState(ctx, scope)
	if err != nil {
		return false, err
	}
	if state.Validate(scope) != nil {
		return false, privateDrive.ErrSource
	}
	return state.Mode != "legacy", nil
}

// claveEnDispositivo dice si la sesión tiene la clave de desbloqueo de Sytue ID en este
// dispositivo. Las copias que devuelve la sesión se borran enseguida: aquí solo se
// pregunta, y abrir la bóveda sigue siendo cosa de su puerta.
func claveEnDispositivo(s *auth.Session) bool {
	clave, legado := s.Desbloqueo()
	defer func() {
		clear(clave)
		for _, l := range legado {
			clear(l.Salt)
			clear(l.IKM)
		}
	}()
	return len(clave) > 0
}

// Destinos son los dos Drive de `cuenta` (la de la API del servicio de Docs) para
// «Guardar en Drive». Preguntar si el Drive está en la bóveda no pide ninguna clave.
func (d *DriveOficina) Destinos(cuenta Cuenta) *guardardrive.Destinos {
	if d == nil || cuenta == nil {
		return nil
	}
	servidor := api.NewDrive(d.driveURL, cuenta.HTTP(), nil)
	return &guardardrive.Destinos{
		DriveEnBoveda: func(ctx context.Context) (bool, error) { return driveEnBoveda(ctx, servidor, cuenta) },
		Servidor:      servidor,
		Boveda:        d.boveda(cuenta),
	}
}
