// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"math"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/layout"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	pet "git.sytue.eu/sytue/one/apps/fyne/peticion"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	colaNotas "git.sytue.eu/sytue/one/apps/nucleo/notas"
	"git.sytue.eu/sytue/one/apps/nucleo/offline"
)

// Pantalla es la aplicación entera: el armazón con su menú, el panel del árbol de
// notas y la vista de la sección activa. Es lo único de este paquete que habla con
// Sytue Notepads.
//
// El estado de cada vista vive en su propio tipo (`Lateral`, `Barra`, `Lienzo`,
// `ArbolNotas`, `Busqueda`, `Papelera`) y es una función pura de sus campos; aquí solo
// se rellenan esos campos y se vuelve a pintar. Es lo que hace que los guardianes de
// píxel no necesiten ni red ni servicio.
type Pantalla struct {
	borrandoCuaderno       bool
	eliminados             map[string]bool
	lifetime               vidaPantalla
	erroresEdiciones       map[string]borradorEdicion
	avisoBorradorBloqueado bool // solo se accede en el hilo de la interfaz
	avisoCapturaBloqueada  bool // solo se accede en el hilo de la interfaz
	prepararSuite          func(context.Context) context.Context
	// imagenDelPortapapeles lee la imagen que se pega en el texto; nil es la del sistema
	// (portapapeles.ImagenPNG). Las pruebas ponen la suya.
	imagenDelPortapapeles func(context.Context) ([]byte, error)
	verificarSuite        func(context.Context) error
	// peticion es la franja de «Pedir acceso de edición» del cuaderno abierto, y
	// cuadernoDelAviso el del aviso de una petición que atiende su dueño (peticiones.go).
	peticion         pet.Estado
	cuadernoDelAviso string
	svc              *api.Notes
	tr               *i18n.Translator
	loc              i18n.Locale
	red              *offline.Monitor
	win              fyne.Window

	lateral  *Lateral
	barra    *Barra
	lienzo   *Lienzo
	arbol    *ArbolNotas
	busqueda *Busqueda
	papelera *Papelera
	fijadas  *Fijadas
	archivo  *Archivo
	avisos   *ui.PilaAvisos

	vista     Vista
	cuadernos []Cuaderno
	activo    Cuaderno
	notas     []Nota
	etiquetas []api.Tag
	// recordatorios son los míos, por nota (recordatorios.go).
	recordatorios map[string]api.NoteReminder
	orden         Orden
	filtro        string
	// filtroPintado es el filtro del último repintado y relojFiltro, la espera antes de
	// repintar con el que se está escribiendo (filtrarConEspera).
	filtroPintado string
	relojFiltro   *time.Timer
	// repintePendiente es un repintado ya pedido por lo que llega de la red (imágenes y
	// documentos): los que lleguen antes de que corra no piden otro (repintarJuntos).
	repintePendiente bool
	// filtroEstado es el estado de etiqueta por el que se filtra; vacío, ninguno.
	filtroEstado string
	// textos es el texto de filtrar de cada nota, mientras no cambie (textosPlegados).
	textos textosPlegados
	// Lo ordenado en el último repintado, con la lista de la que salió: lo que se ve y lo del lateral
	// (ordenadas).
	ordenHecho, ordenLateral ordenHecho
	// lateralHecho y barraHecha son el carril y la barra del último repintado, con la
	// clave con que se hicieron (conservar.go); filasLateral, las filas de ese carril.
	lateralHecho fyne.CanvasObject
	lateralClave claveLateral
	filasLateral map[string]*ui.FilaLateral
	barraHecha   fyne.CanvasObject
	barraClave   claveBarra
	// bloqueado oculta también los datos legados hasta verificar la clave local.
	bloqueado bool
	// puerta es la tarjeta del cuaderno cerrado (tarjetaBloqueado) y puertaDe, de cuál.
	puerta   *ui.Desbloqueo
	puertaDe string

	// hist es el deshacer y rehacer del cuaderno: crear, editar, mover y eliminar.
	hist Historial
	// versiones lleva la versión del servidor de cada nota guardada desde aquí y pone
	// sus guardados en fila; conflicto es el que espera respuesta (conflicto.go).
	versiones versiones
	conflicto *conflictoAbierto
	// cambios son los pintados que el servicio no ha confirmado, por nota y en orden, y
	// apuntes, cuántos ha habido (guardado.go). enMovimiento son las posiciones que se están
	// mandando y colocaciones, su turno; enviando, los borradores con un guardado en camino;
	// revisiones, la última de cada borrador; saliendo, el final de lo demás que está en camino.
	cambios      map[string][]*cambioNota
	apuntes      uint64
	enMovimiento map[string]api.NotePosition
	colocaciones versiones
	enviando     map[string]int
	revisiones   map[string]string
	saliendo     []chan struct{}
	// aplazados son las notas cuyo guardado no se reintenta solo: se dejó la pregunta para
	// luego o el servicio no lo admite. avisosDeFallo es el aviso de cada una que no ha llegado.
	aplazados     map[string]bool
	avisosDeFallo map[string]*ui.Aviso
	// cierre guarda lo que falte antes de cerrar la ventana, y volcado es el último apunte que
	// ya se guardó para eso (AntesDeCerrar).
	cierre  *editor.Cierre
	volcado uint64
	// creando corta el doble clic en «Nueva nota». Solo se toca en el hilo de la
	// interfaz.
	creando          bool
	enfoque          string
	abriendoDia      bool
	guardandoCaptura bool
	campoCaptura     *ui.Entrada
	// capturaTexto es lo que lleva la captura, con los saltos de lo pegado que aún no ha
	// salido: el `draft` de la web. El campo es de UNA línea y los enseña como espacios.
	capturaTexto string
	tipoCaptura  string
	// capturaEnfocada, lineaCaptura y cajaCaptura son el `focus-within` de la barra de
	// captura: el borde pasa a `primary` y la marca sube de contraste.
	capturaEnfocada bool
	lineaCaptura    *canvas.Rectangle
	cajaCaptura     *cajaCapturaWidget
	// pistaCaptura es la pista de la sintaxis: solo se ve con el foco en la captura.
	pistaCaptura  fyne.CanvasObject
	añadirCaptura *ui.BotonIcono
	capturaInerte bool
	borradores    map[string]string
	// dia es lo que el diario trae además de sus notas (semana.go).
	dia estadoDiario
	// cola es lo capturado que aún no ha llegado al servicio (cola.go); vaciando corta
	// dos envíos a la vez y vigilando arranca la vigilancia una sola vez.
	cola     []capturaPendiente
	vaciando atomic.Bool
	// busquedas numera las búsquedas: la respuesta de una vieja no pisa la de la última.
	busquedas atomic.Uint64
	vigilando sync.Once
	// Almacen es donde se guardan la cola y los borradores (`sesion.Almacen`). Nil: sin
	// red no se captura, como antes.
	Almacen *offline.Store
	// ajustes es el diálogo de ajustes abierto, para cerrarlo al guardar.
	ajustes *ui.Dialogo

	raiz *fyne.Container
	// desplazador es el del lienzo, el mismo en cada repintado (ver `desplazar`).
	desplazador *container.Scroll
	// animAncla es el desplazamiento suave hasta el título de un enlace, si va a medias.
	animAncla    *fyne.Animation
	autoArrastre ui.AutoScrollArrastre
	// imagenes son las de las notas de imagen, por dirección (ver `imagenDe`), y docs
	// los documentos de las notas `doc`, por ID (ver `docDe`).
	imagenes map[string]imagenRemota
	docs     map[string]docRemoto
	// bajandoImagen son las notas de imagen por URL cuya imagen se está bajando a
	// petición (imagen_url.go), por ID.
	bajandoImagen map[string]bool
	// ancla es el título (su slug) al que llevar la nota abierta en cuanto se pinte: el
	// `h=` de un enlace a una nota (`ancla` de NotesApp.tsx).
	ancla string
	// entrante es lo que un enlace entrante pide y todavía no se ha podido hacer
	// (entrante.go).
	entrante *Entrante
	// vinculoPendiente es la nota que pide un enlace entrante, u otra app, y todavía no se
	// ha creado: está preguntada, y la crea `aceptarVinculo` si se dice que sí.
	vinculoPendiente *api.NoteInput
	// nuevaPendiente: se ha preguntado «Nueva nota» por la acción del widget y aún no se
	// ha dicho que sí (preguntarNueva).
	nuevaPendiente bool
	// clave es la del cuaderno cifrado abierto, mientras está abierto (ver cifrado.go).
	clave            []byte
	cryptoEpoch      uint64
	migracionCancel  context.CancelFunc
	migrando         bool
	migracionFallida bool
	GeneracionSesion func() string
	// edicion es la nota abierta en el editor, si la hay.
	edicion *sesionEdicion
	// notasDeOtros son las notas de otros cuadernos que ha pedido la ficha de un enlace
	// (previa.go), por cuaderno; nil es «pedidas y en camino».
	notasDeOtros map[string]*[]Nota
	// portal es la capa sin layout de los flotantes: el menú de «/», la burbuja y la
	// ficha de un enlace (flotante.go).
	portal *portal
	// cajon es el menú abierto por encima en el móvil. Activar algo del menú lo cierra:
	// el cajón tapa lo que se acaba de elegir.
	cajon bool
	// Plazo es cuánto se espera a una petición. Se deja abierto para el guardián.
	Plazo time.Duration
	// AppURL compone una dirección de la WEB de Notepads (`/p/<token>` del enlace
	// público). La pone quien sabe el dominio de la suite; sin ella no se enseña.
	AppURL func(ruta string) string
	// AbrirCalendar abre el día del cuaderno en la app nativa o en su web.
	AbrirCalendar func(ruta string)
	// Docs es el servicio de Sytue Docs, con la misma sesión: de él sale la vista previa
	// de una nota `doc`. nil: la caja se queda vacía.
	Docs *api.Docs
	// Suite son los clientes de las otras apps con la sesión de la persona: «Compartir
	// en Rooms» y los ficheros de Drive de la herramienta de enlaces (suite.go). Nil, no
	// se ofrecen.
	Suite *api.Elegir
	// Llaves abre los cuadernos cifrados cuya contraseña ya se escribió una vez, aquí o en
	// otro equipo (llaves.go). Nil: la contraseña se pide en cada apertura.
	Llaves Llaves
	// Recordar es de dónde sacar lo que se guardó con Touch ID antes de Llaves. Nil: nada.
	Recordar *Recordador
	// recien es la clave de un cuaderno que se está cifrando, hasta que se guarda.
	recien atomic.Pointer[claveRecien]
	// importando es que se está importando una copia, y volverAImportar la que quedó en no
	// se sabe qué (importar_incierto.go); nil, ninguna. Se toca en el hilo de la interfaz.
	importando      atomic.Bool
	volverAImportar func()
	// buscandoLlave es el cuaderno cuya clave se está pidiendo a la cuenta, y pideClave, el
	// último diálogo de la contraseña.
	buscandoLlave string
	pideClave     *ui.Dialogo
	// porCandado es el cuaderno que se abrió pulsando su candado (abrirYDesbloquear).
	porCandado string
	// Directorio traduce el correo con que se comparte al `sub` con que se guarda, y de
	// vuelta para decir quién me compartió algo (compartidas.go). Nil: no se ofrece
	// compartir con personas.
	Directorio *api.Directorio
	// agenda es la gente de la organización para el «@» del editor (agendaMenciones).
	agenda *ui.AgendaMenciones
	// Yo es el `sub` de quien usa la app: solo el dueño comparte un cuaderno, y solo quien
	// la escribió, una nota.
	Yo func() string
	// AdminOrg consulta en el hilo de la interfaz el rol de la sesión y organización
	// vigentes. No sustituye los permisos que comprueba el servicio.
	AdminOrg func() bool
	// Org es la organización activa: la cola y los borradores se guardan por persona Y
	// organización (claveAlmacen), o lo capturado en una saldría con el token de otra.
	Org func() string
	// recuerdos es lo que este equipo recuerda (recuerdos.go) y camino, el atrás y
	// adelante de esta sesión (recorrido.go). cuadernoLeido es aquel cuyas notas ya se han
	// leído y llegada, la nota a la que se ha ido a propósito —un enlace, «Ir a»—, que es
	// lo que cuenta como reciente.
	recuerdos     recuerdos
	camino        camino
	cuadernoLeido string
	llegada       string
	// porVer es la nota que hay que llevar a la vista en cuanto esté pintada (indice_lectura.go).
	porVer string
	// posiciones es por dónde iba cada cuaderno en esta sesión, y volverA, la del que se está
	// abriendo (indice_lectura.go).
	posiciones map[string]float32
	volverA    float32
	deVuelta   bool // se abre con Atrás o Adelante: gana el sitio en el que se dejó
	// escribirAlLlegar es la nota que se abre en el editor en cuanto lleguen las de su cuaderno.
	escribirAlLlegar string
	// fueraDelTablero deja de ver ESTE cuaderno como tablero sin olvidar que se mira así: se
	// ha abierto una de sus notas (tablero.go).
	fueraDelTablero bool
	// lote son las notas que se están eligiendo; nil, no se está eligiendo (seleccion.go).
	lote *loteNotas
	// propia es lo desplazada que está la elección o el tablero, que ocupan el sitio del lienzo.
	propia sitioPropio
	// pagina es lo mismo de una página —buscar, tareas, la papelera, una compartida—.
	pagina paginaPuesta
	// duplicando corta la segunda copia de un cuaderno mientras se hace la primera.
	duplicando bool
	// recordadas es la vista «Recordatorios» (recordadas.go).
	recordadas estadoRecordadas
	// comp es «Compartido conmigo» (compartidas.go).
	comp estadoCompartidas
	// tareas es la vista «Tareas» (tareas.go).
	tareas estadoTareas
	// filtroTareas es lo escrito en su filtro, que sobrevive al cambio de pestaña.
	filtroTareas filtroDeTareas
	// ocultarTerminadas quita del cuaderno las tareas hechas o canceladas.
	ocultarTerminadas bool
	// Asistir es Sytue AI (`api.IA.Asistir`): con él, el editor lleva el asistente al
	// final de la barra (asistente.go). Nil: no sale.
	Asistir func(context.Context, api.PeticionIA) (string, error)
	// SinCompartir quita lo que no tiene sentido sin cuenta (Sytue Office, N-05):
	// «Compartido conmigo» de la barra y cifrar un cuaderno en sus ajustes. Falso: todo
	// como siempre.
	SinCompartir bool
	// VolcadoCifrado es el aviso al importar la copia de un cuaderno cifrado donde no se
	// puede abrir (N-05). Vacío: el aviso genérico de siempre.
	VolcadoCifrado string
	// CrearEventoFuera, sin Calendar de la suite (Sytue Office, N-08), da «Añadir al
	// calendario» abriendo la app de calendario con el formulario relleno: el título y el
	// texto de la nota. Nil: como siempre (solo con `Suite.Calendar`).
	CrearEventoFuera func(titulo, descripcion string)
	// AbrirLocal abre un fichero de este equipo enlazado desde una nota (`file://…`, N-07)
	// con su app. Nil: un `file://` va al sistema como cualquier enlace, como siempre.
	AbrirLocal func(ruta string)
	// FicherosLocales son los ficheros del equipo en las notas (Sytue Office, N-06 y
	// N-07, ficheros_locales.go): la nota de imagen con la imagen dentro y el enlace al
	// soltar un fichero. Nil: como siempre.
	FicherosLocales *FicherosLocales
	// concentrado es el modo concentración y notaConcentrada, la nota que se ve sola en él; vacía,
	// las del cuaderno (concentracion.go).
	concentrado     bool
	notaConcentrada string
	// inactivo vigila cuánto hace que no se toca nada (autobloqueo.go). subiendo son los adjuntos
	// a medio guardar y dialogos y menu, lo que puede haber encima: bloquear los cierra.
	inactivo inactividad
	subiendo atomic.Int32
	dialogos []*ui.Dialogo
	menu     *ui.Menu
}

