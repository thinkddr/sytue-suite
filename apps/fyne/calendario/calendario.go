// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package calendario es la interfaz de Sytue Calendar en Fyne.
//
// paridad-web: apps/frontend/apps/calendar/src/pages/index.astro
// paridad-web: apps/frontend/apps/calendar/src/pages/events/new.astro
//
// Las dos rutas van juntas a propósito y no es un atajo: están MEDIDAS y devuelven la
// misma pantalla. El volcado de producción da 285 elementos y los mismos 19 estilos de
// texto en `/calendar` y en `/calendar/events/new`, píxel por píxel. `events/new` es un
// enlace profundo que abre el modal de creación sobre el mes, no una pantalla aparte, y
// aquí es lo mismo: `Pantalla.AbrirNuevoEvento`.
//
// Es UN producto, así que las dos entradas pueden vivir en el mismo fichero nativo: lo
// que `docs/CONVENTIONS.md` §13.7 prohíbe es que un fichero porte pantallas de DOS
// productos, y Sytue Calendar es uno.
//
// # De dónde salen los números
//
// De `test/e2e/medidas-web.mjs calendar` contra producción (corporate.sytue.eu,
// 1280×800, rem 14), y de las clases de `apps/frontend/apps/calendar/src/**`. Cada
// medida lleva «medido» u «hoja» en el comentario donde se declara.
//
//	cabecera de vista   46,5 (`max(min-h-12, 28 + 2×py-2.5 + borde)`)   medido
//	menú lateral        260, con 231 útiles                             medido
//	contenido           1020 de ancho                                   medido
//	fila de días        28 + filete                                     medido
//	semana              111,41 · seis                                   medido
//	celda               145,703 / 145,719                               medido
package calendario

import (
	"image/color"
	"time"
	"unicode"
	"unicode/utf8"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/peticion"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/sistema"
)

// Estado es el estado de carga de la pantalla, con los seis del encargo.
type Estado = ui.Estado

