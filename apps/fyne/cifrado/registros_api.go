// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cifrado

// Las apps nativas de registros igual que la web (ADR 0086, «clientes nativos»): en
// la web, calendar, contacts, erp, bases, cast, hub y las ofimáticas pasan la puerta
// de la bóveda y leen y escriben por la API de su servicio. Aquí, mientras la fuente
// del servidor de esa cuenta siga `legacy`, la app nativa hace lo mismo: monta su
// vista sobre la API con la sesión de Sytue ID, sin Matrix y sin congelar nada.
//
// Si la fuente ya NO es `legacy`, los datos de esa cuenta se copiaron a Matrix desde
// un dispositivo nativo y el servidor ya no admite escrituras en la fuente (el
// disparador `sytue_private_storage_guard` no deja volver a `legacy` sin soltarla).
// Hasta el 2026-12-06 la app seguía ahí por Matrix; desde entonces las apps no usan
// Matrix, salvo Rooms (decisión del dueño), y la app enseña la fuente retenida
// (fuente_retenida.go): la salida es soltarla, y lo escrito en Matrix se pierde.

import (
	"context"
	"errors"
	"slices"
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/sesion"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/auth"
	mx "git.sytue.eu/sytue/one/apps/nucleo/matrix"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

// FuenteLegacy es el modo de la fuente del servidor que todavía es la de la web.
const FuenteLegacy = "legacy"

// Cuenta es lo que una vista de registros necesita de la cuenta que la monta, venga
// de la API (CuentaAPI) o de la bóveda (*Resources).
type Cuenta interface {
	Context() context.Context
	PrivateStorageScope() storage.Scope
	HTTP() api.Session
	Check(context.Context) error
}

var _ Cuenta = (*Resources[*mx.Client])(nil)

// ModoFuente lee el modo de la fuente de un producto en su servidor (`legacy`,
// `building`, `frozen` o `private`).
type ModoFuente func(context.Context, api.Session, storage.Scope) (string, error)

// AplicacionRegistrosConfig es una app de registros nativa: cómo montar su vista sobre
// la API y cómo saber si la cuenta puede ir por ella.
type AplicacionRegistrosConfig[R PrivateRepository] struct {
	// Matrix era la app de Matrix de la cuenta. Desde el 2026-12-06 no se arranca nunca
	// y de ella solo se leen Suite (o NativeApp), Product y Translate; el resto queda
	// hasta que cada anfitrión lo quite (los de cmd/ y secciones/ se están moviendo de
	// sitio).
	Matrix PrivateApplicationConfig[R]
	Modo   ModoFuente
	// API monta la vista sobre la API del servidor, como la web.
	API func(Cuenta) (ApplicationView, error)
	// Soltar devuelve la fuente del servidor a legacy («soltar la fuente», ADR 0086):
	// la salida de la fuente retenida. Nil: la vista no la suelta y dice que se hace
	// desde la app del producto. SoltarEn(servicio) es la de todos los servicios de
	// registros.
	Soltar SoltarFuente
	// Atajos van en la fuente retenida y en el fallo de leer su modo: lo que la persona
	// puede hacer sin los datos de esta app (FuenteRetenidaConfig.Atajos). Los pasa el
	// Hub, cuya vista tapa la portada entera: «Mi cuenta» y «Tus datos», en la web.
	Atajos []AtajoRetenida
	// Local, si está, monta una vista que no necesita los datos privados de la cuenta
	// (D5): abrir ficheros locales en Docus, Calcus y Diapos (también sin sesión), la
	// portada pública de Cast o un enlace público de Photos.
	Local func() (ApplicationView, error)
	// LocalSinSesion monta Local directamente cuando no hay sesión (Docus, Calcus,
	// Diapos y Cast). En false (Photos), sin sesión se enseña «Iniciar sesión» hasta
	// que la app llame a AbrirLocal (por ejemplo, al abrir un enlace público).
	LocalSinSesion bool
	// EtiquetaLocal, si está con Local, añade a la fuente retenida (y al fallo) un
	// botón secundario que entra en modo local (AbrirLocal).
	EtiquetaLocal string
}

// SoltarFuente pide al servidor volver a los datos de antes de congelar.
type SoltarFuente func(context.Context, api.Session, storage.Scope) error

// SoltarEn es «soltar la fuente» contra la raíz de un servicio (Suite.URL). Suelta solo
// la época que fija la primera petición de cada pulsación de «Soltar» (epocaVista): la
// que había cuando la persona marcó la casilla y pulsó. Si el servicio pide identificarse
// otra vez y quien llama repite con el mismo contexto (registros.soltarFuente), se pide
// esa misma época, no la que haya al volver de Sytue ID: el servidor la compara en el
// mismo paso que suelta (api.SoltarFuentePrivada) y, si ya es otra, no suelta nada.
//
// La vista de registros solo enseña el modo (ModoFuente no devuelve la época, y sus
// implementaciones viven en los anfitriones), así que la época se fija al pulsar y no al
// enseñar la vista. Desde que los servicios de registros no aceptan el comienzo de la
// copia (ADR 0091, fase C), en ese rato la época solo puede soltarse, no cambiar por otra.
func SoltarEn(servicio string) SoltarFuente {
	return func(ctx context.Context, session api.Session, scope storage.Scope) error {
		vista := epocaVistaDe(ctx)
		if !vista.fijada {
			state, err := api.FuentePrivada(ctx, servicio, session, scope)
			if err != nil {
				return err
			}
			if state.Mode == FuenteLegacy {
				return nil
			}
			vista.epoca, vista.fijada = state.Epoch, true
		}
		return api.SoltarFuentePrivada(ctx, servicio, session, scope, vista.epoca)
	}
}

// epocaVista es la época que suelta una pulsación de «Soltar»: la fija la primera
// petición (SoltarEn) y la repiten las de después en esa misma pulsación. Va en el
// contexto porque SoltarFuente es la firma con la que los anfitriones montan sus apps de
// registros; una pulsación corre en una sola goroutine (fuenteRetenida.soltar no deja
// otra a la vez), así que no necesita cerrojo.
type epocaVista struct {
	epoca  string
	fijada bool
}

type claveEpocaVista struct{}

// conEpocaVista abre una pulsación: las peticiones con el contexto devuelto sueltan la
// misma época.
func conEpocaVista(ctx context.Context) context.Context {
	return context.WithValue(ctx, claveEpocaVista{}, &epocaVista{})
}

// epocaVistaDe es la época de la pulsación de `ctx`; sin pulsación abierta, una suelta,
// que fija la de ahora y vale para una sola petición.
func epocaVistaDe(ctx context.Context) *epocaVista {
	if vista, ok := ctx.Value(claveEpocaVista{}).(*epocaVista); ok {
		return vista
	}
	return &epocaVista{}
}

// AplicacionRegistros elige por cuenta entre la API y la fuente retenida. Sus métodos
// se llaman desde el hilo de la interfaz.
type AplicacionRegistros[R PrivateRepository] struct {
	host *registros
}

// NuevaAplicacionRegistros monta la app; Start la arranca. Ya no construye la app de
// Matrix: sin ella no hay nada que la pueda arrancar, ni su fábrica ni su almacén.
func NuevaAplicacionRegistros[R PrivateRepository](cfg AplicacionRegistrosConfig[R]) (*AplicacionRegistros[R], error) {
	suite := cfg.Matrix.suite()
	if suite.SinSesion() || cfg.Modo == nil || cfg.API == nil || cfg.Matrix.Translate == nil {
		return nil, ErrPrivateResources
	}
	translate := cfg.Matrix.Translate
	host := &registros{
		product:   cfg.Matrix.Product,
		translate: cfg.Matrix.Translate,
		identity: func() (auth.IdentitySnapshot, bool) {
			return suite.Sesion.SnapshotIdentity(), suite.Estado().Dentro()
		},
		session: func(owner auth.IdentitySnapshot) api.Session {
			return nuevaSesionDeCuenta(suite.Sesion, owner)
		},
		modo:          cfg.Modo,
		montar:        cfg.API,
		devolver:      cfg.Soltar,
		reidentificar: suite.Reidentificar,
		dispatch:      fyne.Do,
		slot:          container.NewStack(),
		sinSesion: func() fyne.CanvasObject {
			return ui.NuevaPaginaSinSesionCon(translate, func() { go func() { _ = suite.Entrar(context.Background()) }() })
		},
		atajos:         slices.Clone(cfg.Atajos),
		local:          cfg.Local,
		localSinSesion: cfg.LocalSinSesion,
		etiquetaLocal:  cfg.EtiquetaLocal,
	}
	app := &AplicacionRegistros[R]{host: host}
	suite.AlCambiar(func(sesion.Estado) { fyne.Do(host.adoptar) })
	// La fuente se suelta también en la web, en otro dispositivo o en otra app: quien
	// vuelve a esta (la ventana recibe el foco, la app pasa a primer plano) la encuentra
	// por la API sin cerrarla del todo. One se queda semanas en la bandeja.
	suite.AlVolver(host.revisar)
	host.apuntar()
	return app, nil
}

func (a *AplicacionRegistros[R]) Objeto() fyne.CanvasObject { return a.host.slot }

// Start decide para la cuenta de la sesión.
func (a *AplicacionRegistros[R]) Start() { a.host.adoptar() }

// AbrirLocal entra en modo local (D5) si la vista de la API no está montada (sin
// sesión, fuente retenida o fallo): monta Local debajo de la franja de fuente retenida
// si aplica, o directamente si no hay sesión. Si la API ya está montada no hace nada.
func (a *AplicacionRegistros[R]) AbrirLocal() bool {
	if a == nil || a.host == nil {
		return false
	}
	return a.host.abrirLocal()
}

// Show y Retry eran los de la app de Matrix. Sin ella no hacen nada: la vista ya está a
// la vista, y por la API no hay nada que reintentar. Siguen porque los llaman anfitriones
// de cmd/ (Cast y Notes antes del montaje, Photos al montarse su Drive), que los dejarán
// al quitar su parte de Matrix.
func (a *AplicacionRegistros[R]) Show()  {}
func (a *AplicacionRegistros[R]) Retry() {}

// Close desmonta la vista de la API.
func (a *AplicacionRegistros[R]) Close() { a.host.cerrar() }

// destino es lo que se decidió para una cuenta.
type destino uint8

const (
	destinoSinDecidir destino = iota
	destinoAPI
	// destinoRetenida: la fuente no está en `legacy` y la app enseña la fuente retenida.
	destinoRetenida
	destinoFallo
)

type registros struct {
	product   string
	translate func(string) string
	identity  func() (auth.IdentitySnapshot, bool)
	session   func(auth.IdentitySnapshot) api.Session
	modo      ModoFuente
	montar    func(Cuenta) (ApplicationView, error)
	devolver  SoltarFuente
	// reidentificar vuelve a entrar en Sytue ID pidiendo identificarse otra vez.
	reidentificar func(context.Context) error
	dispatch      func(func())
	slot          *fyne.Container
	// sinSesion es la página de quien no ha entrado, con su «Iniciar sesión».
	sinSesion func() fyne.CanvasObject
	// atajos van en la fuente retenida y en el fallo (AplicacionRegistrosConfig.Atajos).
	atajos         []AtajoRetenida
	local          func() (ApplicationView, error)
	localSinSesion bool
	etiquetaLocal  string

	owner   auth.IdentitySnapshot
	inside  bool
	life    context.Context
	stop    context.CancelFunc
	cerrado bool
	// enLocal: la vista montada en `vista` es la del modo local (D5), no la de la API.
	// modoRetenida conserva el modo de la fuente mientras el destino es destinoRetenida
	// para poder enseñarla en franja encima de la vista local.
	enLocal      bool
	modoRetenida string
	// ronda cuenta las lecturas del modo que pueden decidir (decidir y revisar): solo
	// vale la vuelta de la última, así que dos que se cruzan no montan dos vistas.
	ronda uint64
	// revisando: ya hay una lectura de revisar en marcha y otra vuelta no pide otra.
	revisando bool
	// mu guarda destino y para: los lee soltarFuente, que corre fuera del hilo de la
	// interfaz.
	mu      sync.Mutex
	destino destino
	para    auth.IdentitySnapshot
	vista   *ApplicationView
	cuenta  *CuentaAPI
}

// adoptar sigue a la sesión: otra cuenta (o salir) desmonta lo de la anterior y
// vuelve a decidir. Refrescar el token no cambia nada.
func (h *registros) adoptar() {
	if h.cerrado {
		return
	}
	owner, inside := h.identity()
	if (h.life != nil || h.enLocal) && h.owner == owner && h.inside == inside {
		return
	}
	h.soltar()
	h.owner, h.inside = owner, inside
	if !inside || owner.Subject == "" {
		if h.local != nil && h.localSinSesion && h.abrirLocal() {
			return
		}
		h.enseñar(h.sinSesion())
		return
	}
	h.life, h.stop = context.WithCancel(context.Background()) //nolint:gosec // G118: soltar y cerrar llaman a stop.
	h.decidir()
}

func (h *registros) decidir() {
	life, owner := h.life, h.owner
	if life == nil {
		return
	}
	h.mu.Lock()
	h.destino, h.para = destinoSinDecidir, auth.IdentitySnapshot{}
	h.mu.Unlock()
	h.modoRetenida = ""
	if !h.enLocal {
		h.enseñarCargando()
	}
	h.ronda++
	ronda := h.ronda
	scope := storage.Scope{Tenant: owner.Organization, Subject: owner.Subject, Product: h.product}
	session := h.session(owner)
	go func() {
		modo, err := h.modo(life, session, scope)
		h.dispatch(func() { h.decidido(life, owner, ronda, scope, session, modo, err) })
	}()
}

// revisar vuelve a leer el modo de una cuenta que enseña la fuente retenida o el fallo
// de leerlo, sin tocar lo que se ve mientras tanto. Si la fuente sigue retenida no cambia
// nada (la casilla sigue como estaba); si ya está en `legacy`, porque se soltó en otro
// sitio, o si el modo ya se puede leer, decide con lo leído. Con la vista de la API
// montada no hay nada que mirar. Se llama desde el hilo de la interfaz.
func (h *registros) revisar() {
	if h.cerrado || h.life == nil || h.revisando {
		return
	}
	h.mu.Lock()
	antes := h.destino
	h.mu.Unlock()
	if antes != destinoRetenida && antes != destinoFallo {
		return
	}
	life, owner, ronda := h.life, h.owner, h.ronda
	scope := storage.Scope{Tenant: owner.Organization, Subject: owner.Subject, Product: h.product}
	session := h.session(owner)
	h.revisando = true
	go func() {
		modo, err := h.modo(life, session, scope)
		h.dispatch(func() {
			h.revisando = false
			if err != nil || ronda != h.ronda || antes == destinoRetenida && modo != FuenteLegacy {
				return
			}
			h.ronda++
			h.decidido(life, owner, h.ronda, scope, session, modo, nil)
		})
	}()
}

func (h *registros) decidido(life context.Context, owner auth.IdentitySnapshot, ronda uint64, scope storage.Scope, session api.Session, modo string, err error) {
	if h.cerrado || life.Err() != nil || h.life != life || h.owner != owner || ronda != h.ronda {
		return
	}
	if err != nil {
		h.fallar()
		return
	}
	if modo != FuenteLegacy {
		h.mu.Lock()
		h.destino, h.para = destinoRetenida, owner
		h.mu.Unlock()
		h.modoRetenida = modo
		if h.enLocal && h.vista != nil {
			h.pintarLocal()
			return
		}
		h.enseñar(h.vistaRetenida(life, modo, false))
		return
	}
	h.soltarVista() //nolint:contextcheck // Join de la vista local desmontada corre fuera del contexto de decisión.
	h.modoRetenida = ""
	cuenta := &CuentaAPI{life: life, scope: scope, session: session, current: func() bool {
		actual, dentro := h.identity()
		return dentro && actual == owner
	}}
	view, err := h.montar(cuenta)
	if err != nil {
		h.fallar()
		return
	}
	h.mu.Lock()
	h.destino, h.para = destinoAPI, owner
	h.mu.Unlock()
	h.vista, h.cuenta = &view, cuenta
	h.enseñar(view.Object)
}

// soltarFuente es la salida de la fuente retenida: el servidor vuelve a los datos de
// antes de congelar y la cuenta va por la API. Si el servicio pide identificarse otra
// vez, se abre Sytue ID (prompt=login, max_age=0) y se repite una vez, para la MISMA
// cuenta y la MISMA época (conEpocaVista). La persona ya lo confirmó en la vista; el
// servicio exige además la confirmación en el cuerpo. Corre fuera del hilo de la
// interfaz.
//
// Si la fuente ya no está en esa época (api.ErrFuenteCambiada), no se soltó nada y no se
// repite: soltar la de ahora sería perder lo escrito en ella sin que nadie lo haya visto.
// Se vuelve a mirar, como la puerta de Drive (PuertaBoveda.soltarRetenida): la vista
// enseña lo de ahora con la casilla sin marcar, o la API si ya está en `legacy`.
//
// Si una fusión tiene cerrada la organización (api.ErrFusionEnCurso), tampoco se soltó
// nada, pero la fuente sigue como se vio: ni se repite (la fusión puede durar, y otro
// intento es otro clic) ni se vuelve a mirar. Vuelve tal cual a la vista de la fuente
// retenida, que lo dice sin tono de error (vault.releaseMerging).
func (h *registros) soltarFuente(ctx context.Context) error {
	if h.devolver == nil {
		return ErrPrivateResources
	}
	owner, inside := h.identity()
	h.mu.Lock()
	propia := inside && !h.cerrado && h.destino == destinoRetenida && h.para == owner
	h.mu.Unlock()
	if !propia || owner.Subject == "" {
		return auth.ErrAuthorizationChanged
	}
	scope := storage.Scope{Tenant: owner.Organization, Subject: owner.Subject, Product: h.product}
	ctx = conEpocaVista(ctx)
	err := h.devolver(ctx, h.session(owner), scope)
	if errors.Is(err, api.ErrReautenticacion) && h.reidentificar != nil {
		if errEntrar := h.reidentificar(ctx); errEntrar != nil {
			return errEntrar
		}
		if actual, dentro := h.identity(); !dentro || actual != owner {
			return auth.ErrAuthorizationChanged
		}
		err = h.devolver(ctx, h.session(owner), scope)
	}
	if errors.Is(err, api.ErrFuenteCambiada) {
		h.dispatch(func() { h.soltada(owner) }) //nolint:contextcheck // Volver a mirar vive con la cuenta, no con esta petición del panel.
		return nil
	}
	if err != nil {
		return err
	}
	h.dispatch(func() { h.soltada(owner) }) //nolint:contextcheck // La vista nueva vive con la cuenta, no con esta petición del panel.
	h.avisarSoltada()
	return nil
}

// abiertas son las apps de registros vivas de este proceso. En Sytue One conviven la
// app de un producto y quien lo lee sin Soltar ni verse (la agenda del Hub, la libreta
// de Mail), y cambiar de sección no es volver a la app: sin este aviso, la agenda seguía
// vacía después de soltar Calendar hasta cerrar One del todo.
var abiertas = struct {
	sync.Mutex
	hosts map[*registros]struct{}
}{hosts: map[*registros]struct{}{}}

func (h *registros) apuntar() {
	abiertas.Lock()
	abiertas.hosts[h] = struct{}{}
	abiertas.Unlock()
}

func (h *registros) desapuntar() {
	abiertas.Lock()
	delete(abiertas.hosts, h)
	abiertas.Unlock()
}

// avisarSoltada hace que las demás apps de este producto vuelvan a mirar su fuente. Cada
// una la lee con su cuenta (revisar), así que el aviso no lleva nada de esta. Corre
// fuera del hilo de la interfaz.
func (h *registros) avisarSoltada() {
	abiertas.Lock()
	var otras []*registros
	for o := range abiertas.hosts {
		if o != h && o.product == h.product {
			otras = append(otras, o)
		}
	}
	abiertas.Unlock()
	for _, o := range otras {
		o.dispatch(o.revisar)
	}
}

// soltada: la fuente de `owner` ya es legacy, o cambió de época y no se soltó. Se vuelve
// a decidir, que monta la vista sobre la API o enseña la fuente retenida de ahora.
func (h *registros) soltada(owner auth.IdentitySnapshot) {
	if h.cerrado || h.life == nil || h.owner != owner {
		return
	}
	// Volver a mirar (revisar) puede haberla montado ya: decidir otra vez taparía esa
	// vista con la de cargar y montaría otra encima sin soltar la primera.
	h.mu.Lock()
	montada := h.destino == destinoAPI
	h.mu.Unlock()
	if montada {
		return
	}
	h.decidir()
}

func (h *registros) atajosConLocal() []AtajoRetenida {
	out := slices.Clone(h.atajos)
	if h.local != nil && h.etiquetaLocal != "" {
		out = append(out, AtajoRetenida{Etiqueta: h.etiquetaLocal, Abrir: func() { _ = h.abrirLocal() }})
	}
	return out
}

func (h *registros) vistaRetenida(life context.Context, modo string, franja bool) fyne.CanvasObject {
	atajos := h.atajos
	if !franja {
		atajos = h.atajosConLocal()
	}
	retenida := FuenteRetenidaConfig{
		Translate:  h.translate,
		Modo:       modo,
		Reintentar: h.decidir,
		Contexto:   life,
		Atajos:     atajos,
		Producto:   h.product,
		Franja:     franja,
	}
	if h.devolver != nil {
		retenida.Soltar = h.soltarFuente
	}
	return NuevaFuenteRetenida(retenida)
}

func (h *registros) vistaFallo(franja bool) fyne.CanvasObject {
	aviso := ui.NuevoDesbloqueo(ui.DesbloqueoFallo, h.translate("error.connection"), "").
		Con(botonDesbloqueo(h.translate("action.retry"), ui.Primario, franja, h.decidir))
	aviso.Marca = marcaDe(h.product)
	aviso.Franja = franja
	atajos := h.atajos
	if !franja {
		atajos = h.atajosConLocal()
	}
	// Con los atajos debajo: este fallo tapa la vista entera, como la fuente retenida, y
	// lo que no depende del servicio que no contesta tiene que seguir a mano.
	aviso.Acciones = append(aviso.Acciones, botonesAtajo(atajos, franja)...)
	return aviso
}

func (h *registros) abrirLocal() bool {
	if h.cerrado || h.local == nil {
		return false
	}
	h.mu.Lock()
	dest := h.destino
	h.mu.Unlock()
	if dest == destinoAPI {
		return false
	}
	if h.enLocal && h.vista != nil {
		h.pintarLocal()
		return true
	}
	view, err := h.local()
	if err != nil {
		return false
	}
	h.vista = &view
	h.enLocal = true
	h.pintarLocal()
	return true
}

func (h *registros) pintarLocal() {
	if !h.enLocal || h.vista == nil {
		return
	}
	h.mu.Lock()
	dest := h.destino
	h.mu.Unlock()
	switch {
	case dest == destinoRetenida && h.modoRetenida != "":
		h.enseñar(container.NewBorder(h.vistaRetenida(h.life, h.modoRetenida, true), nil, nil, nil, h.vista.Object))
	case dest == destinoFallo:
		h.enseñar(container.NewBorder(h.vistaFallo(true), nil, nil, nil, h.vista.Object))
	default:
		h.enseñar(h.vista.Object)
	}
}

func (h *registros) fallar() {
	h.mu.Lock()
	h.destino = destinoFallo
	h.mu.Unlock()
	h.modoRetenida = ""
	if h.enLocal && h.vista != nil {
		h.pintarLocal()
		return
	}
	h.enseñar(h.vistaFallo(false))
}

func (h *registros) soltarVista() {
	view := h.vista
	h.vista, h.cuenta = nil, nil
	h.enLocal = false
	if view == nil {
		return
	}
	if view.Detach != nil {
		view.Detach()
	}
	if view.Join != nil {
		go func() { _ = view.Join(context.Background()) }()
	}
}

// soltar desmonta la vista de la API o local y corta lo que quede en marcha de esa cuenta.
func (h *registros) soltar() {
	if h.stop != nil {
		h.stop()
	}
	h.life, h.stop = nil, nil
	h.modoRetenida = ""
	h.mu.Lock()
	h.destino, h.para = destinoSinDecidir, auth.IdentitySnapshot{}
	h.mu.Unlock()
	h.soltarVista()
}

func (h *registros) cerrar() {
	h.desapuntar()
	h.soltar()
	h.mu.Lock()
	h.cerrado = true
	h.mu.Unlock()
}

func (h *registros) enseñarCargando() {
	// Aún no se sabe si hay algo que descifrar: no lo dice.
	aviso := ui.NuevoDesbloqueo(ui.DesbloqueoAbriendo, h.translate("state.loading"), "")
	aviso.Marca = marcaDe(h.product)
	h.enseñar(aviso)
}

func (h *registros) enseñar(object fyne.CanvasObject) {
	h.slot.Objects = []fyne.CanvasObject{object}
	h.slot.Refresh()
	ui.RecolocarBarraSuite(h.slot)
}

// CuentaAPI es la cuenta de una vista montada sobre la API: su vida acaba al
// cambiar de cuenta o salir, y su sesión no da el token de nadie más.
type CuentaAPI struct {
	life    context.Context
	scope   storage.Scope
	session api.Session
	current func() bool
}

// CuentaDeAhora es la cuenta con la sesión abierta, para quien usa de paso el Drive de la
// bóveda (DriveOficina.Abierto) sin montar su vista sobre una cuenta: Rooms. Acaba con
// `vida` o en cuanto la suite cambia de cuenta.
func CuentaDeAhora(vida context.Context, suite *sesion.Suite) (*CuentaAPI, error) {
	if suite.SinSesion() || !suite.Estado().Dentro() {
		return nil, ErrPrivateResources
	}
	owner := suite.Sesion.SnapshotIdentity()
	return &CuentaAPI{
		life:    vida,
		scope:   storage.Scope{Tenant: owner.Organization, Subject: owner.Subject, Product: "drive"},
		session: nuevaSesionDeCuenta(suite.Sesion, owner),
		current: func() bool { return suite.Estado().Dentro() && suite.Sesion.SnapshotIdentity() == owner },
	}, nil
}

func (c *CuentaAPI) Context() context.Context           { return c.life }
func (c *CuentaAPI) PrivateStorageScope() storage.Scope { return c.scope }
func (c *CuentaAPI) HTTP() api.Session                  { return c.session }

// Check falla en cuanto la cuenta deja de ser la de la vista.
func (c *CuentaAPI) Check(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := c.life.Err(); err != nil {
		return err
	}
	if !c.current() {
		return auth.ErrAuthorizationChanged
	}
	return nil
}

// tokenDeSesion es lo que sesionDeCuenta usa de auth.Session.
type tokenDeSesion interface {
	AccessToken(context.Context) (string, error)
	Invalidate(string)
	SnapshotIdentity() auth.IdentitySnapshot
}

// sesionDeCuenta es la sesión de la suite atada a una cuenta: cada petición captura
// su intención de autorización y la compara con la dueña de la vista, y la sesión
// la vuelve a comprobar bajo su cerrojo al dar el token (AccessTokenScoped). Una
// petición que sale después de cambiar de cuenta falla; nunca lleva el token de la
// cuenta nueva a la vista de la anterior.
type sesionDeCuenta struct {
	session tokenDeSesion
	// capturar devuelve el contexto con la intención y la cuenta que la capturó.
	capturar func(context.Context) (context.Context, auth.IdentitySnapshot)
	owner    auth.IdentitySnapshot
}

func nuevaSesionDeCuenta(session *auth.Session, owner auth.IdentitySnapshot) sesionDeCuenta {
	return sesionDeCuenta{session: session, owner: owner, capturar: func(ctx context.Context) (context.Context, auth.IdentitySnapshot) {
		ctx = session.WithAuthorizationIntent(ctx)
		var identity auth.IdentitySnapshot
		if intent := auth.RequestAuthorizationIntent(ctx); intent != nil {
			identity = intent.Identity()
		}
		return ctx, identity
	}}
}

func (s sesionDeCuenta) AccessToken(ctx context.Context) (string, error) {
	ctx, identity := s.capturar(ctx)
	if identity != s.owner {
		return "", auth.ErrAuthorizationChanged
	}
	return s.session.AccessToken(ctx)
}

func (s sesionDeCuenta) Invalidate(rechazado string) {
	if s.session.SnapshotIdentity() == s.owner {
		s.session.Invalidate(rechazado)
	}
}