// ConServiciosVinculados añade el acceso a las páginas del proveedor sin copiarlas
// ni convertirlas a notas nativas.
func (p *Pantalla) ConServiciosVinculados(abrir func()) {
	p.lateral.AlServiciosVinculados = nil
	if abrir != nil {
		p.lateral.AlServiciosVinculados = func() { p.cajon = false; p.Repintar(); abrir() }
	}
	p.Repintar()
}

// clavePrefOrden es donde estaba el orden de todos los cuadernos, el `sytue.notes.orden` de
// la web: ya solo se lee, para el que no tiene uno propio (recuerdos.go). Va con guiones y
// no con puntos: es una preferencia, no una clave del catálogo, y con forma de clave el
// guardián de `catalogos` la buscaría en los mensajes.
const clavePrefOrden = "sytue-notes-orden"

// clavePrefOcultarTerminadas recuerda «Ocultar completadas» (el `localStorage` de la web).
const clavePrefOcultarTerminadas = "sytue-notes-ocultar-terminadas"

// NuevaPantalla monta la aplicación. `svc` puede ser nil: la pantalla se pinta igual y
// se queda en la fase que se le ponga, que es lo que hace el guardián.
func NuevaPantalla(tr *i18n.Translator, l i18n.Locale, svc *api.Notes, red *offline.Monitor, win fyne.Window) *Pantalla {
	return NuevaPantallaConContexto(context.Background(), tr, l, svc, red, win)
}

// NuevaPantallaConContexto creates one presenter for one verified device session.
func NuevaPantallaConContexto(parent context.Context, tr *i18n.Translator, l i18n.Locale, svc *api.Notes, red *offline.Monitor, win fyne.Window) *Pantalla {
	return nuevaPantalla(parent, nil, tr, l, svc, red, win)
}

func nuevaPantalla(parent context.Context, work *colaNotas.LocalWork, tr *i18n.Translator, l i18n.Locale, svc *api.Notes, red *offline.Monitor, win fyne.Window) *Pantalla {
	// Notepads es una libreta: marco, menú y barra en el fondo de la página, la hoja en
	// blanco con su filete y los glifos de una sola tinta (el `data-cromo="papel"` de la
	// web, ADR 0079). El cromo «papel» lo elige quien abre la ventana (`conjunto.Solo`,
	// Sytue One, `local/apps/notes`), no la pantalla: es de toda la app, y una sección no
	// toca el tema global.
	p := &Pantalla{
		svc: svc, tr: tr, loc: l, red: red, win: win,
		lifetime: vidaPantalla{parent: parent, work: work},
		Plazo:    30 * time.Second, avisos: ui.NuevaPilaAvisos(), orden: OrdenManual,
	}
	p.orden = p.ordenDe(Cuaderno{})
	p.ocultarTerminadas = fyne.CurrentApp().Preferences().Bool(clavePrefOcultarTerminadas)
	p.lateral = NuevoLateral(tr)
	p.barra = NuevaBarra(tr)
	p.lienzo = NuevoLienzo(tr)
	p.portal = nuevoPortal()
	p.lienzo.portal = p.portal
	p.arbol = NuevoArbolNotas(tr, l)
	p.busqueda = NuevaBusqueda(tr)
	p.papelera = NuevaPapelera(tr)
	p.fijadas, p.archivo = &Fijadas{tr: tr}, &Archivo{tr: tr}
	p.enganchar()            //nolint:contextcheck // These handlers run later with the mounted presenter lifetime, not during construction.
	p.engancharCompartidas() //nolint:contextcheck // These handlers run later with the mounted presenter lifetime, not during construction.
	p.atajos()               //nolint:contextcheck // These handlers run later with the mounted presenter lifetime, not during construction.
	return p
}

// Objeto arma el armazón. La TOPBAR no está: existe solo en la web y en nativo la
// sustituye el cromo de la ventana (CONVENTIONS.md §13.6, excepción 1).
func (p *Pantalla) Objeto() fyne.CanvasObject {
	p.raiz = container.New(&raiz{p: p, corte: corteDe(p.anchoVentana()), baja: p.sinPistaCaptura()}, p.armazon(p.variante()), p.portal.c, p.avisos)
	return p.raiz
}

// raiz apila el armazón y los avisos, y vigila los CORTES de la ventana: la barra y el
// árbol se arman distinto por debajo de `sm` y de `md`, y redimensionar la ventana no
// repinta nada por sí solo. Al cruzar un corte (o el alto de la pista de captura), se
// repinta.
type raiz struct {
	p     *Pantalla
	corte int
	ancho float32
	baja  bool
}

func (r *raiz) MinSize(objs []fyne.CanvasObject) fyne.Size {
	return layout.NewStackLayout().MinSize(objs)
}

func (r *raiz) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	layout.NewStackLayout().Layout(objs, t)
	baja := t.Height > 0 && t.Height <= altoSinPistaCaptura
	if c := corteDe(t.Width); c != r.corte || t.Width != r.ancho || baja != r.baja {
		r.corte, r.ancho, r.baja = c, t.Width, baja
		// `fyne.Do` desde la rutina de la interfaz ENCOLA: el repintado va después de
		// este Layout y no cambia los hijos que se están colocando ahora mismo. (El
		// driver de pruebas lo ejecuta en el acto, en la misma rutina.)
		r.p.enHilo(r.p.Repintar)
	}
}

// corteDe es en qué tramo de la hoja está un ancho de ventana: 0 por debajo de `sm`, 1
// hasta `md`, 2 desde `md`. Son los dos cortes que cambian cómo se ARMA la pantalla; los
// demás los resuelven los propios layouts al colocar.
func corteDe(ancho float32) int {
	switch {
	case ancho < ui.CorteSM:
		return 0
	case ancho < ui.Estrecho:
		return 1
	}
	return 2
}

func (p *Pantalla) armazon(v tema.Variante) *ui.Armazon {
	return p.armarEn(ui.NuevoArmazon(nil), v)
}

// armarEn pone en el armazón `a` las columnas del estado de ahora: Repintar cuelga las
// nuevas en el que ya está montado en vez de dejar uno entero cada vez, que Fyne
// retenía un minuto con todo lo de dentro.
func (p *Pantalla) armarEn(a *ui.Armazon, v tema.Variante) *ui.Armazon {
	a.Contenido = p.contenido(v)
	a.Menu = p.lateralConservado(v)
	a.Panel = nil
	// El panel secundario SOLO existe en la vista de árbol, que es cuando hay una lista
	// de notas a la izquierda y una nota a la derecha. En las otras tres disposiciones
	// el lienzo ocupa el panel entero.
	conPanel := p.vista == VistaCuaderno && p.activo.Vista == VistaArbol && !p.enVistaPropia()
	if conPanel {
		// `border-border bg-surface border-r`: el panel es papel blanco con su filete.
		refresco := p.refrescoNotas()
		refresco.Arriba = func() bool { return p.arbol.desplazado == nil || p.arbol.desplazado.Offset.Y <= 0.5 }
		a.Panel = container.New(&conFondo{}, canvas.NewRectangle(tema.Color("surface", v)),
			canvas.NewRectangle(tema.Color("border", v)), ui.RefrescarAlTirar(p.arbol.Objeto(v), &refresco))
		a.ClavePreferenciaPanel = "sytue.notes.panel-width"
		a.DetalleAbierto = p.lienzo.Seleccionada != ""
	}
	a.BarraMovil = p.barraMovil(conPanel, a.DetalleAbierto)
	a.CajonAbierto = p.cajon
	a.OcultarBarraMovil = func() bool { return p.concentrado }
	if p.concentrado {
		p.armarConcentrado(a)
	}
	a.AlCajon = func(abierto bool) { p.cajon = abierto } // el velo lo cierra solo
	return a
}

// conFondo pone un fondo entero, un filete de un píxel a la derecha y el contenido.
type conFondo struct{}

func (conFondo) MinSize(objs []fyne.CanvasObject) fyne.Size { return objs[2].MinSize() }

func (conFondo) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	objs[0].Move(fyne.NewPos(0, 0))
	objs[0].Resize(t)
	objs[1].Move(fyne.NewPos(t.Width-tema.Borde, 0))
	objs[1].Resize(fyne.NewSize(tema.Borde, t.Height))
	objs[2].Move(fyne.NewPos(0, 0))
	objs[2].Resize(fyne.NewSize(t.Width-tema.Borde, t.Height))
}