// Pantalla es Sytue Calendar entero: menú, cabecera de vista y la vista activa.
//
// No habla con la red: recibe los datos ya cargados y avisa por callbacks. Así la
// pantalla se puede pintar en un test sin servidor y sin CGO, que es lo que hace el
// guardián.
type Pantalla struct {
	// T traduce con el catálogo de esta app.
	T *i18n.Translator
	// Cursor es el día que manda la vista.
	Cursor time.Time
	// Zona es la de visualización; nil, la del sistema.
	Zona *time.Location
	// Vista es cuál de las cinco se enseña.
	Vista Vista
	// Estado son los seis del encargo. `ui.EstadoExito` pinta los datos.
	Estado Estado
	// Fallo es la clave del mensaje de error («no se pudieron cargar los calendarios» o
	// «los eventos»), el `error` de la web. Vacía: el de los eventos.
	Fallo string
	// CargandoCalendarios pone el esqueleto en «Mis calendarios». Va aparte de Estado
	// porque en la web el menú solo mira `loadingCals`: mientras llegan los EVENTOS de
	// otro mes, la lista de calendarios sigue en su sitio.
	CargandoCalendarios bool
	// Recargando es el refresco con datos previos: la rejilla se queda, atenuada al
	// 60 % y sin atender al puntero, en vez de volver al esqueleto en cada navegación.
	Recargando bool
	// Calendarios son los propios; Compartidos, los de «Compartidos conmigo».
	Calendarios []api.Calendar
	Compartidos []api.Calendar
	// Visibles son los IDs cuyos eventos se pintan. nil: todos.
	Visibles map[string]bool
	// Eventos son las ocurrencias del rango visible, ya expandidas.
	Eventos []Ocurrencia
	// Invitaciones es el contador de la cabecera. 0: sin insignia.
	Invitaciones int
	// Conjuntos son las selecciones de calendarios guardadas; ConConjuntos, que hay dónde
	// guardarlas y la sección se ofrece (conjuntos.go).
	Conjuntos    []Conjunto
	ConConjuntos bool
	// hueco es el rato pulsado con la creación rápida abierta, que se ve pintado en la
	// rejilla; nil, ninguna (creacionrapida.go).
	hueco *Hueco
	ancla *anclaHueco
	// puntosMini son los colores de los eventos de cada día del mini-mes, por `claveDia`.
	puntosMini map[int][]color.NRGBA
	// Recordatorios son los vencidos sin descartar: el contador de la campana.
	Recordatorios []api.Reminder
	// SinConexion apaga las escrituras, como hace `useConnectivity` en la web.
	SinConexion bool
	// PuedeGestionarRecursos es `user.roles` con admin u owner: solo entonces sale el
	// botón de salas y recursos.
	PuedeGestionarRecursos bool
	// SinPersonas oculta lo que es de otras personas: «Invitaciones», «Compartidos
	// conmigo», compartir un calendario, invitar desde el formulario y las salas y
	// recursos. Es la edición sin cuenta (Sytue Office), que no tiene a quién. Falso:
	// todo como siempre.
	SinPersonas bool
	// Invitar, si no es nil y SinPersonas está puesto, vuelve a poner los invitados en el
	// formulario de los eventos de un calendario de una cuenta (Sytue Office:
	// invitarlocal.go), con el autocompletado de la libreta y la ocupación de los
	// invitados en «buscar un hueco». nil: como siempre.
	Invitar *Invitar
	// PistaEnlace, si no está vacía, cambia la sala de Sytue Rooms del formulario por un
	// campo libre para el enlace de la reunión (Meet, Teams, Zoom…), con esta pista
	// debajo. Vacía: la sala de Rooms, como siempre.
	PistaEnlace string
	// Reunion, si no es nil y hay PistaEnlace, pone bajo ese campo el botón que crea la
	// reunión con el proveedor del calendario elegido (Sytue Office, reunionlocal.go):
	// Meet en Google, Teams en Microsoft o la cuenta de mensajería que la cree. nil, el
	// campo libre como siempre.
	Reunion *Reunion
	// Cuentas agrupa los calendarios sincronizados con cuentas externas (Sytue Office,
	// A-12): cada cuenta sale en su sección, debajo de «Mis calendarios», con su nombre
	// y «Sincronizar ahora»; los de solo lectura llevan su insignia. nil, como siempre.
	Cuentas []GrupoCuenta
	// Importar es «Trae tus calendarios» (`ui.ImportarDatos`), en el pie del menú; nil,
	// el pie se queda vacío.
	Importar *ui.ImportarDatos
	// AlServiciosVinculados abre las cuentas y calendarios vivos de otros proveedores.
	AlServiciosVinculados func()

	// alCrearEnCuenta abre el formulario de un calendario nuevo en la cuenta de un
	// GrupoCuenta con CrearCalendario; lo pone la App.
	alCrearEnCuenta func(GrupoCuenta)

	// peticiones son las franjas de «Pedir acceso de edición» de los compartidos de
	// lector, por calendario; delAviso, el calendario propio del aviso de una petición,
	// y peticionesDueno, su franja (peticiones.go).
	peticiones      map[string]*peticion.Estado
	delAviso        string
	peticionesDueno peticion.Estado

	// consultaAgenda es lo escrito en el buscador de la agenda y filtroAgenda el filtro
	// rápido activo (""/"all", "video", "guests"). Viven aquí para sobrevivir al repintado.
	consultaAgenda string
	filtroAgenda   string
	// pasoIman es el imantado del arrastre (15 o 30; 0 es 15).
	pasoIman int
	// scrollHorario es el desplazamiento de la rejilla horaria: se fija al MONTAR la
	// vista y se conserva al navegar de semana, como en la web.
	scrollHorario float32
	scrollPuesto  bool
	// horasDesplaz es el desplazable del día del teléfono del último pintado, y
	// diaEncuadrado el último día que se colocó: cada uno se encuadra una vez (encuadrarDia).
	horasDesplaz  *container.Scroll
	diaEncuadrado time.Time
	// conmutadorDia es el botón del título del día del teléfono, para devolverle el foco.
	conmutadorDia *ui.BotonIcono
	// pendiente es el bloque soltado que se está guardando; lo quita la App.
	pendiente *Fantasma
	// gestoHoras es el deslizar de las horas del día del teléfono en pantalla (enGesto).
	gestoHoras *deslizador
	// cuerpoHorario es el de la vista en pantalla, para mover la línea de la hora.
	cuerpoHorario *cuerpoHorario
	// cajonAbierto es el menú sacado como cajón en ventana estrecha.
	cajonAbierto bool
	// controlesAjustes son los de la página de ajustes montada, para las pruebas.
	controlesAjustes *controlesAjustes

	// Ventana es el ancho de la ventana, que decide el mes del teléfono (< `ui.CorteSM`).
	// Lo pone el armazón al medirse (`AlMedir`); 0 es «aún no se sabe» y no es compacto.
	Ventana float32
	// Ahora es el reloj de la pantalla: qué día es hoy. nil, `time.Now`.
	Ahora func() time.Time
	// altoHoja es el alto de la hoja del mes del teléfono en el último pintado (o en el
	// fotograma en curso, arrastrando o animando); hayAltoHoja, si ya hubo uno. La hoja
	// nueva se anima DESDE él: cambiar de vista con el asa, el teclado o el selector del
	// cajón reconstruye la pantalla, y así no salta. animHoja es esa animación.
	altoHoja    float32
	hayAltoHoja bool
	animHoja    *fyne.Animation
	// diaElegido y asaMes son el día elegido y el asa del último pintado del mes del
	// teléfono: adonde vuelve el foco tras repintar si estaba en un día o en el asa.
	diaElegido *diaCompacto
	asaMes     *asaMes
	// grupoCajon es el selector de vista del cajón del teléfono en el último pintado: las
	// flechas cambian la vista sin cerrar el cajón y el repintado devuelve aquí el foco.
	grupoCajon *ui.Segmentado
	// recEnCajon es la rama de recordatorios desplegada en el cajón del teléfono, y
	// recCargando/recFallo el estado del sondeo, que la App copia aquí al pintar.
	recEnCajon            bool
	recCargando, recFallo bool
	saltarRec, descartRec func(api.Reminder)
	// posponerRec pospone un recordatorio esos minutos y alternarRec abre o cierra sus
	// opciones de «Posponer»; recPosponiendo es el que las tiene abiertas («» ninguno).
	posponerRec func(api.Reminder, int)
	alternarRec func(api.Reminder)
	// unirseRec es entrar en la reunión del recordatorio; nil si no tiene.
	unirseRec      func(api.Reminder) func()
	recPosponiendo string

	// Los avisos hacia fuera. Todos pueden ser nil.
	AlIrHoy   func()
	AlNavegar func(delta int)
	// AlDesplazarMes son las flechas del mini-mes, que cambian de MES sea cual sea la
	// vista: `onShift` de la web es `addMonths`, no `navigate`.
	AlDesplazarMes func(delta int)
	AlCambiarVista func(Vista)
	AlElegirDia    func(time.Time)
	// AlAbrirDia abre ese día en la vista de día: la cabecera de cada columna de la
	// semana y el número del día en el mes (`onOpenDay` de la web).
	AlAbrirDia        func(time.Time)
	AlBuscar          func()
	AlVerInvitaciones func()
	// AlVerRecordatorios despliega el panel de la campana, que es lo que recibe.
	AlVerRecordatorios func(campana fyne.CanvasObject)
	AlCrearEvento      func(dia time.Time)
	// AlCrearRango crea con el rango pintado en la rejilla horaria.
	AlCrearRango func(inicio, fin time.Time)
	// AlMoverEvento guarda lo movido o estirado en la rejilla horaria.
	AlMoverEvento func(o Ocurrencia, inicio, fin time.Time)
	// AlAbrirEvento abre la vista rápida junto a `ancla`, el objeto pulsado.
	AlAbrirEvento func(o Ocurrencia, ancla fyne.CanvasObject)
	// AlAbrirEnlace abre una URL externa (p. ej. el botón «Unirse» en un toque desde la
	// agenda o la lista del día en móvil). nil: no se muestra el acceso directo.
	AlAbrirEnlace        func(url string)
	AlConmutarCalendario func(id string)
	AlCrearCalendario    func()
	// AlMenuCalendario despliega el menú «⋮» de un calendario propio.
	AlMenuCalendario    func(c api.Calendar, disparador fyne.CanvasObject)
	AlSuscribirse       func()
	AlGestionarRecursos func()
	AlReintentar        func()
	// AlConmutarCajon abre o cierra el menú en ventana estrecha.
	AlConmutarCajon func()

	// Ajustes son los de la persona (ajustes.go); EnAjustes, que su página ocupa el
	// sitio de la vista. AlCambiarAjustes guarda unos nuevos; AlAbrirAjustes y
	// AlCerrarAjustes entran y salen de la página.
	Ajustes          Ajustes
	EnAjustes        bool
	AlCambiarAjustes func(Ajustes)
	AlAbrirAjustes   func()
	AlCerrarAjustes  func()
	// AlCompartirDisponibilidad abre «Compartir mi disponibilidad»; nil, la fila no sale.
	AlCompartirDisponibilidad func()
	// AlPonerConjunto enciende esos calendarios y apaga los demás; AlGuardarConjunto pide
	// el nombre para guardar los que hay a la vista; AlQuitarConjunto lo borra.
	AlPonerConjunto   func(ids []string)
	AlGuardarConjunto func()
	AlQuitarConjunto  func(nombre string)
	// AlImportarICS pide el fichero a importar y AlImprimir guarda el periodo en PDF; nil,
	// la fila no sale.
	AlImportarICS func()
	AlImprimir    func()
	// AlRehacer pide reconstruir la pantalla FUERA del Layout: la ventana cruzó el corte
	// del mes del teléfono.
	AlRehacer func()

	// latidos son los esqueletos de carga del último pintado (ver `conLatido`).
	latidos []latido

	// mes, mesDesplazador y mesObjeto son el mes de escritorio montado, el mismo en cada
	// repintado (ver vistaMes). mesEnPantalla y mesUsado distinguen un cambio de mes con
	// el mes ya visible de entrar desde otra vista o del primer pintado.
	mes            *Mes
	mesDesplazador *container.Scroll
	mesObjeto      fyne.CanvasObject
	mesEnPantalla  bool
	mesUsado       bool
	// transCompacta, transDia, transHorario, transAgenda y transMini animan el cambio de
	// periodo en cada vista según su unidad (mes, semana o día): viven en Pantalla para
	// seguir sin saltos si llegan eventos o puntos a mitad de la animación y reconstruyen
	// el widget.
	transCompacta     transicionMes
	mesCompactoActivo *mesCompacto
	mesCompactoCursor time.Time
	mesCompactoModo   PosicionAsa
	mesCompactoEnUso  bool

	transDia       transicionMes
	marcoDiaActivo *marcoTransicion
	diaListaCursor time.Time
	diaListaEnUso  bool
	diaListaUsada  bool

	transHorario    transicionMes
	cabHorarioAct   *cabeceraHoraria
	cuerpoHorarioAc *cuerpoHorario
	horarioVista    Vista
	horarioMovil    bool
	horarioCursor   time.Time
	horarioEnUso    bool
	horarioUsado    bool

	transAgenda       transicionMes
	marcoAgendaActivo *marcoTransicion
	agendaCursor      time.Time
	agendaEnUso       bool

	transMini     transicionMes
	miniMesActivo *MiniMes
	miniMesCursor time.Time
	habiaMiniMes  bool
	// menuHecho y cabeceraHecha son el menú y la cabecera del último repintado, con la
	// clave con que se hicieron (menuConservado, cabeceraConservada); grupoMenu es el
	// selector de vista de ese menú.
	menuHecho     *ui.Lateral
	menuClave     claveMenu
	grupoMenu     *ui.Segmentado
	cabeceraHecha *CabeceraVista
	cabeceraClave claveCabecera
	// buscadorAgenda es el campo de la agenda, el mismo en cada pintado, con el idioma
	// de su marca de agua; listaAgendaViva, la lista que filtra (vistaAgenda).
	buscadorAgenda   *ui.Entrada
	buscadorAgendaEn i18n.Locale
	listaAgendaViva  *fyne.Container
	// compactaHecha es la vista del mes del teléfono del último pintado, con la clave con
	// que se hizo, el día elegido, el asa y el botón del título (los del foco);
	// agendaHecha, la agenda. Un pintado con la misma clave las devuelve tal cual
	// (vistaMesCompacta, vistaAgenda).
	compactaHecha fyne.CanvasObject
	compactaClave claveCompacta
	compactaDia   *diaCompacto
	compactaAsa   *asaMes
	compactaBoton *ui.BotonIcono
	agendaHecha   fyne.CanvasObject
	agendaClave   claveCompacta
	// compactaUsada y agendaUsada dicen si el pintado en curso las enseña (contenido).
	compactaUsada, agendaUsada bool
	// compactaDesplaz y agendaDesplaz son sus desplazables, para que ponerse al día sola no
	// los devuelva arriba (repintarEnSuSitio).
	compactaDesplaz, agendaDesplaz *container.Scroll
}

// latido es un esqueleto de carga que late hasta que alguien lo para.
type latido interface{ Parar() }

// conLatido apunta un esqueleto de carga del pintado en curso. Un esqueleto solo deja de
// latir al destruirse su renderer, y Fyne destruye los de un árbol sustituido un minuto
// después: los del arranque seguían latiendo —a 60 fps— con los datos ya en pantalla.
func conLatido[T latido](p *Pantalla, e T) T {
	p.latidos = append(p.latidos, e)
	return e
}

// pararLatidos para los esqueletos de un pintado que ya no está en pantalla.
func pararLatidos(viejos []latido) {
	for _, e := range viejos {
		e.Parar()
	}
}

// t es azúcar para no repetir el nil-check del traductor en cada rótulo.
func (p *Pantalla) t(clave string, vars i18n.Vars) string {
	if p.T == nil {
		return clave
	}
	return p.T.T(clave, vars)
}

func (p *Pantalla) locale() i18n.Locale {
	if p.T == nil {
		return i18n.Default
	}
	return p.T.Locale()
}

// nombreZona es el nombre IANA de la zona de visualización (`browserZone()`).
func (p *Pantalla) nombreZona() string { return sistema.ZonaIANA(p.zona()) }

func (p *Pantalla) zona() *time.Location {
	if p.Zona == nil {
		return time.Local
	}
	return p.Zona
}