// AltoBarraMovil es el `h-11` de la barra del AppShell en el móvil.
var AltoBarraMovil = ui.AltoBarraMovil

// barraMovil configura la navegación compartida: conserva el estado de Notepads y
// deja al armazón pintar el marco continuo, también al cambiar la apariencia.
func (p *Pantalla) barraMovil(conPanel, detalle bool) *ui.BarraMovil {
	t := p.tr.T
	b := ui.NuevaBarraMovil()
	b.ConLista, b.EnDetalle, b.CajonAbierto = conPanel, conPanel && detalle, p.cajon
	b.RotuloAbrir, b.RotuloCerrar, b.RotuloVolver = t("ui.openNav", nil), t("ui.closeNav", nil), t("ui.backToList", nil)
	b.AlMenu = func() {
		p.cajon = !p.cajon
		p.Repintar()
	}
	b.AlVolver = func() {
		p.cerrarEditor()
		if p.edicion != nil {
			return
		}
		p.lienzo.Seleccionada = ""
		p.Repintar()
	}
	b.Titulo = p.tituloMovil()
	return b
}

// tituloMovil es el que lleva la barra móvil, o "". Va solo en la vista de un cuaderno que
// no es un día ni una página en lista (`!enDia` de NotesApp.tsx) —mirado como tablero sí:
// entonces no hay página que lo escriba—: en Buscar, Tareas, Fijadas, Archivo, Papelera o
// Compartidas no debe arrastrarse el del cuaderno anterior.
func (p *Pantalla) tituloMovil() string {
	if p.vista != VistaCuaderno || p.activo.ID == "" || p.activo.Crudo.DailyDate != "" || enPagina(p.activo) && !p.enTablero() {
		return ""
	}
	return p.activo.Titulo
}

// contenido es el panel principal de la vista activa, con su barra si la lleva.
func (p *Pantalla) contenido(v tema.Variante) fyne.CanvasObject {
	if p.vista == VistaCuaderno {
		p.pagina = paginaPuesta{} // al volver a una página se empieza por arriba
	}
	if p.vista != VistaCuaderno || p.activo.Crudo.DailyDate == "" {
		p.diarioFuera()
	}
	return p.conImportacionIncierta(p.enSuSitio(p.paginaDeVista(v)), v)
}

// paginaDeVista es lo que enseña la vista activa.
func (p *Pantalla) paginaDeVista(v tema.Variante) fyne.CanvasObject {
	switch p.vista {
	case VistaBusqueda:
		p.busqueda.Ancho = p.anchoVentana()
		return p.busqueda.Objeto(v)
	case VistaPapelera:
		return p.papelera.Objeto(v)
	case VistaCompartidas:
		return p.vistaCompartidas(v)
	case VistaTareas:
		return p.vistaTareas(v)
	case VistaFijadas:
		return p.fijadas.Objeto(v)
	case VistaArchivo:
		p.archivo.Cuadernos = raicesArchivadas(p.cuadernos)
		return p.archivo.Objeto(v)
	case VistaRecordatorios:
		return p.vistaRecordatorios(v)
	case VistaCuaderno:
	}
	return p.contenidoCuaderno(v)
}

// paginaPuesta es el desplazador de la página que se ve, que se conserva de un repintado a otro.
type paginaPuesta struct {
	vista  Vista
	nota   string // la compartida que está abierta
	scroll *container.Scroll
}

// enSuSitio mete lo recién pintado de una página en el desplazador que ya tenía, para que siga
// donde estaba: repintan también lo que llega de la red, un guardado o restaurar una nota.
func (p *Pantalla) enSuSitio(o fyne.CanvasObject) fyne.CanvasObject {
	nuevo, es := o.(*container.Scroll)
	if !es {
		return o
	}
	esta := paginaPuesta{vista: p.vista, scroll: nuevo}
	if p.vista == VistaCompartidas {
		esta.nota = p.comp.abierta
	}
	if vieja := p.pagina; vieja.scroll != nil && vieja.vista == esta.vista && vieja.nota == esta.nota {
		ponerEnDesplazador(vieja.scroll, nuevo.Content)
		esta.scroll = vieja.scroll
	}
	p.pagina = esta
	if esta.nota != "" {
		p.comp.lienzo.desplazador = esta.scroll
	}
	return esta.scroll
}

// franjasDeEstado son las de «sin conexión» y la petición de acceso, si tocan.
func (p *Pantalla) franjasDeEstado() (franjas []fyne.CanvasObject) {
	if !p.hayRed() {
		franjas = append(franjas, ui.NuevoAviso(ui.AvisoAdvertencia, p.tr.T("common.offline", nil), ""))
	}
	if f := p.franjaPeticion(); f != nil {
		franjas = append(franjas, f)
	}
	return franjas
}

// contenidoCuaderno monta las franjas y el lienzo del cuaderno activo.
func (p *Pantalla) contenidoCuaderno(v tema.Variante) fyne.CanvasObject {
	if p.activo.ID == "" {
		// Sin ningún cuaderno: el estado vacío que invita a crear el primero, que es
		// lo que hace la web con `empty.noNotebooks`.
		x := ui.NuevoVacio(p.tr.T("empty.noNotebooks.title", nil),
			p.tr.T("empty.noNotebooks.body", nil))
		x.Ilustracion = iconos.Pintar(iconos.VacioNotas, v).A(LadoIlustracion).Objeto() // `Illustration name="emptyNotes"`
		x.Accion = ui.NuevoBoton(p.tr.T("sidebar.newNotebook", nil), p.lateral.AlNuevoCuaderno)
		return centrar(x, v)
	}
	// Un día y un cuaderno en lista son páginas: su título y sus acciones los escribe el
	// panel (dashboard), sin barra encima.
	var franjas []fyne.CanvasObject
	sola, haySola := p.solaConcentrada()
	if p.concentrado {
		franjas = append(franjas, p.salidaConcentracion())
	} else if !p.eligiendo() && (p.enTablero() || !enPagina(p.activo)) {
		franjas = append(franjas, p.barraConservada(v))
	}
	// El aviso de «sin conexión» va SOBRE el contenido y debajo de la barra, que es
	// donde lo pone la web (`role="status"`).
	if aviso := p.avisoMigracion(); aviso != nil {
		franjas = append(franjas, aviso)
	}
	franjas = append(franjas, p.franjasDeEstado()...)
	// Y el cartel de SOLO LECTURA de la nota abierta, que es la regla que manda: si el
	// documento no vuelve entero, se dice antes de que nadie escriba nada.
	if n, ok := p.notaAbierta(); ok && (!p.enVistaPropia() || haySola && sola.ID == n.ID) {
		if c := Cartel(p.tr, n, v); c != nil {
			franjas = append(franjas, c)
		}
	}
	p.lienzo.AnchoVentana = p.anchoVentana()
	// Elegir varias notas o mirarlas como tablero ocupa el sitio del lienzo, también en árbol.
	if o := p.vistaPropia(v); o != nil && !haySola {
		return container.New(pilaElastica{elastico: len(franjas)}, append(franjas, o)...)
	}
	if p.bloqueado && (p.lienzo.Fase == Exito || p.lienzo.Fase == Vacia) {
		return container.New(pilaElastica{elastico: len(franjas)}, append(franjas, p.tarjetaBloqueado())...)
	}
	contenido := ui.PilaBloques(p.bloquesDelCuaderno(v)...)
	elastico := len(franjas)
	franjas = append(franjas, p.desplazar(ui.AlAnchoFluido(p.anchoContenido(), contenido), p.lienzo.Cuaderno.Vista == Libre))
	if p.activo.Vista != VistaArbol && !p.concentrado {
		franjas = append(franjas, p.capturaFija(v))
	}
	return container.New(pilaElastica{elastico: elastico}, franjas...)
}

// bloquesDelCuaderno es lo que se desplaza: el título con sus filtros, y las notas o los días.
func (p *Pantalla) bloquesDelCuaderno(v tema.Variante) []ui.Bloque {
	// En árbol el panel es UNA nota: ni captura ni filtros encima de ella (las notas
	// nuevas nacen en la lista de la izquierda).
	var bloques []ui.Bloque
	if p.activo.Vista != VistaArbol && !p.concentrado {
		bloques = append(bloques, ui.Bloque{Obj: p.dashboard(v)})
	}
	if d, err := diaDe(p.activo.Crudo.DailyDate); err == nil && p.vistaDiario() != VistaDia && !p.concentrado {
		bloques = append(bloques, ui.Bloque{Obj: p.vistaDias(d, v)})
	} else {
		// En árbol la nota es una hoja que llena el panel hasta abajo: escribir se
		// puede en todo el alto, no solo en las líneas que ya tiene.
		bloques = append(bloques, ui.Bloque{Obj: p.lienzo.Objeto(v), Llenar: p.lienzo.Llenar})
		if e := p.esteDia(v); err == nil && e != nil && !p.concentrado {
			bloques = append(bloques, ui.Bloque{Obj: e})
		}
	}
	return bloques
}

// desplazar mete el lienzo en su desplazador (`min-h-0 flex-1 overflow-auto`), que es
// SIEMPRE el mismo: con uno nuevo en cada repintado, marcar una tarea del fondo de la
// lista devolvía el cuaderno arriba del todo. El libre se desplaza en los dos ejes.
func (p *Pantalla) desplazar(o fyne.CanvasObject, libre bool) fyne.CanvasObject {
	if p.desplazador == nil {
		p.desplazador = container.NewScroll(o)
		// Al desplazar, las columnas cuelgan las tarjetas que entran en la vista.
		p.desplazador.OnScrolled = func(fyne.Position) {
			p.lienzo.alDesplazar()
			p.marcarApartado(p.desplazador.Offset.Y)
		}
	}
	p.lienzo.desplazador = p.desplazador
	p.desplazador.Direction = container.ScrollVerticalOnly
	if libre {
		p.desplazador.Direction = container.ScrollBoth
	}
	ponerEnDesplazador(p.desplazador, o)
	refresco := p.refrescoNotas()
	refresco.Arriba = func() bool { return p.desplazador.Offset.Y <= 0.5 }
	return ui.RefrescarAlTirar(p.desplazador, &refresco)
}

// ponerEnDesplazador cambia lo que hay dentro de un desplazador sin moverlo de donde estaba.
// Conservarlo no bastaba: lo nuevo aún no tiene tamaño, y con el contenido más pequeño que la
// vista Fyne pone el desplazamiento a cero al refrescar (Scroll.updateOffset). Elegir una nota,
// que repinta, devolvía la lista arriba. Se le da ya el tamaño que le dará su Layout.
func ponerEnDesplazador(s *container.Scroll, o fyne.CanvasObject) {
	s.Content = o
	if tam := s.Size(); tam.Height > 0 {
		m := o.MinSize()
		o.Resize(fyne.NewSize(max(m.Width, tam.Width), max(m.Height, tam.Height)))
	}
	s.Refresh()
}

// notaAbierta es la seleccionada, si la hay.
func (p *Pantalla) notaAbierta() (Nota, bool) {
	for _, n := range p.notas {
		if n.ID == p.lienzo.Seleccionada {
			return n, true
		}
	}
	return Nota{}, false
}

// anchoVentana es el área útil: el notch lateral queda fuera al girar el teléfono.
// Sin una ventana medida, los guardianes conservan el ancho de escritorio.
func (p *Pantalla) anchoVentana() float32 {
	if p.win != nil {
		_, tam := p.win.Canvas().InteractiveArea()
		if tam.Width > 0 {
			return tam.Width
		}
	}
	return 1280
}

// altoVentana es el alto útil del área interactiva, o 800 sin ventana medida.
func (p *Pantalla) altoVentana() float32 {
	if p.win != nil {
		_, tam := p.win.Canvas().InteractiveArea()
		if tam.Height > 0 {
			return tam.Height
		}
	}
	return 800
}

func (p *Pantalla) variante() tema.Variante {
	return tema.De(fyne.CurrentApp().Settings().ThemeVariant())
}