// visible dice si los eventos de ese calendario se pintan. Sin mapa, todos.
func (p *Pantalla) visible(id string) bool {
	if p.Visibles == nil {
		return true
	}
	return p.Visibles[id]
}

// Construir arma el árbol de la pantalla entera, listo para `SetContent`.
func (p *Pantalla) Construir() fyne.CanvasObject {
	return p.ConstruirEn(ui.NuevoArmazon(nil))
}

// ConstruirEn es Construir sobre un armazón que ya está en la ventana: la App repinta
// así, con el armazón de siempre, en vez de colgar uno nuevo con cada cambio.
func (p *Pantalla) ConstruirEn(a *ui.Armazon) *ui.Armazon {
	ajustarFechas(p.ajustes())
	a.Contenido = p.contenido()
	a.AlMedir = p.medirVentana
	a.Menu = p.menuConservado()
	a.BarraMovil = p.nuevaBarraMovil()
	a.CajonAbierto = p.cajonAbierto
	a.AlCajon = func(abierto bool) {
		if p.cajonAbierto != abierto && p.AlConmutarCajon != nil {
			p.AlConmutarCajon()
		} else {
			p.cajonAbierto = abierto
		}
	}
	return a
}

// Titulo es el `titleFor(mode, cursor, locale)` de la web: el mes con su año, la
// semana como RANGO (`formatRange`, que une los extremos a la manera de cada lengua),
// el día entero con su año y, en la agenda, la fecha sin más: ahí la web no capitaliza.
func (p *Pantalla) Titulo() string {
	l := p.locale()
	switch p.Vista {
	case VistaDia:
		return capitalizar(i18n.FormatFullDate(l, p.Cursor))
	case VistaAgenda:
		return i18n.FormatDayMonthLong(l, p.Cursor)
	case VistaSemana:
		desde, _ := Rango(VistaSemana, p.Cursor, p.zona())
		return capitalizar(i18n.FormatDateRange(l, desde, desde.AddDate(0, 0, 6)))
	case VistaDias:
		desde, hasta := p.rango()
		return capitalizar(i18n.FormatDateRange(l, desde, hasta.AddDate(0, 0, -1)))
	case VistaMes:
	}
	return capitalizar(i18n.FormatMonthYear(l, p.Cursor))
}

// capitalizar es el `capitalize()` de dates.ts: `Intl` devuelve «septiembre de 2026»
// en minúscula —en español el mes no es nombre propio— y la web lo pone en mayúscula
// para el título de la vista. Se vio en la captura: el título salía en minúscula donde
// producción pone «Septiembre de 2026».
//
// Va sobre RUNAS y no sobre bytes: en griego «Σεπτεμβρίου» y en checo «září» la primera
// letra no cabe en un byte, y `s[0]` la partiría por la mitad.
func capitalizar(s string) string {
	for i, r := range s {
		return string(unicode.ToUpper(r)) + s[i+utf8.RuneLen(r):]
	}
	return s
}

// cabecera arma la barra de control con sus dos grupos. En el teléfono (solo la vista
// de varios días llega aquí) los controles de vista, buscar, recordatorios e invitaciones
// viven en el cajón y «Hoy» en la barra superior, así que aquí quedan solo `[‹ | ›]` y el
// rango de fechas.
func (p *Pantalla) cabecera() *CabeceraVista {
	if p.enMovil() {
		nav := nuevaPildoraFlechas(
			p.t("nav.prev", nil), func() { p.navegar(-1) },
			p.t("nav.next", nil), func() { p.navegar(1) },
		)
		nav.antes.pista = p.conTecla(nav.antes.rotulo, "P")
		nav.despues.pista = p.conTecla(nav.despues.rotulo, "N")
		return NuevaCabeceraVista(p.Titulo(), []fyne.CanvasObject{nav}, nil)
	}
	nav := nuevaPildoraNavegacion(
		p.t("header.today", nil), p.AlIrHoy,
		p.t("nav.prev", nil), func() { p.navegar(-1) },
		p.t("nav.next", nil), func() { p.navegar(1) },
	)
	// Cada uno dice su tecla, como el `title` de la web.
	nav.hoy.pista = p.conTecla(nav.hoy.rotulo, "T")
	nav.antes.pista = p.conTecla(nav.antes.rotulo, "P")
	nav.despues.pista = p.conTecla(nav.despues.rotulo, "N")
	izquierda := []fyne.CanvasObject{nav}

	buscar := BotonIconoCabecera(iconos.Buscar, p.t("search.events", nil), p.AlBuscar)
	buscar.TamIcono = 18 // `<Icon name="search" size={18} />`
	conTecla := ui.NuevaPista(p.conTecla(buscar.Rotulo, "/"), buscar)
	conTecla.Abajo = true

	// «Invitaciones» lleva `users` y NO `bell`: la campana ya es el centro de
	// recordatorios, que va justo a su izquierda, y dos campanas seguidas con
	// significados distintos no distinguen nada. Es el comentario de la web.
	invitaciones := nuevoBotonInvitaciones(p.t("header.invitations", nil), p.Invitaciones,
		p.t("header.pending", i18n.Vars{"count": p.Invitaciones}), p.AlVerInvitaciones)

	derecha := []fyne.CanvasObject{conTecla, p.nuevaCampana(), invitaciones}
	if p.SinPersonas {
		derecha = derecha[:2]
	}
	derecha = append(derecha, NuevoGrupoVista(p.t("view.label", nil), p.rotulosVista(), p.Vista, p.cambiarVista))
	return NuevaCabeceraVista(p.Titulo(), izquierda, derecha)
}

// rotulosVista son los del conmutador; el de varios días dice cuántos.
func (p *Pantalla) rotulosVista() [5]string {
	return [5]string{
		p.t("view.month", nil), p.t("view.week", nil),
		p.t("findTime.windowDays", i18n.Vars{"count": diasDeVista()}),
		p.t("view.day", nil), p.t("view.agenda", nil),
	}
}

// navegar es «anterior/siguiente» (los botones de la cabecera y las teclas `p`/`n`). En
// el mes del teléfono es el mismo paso que deslizar porque la vista ES la posición del
// asa: un mes en el mes, una semana en la semana (el mes plegado), que es lo que se ve
// (`navigate` en CalendarApp.tsx).
func (p *Pantalla) navegar(d int) {
	if p.AlNavegar != nil {
		p.AlNavegar(d)
	}
}

func (p *Pantalla) cambiarVista(v Vista) {
	if p.AlCambiarVista != nil {
		p.AlCambiarVista(v)
	}
}

// contar escribe un entero pequeño sin traer `strconv` a la cabecera.
func contar(n int) string {
	if n <= 0 {
		return ""
	}
	d := make([]byte, 0, 4)
	for n > 0 {
		d = append([]byte{byte('0' + n%10)}, d...)
		n /= 10
	}
	return string(d)
}

// contenido es la cabecera y, debajo, la vista o el estado que toque. En el mes del
// teléfono no hay cabecera de vista: lo suyo va en la barra móvil y en el cajón.
func (p *Pantalla) contenido() fyne.CanvasObject {
	// Lo que no se enseña en este pintado no se conserva: guardarlo era recorrerlo en
	// cada repintado para no soltarlo (soltarArboles), sin volver a enseñarlo hasta
	// cruzar el corte del teléfono o cambiar de vista, que lo rehacen de todos modos.
	p.compactaUsada, p.agendaUsada, p.mesUsado, p.horarioUsado, p.diaListaUsada = false, false, false, false, false
	defer func() {
		if !p.compactaUsada {
			p.compactaHecha, p.compactaDesplaz = nil, nil
			p.mesCompactoEnUso, p.mesCompactoActivo = false, nil
			p.transCompacta.parar()
		}
		if !p.diaListaUsada {
			p.diaListaEnUso, p.marcoDiaActivo = false, nil
			p.transDia.parar()
		}
		if !p.horarioUsado {
			p.horarioEnUso, p.cabHorarioAct, p.cuerpoHorarioAc = false, nil, nil
			p.transHorario.parar()
		}
		if !p.agendaUsada {
			p.agendaHecha, p.agendaDesplaz = nil, nil
			p.agendaEnUso, p.marcoAgendaActivo = false, nil
			p.transAgenda.parar()
		}
		if !p.mesUsado {
			p.mesEnPantalla = false
			if p.mes != nil {
				p.mes.pararTransicion()
			}
		}
	}()
	if p.EnAjustes {
		return p.paginaAjustes()
	}
	if p.compacta() {
		return p.conFranjas(p.vistaMesCompacta())
	}
	cuerpo := p.conFranjas(p.cuerpo())
	cab := p.cabeceraConservada()
	return container.New(&bajoCabecera{c: cab}, cab, cuerpo)
}