// Repintar rehace el árbol con el estado de ahora. Se llama SIEMPRE desde la rutina
// principal: quien venga de una goroutine pasa por `enHilo`.
func (p *Pantalla) Repintar() {
	if !p.vigente() {
		return
	}
	p.autoArrastre.Parar()
	if p.raiz == nil {
		return
	}
	p.apuntarLugar()
	p.sincronizar()
	p.vigilarInactividad()
	// Repintar rehace las tarjetas: la ficha de un enlace era de una prosa que ya no está.
	p.portal.poner(clavePrevia)
	// Lo que se descuelga se suelta en cuanto lo nuevo está colocado (ui.SoltarArboles):
	// la caché de Fyne lo guardaba un minuto, con las tarjetas que ya no se ven dentro.
	var viejos []fyne.CanvasObject
	if p.desplazador != nil {
		// El desplazador es el mismo y se conserva; lo de antes de dentro, no, y por él
		// ya no se llegaría: cuelga solo del contenido viejo.
		viejos = append(viejos, p.desplazador.Content)
	}
	if p.propia.scroll != nil {
		viejos = append(viejos, p.propia.scroll.Content)
	}
	if p.pagina.scroll != nil {
		viejos = append(viejos, p.pagina.scroll.Content)
	}
	if a, ok := p.raiz.Objects[0].(*ui.Armazon); ok {
		viejos = append(viejos, a.Contenido, a.Menu, a.Panel, a.BarraMovil)
		p.armarEn(a, p.variante()).Refresh()
	} else {
		viejos = append(viejos, p.raiz.Objects[0])
		p.raiz.Objects[0] = p.armazon(p.variante())
	}
	p.raiz.Refresh()
	soltarArboles(viejos, p.conservados()...)
	if p.win != nil {
		p.lienzo.devolverFoco(p.win.Canvas())
	}
	p.volverAPosicion()
	p.enseñarNota()
	if p.desplazador != nil {
		p.marcarApartado(p.desplazador.Offset.Y)
	}
	// En el pintado en que la nota ya está —la de otro cuaderno llega después—, al título.
	if a := p.ancla; a != "" {
		if _, ok := p.nota(p.lienzo.Seleccionada); ok {
			p.ancla = ""
			p.enHilo(func() { p.irAlAncla(a) })
		}
	}
}

// soltarArboles es `ui.SoltarArboles`; el guardián de la memoria retenida lo cambia para
// medir sin él.
var soltarArboles = ui.SoltarArboles

// conservados son el árbol de la pantalla y lo que se guarda de un repintado a otro
// aunque ahora no esté colgado (en otra vista, con el panel cerrado): soltarlo le
// quitaría su renderer para nada.
func (p *Pantalla) conservados() []fyne.CanvasObject {
	return []fyne.CanvasObject{
		p.raiz, p.desplazador, p.propia.scroll, p.pagina.scroll, p.lateralHecho, p.barraHecha, p.campoCaptura, p.barra.filtro,
		p.lienzo.Editor, p.lienzo.CampoTitulo, p.arbol.desplazado, p.arbol.Campo, p.busqueda.campo, p.dia.semana,
	}
}

// irAlAncla desplaza el lienzo hasta el título con ese slug de la nota abierta: es el
// `scrollIntoView({behavior: 'smooth', block: 'start'})` de la web.
func (p *Pantalla) irAlAncla(slug string) {
	s := p.desplazador
	n, ok := p.nota(p.lienzo.Seleccionada)
	if s == nil || s.Content == nil || !ok {
		return
	}
	i, ok := bloqueDeAncla(n.Doc, slug)
	if !ok {
		return
	}
	y, ok := p.sitioDeBloque(p.lienzo.vivas[n.ID], i)
	if !ok {
		return
	}
	tope := max(s.Content.MinSize().Height-s.Size().Height, 0)
	y = min(max(y, 0), tope)
	p.animAncla = ui.DesplazarSuave(s, y, p.animAncla)
	p.marcarApartado(y) // movido desde el código, el desplazador no avisa
}

// bloqueDeAncla es el bloque del título con ese slug, contados como `titulosDe`: en
// orden, y el segundo título igual con «-2».
func bloqueDeAncla(d *Documento, slug string) (int, bool) {
	if d == nil {
		return 0, false
	}
	vistos := map[string]int{}
	for i, b := range d.Bloques {
		texto := strings.TrimSpace(b.Texto())
		if b.Tipo != Titulo || texto == "" {
			continue
		}
		base := cmp.Or(slugDe(texto), "titulo")
		n := vistos[base]
		vistos[base] = n + 1
		if s := base; (n == 0 && s == slug) || (n > 0 && s+"-"+strconv.Itoa(n+1) == slug) {
			return i, true
		}
	}
	return 0, false
}

// sincronizar vuelca el estado de la pantalla en cada vista antes de pintarla. Está
// junto y no repartido para que no haya un campo que solo se actualice en un camino.
//
//nolint:gocognit,gocyclo // Junto a propósito (ver arriba): repartido, un campo se quedaría sin actualizar en algún camino.
func (p *Pantalla) sincronizar() {
	if p.activo.Crudo.DailyDate == "" {
		p.dia.semana, p.dia.marcasDestino = nil, nil
	}
	p.concentrado = p.concentrado && p.puedeConcentrarse()
	p.filtroPintado = p.filtro
	enfocadas := enfocarNotas(p.notas, p.enfoque, p.ocultarTerminadas)
	if len(p.textos) > 4*len(p.notas)+64 {
		p.textos = nil // de cuadernos que ya no están abiertos
	}
	visibles := p.ordenadas(filtrarCon(enfocadas, p.filtro, p.filtroEstado, p.textos.de))

	p.lateral.Cuadernos, p.lateral.Activo, p.lateral.EsMio = enArbol(p.cuadernos), p.activo.ID, p.esMio
	// Las del cuaderno abierto cuelgan de su fila en el orden propio, y todas: la web le pasa
	// `notes` y no las visibles, así que ni el filtro ni el orden elegido las tocan ahí.
	p.lateral.Notas, p.lateral.NotaActiva = p.notas, p.lienzo.Seleccionada
	if p.activo.Vista == VistaArbol {
		p.lateral.Notas = p.ordenLateral.con(p.notas, OrdenManual)
	}
	p.lateral.Leidas = p.cuadernoLeido == p.activo.ID
	p.lateral.Vista, p.lateral.Bloqueado = p.vista, p.bloqueado
	p.lateral.SinCompartidas, p.lateral.Favoritos = p.SinCompartir, p.recuerdos.favoritos

	p.barra.Cuaderno, p.barra.Filtro, p.barra.Orden = p.activo, p.filtro, p.orden
	p.barra.Etiquetas, p.barra.FiltroEstado = p.etiquetas, p.filtroEstado
	p.barra.Bloqueado, p.barra.SinRed = p.bloqueado, !p.hayRed()
	p.barra.Deshacer, p.barra.Rehacer = p.hist.SiguienteDeshacer(), p.hist.SiguienteRehacer()
	p.barra.Estrecha = p.anchoVentana() < ui.CorteSM
	// Por debajo de `ui.Estrecho` el nombre ya lo dice la barra de la suite (`repiteLaBarra`
	// de NotesApp.tsx, encendido desde que la cabecera móvil es la limpia).
	p.barra.RepiteLaBarra = p.anchoVentana() < ui.Estrecho && p.tituloMovil() != ""
	// «Compartir con personas» del cuaderno: solo su dueño, con red y con directorio.
	p.barra.AlCompartir = nil
	if p.Directorio != nil && p.svc != nil && p.hayRed() && p.esMio(p.activo.Crudo.OwnerSub) {
		p.barra.AlCompartir = p.compartirCuaderno
	}
	p.barra.AlMoverCuaderno = nil
	if p.puedeMoverCuaderno(p.activo) {
		p.barra.AlMoverCuaderno = func() { p.dialogoMoverCuaderno(p.activo) }
	}
	p.barra.Atras, p.barra.Adelante = "", ""
	if r, ok := p.destinoDe(-1); ok {
		p.barra.Atras = p.nombreDeLugar(r.lugares[r.i])
	}
	if r, ok := p.destinoDe(1); ok {
		p.barra.Adelante = p.nombreDeLugar(r.lugares[r.i])
	}
	p.barra.ConSeleccion = p.puedeEscribir() && !p.bloqueado && len(p.notas) > 0
	p.barra.ConTablero = !p.bloqueado && len(p.etiquetas) > 0 && !p.enTablero()
	p.barra.ConDuplicar = p.puedeDuplicarCuaderno(p.activo) && !p.duplicando
	p.sincronizarMenu()
	// «Añadir una imagen del equipo…» (Sytue Office, N-06).
	p.barra.AlImagenLocal, p.barra.RotuloImagenLocal = nil, ""
	if f := p.FicherosLocales; f != nil && f.Elegir != nil && p.puedeFicherosLocales() {
		p.barra.AlImagenLocal, p.barra.RotuloImagenLocal = p.elegirImagenLocal, f.Rotulo
	}
	// «Añadir una imagen de una dirección web…» (Sytue Office, imagen_url.go).
	p.barra.AlImagenURL, p.barra.RotuloImagenURL = nil, ""
	if p.puedeImagenURL() {
		p.barra.AlImagenURL, p.barra.RotuloImagenURL = p.dialogoImagenURL, textoImagenURL(p.tr.Locale(), "anadir")
	}
	// La imagen que una nota de imagen lleva dentro, solo donde puede haberla. Ahí la de
	// una dirección no se pide sola: «Cargar la imagen», si se puede.
	p.lienzo.ImagenAdjunta, p.lienzo.SinBajar, p.lienzo.CargarImagen, p.lienzo.CargandoImagen = nil, false, nil, nil
	if p.FicherosLocales != nil {
		p.lienzo.ImagenAdjunta, p.lienzo.SinBajar = p.imagenAdjuntaDe, true
		if p.puedeImagenURL() {
			p.lienzo.CargarImagen = p.cargarImagenRemota
			p.lienzo.CargandoImagen = func(id string) bool { return p.bajandoImagen[id] }
		}
	}

	p.lienzo.Cuaderno, p.lienzo.Bloqueado = p.activo, p.bloqueado
	p.lienzo.Tamano = factorTexto(p.recuerdos.texto)
	p.lienzo.AlCopiarTitulo, p.lienzo.AlEstado, p.lienzo.FiltroEstado = nil, nil, p.filtroEstado
	if !p.activo.Cifrado && p.AppURL != nil {
		p.lienzo.AlCopiarTitulo = p.copiarEnlaceATitulo
	}
	if p.lote == nil && !p.enTablero() && !p.activo.Crudo.ReadOnly {
		p.lienzo.AlEstado = func(estado string) {
			if p.filtroEstado == estado {
				estado = ""
			}
			p.filtroEstado = estado
			p.Repintar()
		}
	}
	p.barra.AlaVista, p.barra.Total = len(visibles), len(enfocadas)
	// Un cuaderno público de otra persona se lee y no se escribe: su franja ofrece pedir
	// acceso de edición (peticiones.go).
	p.lienzo.SoloLectura = !p.hayRed() || p.activo.Crudo.ReadOnly || p.migrando
	p.arbol.Notas, p.arbol.Bloqueado = visibles, p.bloqueado
	p.arbol.SoloLectura, p.arbol.Seleccionada = p.lienzo.SoloLectura, p.lienzo.Seleccionada
	p.arbol.Fase = p.lienzo.Fase
	// Hay notas y el filtro las oculta todas: los dos vacíos lo dicen y ofrecen quitarlo.
	// Las notas que cuentan son las que deja el enfoque (y «ocultar completadas»): si
	// esas ya son cero, quitar el filtro volvería al mismo vacío.
	p.lienzo.AlQuitarFiltro, p.arbol.AlQuitarFiltro = nil, nil
	if len(enfocadas) > 0 && len(visibles) == 0 && (strings.TrimSpace(p.filtro) != "" || p.filtroEstado != "") {
		p.arbol.AlQuitarFiltro = p.quitarFiltro
		if p.activo.Vista != VistaArbol {
			p.lienzo.AlQuitarFiltro = p.quitarFiltro
		}
	}

	// En árbol el panel principal es UNA nota a todo el ancho. Se reutiliza la
	// disposición de LISTA con una sola nota: es exactamente eso, y así no hay una
	// segunda tarjeta que mantener. Es lo que hace la web.
	if p.activo.Vista == VistaArbol {
		p.lienzo.Cuaderno.Vista, p.lienzo.Llenar = Lista, true
		p.lienzo.Notas = nil
		if n, ok := p.notaAbierta(); ok {
			p.lienzo.Notas = []Nota{n}
		} else if p.concentrado {
			// Sin nota abierta y sin la lista de al lado, el cuaderno entero.
			p.lienzo.Llenar, p.lienzo.Notas = false, visibles
		}
		return
	}
	p.lienzo.Llenar, p.lienzo.Notas = false, visibles
	if n, ok := p.solaConcentrada(); ok {
		p.lienzo.Cuaderno.Vista, p.lienzo.Llenar, p.lienzo.Notas = Lista, true, []Nota{n}
	}
}