// claveCabecera es lo que decide la cabecera de la vista: el título, los dos contadores
// y la vista elegida, con el idioma y el tema. Lo demás son avisos fijos de la App.
type claveCabecera struct {
	v                   tema.Variante
	locale              i18n.Locale
	titulo              string
	vista               Vista
	invitaciones, nRecs int
	dias                int
	enMovil             bool
}

// cabeceraConservada es la cabecera del último repintado mientras su clave no cambie,
// como el menú (menuConservado): una campana que suena o una invitación que llega la
// rehacen; un evento que llega, no.
func (p *Pantalla) cabeceraConservada() *CabeceraVista {
	k := claveCabecera{
		v: tema.De(fyne.CurrentApp().Settings().ThemeVariant()), locale: p.locale(), titulo: p.Titulo(),
		vista: p.Vista, invitaciones: p.Invitaciones, nRecs: len(p.Recordatorios),
		dias: diasDeVista(), enMovil: p.enMovil(),
	}
	if p.cabeceraHecha == nil || k != p.cabeceraClave {
		p.cabeceraHecha, p.cabeceraClave = p.cabecera(), k
	}
	return p.cabeceraHecha
}

// cuerpo es la vista activa, o el panel del estado cuando no hay datos que enseñar.
func (p *Pantalla) cuerpo() fyne.CanvasObject {
	if p.Estado != ui.EstadoExito {
		// El esqueleto solo se arma cargando: con datos eran 42 círculos, su latido y
		// sus aros en cada repintado, para tirarlos sin pintarlos.
		var esqueleto fyne.CanvasObject
		if p.Estado == ui.EstadoCargando {
			esqueleto = p.esqueletoVista()
		}
		if panel := ui.PanelEstado(p.Estado, p.textosDeEstado(), esqueleto); panel != nil {
			return panel
		}
	}
	vista := p.vista()
	if p.Recargando {
		return container.NewStack(vista, nuevaCortina())
	}
	return vista
}

// vista es la vista activa con sus datos.
func (p *Pantalla) vista() fyne.CanvasObject {
	p.olvidarDia()
	if p.Vista != VistaSemana && p.Vista != VistaDias && p.Vista != VistaDia {
		// Volver a semana o día vuelve a encuadrar la jornada, como un montaje nuevo.
		p.scrollPuesto, p.cuerpoHorario = false, nil
	}
	switch p.Vista {
	case VistaAgenda:
		return p.vistaAgenda()
	case VistaSemana, VistaDias, VistaDia:
		return p.vistaHoraria()
	case VistaMes:
	}
	return p.vistaMes()
}

// vistaMes es el mes de escritorio. El mes, su desplazador y el tema que le quita la
// sombra son los MISMOS en cada repintado: rehacerlos eran 42 celdas con sus píldoras y
// recorrer el árbol entero con el tema, aunque no cambiara nada (la campana, una
// invitación, el menú). El mes se rehace solo si cambia lo que lo decide (`claveMes`), y
// el desplazador vuelve arriba al cambiar de mes, como uno nuevo.
func (p *Pantalla) vistaMes() fyne.CanvasObject {
	p.mesUsado = true
	m := p.mes
	dir := 0
	if m == nil {
		m = NuevoMes(p.locale(), p.Cursor)
	} else {
		if p.mesEnPantalla {
			dir = direccionMes(m.Cursor, p.Cursor, p.zona())
		}
		if m.Cursor.Year() != p.Cursor.Year() || m.Cursor.Month() != p.Cursor.Month() {
			p.mesDesplazador.Offset = fyne.Position{}
		}
	}
	p.mesEnPantalla = true
	m.Locale, m.Cursor = p.locale(), p.Cursor
	m.Zona = p.zona()
	m.Eventos = p.Eventos
	m.SinTitulo = p.t("event.untitled", nil)
	m.MasRotulo = func(n int) string { return p.t("grid.more", i18n.Vars{"count": n}) }
	m.RotuloCrear = func(d time.Time) string {
		return p.t("nav.createEventOn", i18n.Vars{"date": i18n.FormatDayMonthLong(p.locale(), d)})
	}
	m.DesdeAntes = p.t("cal.fromEarlier", nil)
	m.Rechazado = p.t("guests.status.declined", nil)
	m.NumeroSemana = nil
	if p.ajustes().NumeroSemana {
		m.NumeroSemana = func(n int) string { return p.t("grid.weekNumber", i18n.Vars{"week": n}) }
	}
	m.AlCrear, m.AlAnclar = p.AlCrearEvento, p.anclarEn
	m.AlAbrirDia, m.RotuloAbrirDia = p.AlAbrirDia, p.rotuloAbrirDia
	m.AlAbrir = p.AlAbrirEvento
	m.AlMas = func(d time.Time, ancla fyne.CanvasObject) { p.mostrarDiaMes(d, ancla) }
	// Arrastrar a otro día guarda por el mismo camino que la rejilla horaria.
	m.AlMover = p.AlMoverEvento
	if p.mes == nil {
		// El mes conserva seis semanas legibles en horizontal: si no cabe su mínimo,
		// se recorre entero en vez de apretar los números y eventos unos sobre otros.
		desplazar, vista := desplazable(m)
		// Tumbado o en un plegable el mes se desplaza, y su papel no puede seguir hasta el
		// pie desde dentro: va uno detrás.
		p.mes, p.mesDesplazador, p.mesObjeto = m, desplazar, container.NewStack(ui.NuevoFondoAlPie("surface"), vista)
	} else {
		// Rehace el mes si hace falta y recoloca el desplazador si cambia su mínimo.
		p.mesDesplazador.Refresh()
		if dir != 0 {
			m.iniciarTransicion(dir)
		}
	}
	return p.mesObjeto
}

// textosDeEstado es la copia de cada uno de los seis, con las claves del catálogo de
// la app. No se inventa ninguna: son las que la web ya tiene.
func (p *Pantalla) textosDeEstado() ui.TextosEstado {
	switch p.Estado {
	case ui.EstadoError:
		// `illustration={<Illustration name="errorRetry" />}`.
		return ui.TextosEstado{
			Titulo:       p.t("load.error", nil),
			Descripcion:  p.t(p.claveFallo(), nil),
			RotuloAccion: p.t("common.retry", nil),
			Accion:       p.AlReintentar,
			Ilustracion:  iconos.Pintar(iconos.ErrorReintentar, tema.De(fyne.CurrentApp().Settings().ThemeVariant())).Objeto(),
		}
	case ui.EstadoSinConexion:
		// Sin red Calendar pasa a consulta: el reintento existe pero no se puede
		// pulsar, que es lo que hace `disabled={offline}` en la web.
		return ui.TextosEstado{
			Titulo:       p.t("load.error", nil),
			Descripcion:  p.t("cal.error.loadEvents", nil),
			RotuloAccion: p.t("common.retry", nil),
		}
	case ui.EstadoSinPermiso:
		// Un 403 no se arregla reintentando, así que no lleva botón.
		return ui.TextosEstado{
			Titulo:      p.t("load.error", nil),
			Descripcion: p.t(p.claveFallo(), nil),
		}
	case ui.EstadoVacia:
		// Sin descripción: `agenda.empty` dice lo MISMO que el título («No hay eventos
		// próximos»), y salía la frase dos veces, una encima de otra. Con la
		// ilustración del vacío de Calendar, como la agenda.
		return ui.TextosEstado{
			Titulo:       p.t("cal.noUpcoming", nil),
			RotuloAccion: p.t("nav.createEvent", nil),
			Accion:       p.crearHoy,
			Ilustracion: iconos.Pintar(iconos.VacioCalendario, tema.De(fyne.CurrentApp().Settings().ThemeVariant())).
				A(ui.LadoSpotVacio).Objeto(),
		}
	case ui.EstadoExito, ui.EstadoCargando:
	}
	return ui.TextosEstado{}
}

// claveFallo es la clave del mensaje de error: la que dejó la carga que falló o, sin
// ella, la de los eventos.
func (p *Pantalla) claveFallo() string {
	if p.Fallo != "" {
		return p.Fallo
	}
	return "cal.error.loadEvents"
}

func (p *Pantalla) crearHoy() {
	if p.AlCrearEvento != nil {
		p.AlCrearEvento(p.Cursor)
	}
}

// esqueleto es el `GridSkeleton` del mes de la web: la GEOMETRÍA de la rejilla sin
// datos, para que cambiar de mes no dé un salto de layout.
//
// Es la de la web pieza a pieza: la fila de nombres con un bloque de `2rem × 0.75rem`
// en `px-2.5 py-2.5` y su `border-b`; debajo, seis semanas que se reparten el alto
// (`flex-1 grid-rows-6`), cada celda con `border-r border-b` y un círculo de `1.5rem`
// en su `p-1.5`. Los bloques NO se estiran con la celda: hasta el 2026-11-16 eran
// `Bloque` dentro de un `Margen` y la rejilla salía con barras de 128 × 24 en vez de
// círculos, apiladas arriba sin líneas.
//
// Los 49 bloques son de UN `ui.BloquesEsqueleto`: laten a una y la rejilla se anuncia
// una vez, como el `role="status"` con `loading.calendar` de la web.
func (p *Pantalla) esqueleto() fyne.CanvasObject {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	b := conLatido(p, ui.NuevosBloquesEsqueleto().ConRotulo(p.t("loading.calendar", nil)))
	c := &cargaMes{fondo: canvas.NewRectangle(tema.Color("surface", v))}
	objs := []fyne.CanvasObject{c.fondo}
	for range 7 {
		c.dias = append(c.dias, b.BloqueFijo(AnchoDiaCarga, AltoDiaCarga))
	}
	for range 42 {
		c.celdas = append(c.celdas, b.Circulo(LadoCeldaCarga))
	}
	linea := func() *canvas.Rectangle {
		r := canvas.NewRectangle(tema.Color("border", v))
		objs = append(objs, r)
		return r
	}
	objs = append(objs, c.dias...)
	objs = append(objs, c.celdas...)
	c.filete = linea()
	for range 7 {
		c.verticales = append(c.verticales, linea())
	}
	for range 6 {
		c.horizontales = append(c.horizontales, linea())
	}
	return b.Con(container.New(c, objs...))
}