// sincronizarMenu pone las entradas del «…» que dependen de cómo está el cuaderno.
func (p *Pantalla) sincronizarMenu() {
	b := p.barra
	b.AlReemplazar, b.AlArchivos, b.AlConcentrarse, b.AlAutobloqueo, b.AlFavorito = nil, nil, nil, nil, nil
	b.AlRevision, b.AlBorrarCuaderno = nil, nil
	b.AlTamano = p.dialogoTamanoTexto
	if p.activo.ID == "" {
		return
	}
	if p.ofreceBorrado(p.activo) {
		b.AlBorrarCuaderno = func() { p.confirmarBorrado(p.activo) }
	}
	b.Favorito = slices.Contains(p.recuerdos.favoritos, p.activo.ID)
	if p.activo.Crudo.DailyDate == "" { // un día no está en el carril
		b.AlFavorito = func() { p.alternarFavorito(p.activo) }
	}
	if p.activo.Cifrado {
		b.AlAutobloqueo = p.dialogoAutobloqueo
	}
	if p.bloqueado {
		return
	}
	b.AlRevision = func() { p.trasGuardar(func() error { p.enHilo(p.dialogoRevision); return nil }) }
	b.AlArchivos, b.AlConcentrarse = p.dialogoArchivos, p.alternarConcentracion
	if p.puedeEscribir() {
		b.AlReemplazar = func() {
			p.trasGuardar(func() error { p.enHilo(p.dialogoReemplazar); return nil })
		}
	}
}

// ordenHecho es lo que dejó `ordenadas`: la lista de entrada (que la mantiene viva, para
// que su memoria no la reutilice otra lista del mismo largo), el orden con que se ordenó
// (`perm`: la posición en la entrada de cada nota de la salida) y la salida, que se
// reescribe en cada repintado sin pedir memoria nueva.
type ordenHecho struct {
	de    []Nota
	orden Orden
	perm  []int
	out   []Nota
}

// ordenadas es Ordenar con el orden de la pantalla, sin copiar el cuaderno en memoria
// nueva en cada repintado: eran ~0,7 MB con mil notas por una imagen que llega o un cambio
// de foco. Ordena las posiciones y no las notas; con la MISMA lista que el repintado
// anterior y su orden aún válido (nadie ha tocado una clave en su sitio) no reordena; y
// copia las notas en la salida de antes, que vuelve a escribirse entera, así que nunca
// enseña una nota vieja. En el orden en que ya venían, devuelve la entrada tal cual.
func (p *Pantalla) ordenadas(notas []Nota) []Nota { return p.ordenHecho.con(notas, p.orden) }

func (h *ordenHecho) con(notas []Nota, orden Orden) []Nota {
	cmpNotas := compararNotas(orden)
	misma := len(notas) > 0 && len(h.de) == len(notas) && &h.de[0] == &notas[0] && h.orden == orden
	if !misma || !sigueOrdenada(notas, h.perm, cmpNotas) {
		h.perm = h.perm[:0]
		for i := range notas {
			h.perm = append(h.perm, i)
		}
		slices.SortStableFunc(h.perm, func(i, j int) int { return cmpNotas(&notas[i], &notas[j]) })
		h.de, h.orden = notas, orden
	}
	identidad := true
	for k, i := range h.perm {
		if k != i {
			identidad = false
			break
		}
	}
	if identidad {
		return notas
	}
	h.out = h.out[:0]
	for _, i := range h.perm {
		h.out = append(h.out, notas[i])
	}
	return h.out
}

// sigueOrdenada dice si `perm` aún ordena `notas`, estable: a claves iguales, la de antes
// en la entrada va antes.
func sigueOrdenada(notas []Nota, perm []int, c func(a, b *Nota) int) bool {
	if len(perm) != len(notas) {
		return false
	}
	return slices.IsSortedFunc(perm, func(i, j int) int {
		if r := c(&notas[i], &notas[j]); r != 0 {
			return r
		}
		return cmp.Compare(i, j)
	})
}

// EsperaFiltro es lo que se espera tras la última tecla del filtro antes de repintar el
// cuaderno filtrado: escribir «mudanza» repinta una vez y no siete.
const EsperaFiltro = 130 * time.Millisecond

// filtrarConEspera apunta lo escrito en el filtro y repinta cuando se deja de escribir.
// El campo es el mismo de un repintado a otro, así que lo escrito se ve en el acto.
func (p *Pantalla) filtrarConEspera(s string) {
	p.filtro = s
	if p.relojFiltro != nil {
		p.relojFiltro.Stop()
	}
	p.relojFiltro = time.AfterFunc(EsperaFiltro, func() {
		p.enHilo(func() {
			if p.filtro != p.filtroPintado {
				p.Repintar()
			}
		})
	})
}

// quitarFiltro vacía el filtro de texto y el de estado, y también el campo de la barra,
// que conserva lo escrito mientras no se le diga otra cosa.
func (p *Pantalla) quitarFiltro() {
	p.filtro, p.filtroEstado = "", ""
	p.barra.VaciarFiltro()
	p.Repintar()
}

// sinFiltros quita además el de pendientes y hechas, para que se vea la nota a la que se va.
func (p *Pantalla) sinFiltros() {
	p.enfoque = "all"
	p.quitarFiltro()
}

// conCuaderno llama a `f` con ese cuaderno. Si no está en la lista se vuelve a pedir una vez
// —puede ser nuevo, o recién compartido—, y si sigue sin estar se dice: pulsar una nota no
// puede no hacer nada.
func (p *Pantalla) conCuaderno(id string, f func(Cuaderno)) {
	es := func(c Cuaderno) bool { return c.ID == id }
	if i := slices.IndexFunc(p.cuadernos, es); i >= 0 {
		f(p.cuadernos[i])
		return
	}
	if p.svc == nil || !p.hayRed() {
		p.avisar(ui.AvisoPeligro, p.tr.T("common.offline", nil), "")
		return
	}
	p.iniciar(func() {
		ctx, cancelar := p.ctx()
		defer cancelar()
		lista, err := p.svc.ListNotebooks(ctx)
		p.enHilo(func() {
			if err != nil {
				p.fallo("error.loadFailed", err)
				return
			}
			p.cuadernos = DeCuadernos(lista)
			if i := slices.IndexFunc(p.cuadernos, es); i >= 0 {
				f(p.cuadernos[i])
				return
			}
			p.avisos.Notificar(ui.NuevoAviso(ui.AvisoPeligro, p.tr.T("note.notebookGone", nil), ""))
			p.Repintar()
		})
	})
}

func (p *Pantalla) ctx() (context.Context, context.CancelFunc) {
	ctx, _ := p.contextoTrabajo()
	return context.WithTimeout(ctx, p.Plazo)
}

// hayRed dice si el monitor de conectividad ve red. Sin monitor se asume que sí: no
// tenerlo no es estar desconectado.
func (p *Pantalla) hayRed() bool {
	return p.red == nil || p.red.State() != offline.Offline
}

// Recargar vuelve a leer los cuadernos y las etiquetas; el que está abierto sigue abierto.
func (p *Pantalla) Recargar() {
	if p.vigente() {
		p.iniciar(p.cargarCuadernos)
		p.iniciar(p.cargarEtiquetas)
	}
}

// Arrancar hace la primera carga.
func (p *Pantalla) Arrancar() {
	if !p.vigente() {
		return
	}
	p.iniciar(p.cargarCuadernos)
	p.iniciar(p.cargarEtiquetas)
	p.iniciar(p.cargarRecordatorios)
	p.leerRecuerdos()
	if p.Almacen != nil {
		p.cola = pendientesDe(p.Almacen, p.claveAlmacen())
	}
	p.vigilarCola()
}

//nolint:gocognit,gocyclo // la carga, su vigencia por época y el cuaderno que se reabre van juntos para no pintar uno de otra sesión.
func (p *Pantalla) cargarCuadernos() {
	var generacion string
	p.enHiloEsperar(func() { generacion = p.generacionCrypto() })
	p.enHilo(func() {
		// Con algo que enseñar no hay esqueleto, y la frase del fallo se queda con su botón ocupado.
		if !p.lateral.Reintentando && len(p.cuadernos) == 0 {
			p.lateral.Fase = Cargando
		}
		p.Repintar()
	})
	// Con almacén se pide igual sin red: el transporte sirve la última copia.
	if p.svc == nil || !p.hayRed() && p.Almacen == nil {
		p.enHilo(func() { p.lateral.Fase, p.lateral.Reintentando = SinConexion, false; p.Repintar() })
		return
	}
	ctx, cancelar := p.ctx()
	defer cancelar()
	lista, err := p.svc.ListNotebooks(ctx)
	cuadernos := DeCuadernos(lista)
	p.enHilo(func() {
		p.lateral.Reintentando = false
		if p.generacionCrypto() != generacion {
			return
		}
		if err == nil {
			cuadernos = slices.DeleteFunc(cuadernos, func(c Cuaderno) bool { return p.eliminados[c.ID] })
			p.cuadernos = cuadernos // si falla, siguen los que se veían
		}
		p.lateral.Fase = FaseDe(err, p.hayRed(), len(cuadernos))
		// El abierto se queda, con sus datos frescos: es el `lista.find(n => n.id ===
		// prev.id) ?? prev` de la web, que es lo que hace que renombrarlo se vea.
		for _, c := range cuadernos {
			if c.ID == p.activo.ID {
				changed := c.Cifrado != p.activo.Cifrado || !bytes.Equal(c.Crudo.Crypto, p.activo.Crudo.Crypto)
				if changed && p.edicion != nil && p.edicion.bloqueoBorrador {
					p.cerrarEditor()
					if p.edicion != nil {
						return
					}
				}
				p.activo = c
				if changed {
					p.cifradoCambiado()
				}
			}
		}
		if p.entrante != nil && p.activo.ID == "" {
			p.aplicarEntrante() // el cuaderno del enlace, y no el primero
		}
		if visibles := enArbol(cuadernos); p.activo.ID == "" && len(visibles) > 0 {
			p.abrirCuaderno(visibles[0])
			return
		}
		p.Repintar()
	})
}

func (p *Pantalla) cargarEtiquetas() {
	if p.svc == nil || !p.hayRed() {
		return
	}
	ctx, cancelar := p.ctx()
	defer cancelar()
	tags, err := p.svc.ListTags(ctx)
	if err != nil {
		return // las etiquetas son un extra: sin ellas la app funciona entera
	}
	p.enHilo(func() { p.etiquetas = tags; p.Repintar() })
}

// abrirCuaderno cambia de cuaderno y carga sus notas.
//
// AL CAMBIAR DE CUADERNO SE OLVIDA TODO LO DESCIFRADO. Aquí no hay nada descifrado
// todavía, pero la bandera se reinicia igual: dejarla puesta haría que un cuaderno
// cifrado se abriera como si ya lo estuviera.
func (p *Pantalla) abrirCuaderno(c Cuaderno) {
	if !p.vigente() {
		return
	}
	p.cerrarEditor()
	if p.edicion != nil {
		return
	}
	if p.campoCaptura != nil && p.activo.ID != "" {
		p.guardarBorrador(p.activo.ID, p.capturaTexto)
	}
	p.campoCaptura, p.capturaTexto = nil, ""
	p.enfoque = "all"
	p.apuntarPosicion()
	p.apuntarCuenta()
	p.activo, p.vista, p.cajon, p.orden = c, VistaCuaderno, false, p.ordenDe(c)
	p.desplegarHasta(c)
	// AL CAMBIAR DE CUADERNO SE OLVIDA LA CLAVE, y con ella todo lo descifrado.
	p.cancelarMigracion()
	p.creando = false
	p.soltarCifrados()
	p.olvidarClaveActiva()
	p.bloqueado = c.Cifrado
	p.notas, p.lienzo.Seleccionada = nil, ""
	p.cuadernoLeido, p.llegada, p.lote, p.fueraDelTablero, p.propia = "", "", nil, false, sitioPropio{}
	p.escribirAlLlegar, p.porCandado = "", ""
	p.engancharPeticion(c)
	p.volverA, p.porVer, p.deVuelta = p.posiciones[c.ID], "", false
	if p.desplazador != nil {
		p.desplazador.ScrollToTop() // otro cuaderno empieza por arriba, o por donde se dejó
	}
	p.Repintar()
	{
		notaFuncion := p.cargarNotas
		notaArgumento0 := c
		p.iniciar(func() { notaFuncion(notaArgumento0) })
	}
}

func (p *Pantalla) cargarNotas(c Cuaderno) {
	var generacion string
	var epoch uint64
	p.enHiloEsperar(func() { generacion, epoch = p.generacionCrypto(), p.cryptoEpoch })
	if esProvisional(c.ID) {
		// El día provisional no existe todavía: no hay nada que leer.
		p.enHilo(func() { p.notas, p.lienzo.Fase = nil, Vacia; p.Repintar() })
		return
	}
	p.enHilo(func() { p.lienzo.Fase = Cargando; p.Repintar() })
	if p.svc == nil || !p.hayRed() && p.Almacen == nil {
		p.enHilo(func() { p.lienzo.Fase = SinConexion; p.Repintar() })
		return
	}
	ctx, cancelar := p.ctx()
	defer cancelar()
	// La clave de un cuaderno cifrado, a la vez que sus notas: se pinta abierto a la primera.
	recoger := func() ([]byte, bool) { return nil, false }
	if c.Cifrado {
		recoger = p.llaveDelEquipo(ctx, c.ID, c.Crudo.Crypto)
	}
	lista, err := p.svc.ListNotes(ctx, c.ID)
	llave, preguntar := recoger()
	p.enHilo(func() {
		defer clear(llave)
		if p.activo.ID != c.ID || p.generacionCrypto() != generacion || p.cryptoEpoch != epoch {
			return // se ha cambiado de cuaderno mientras llegaba: esto ya no vale
		}
		if err != nil && len(p.notas) > 0 {
			// Releerlo ha fallado: lo que ya se veía sigue valiendo, y vaciarlo parecía que se
			// hubiera borrado.
			p.lienzo.Fase = Exito
			p.fallo("error.loadFailed", err)
			p.Repintar()
			return
		}
		p.abrirConLlave(llave, preguntar, c.Crudo.Crypto)
		// Se convierten AQUÍ y no antes: si el cuaderno está abierto, con su clave.
		p.notas = p.vistasDe(lista)
		if p.clave != nil && !p.migrando {
			p.migrarContenido()
		}
		p.lienzo.Fase = FaseDe(err, p.hayRed(), len(p.notas))
		if err == nil {
			p.cuadernoLeido = c.ID
		}
		p.aplicarEntrante()
		p.Repintar()
		if n, ok := p.nota(p.escribirAlLlegar); ok {
			p.abrirEditor(n)
		}
		p.escribirAlLlegar = ""
		if err == nil {
			p.reintentarFallidos()
		}
	})
}

// abrirConLlave abre el cuaderno que está delante con la clave de este equipo. Sin ella la
// busca en la cuenta, si merece la pena, o pide la contraseña.
func (p *Pantalla) abrirConLlave(llave []byte, preguntar bool, crudo json.RawMessage) {
	if llave != nil && p.bloqueado && bytes.Equal(p.activo.Crudo.Crypto, crudo) {
		p.clave, p.bloqueado = bytes.Clone(llave), false
	}
	if p.bloqueado && preguntar {
		p.buscarEnLaCuenta()
	} else {
		p.pedirSiHaceFalta()
	}
}

func (p *Pantalla) cargarPapelera() {
	p.enHilo(func() { p.papelera.Fase = Cargando; p.Repintar() })
	if !p.hayRed() || p.svc == nil {
		p.enHilo(func() { p.papelera.Fase = SinConexion; p.Repintar() })
		return
	}
	ctx, cancelar := p.ctx()
	defer cancelar()
	lista, err := p.svc.ListTrash(ctx, limitePapelera)
	notas := DeNotasPapelera(lista)
	p.enHilo(func() {
		if err != nil && len(p.papelera.Notas) > 0 {
			p.papelera.Fase = Exito
			p.fallo("error.loadFailed", err)
			p.Repintar()
			return
		}
		p.papelera.Notas = notas
		p.papelera.Fase = FaseDe(err, p.hayRed(), len(notas))
		p.Repintar()
	})
}

func (p *Pantalla) buscar(q string, archivados bool) {
	esta := p.busquedas.Add(1)
	p.enHilo(func() { p.busqueda.Fase = Cargando; p.busqueda.Consulta = q; p.Repintar() })
	if !p.hayRed() || p.svc == nil {
		p.enHilo(func() { p.busqueda.Fase = SinConexion; p.Repintar() })
		return
	}
	ctx, cancelar := p.ctx()
	defer cancelar()
	res, err := p.svc.Search(ctx, q, limiteBusqueda, archivados)
	p.enHilo(func() {
		if p.busquedas.Load() != esta {
			return
		}
		p.busqueda.Resultados, p.busqueda.Buscada = res, q
		p.busqueda.Fase = FaseDe(err, p.hayRed(), len(res))
		if err == nil && len(res) > 0 {
			p.apuntarBusqueda(q)
		}
		p.Repintar()
	})
}

// cargarHashtags trae los hashtags del panel de búsqueda. Un fallo deja los que hubiera:
// son un atajo, y lo que no se ha podido buscar ya lo dice la lista.
func (p *Pantalla) cargarHashtags() {
	if !p.hayRed() || p.svc == nil {
		return
	}
	ctx, cancelar := p.ctx()
	defer cancelar()
	if tags, err := p.svc.Hashtags(ctx); err == nil {
		p.enHilo(func() { p.busqueda.Hashtags = tags; p.Repintar() })
	}
}

// Los dos topes de una consulta. Son los mismos que pide la web.
const (
	limitePapelera = 100
	limiteBusqueda = 100 // el máximo del servicio: los filtros miran lo que llega
)

// enganchar conecta las acciones de las vistas con el servicio.
func (p *Pantalla) enganchar() {
	l := p.lateral
	l.AlIrA = p.irA
	l.AlAbrir = p.abrirCuaderno
	// Con el camino de un resultado: el árbol del cuaderno abierto se ve también desde Fijadas,
	// Recordatorios o Buscar, y con el tablero puesto.
	l.AlAbrirNota = func(id string) { p.abrirResultado(api.NoteHit{ID: id, NotebookID: p.activo.ID}) }
	l.AlPlegar, l.AlFavorito = p.alternarPlegado, p.alternarFavorito
	l.AlReintentar = func() {
		l.Reintentando = true
		p.Repintar()
		p.iniciar(p.cargarCuadernos)
	}
	l.AlNuevoCuaderno = func() { p.dialogoAjustes(nil, "") }
	l.AlNuevoDentro = func(c Cuaderno) { p.dialogoAjustes(nil, c.ID) }
	l.PuedeBorrar, l.AlBorrar = p.ofreceBorrado, p.confirmarBorrado
	l.AlAjustes = func(c Cuaderno) { p.dialogoAjustes(&c, "") }
	// El «…» de cada fila: «Mover cuaderno a…» con las mismas condiciones que el de la
	// página, y sin tener que abrir antes el cuaderno.
	l.PuedeMover = p.puedeMoverCuaderno
	l.AlMover = p.dialogoMoverCuaderno
	l.PuedeDuplicar, l.AlDuplicar = p.puedeDuplicarCuaderno, p.duplicarCuaderno
	l.AlMenu = p.abrirMenu
	l.AlEtiquetas = p.dialogoEtiquetas
	l.AlImportar = p.importar
	l.AlHoy = func() { p.abrirDia(time.Now().Format(time.DateOnly)) }
	l.AlDia = p.abrirDia
	// El candado del árbol abre el cuaderno y pide su contraseña (`onUnlock`), y el
	// candado abierto del cuaderno activo lo bloquea al instante.
	l.AlDesbloquear = p.abrirYDesbloquear
	l.AlBloquear = func(c Cuaderno) {
		if c.ID == p.activo.ID && !p.bloqueado {
			p.bloquear()
		}
	}

	b := p.barra
	b.AlFiltrar = p.filtrarConEspera
	b.AlOrdenar = p.elegirOrden
	b.AlFiltroEstado = func(s string) { p.filtroEstado = s; p.Repintar() }
	// La lupa de una página: abre el campo y le da el foco; con el campo vacío, lo cierra.
	b.AlAbrirFiltro = func() {
		b.Filtrando = !b.Filtrando
		p.Repintar()
		if b.Filtrando && p.win != nil {
			p.win.Canvas().Focus(b.campoFiltro())
		}
	}
	b.AlCerrarFiltro = func() {
		if p.relojFiltro != nil {
			p.relojFiltro.Stop()
		}
		p.filtro = ""
		b.VaciarFiltro()
		p.Repintar()
	}
	b.AlExportar = func(formato string, ver bool) {
		{
			notaFuncion := p.exportar
			notaArgumento0 := p.activo.ID
			notaArgumento1 := ""
			notaArgumento2 := formato
			notaArgumento3 := ver
			p.iniciar(func() { notaFuncion(notaArgumento0, notaArgumento1, notaArgumento2, notaArgumento3) })
		}
	}
	b.AlMenu = p.abrirMenu
	b.AlNuevaNota = p.nuevaNota
	b.AlAjustes = func() { c := p.activo; p.dialogoAjustes(&c, "") }
	b.AlAtajos = p.verAtajos
	b.AlIrA = p.abrirIrA
	b.AlAtras, b.AlAdelante = func() { p.recorrer(-1) }, func() { p.recorrer(1) }
	b.AlSeleccionar = p.empezarLote
	b.AlTablero = func() { p.verTablero(p.etiquetaDeTablero()) }
	b.AlDuplicar = func() { p.duplicarCuaderno(p.activo) }
	b.AlDeshacer = func() { p.iniciar(p.deshacer) }
	b.AlRehacer = func() { p.iniciar(p.rehacer) }
	b.AlDesbloquear = p.desbloquear
	b.AlBloquear = p.bloquear

	p.lienzo.AlSeleccionar = p.abrirNota
	p.lienzo.AlMantener = p.empezarLoteCon
	p.lienzo.AlMarcar = func(n Nota, m bool) {
		p.lanzar(func() error { return p.editar(n.ID, Parche{Marcada: &m}, true) })
	}
	p.lienzo.AlConvertir = func(n Nota) { p.convertir(n.ID) }
	p.lienzo.AlRecordatorio = p.dialogoRecordatorio
	p.lienzo.AlReintentar = func() {
		{
			notaFuncion := p.cargarNotas
			notaArgumento0 := p.activo
			p.iniciar(func() { notaFuncion(notaArgumento0) })
		}
	}
	p.lienzo.AlCrearPrimera = p.nuevaNota
	p.lienzo.AlTecla = p.tecla
	p.lienzo.AlTeclaEspecial = p.teclaEspecial
	p.lienzo.AlMenuNota = func(n Nota, d fyne.CanvasObject) { p.abrirMenu(d, p.menuNota(n, false)) }

	p.arbol.AlReintentar = func() {
		c := p.activo
		p.iniciar(func() { p.cargarNotas(c) })
	}
	p.arbol.AlSeleccionar = p.abrirNota
	p.arbol.AlNueva = p.nuevaNota
	p.arbol.AlPlegar = func(n Nota, plegada bool) {
		p.lanzar(func() error { return p.editar(n.ID, Parche{Plegada: &plegada}, true) })
	}
	p.arbol.AlMenuNota = func(n Nota, d fyne.CanvasObject) { p.abrirMenu(d, p.menuNota(n, true)) }
	p.arbol.AlRenombrar = p.renombrarEnArbol
	p.lienzo.AlRenombrar = p.renombrar
	p.lienzo.AlEnlace = p.seguirEnlace
	p.lienzo.AlImagen, p.lienzo.AlCopiarCodigo, p.lienzo.AlTitulo = p.ampliarImagen, p.copiarCodigo, p.irAlAncla
	p.lienzo.AlIndice = p.alternarIndice
	p.lienzo.AlAncho = func(n Nota) { p.lanzar(func() error { return p.alternarAnchoLectura(n.ID) }) }
	p.lienzo.Previa = p.previaDe
	p.lienzo.AlPlegarLista = p.plegarLista
	p.lienzo.AlMarcarTarea = p.marcarTareaNota
	p.lienzo.AlCambiarAlto = p.recolocarLienzo
	p.lienzo.AlEditar = p.abrirEditor
	p.lienzo.AlMoverLibre = func(n Nota, en fyne.Position) { p.lanzar(func() error { return p.moverLibre(n, en) }) }
	p.lienzo.AlSoltarEnDia = p.soltarEnDia
	p.lienzo.AlArrastrarNota = p.marcarArrastreNota
	p.lienzo.AlSoltarNota = p.soltarNota
	p.lienzo.AlCancelarArrastre = p.cancelarArrastreNota
	p.lienzo.AlEnsanchar = func() {
		p.lienzo.Ancha = !p.lienzo.Ancha
		p.Repintar()
		if p.edicion != nil {
			p.enfocar(p.edicion.editor.Zona())
		}
	}
	p.lienzo.AlDescargar = p.descargarAdjunto
	p.lienzo.Imagen, p.lienzo.Documento = p.imagenDe, p.docDe
	p.lienzo.AlQuitarAdjunto = p.quitarAdjunto

	p.busqueda.AlBuscar = func(q string) {
		{
			notaFuncion := p.buscar
			notaArgumento0 := q
			notaArgumento1 := p.busqueda.Archivados
			p.iniciar(func() { notaFuncion(notaArgumento0, notaArgumento1) })
		}
	}
	p.busqueda.AlAbrir, p.busqueda.AlRepintar = p.abrirResultado, p.Repintar
	p.busqueda.AlRecientes = func(lista []string) {
		p.recuerdos.busquedas, p.busqueda.Recientes = lista, lista
		p.guardarRecuerdo("busquedas", lista)
		p.Repintar()
	}

	p.fijadas.AlAbrir, p.fijadas.PuedeEscribir = p.abrirResultado, p.puedeEscribirEn
	p.fijadas.AlDesfijar = func(h api.NoteHit) { p.iniciar(func() { p.desfijar(h, false) }) }
	p.fijadas.ColorDe, p.busqueda.ColorDe = p.colorDeCuaderno, p.colorDeCuaderno
	p.fijadas.AlReintentar = func() { p.iniciar(p.cargarFijadas) }
	p.archivo.AlAbrir, p.archivo.EsMio = p.abrirCuaderno, p.esMio
	p.archivo.AlDesarchivar = func(c Cuaderno) {
		{
			notaFuncion := p.archivar
			notaArgumento0 := c
			notaArgumento1 := false
			p.iniciar(func() { notaFuncion(notaArgumento0, notaArgumento1) })
		}
	}
	p.papelera.AlRestaurar = func(n Nota) {
		{
			notaFuncion := p.restaurar
			notaArgumento0 := n
			p.iniciar(func() { notaFuncion(notaArgumento0) })
		}
	}
	p.papelera.AlPurgar = p.purgar
	p.papelera.AlLeer, p.papelera.AlFiltrar = p.leerDeLaPapelera, p.Repintar
	p.papelera.AlVaciar = p.vaciarPapelera
	p.papelera.AlReintentar = func() { p.iniciar(p.cargarPapelera) }
}