// Las medidas de los bloques de `GridSkeleton` (CalendarApp.tsx): el nombre del día es
// `<Skeleton width="2rem" height="0.75rem" />` y la celda `<Skeleton width="1.5rem"
// height="1.5rem" circle />`.
const (
	AnchoDiaCarga  float32 = 2 * tema.Rem
	AltoDiaCarga   float32 = 0.75 * tema.Rem
	LadoCeldaCarga float32 = 1.5 * tema.Rem
)

// cargaMes coloca la rejilla de carga como `mesRenderer` coloca la de verdad: las
// columnas de `Cuadricula`, la fila de nombres de `AltoDiasSemana` y las semanas de
// `AltoSemana`. Así el esqueleto y el mes que lo sustituye caen en el mismo sitio.
type cargaMes struct {
	fondo, filete            *canvas.Rectangle
	dias, celdas             []fyne.CanvasObject
	verticales, horizontales []*canvas.Rectangle
}

var _ fyne.Layout = (*cargaMes)(nil)

// MinSize es el de un mes vacío: la fila de nombres y seis semanas con su círculo.
func (c *cargaMes) MinSize([]fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(0, AltoDiasSemana+tema.Borde+6*(2*RellenoCelda+LadoCeldaCarga+tema.Borde))
}

func (c *cargaMes) Layout(_ []fyne.CanvasObject, t fyne.Size) {
	ui.FondoHastaElPie(c.fondo, c.fondo, t)
	ancho := Cuadricula.AnchoColumna(t.Width)
	for i, d := range c.dias {
		// `px-2.5 py-2.5`: el bloque de 12 de alto deja la fila en los 32 de la de verdad.
		d.Move(fyne.NewPos(Cuadricula.X(t.Width, i)+espacio2p5, espacio2p5))
		d.Resize(fyne.NewSize(max(ancho-2*espacio2p5, 0), AltoDiaCarga))
	}
	c.filete.Move(fyne.NewPos(0, AltoDiasSemana))
	c.filete.Resize(fyne.NewSize(t.Width, tema.Borde))
	arriba := AltoDiasSemana + tema.Borde
	alto := AltoSemana(t.Height)
	for i, d := range c.celdas {
		fila, col := i/7, i%7
		d.Move(fyne.NewPos(Cuadricula.X(t.Width, col)+RellenoCelda, arriba+float32(fila)*alto+RellenoCelda))
		d.Resize(fyne.NewSize(max(ancho-2*RellenoCelda, 0), max(alto-2*RellenoCelda-tema.Borde, 0)))
	}
	// `border-r border-b` de cada celda: la raya derecha de cada columna y la de abajo
	// de cada semana, por dentro de la celda.
	for col, r := range c.verticales {
		r.Move(fyne.NewPos(Cuadricula.X(t.Width, col)+ancho-tema.Borde, arriba))
		r.Resize(fyne.NewSize(tema.Borde, 6*alto))
	}
	for fila, r := range c.horizontales {
		r.Move(fyne.NewPos(0, arriba+float32(fila+1)*alto-tema.Borde))
		r.Resize(fyne.NewSize(t.Width, tema.Borde))
	}
}

// AbrirNuevoEvento es la ruta `/calendar/events/new`: el enlace profundo de creación.
// En la web no cambia la pantalla —el volcado da los mismos 285 elementos— sino que
// abre el modal encima, y aquí hace lo mismo.
func (p *Pantalla) AbrirNuevoEvento() {
	if p.SinConexion {
		return
	}
	p.crearHoy()
}

// bajoCabecera es `flex flex-col` con la cabecera arriba —que mide lo que pidan sus
// filas al ancho que tenga— y la vista debajo, con lo que sobre.
type bajoCabecera struct{ c *CabeceraVista }

func (b *bajoCabecera) MinSize(objs []fyne.CanvasObject) fyne.Size {
	return (&arriba{Alto: AltoCabeceraVista()}).MinSize(objs)
}

func (b *bajoCabecera) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	b.c.medirPara(t)
	(&arriba{Alto: b.c.AltoPara(t.Width)}).Layout(objs, t)
}

// arriba es el layout de «una franja de alto fijo y el resto para el segundo hijo»:
// `flex flex-col` con un `flex-1 min-h-0` debajo. No usa `ui.Columna` porque allí cada
// hijo se queda su MinSize y aquí el segundo tiene que estirarse.
type arriba struct{ Alto float32 }

var _ fyne.Layout = (*arriba)(nil)

func (a *arriba) MinSize(objs []fyne.CanvasObject) fyne.Size {
	m := fyne.NewSize(0, a.Alto)
	if len(objs) > 1 {
		h := objs[1].MinSize()
		m = fyne.NewSize(h.Width, a.Alto+h.Height)
	}
	return m
}

func (a *arriba) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	if len(objs) == 0 {
		return
	}
	objs[0].Move(fyne.NewPos(0, 0))
	objs[0].Resize(fyne.NewSize(t.Width, a.Alto))
	if len(objs) > 1 {
		objs[1].Move(fyne.NewPos(0, a.Alto))
		objs[1].Resize(fyne.NewSize(t.Width, max(t.Height-a.Alto, 0)))
	}
}