// nuevaNota es «Nueva nota», venga de la barra, del estado vacío, del árbol o de la
// tecla `n`.
func (p *Pantalla) nuevaNota() {
	p.lanzar(func() error { return p.crear(api.NoteInput{Kind: "text"}) })
}

// atajos engancha al lienzo de la ventana lo que la web escucha en `document`: Ctrl+Z y
// Ctrl+Mayús+Z (o Ctrl+Y) deshacen y rehacen el CUADERNO, y la `n` crea una nota.
//
// Dentro de un campo no llegan, y es lo que se quiere: el campo que tiene el foco se
// queda el atajo —Fyne se lo da primero al que lo sabe atender— y ahí deshacer es letra a
// letra, como en la web.
func (p *Pantalla) atajos() {
	if p.win == nil {
		return
	}
	c := p.win.Canvas()
	poner := func(s fyne.Shortcut, f func()) {
		hacer := p.atajo(f)
		c.AddShortcut(s, func(fyne.Shortcut) { hacer() })
	}
	atajo := func(k fyne.KeyName, m fyne.KeyModifier, f func()) {
		poner(&desktop.CustomShortcut{KeyName: k, Modifier: m}, f)
	}
	// Ctrl/⌘+Z y Ctrl/⌘+Y los entrega el driver con su nombre propio, no como los demás.
	poner(&fyne.ShortcutUndo{}, func() { p.iniciar(p.deshacer) })
	poner(&fyne.ShortcutRedo{}, func() { p.iniciar(p.rehacer) })
	atajo(fyne.KeyZ, fyne.KeyModifierShortcutDefault|fyne.KeyModifierShift, func() { p.iniciar(p.rehacer) })
	// Los del diario, como la web: ⌘D hoy y ⌘⇧←/→ el día de al lado (⌘K lo cede la
	// barra de la suite: `EnfocarCaptura`).
	atajo(fyne.KeyD, fyne.KeyModifierShortcutDefault, func() { p.atajoDiario("today") })
	atajo(fyne.KeyLeft, fyne.KeyModifierShortcutDefault|fyne.KeyModifierShift, func() { p.atajoDiario("previous") })
	atajo(fyne.KeyRight, fyne.KeyModifierShortcutDefault|fyne.KeyModifierShift, func() { p.atajoDiario("next") })
	// «Ir a» (abrir_rapido.go): Ctrl/⌘+P y Ctrl/⌘+O, como la web.
	atajo(fyne.KeyP, fyne.KeyModifierShortcutDefault, p.abrirIrA)
	atajo(fyne.KeyO, fyne.KeyModifierShortcutDefault, p.abrirIrA)
	atajo(fyne.KeyF, fyne.KeyModifierShortcutDefault|fyne.KeyModifierShift, p.alternarConcentracion)
	// Atrás y adelante por lo abierto (recorrido.go), con Mayús como en la web: Alt+flechas a
	// solas mueve una nota.
	atajo(fyne.KeyLeft, fyne.KeyModifierAlt|fyne.KeyModifierShift, func() { p.recorrer(-1) })
	atajo(fyne.KeyRight, fyne.KeyModifierAlt|fyne.KeyModifierShift, func() { p.recorrer(1) })
	c.AddShortcut(&fyne.ShortcutPaste{}, p.pegar)
	// Alt+flechas mueve la nota seleccionada: la alternativa de teclado al arrastre
	// (WCAG 2.1.1), que en la web escucha `document`.
	for _, k := range []fyne.KeyName{fyne.KeyLeft, fyne.KeyRight, fyne.KeyUp, fyne.KeyDown} {
		atajo(k, fyne.KeyModifierAlt, func() { p.moverConTeclado(k) })
	}
	// Las teclas sueltas solo llegan aquí cuando NO hay nada enfocado; con una tarjeta
	// enfocada las recibe ella y las pasa a `tecla` y a `teclaEspecial`.
	c.SetOnTypedRune(p.tecla)
	c.SetOnTypedKey(p.teclaEspecial)
}

// conCapa es que hay un diálogo o un menú encima (`haySuperposicionAbierta` de la web): las
// teclas son suyas, y lo de detrás no se toca aunque él no tenga el foco en nada.
func (p *Pantalla) conCapa() bool {
	return p.win != nil && p.win.Canvas().Overlays().Top() != nil
}

// atajo es `f` si no hay una capa encima.
func (p *Pantalla) atajo(f func()) func() {
	return func() {
		if !p.conCapa() {
			f()
		}
	}
}

// teclaEspecial atiende Escape: quita la selección, que es la única forma de hacerlo en
// la web (no hay «clic en el vacío», que sería un manejador sin equivalente de teclado).
func (p *Pantalla) teclaEspecial(e *fyne.KeyEvent) {
	if p.conCapa() {
		return
	}
	if e.Name == fyne.KeyEscape {
		p.cancelarArrastreNota()
		if p.lote != nil {
			p.acabarLote()
			return
		}
		if p.concentrado {
			p.alternarConcentracion()
			return
		}
	}
	if e.Name == fyne.KeyEscape && p.lienzo.Seleccionada != "" {
		p.lienzo.Seleccionada = ""
		p.Repintar()
	}
}

// moverLibre coloca una nota soltada en el lienzo libre: `{x, y, col: 0, position}` de
// `empezarArrastre`, redondeado.
//
// ponytail: la web no manda `group_id` y el servicio entiende que la saca de su grupo;
// aquí se conserva, como en Alt+flechas.
func (p *Pantalla) moverLibre(n Nota, en fyne.Position) error {
	pos := posicionDe(n.Crudo)
	pos.X, pos.Y, pos.Col = int(math.Round(float64(en.X))), int(math.Round(float64(en.Y))), 0
	return p.colocar(n.ID, pos, true)
}

// PasoTeclado es cuánto mueve Alt+flecha una nota en el lienzo libre.
const PasoTeclado = 24

// moverConTeclado es el Alt+flecha de NoteCanvas.tsx: en el libre desplaza la nota 24 px; en
// la lista y en columnas la pasa por encima o por debajo de la de al lado, y en columnas,
// además, al final de la columna siguiente o de la anterior.
func (p *Pantalla) moverConTeclado(k fyne.KeyName) {
	n, ok := p.nota(p.lienzo.Seleccionada)
	if !ok || p.vista != VistaCuaderno || p.lienzo.Llenar || !p.puedeEscribir() {
		return
	}
	if p.activo.Vista == Libre {
		if punto, ok := p.lienzo.PuntoLibre(n.ID); ok {
			// Desde donde se ve, que en cascada no es lo guardado (posicionesLibres).
			n.Crudo.X, n.Crudo.Y = int(punto.X), int(punto.Y)
		}
		p.porVer = n.ID
		p.lanzar(func() error { return p.colocar(n.ID, pasoConTeclado(posicionDe(n.Crudo), k), true) })
		return
	}
	columna := -1
	if p.activo.Vista == Columnas {
		columna = columnaDe(n)
	}
	switch k {
	case fyne.KeyUp, fyne.KeyDown:
		if junto, ok := p.vecinaDe(n, k == fyne.KeyDown, columna); ok {
			p.reordenarNota(n, junto.ID, k == fyne.KeyDown, columna)
		}
	case fyne.KeyLeft, fyne.KeyRight:
		otra := columna - 1
		if k == fyne.KeyRight {
			otra = columna + 1
		}
		if columna >= 0 && otra >= 0 && otra < NumColumnas {
			p.llevarJunto(n, "", false, otra)
		}
	default:
	}
}

// vecinaDe es la que se ve justo debajo o encima de la nota entre las suyas: de su grupo,
// fijadas o no como ella, y de su columna si la hay.
func (p *Pantalla) vecinaDe(n Nota, debajo bool, columna int) (Nota, bool) {
	var anterior Nota
	pasada := false
	for _, x := range p.lienzo.Notas {
		if x.Grupo != n.Grupo || x.Fijada != n.Fijada || columna >= 0 && columnaDe(x) != columna {
			continue
		}
		switch {
		case x.ID == n.ID && !debajo:
			return anterior, anterior.ID != ""
		case x.ID == n.ID:
			pasada = true
		case pasada:
			return x, true
		}
		anterior = x
	}
	return Nota{}, false
}

// pasoConTeclado es adónde lleva Alt+flecha una nota del lienzo libre.
func pasoConTeclado(pos api.NotePosition, k fyne.KeyName) api.NotePosition {
	switch k {
	case fyne.KeyLeft:
		pos.X = max(0, pos.X-PasoTeclado)
	case fyne.KeyRight:
		pos.X += PasoTeclado
	case fyne.KeyUp:
		pos.Y = max(0, pos.Y-PasoTeclado)
	case fyne.KeyDown:
		pos.Y += PasoTeclado
	default:
	}
	return pos
}

// tecla atiende una tecla suelta fuera de todo campo: es `esAtajoDeApp` de la web.
//
// Con una nota seleccionada, primero los atajos de estado de etiqueta: un carácter que
// alguien ha asignado a «Alta» es de esa persona antes que de la app.
func (p *Pantalla) tecla(r rune) {
	if p.conCapa() {
		return
	}
	if tag, estado, ok := p.atajoDeEstado(r); ok {
		nota := p.lienzo.Seleccionada
		{
			notaFuncion := p.marcarEstado
			notaArgumento0 := nota
			notaArgumento1 := tag
			notaArgumento2 := estado
			p.iniciar(func() { notaFuncion(notaArgumento0, notaArgumento1, notaArgumento2) })
		}
		return
	}
	if r == 'n' && p.vista == VistaCuaderno && !p.bloqueado && p.hayRed() {
		p.nuevaNota()
	}
	// «?» abre la hoja de atajos (atajos_app.go). Esta ranura pisa la de la barra de la
	// suite, que es la que la abría en las demás apps.
	if r == '?' {
		p.verAtajos()
	}
}

// atajoDeEstado es la etiqueta y el estado cuyo atajo es esa tecla, si hay una nota
// seleccionada a la que aplicarlo.
func (p *Pantalla) atajoDeEstado(r rune) (tag, estado string, ok bool) {
	if p.lienzo.Seleccionada == "" || p.vista != VistaCuaderno {
		return "", "", false
	}
	for _, t := range p.etiquetas {
		for _, s := range t.States {
			if s.Shortcut != "" && s.Shortcut == string(r) {
				return t.ID, s.ID, true
			}
		}
	}
	return "", "", false
}

func (p *Pantalla) irA(v Vista) {
	if v == VistaTareas {
		// Entrar desde otra vista es empezar de cero, como montar `PanelTareas` en la web.
		if p.vista != VistaTareas {
			p.filtroTareas.texto = ""
			if c := p.filtroTareas.campo; c != nil {
				c.PonerTexto("")
			}
		}
		p.verTareas(api.TareaAbierta)
		return
	}
	p.cerrarEditor()
	if p.edicion != nil {
		return
	}
	if v == VistaBusqueda && p.vista != VistaBusqueda {
		p.busqueda.vaciar("")
	}
	if v == VistaPapelera && p.vista != VistaPapelera {
		p.papelera.vaciarFiltro()
	}
	p.vista, p.cajon = v, false
	p.Repintar()
	if v == VistaPapelera {
		p.iniciar(p.cargarPapelera)
	}
	if v == VistaFijadas {
		p.iniciar(p.cargarFijadas)
	}
	if v == VistaCompartidas {
		p.recargarCompartidas()
	}
	if v == VistaRecordatorios {
		p.recargarRecordadas()
	}
	if v == VistaBusqueda {
		{
			notaFuncion := p.buscar
			notaArgumento0 := ""
			notaArgumento1 := p.busqueda.Archivados
			p.iniciar(func() { notaFuncion(notaArgumento0, notaArgumento1) })
		}
		p.iniciar(p.cargarHashtags)
		// `autofocus` del buscador: se abre para escribir.
		if p.win != nil {
			p.win.Canvas().Focus(p.busqueda.Campo())
		}
	}
}

func (p *Pantalla) abrirNota(id string) {
	if p.edicion != nil && p.edicion.nota != id {
		p.cerrarEditor()
		if p.edicion != nil {
			return
		}
	}
	p.lienzo.Seleccionada, p.cajon = id, false
	p.Repintar()
	p.escribirSiVacia(id)
}

// escribirSiVacia abre ya escribiendo la nota vacía de un árbol, que es lo único que se
// puede hacer con ella: enseñarla en lectura dejaba una hoja en blanco sin decir dónde
// pulsar. Es el `autoEditar` de NoteCard.tsx. Solo en árbol: en lista o en columnas,
// elegir una tarjeta no la abre.
func (p *Pantalla) escribirSiVacia(id string) {
	if p.vista != VistaCuaderno || p.activo.Vista != VistaArbol {
		return
	}
	if s := p.edicion; s != nil && s.nota == id {
		return
	}
	n, ok := p.nota(id)
	if !ok || (n.Tipo != "text" && n.Tipo != "todo") || !n.Doc.Vacio() || !n.Editable(!p.hayRed(), p.bloqueado) {
		return
	}
	p.abrirEditor(n)
}

// abrirResultado salta a la nota de un resultado de búsqueda, cambiando de cuaderno si
// hace falta. Sin recargar nada: es lo que hace `navegarA` en la web.
func (p *Pantalla) abrirResultado(h api.NoteHit) {
	if h.ID != "" {
		p.dia.vista = VistaDia // en la semana o el mes la nota es una línea: hay que abrir el día
	}
	if h.NotebookID == p.activo.ID {
		// Ni eligiendo ni en el tablero se ve una nota abierta.
		p.vista, p.lote, p.fueraDelTablero = VistaCuaderno, nil, true
		p.llegarA(h.ID)
		p.abrirNota(h.ID)
		return
	}
	p.conCuaderno(h.NotebookID, func(c Cuaderno) {
		p.abrirCuaderno(c)
		if p.activo.ID != c.ID {
			return // lo que se está escribiendo no se puede soltar, y ya se ha dicho
		}
		p.lienzo.Seleccionada, p.fueraDelTablero = h.ID, h.ID != ""
		p.llegarA(h.ID)
		p.Repintar()
	})
}

// seguirEnlace es el clic en un enlace del cuerpo: a OTRA nota de esta app se navega
// dentro, sin salir (`destinoInterno` de la web); cualquier otro lo abre el sistema, que
// es el `target="_blank"` que el servicio pone a todos.
func (p *Pantalla) seguirEnlace(href string) {
	if a, ok := p.adjuntoDeEnlace(href); ok {
		p.descargarAdjunto(a) // un fichero del texto (adjuntos_cuerpo.go)
		return
	}
	if tag, ok := hashtagDe(href); ok {
		p.buscarHashtag("#" + tag)
		return
	}
	if cuaderno, nota, ancla, ok := destinoInterno(href, p.AppURL); ok {
		p.ancla = ancla
		p.abrirResultado(api.NoteHit{ID: nota, NotebookID: cuaderno})
		return
	}
	if p.AbrirLocal != nil {
		if u, err := url.Parse(href); err == nil && u.Scheme == "file" && u.Path != "" {
			p.AbrirLocal(rutaDeEnlace(u))
			return
		}
	}
	_ = api.AbrirFuera(fyne.CurrentApp(), href)
}

// buscarHashtag abre «Buscar notas» con `#palabra` escrito y buscado: es pulsar un
// hashtag pintado en una nota, y lo mismo que pulsarlo en la tira de la búsqueda.
func (p *Pantalla) buscarHashtag(q string) {
	p.cerrarEditor()
	if p.edicion != nil {
		return
	}
	if p.vista != VistaBusqueda {
		p.busqueda.vaciar(q)
	}
	p.vista, p.cajon = VistaBusqueda, false
	p.busqueda.Campo().PonerTexto(q)
	p.busqueda.Consulta = q
	p.Repintar()
	archivados := p.busqueda.Archivados
	p.iniciar(func() { p.buscar(q, archivados) })
	p.iniciar(p.cargarHashtags)
}

// destinoInterno reconoce un enlace a una nota de Notepads: mismo origen que la app y
// `?notebook=…&note=…`, con el título al que ir en `h=` si lo trae.
func destinoInterno(href string, appURL func(string) string) (cuaderno, nota, ancla string, ok bool) {
	if appURL == nil {
		return "", "", "", false
	}
	u, err1 := url.Parse(href)
	base, err2 := url.Parse(appURL("/"))
	if err1 != nil || err2 != nil || u.Scheme != base.Scheme || u.Host != base.Host {
		return "", "", "", false
	}
	q := u.Query()
	cuaderno, nota = q.Get("notebook"), q.Get("note")
	return cuaderno, nota, q.Get("h"), cuaderno != "" && nota != ""
}

// vaciarPapelera es «Vaciar la papelera», con su confirmación.
func (p *Pantalla) vaciarPapelera() {
	t := p.tr.T
	notas := p.papelera.Notas
	p.confirmar(t("trash.emptyAll", nil), t("trash.emptyAllConfirm", i18n.Vars{"count": len(notas)}),
		t("trash.emptyAll", nil), func() {
			{
				notaFuncion := p.vaciarYa
				notaArgumento0 := notas
				p.iniciar(func() { notaFuncion(notaArgumento0) })
			}
		})
}

// vaciarYa borra cada nota por su lado y quita de la papelera SOLO las que se han borrado: es el
// `Promise.allSettled` de la web. Una que no se pudo borrar sigue ahí para reintentarla,
// y el aviso dice cuántas. Van unas pocas a la vez, que cien peticiones de golpe ahogan la
// conexión de un teléfono; y si se enseñaban todas las que caben, se piden las demás.
func (p *Pantalla) vaciarYa(notas []Nota) {
	if p.svc == nil {
		return
	}
	var (
		mu       sync.Mutex
		wg       sync.WaitGroup
		borradas = map[string]bool{}
		turnos   = make(chan struct{}, 6)
	)
	for _, n := range notas {
		turnos <- struct{}{}
		wg.Go(func() {
			defer func() { <-turnos }()
			ctx, cancelar := p.ctx()
			defer cancelar()
			// La que ya no está (la borró otro, o caducó) también se ha ido.
			if err := p.svc.PurgeNote(ctx, n.ID); err == nil || api.EsNoEncontrado(err) {
				mu.Lock()
				borradas[n.ID] = true
				mu.Unlock()
			}
		})
	}
	wg.Wait()
	fallidas := len(notas) - len(borradas)
	if len(notas) >= limitePapelera {
		defer p.cargarPapelera()
	}
	p.enHilo(func() {
		p.papelera.Notas = slices.DeleteFunc(slices.Clone(p.papelera.Notas), func(n Nota) bool { return borradas[n.ID] })
		if len(p.papelera.Notas) == 0 {
			p.papelera.Fase = Vacia
		}
		t := p.tr.T
		if fallidas == 0 {
			p.avisos.Notificar(ui.NuevoAviso(ui.AvisoExito, t("trash.emptied", i18n.Vars{"count": len(notas)}), ""))
		} else {
			p.avisos.Notificar(ui.NuevoAviso(ui.AvisoPeligro, t("trash.emptyFailed", i18n.Vars{"count": fallidas}), ""))
		}
		p.Repintar()
	})
}

// abrirMenu saca un menú superpuesto colgando de su disparador. La colocación —que no
// se salga de la ventana, que se vuelque arriba si no cabe abajo— la hace `ui.Menu`.
func (p *Pantalla) abrirMenu(disparador fyne.CanvasObject, m *ui.Menu) {
	if p.win == nil || m == nil || disparador == nil {
		return
	}
	p.menu = m
	m.Mostrar(disparador)
}

// avisar apila un aviso desde cualquier rutina.
func (p *Pantalla) avisar(tono ui.TonoAviso, titulo, descripcion string) {
	p.enHilo(func() { p.avisos.Notificar(ui.NuevoAviso(tono, titulo, descripcion)) })
}
