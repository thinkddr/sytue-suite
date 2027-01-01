// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calendario

import (
	"image/color"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/nucleo/buscar"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// La vista AGENDA: `AgendaView` y `AgendaRow` de CalendarGrid.tsx. Los números salen de
// sus clases con el rem de 16:
//
//	buscador          `border-b p-2`, campo `h-9`                          36 + 16 + 1
//	día (li)          `flex gap-3 px-3 py-2.5`, `divide-y` entre días
//	columna de fecha  `w-14 pt-0.5 text-center`: overline, `text-lg`, meta  56 de ancho
//	fila              `px-2 py-1.5` con `border` transparente
//	  punto 8 · hora `w-20 text-xs` (`w-11` si todas son «09:00») · título `text-sm` ·
//	  lugar `sytue-meta` (≥ sm)
const (
	// AnchoColumnaDia es el `w-14` de la columna de fecha.
	AnchoColumnaDia = 14 * 0.25 * tema.Rem
	// AnchoHoraAgenda es el `w-20` de la hora de una fila, y AnchoHoraCortaAgenda el
	// `w-11` de cuando todas las de la lista son de cinco letras («09:00»).
	AnchoHoraAgenda      = 20 * 0.25 * tema.Rem
	AnchoHoraCortaAgenda = 11 * 0.25 * tema.Rem
	// MaxLugarAgenda es el `max-w-[38%]` del lugar.
	MaxLugarAgenda = 0.38
	// CorteSM es el `sm:` de la hoja: 40rem con el rem del NAVEGADOR (16), medido sobre
	// la VENTANA, no sobre el contenido. Por debajo, la fila se apila en dos líneas y
	// el lugar no se pinta.
	CorteSM float32 = 640
	// AnchoBarraAgenda y AltoBarraAgenda son la barrita vertical `w-[3px] h-6` del color
	// del calendario (`CalendarGrid.tsx:1103`).
	AnchoBarraAgenda float32 = 3
	AltoBarraAgenda  float32 = 24
	// HuecoApiladoAgenda es el `gap-0.5` entre la hora y el título en móvil (< CorteSM).
	HuecoApiladoAgenda float32 = 2
	// ladoCirculoHoy es el `h-8 w-8` del círculo de «hoy» en la columna de fecha.
	ladoCirculoHoy float32 = 32
)

var (
	espacio3 = tema.Espacio(3) // px-3, gap-3
	espacio1 = tema.Espacio(1) // gap-1 entre píldoras de filtro
)

// AltoFilaAgenda es la medida declarada de una fila en escritorio, y la única cuenta. En
// táctil asegura el objetivo de 44 dp (`ui.SueloTactil`).
func AltoFilaAgenda() float32 {
	return AltoFilaAgendaEn(false)
}

// AltoFilaAgendaEn es el alto de una fila de agenda: una línea en escritorio (`apilada ==
// false`) y dos líneas apiladas (hora + título) por debajo de `CorteSM` (`apilada == true`).
func AltoFilaAgendaEn(apilada bool) float32 {
	if apilada {
		bloque := max(AltoBarraAgenda, tema.TextoXS.Linea+HuecoApiladoAgenda+tema.TextoSM.Linea)
		return ui.SueloTactil(2*(tema.Borde+espacio2) + bloque)
	}
	return ui.SueloTactil(2*(tema.Borde+espacio1p5) + max(tema.TextoSM.Linea, tema.TextoXS.Linea, AltoBarraAgenda))
}

// esApiladaAgenda dice si la agenda debe apilar cada fila en dos líneas (`< CorteSM`).
func esApiladaAgenda(p *Pantalla, o fyne.CanvasObject) bool {
	if w := ventanaDe(o); w > 0 {
		return w < CorteSM
	}
	return p != nil && p.Ventana > 0 && p.Ventana < CorteSM
}

// AltoColumnaDia es lo que ocupa la columna de fecha: `pt-0.5`, la overline, el número
// (con el círculo de 32×32 si es hoy) y el mes en `sytue-meta`.
func AltoColumnaDia() float32 {
	return espacio0p5 + tema.TextoXS.Linea + max(tema.TextoLG.Linea, ladoCirculoHoy) + tema.TextoXS.Linea
}

// grupoDia son las ocurrencias de un mismo día, en orden: punteros a las de la pantalla,
// que no se tocan, en vez de una copia de cada una por repintado.
type grupoDia struct {
	dia    time.Time
	dentro []*Ocurrencia
}

// porDia agrupa por día natural, en orden cronológico y con el filtro del buscador y los
// filtros rápidos (videollamada, invitados). Un evento en curso desde ANTES de la ventana
// se ancla al primer día, para no encabezar la agenda con una fecha pasada.
func (p *Pantalla) porDia(consulta string) []grupoDia {
	loc := p.zona()
	inicio := inicioDelDia(p.Cursor, loc)
	q := buscar.Plegar(strings.TrimSpace(consulta))
	var grupos []grupoDia
	for i := range p.Eventos { // ya vienen ordenadas por inicio
		o := &p.Eventos[i]
		if q != "" && !strings.Contains(buscar.Plegar(o.Event.Summary+" "+o.Event.Location+" "+o.Event.Description), q) {
			continue
		}
		switch p.filtroAgenda {
		case "video":
			if strings.TrimSpace(o.Event.ConferenceURL) == "" {
				continue
			}
		case "guests":
			if len(o.Event.Attendees) == 0 {
				continue
			}
		}
		d := o.Day(loc)
		if d.Before(inicio) {
			d = inicio
		}
		if n := len(grupos); n > 0 && mismoDia(grupos[n-1].dia, d) {
			grupos[n-1].dentro = append(grupos[n-1].dentro, o)
			continue
		}
		grupos = append(grupos, grupoDia{dia: d, dentro: []*Ocurrencia{o}})
	}
	return grupos
}

// vistaAgenda monta el buscador y, debajo, la lista. El buscador filtra EN CALIENTE lo
// que ya está cargado —la web lo dice: el índice del servicio queda para cuando haga
// falta escala—, así que al teclear se rehace solo la lista y el campo no pierde el foco.
//
// La agenda entera es también la MISMA mientras no cambie lo que la decide (la clave del
// mes del teléfono sin su posición ni su estado de recarga): rehacerla en cada repintado
// eran sus días montados y su desplazable (~0,4 MB) y volvía arriba.
func (p *Pantalla) vistaAgenda() fyne.CanvasObject {
	k := p.claveCompacta()
	k.pos, k.recargando, k.fallo = 0, false, ""
	p.agendaUsada = true
	if p.agendaHecha != nil && p.agendaClave == k && p.buscadorAgenda != nil && p.buscadorAgendaEn == p.locale() {
		return p.agendaHecha
	}
	o := p.construirAgenda()
	p.agendaHecha, p.agendaClave = o, k
	return o
}

// construirAgenda monta la agenda de cero, con el buscador de siempre.
func (p *Pantalla) construirAgenda() fyne.CanvasObject {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	// El `Input` de Form.tsx con su lupa (`leadingIcon`), como el buscador de Mail y de
	// Contactos: `h-9 text-base`, borde `border-strong`. Fue un `<input>` escrito a mano
	// —sin lupa, en `text-sm` y con el borde decorativo, que no llega al 3:1 del
	// contorno de un control—, y aquí un `ui.CampoPropio` que lo copiaba.
	//
	// El campo es el MISMO de un pintado a otro (con su foco y su cursor), como el filtro
	// de Notepads: uno nuevo en cada pintado —la campana, una invitación— se llevaba el
	// foco de quien escribía, y cada uno se quedaba vivo tras soltarse. Se rehace si
	// cambia el idioma, por su marca de agua.
	if p.buscadorAgenda == nil || p.buscadorAgendaEn != p.locale() {
		b := ui.NuevaEntrada(p.t("search.events", nil))
		b.Icono, b.Busqueda = iconos.Buscar, true
		b.PonerTexto(p.consultaAgenda)
		b.AlCambiar(func(s string) {
			p.consultaAgenda = s
			if m := p.marcoAgendaActivo; m != nil {
				viejos := []fyne.CanvasObject{m.hijo}
				m.ponerHijo(p.listaAgenda())
				soltarArboles(viejos, m)
			} else if l := p.listaAgendaViva; l != nil {
				viejos := l.Objects
				l.Objects = []fyne.CanvasObject{p.listaAgenda()}
				l.Refresh()
				soltarArboles(viejos, l)
			}
		})
		p.buscadorAgenda, p.buscadorAgendaEn = b, p.locale()
	}
	buscador := p.buscadorAgenda
	dirAgenda := 0
	if p.agendaEnUso {
		dirAgenda = direccionDia(p.agendaCursor, p.Cursor, p.zona())
	}
	p.agendaCursor, p.agendaEnUso = p.Cursor, true
	marco := nuevoMarcoTransicion(p.listaAgenda(), &p.transAgenda, "surface")
	p.marcoAgendaActivo = marco
	lista := container.NewStack(marco)
	p.listaAgendaViva = lista
	if dirAgenda != 0 {
		p.transAgenda.iniciar(dirAgenda, DesplazamientoMes, func() {
			if a := p.marcoAgendaActivo; a != nil {
				a.recolocar()
			}
		})
	}
	filtros := make([]*pildoraFiltroAgenda, 0, 3)
	refrescarFiltros := func(id string) {
		if id == "all" {
			id = ""
		}
		p.filtroAgenda = id
		for _, f := range filtros {
			f.activa = f.id == p.filtroAgenda || (f.id == "all" && p.filtroAgenda == "")
			f.Refresh()
		}
		if m := p.marcoAgendaActivo; m != nil {
			viejos := []fyne.CanvasObject{m.hijo}
			m.ponerHijo(p.listaAgenda())
			soltarArboles(viejos, m)
		} else if l := p.listaAgendaViva; l != nil {
			viejos := l.Objects
			l.Objects = []fyne.CanvasObject{p.listaAgenda()}
			l.Refresh()
			soltarArboles(viejos, l)
		}
	}
	for _, spec := range []struct {
		id, clave string
		icono     iconos.Icono
	}{
		{"all", "agenda.filterAll", iconos.Ninguno},
		{"video", "agenda.filterVideo", iconos.Video},
		{"guests", "agenda.filterGuests", iconos.Usuarios},
	} {
		s := spec
		activa := p.filtroAgenda == s.id || (s.id == "all" && p.filtroAgenda == "")
		filtros = append(filtros, nuevaPildoraFiltroAgenda(s.id, p.t(s.clave, nil), s.icono, activa, func() {
			refrescarFiltros(s.id)
		}))
	}
	// `p-2.5` (10 px) en la cabecera de búsqueda y filtros (`CalendarGrid.tsx:943`).
	cabLayout := &cabeceraAgendaLayout{m: espacio2p5, filtros: filtros}
	cabObjs := make([]fyne.CanvasObject, 0, 2+len(filtros))
	cabObjs = append(cabObjs, canvas.NewRectangle(tema.Color("border", v)), buscador)
	for _, f := range filtros {
		cabObjs = append(cabObjs, f)
	}
	cabecera := container.New(cabLayout, cabObjs...)
	return container.NewStack(ui.NuevoFondoAlPie("surface"),
		container.New(&bajoCabeceraAgenda{cab: cabLayout}, cabecera, lista))
}

// listaAgenda es la lista de días o, sin ninguno, el vacío con su acción.
func (p *Pantalla) listaAgenda() fyne.CanvasObject {
	grupos := p.porDia(p.consultaAgenda)
	if len(grupos) == 0 {
		filtrando := strings.TrimSpace(p.consultaAgenda) != "" || p.filtroAgenda != ""
		return p.agendaVacia(filtrando)
	}
	a := &agendaVirtual{p: p, grupos: grupos, hechos: map[int]*grupoAgenda{}, desde: -1, anchoHora: p.anchoHoraAgenda(grupos)}
	a.c = container.New(a)
	// Con el hueco del «+» flotante al final: el último día se baja por encima de él
	// (`sytue-reserva-flotante` en la agenda de CalendarGrid.tsx).
	scroll, lista := desplazable(ui.ConReservaFlotante(a.c))
	a.s, p.agendaDesplaz = scroll, scroll
	scroll.OnScrolled = func(fyne.Position) { a.alDesplazar() }
	// No se llama a `a.ponerVentana()` aquí: el desplazable aún mide 0 y usaría el alto
	// entero de la ventana (montando días de más que `Layout` tiraría en el acto) y el
	// `ThemeOverride` de `desplazable` registraría sus primitivas antes de soltarlos.
	// El primer `Layout` monta los días exactos con el alto real del desplazable.
	return lista
}

// agendaVirtual es la columna de días de la agenda con solo los días que se ven y uno
// más por cada lado: un mes con 170 eventos eran 2.300 objetos rehechos en cada
// repintado. Cada día mide lo que dice `MedidaGrupoAgenda`, así que dónde cae cada uno
// se cuenta sin montarlo; el mínimo es el de la columna entera.
type agendaVirtual struct {
	p            *Pantalla
	grupos       []grupoDia
	s            *container.Scroll
	c            *fyne.Container
	hechos       map[int]*grupoAgenda
	desde, hasta int
	// anchoHora es el de la columna de la hora, el mismo en todas las filas.
	anchoHora float32
}

// anchoHoraAgenda es lo que mide la columna de la hora de esa lista: si TODOS los
// rótulos son de cinco letras («09:00») va estrecha, y basta uno largo —«Todo el día»,
// «10:00 a. m.»— para que vuelva a los 80 en todas, que es lo que las mantiene
// alineadas. Fija a 80, entre «09:00» y el título quedaba un hueco de medio centímetro,
// y en el teléfono el título se cortaba con ese sitio sin usar.
func (p *Pantalla) anchoHoraAgenda(grupos []grupoDia) float32 {
	l, zona := p.locale(), p.zona()
	for _, g := range grupos {
		for _, o := range g.dentro {
			if o.Event.AllDay || utf8.RuneCountInString(textoHora(l, o.Start.In(zona))) > 5 {
				return AnchoHoraAgenda
			}
		}
	}
	return AnchoHoraCortaAgenda
}

// DiasDeMas son los días que se montan fuera de la vista por cada lado.
const DiasDeMas = 1

func (a *agendaVirtual) alto(i int) float32 {
	return MedidaGrupoAgendaEn(len(a.grupos[i].dentro), i > 0, esApiladaAgenda(a.p, a.c))
}

func (a *agendaVirtual) MinSize([]fyne.CanvasObject) fyne.Size {
	var alto float32
	for i := range a.grupos {
		alto += a.alto(i)
	}
	return fyne.NewSize(0, alto)
}

func (a *agendaVirtual) Layout(_ []fyne.CanvasObject, t fyne.Size) {
	a.ponerVentana()
	a.colocar(t.Width)
}

func (a *agendaVirtual) colocar(ancho float32) {
	var y float32
	for i := range a.grupos {
		h := a.alto(i)
		if g, ok := a.hechos[i]; ok {
			g.Move(fyne.NewPos(0, y))
			g.Resize(fyne.NewSize(ancho, h))
		}
		y += h
	}
}

// ventana es [desde, hasta): los días que caen en el desplazable y DiasDeMas.
func (a *agendaVirtual) ventana() (int, int) {
	var arriba, visible float32
	if a.s != nil { // nil mientras se monta su propio desplazable
		arriba, visible = a.s.Offset.Y, a.s.Size().Height
	}
	if visible <= 0 {
		if c := fyne.CurrentApp().Driver().CanvasForObject(a.c); c != nil {
			visible = c.Size().Height
		} else {
			visible = 800
		}
	}
	desde, hasta := len(a.grupos), 0
	var y float32
	for i := range a.grupos {
		h := a.alto(i)
		if y+h > arriba && y < arriba+visible {
			desde, hasta = min(desde, i), i+1
		}
		y += h
	}
	if hasta == 0 { // nada a la vista (aún sin medir): los primeros
		desde, hasta = 0, 1
	}
	return max(desde-DiasDeMas, 0), min(hasta+DiasDeMas, len(a.grupos))
}

// ponerVentana monta los días que entran en la vista y suelta los que salen.
func (a *agendaVirtual) ponerVentana() bool {
	desde, hasta := a.ventana()
	if desde == a.desde && hasta == a.hasta {
		return false
	}
	a.desde, a.hasta = desde, hasta
	var salidos []fyne.CanvasObject
	for i, g := range a.hechos {
		if i < desde || i >= hasta {
			salidos = append(salidos, g)
			delete(a.hechos, i)
		}
	}
	objs := make([]fyne.CanvasObject, 0, hasta-desde)
	for i := desde; i < hasta; i++ {
		g, ok := a.hechos[i]
		if !ok {
			g = a.p.nuevoGrupoAgenda(a.grupos[i], i > 0)
			for _, f := range g.filas {
				f.anchoHora = a.anchoHora
			}
			for _, f := range g.filas {
				f.alEnfocar = a.traerALaVista
			}
			a.hechos[i] = g
		}
		objs = append(objs, g)
	}
	a.c.Objects = objs
	if len(salidos) > 0 {
		soltarArboles(salidos)
	}
	return true
}

// alDesplazar monta lo que entra en la vista al desplazar.
func (a *agendaVirtual) alDesplazar() {
	if a.ponerVentana() {
		a.colocar(a.c.Size().Width)
		a.c.Refresh()
	}
}

// traerALaVista lleva a la vista la fila que recibe el foco con el tabulador, y monta
// el día siguiente: sin eso, el tabulador salía de la agenda en el último día montado.
func (a *agendaVirtual) traerALaVista() {
	if c := fyne.CurrentApp().Driver().CanvasForObject(a.c); c != nil && ui.MostrarFoco(a.s, c, 0) {
		a.alDesplazar()
	}
}

// agendaVacia es el vacío de la agenda: el `EmptyState` de la casa, con su ilustración
// (`emptyCalendar`, o `emptySearch` si lo que no hay son coincidencias) y el título en
// su jerarquía. Sin búsqueda en curso lleva el botón que la llena: un vacío que solo
// dice «no hay nada» deja sin salida.
//
// Fue un renglón `text-sm text-text-subtle` suelto en mitad de la hoja, escrito a mano
// en la web y copiado aquí.
func (p *Pantalla) agendaVacia(buscando bool) fyne.CanvasObject {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	clave, spot := "cal.noUpcoming", iconos.VacioCalendario
	if buscando {
		clave, spot = "agenda.noMatches", iconos.VacioBusqueda
	}
	x := ui.NuevoVacio(p.t(clave, nil), "")
	x.Ilustracion = iconos.Pintar(spot, v).A(ui.LadoSpotVacio).Objeto() // `spot=`: a 120 de ancho
	if !buscando {
		b := ui.NuevoBoton(p.t("nav.createEvent", nil), p.crearHoy).Con(ui.Secundario, ui.TallaSM).ConIcono(iconos.Mas, 16)
		b.Inerte = p.SinConexion
		x.Accion = b
	}
	// El vacío a secas: se centra él solo en el hueco que le den. Dentro de una columna
	// centrada se quedaba con su ancho mínimo y el título se partía en tres renglones.
	return x
}

// cabeceraAgendaLayout coloca el buscador y las píldoras de filtro en una sola fila en
// escritorio (conservando el alto exacto `2*espacio2 + h-9 + borde`) y los apila con
// salto de línea limpio en móvil (< CorteSM) sin desbordamiento horizontal.
type cabeceraAgendaLayout struct {
	m       float32
	filtros []*pildoraFiltroAgenda
}

func (c *cabeceraAgendaLayout) anchoFiltros() float32 {
	var w float32
	for i, f := range c.filtros {
		if i > 0 {
			w += espacio1
		}
		w += f.MinSize().Width
	}
	return w
}

func (c *cabeceraAgendaLayout) altoFiltrosEnvueltos(ancho float32) float32 {
	var x, y, filaH float32
	for _, f := range c.filtros {
		m := f.MinSize()
		if x > 0 && x+m.Width > ancho {
			y += filaH + espacio1
			x, filaH = 0, 0
		}
		x += m.Width + espacio1
		filaH = max(filaH, m.Height)
	}
	return y + filaH
}

func (c *cabeceraAgendaLayout) enUnaFila(ancho float32) bool {
	if ancho <= 0 {
		return true
	}
	util := max(ancho-2*c.m, 0)
	// Mínimo de 180 px para el buscador junto a los filtros; por debajo, dos filas.
	return ancho >= CorteSM && util-c.anchoFiltros()-espacio2 >= 180
}

func (c *cabeceraAgendaLayout) altoPara(ancho float32) float32 {
	altoCampo := ui.AltoCampo(ui.CampoMD)
	if c.enUnaFila(ancho) {
		var maxF float32
		for _, f := range c.filtros {
			maxF = max(maxF, f.MinSize().Height)
		}
		return 2*c.m + max(altoCampo, maxF) + tema.Borde
	}
	util := max(ancho-2*c.m, 1)
	return 2*c.m + altoCampo + espacio2 + c.altoFiltrosEnvueltos(util) + tema.Borde
}

func (c *cabeceraAgendaLayout) MinSize(objs []fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(0, c.altoPara(CorteSM))
}

func (c *cabeceraAgendaLayout) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	objs[0].Move(fyne.NewPos(0, t.Height-tema.Borde))
	objs[0].Resize(fyne.NewSize(t.Width, tema.Borde))
	buscador := objs[1]
	util := max(t.Width-2*c.m, 0)
	altoCampo := ui.AltoCampo(ui.CampoMD)
	if c.enUnaFila(t.Width) {
		wf := c.anchoFiltros()
		wb := max(util-wf-espacio2, 0)
		altoUtil := max(t.Height-2*c.m-tema.Borde, 0)
		buscador.Move(fyne.NewPos(c.m, c.m+(altoUtil-altoCampo)/2))
		buscador.Resize(fyne.NewSize(wb, altoCampo))
		x := c.m + wb + espacio2
		for _, f := range c.filtros {
			m := f.MinSize()
			f.Move(fyne.NewPos(x, c.m+(altoUtil-m.Height)/2))
			f.Resize(m)
			x += m.Width + espacio1
		}
		return
	}
	buscador.Move(fyne.NewPos(c.m, c.m))
	buscador.Resize(fyne.NewSize(util, altoCampo))
	x, y, filaH := c.m, c.m+altoCampo+espacio2, float32(0)
	for _, f := range c.filtros {
		m := f.MinSize()
		w := min(m.Width, util)
		if x > c.m && x+w > c.m+util {
			y += filaH + espacio1
			x, filaH = c.m, 0
		}
		f.Move(fyne.NewPos(x, y))
		f.Resize(fyne.NewSize(w, m.Height))
		x += w + espacio1
		filaH = max(filaH, m.Height)
	}
}

type bajoCabeceraAgenda struct{ cab *cabeceraAgendaLayout }

func (b *bajoCabeceraAgenda) MinSize(objs []fyne.CanvasObject) fyne.Size {
	return (&arriba{Alto: b.cab.altoPara(CorteSM)}).MinSize(objs)
}

func (b *bajoCabeceraAgenda) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	(&arriba{Alto: b.cab.altoPara(t.Width)}).Layout(objs, t)
}

// pildoraFiltroAgenda es una píldora de filtro rápido en la agenda (`Todos`,
// `Con videollamada`, `Con invitados`), con suelo táctil de 44 dp en dedo.
type pildoraFiltroAgenda struct {
	ui.Pulsable
	id     string
	texto  string
	icono  iconos.Icono
	activa bool
}

func nuevaPildoraFiltroAgenda(id, texto string, icono iconos.Icono, activa bool, alPulsar func()) *pildoraFiltroAgenda {
	f := &pildoraFiltroAgenda{id: id, texto: texto, icono: icono, activa: activa}
	f.Nombre, f.AlPulsar = texto, alPulsar
	f.ExtendBaseWidget(f)
	return f
}

func (f *pildoraFiltroAgenda) peso() ui.Peso {
	if f.activa {
		return ui.SemiNegrita
	}
	return ui.Medio
}

func (f *pildoraFiltroAgenda) MinSize() fyne.Size {
	px := tema.Espacio(2.5)
	ancho := 2*px + ui.Medir(f.texto, tema.TextoXS, f.peso()).Width + 2*tema.Borde
	if f.icono != iconos.Ninguno {
		ancho += 12 + espacio1
	}
	return fyne.NewSize(ancho, ui.SueloTactil(tema.Espacio(7)))
}

// radioFiltroAgenda es el `rounded-control` del filtro de la agenda: fue una píldora
// (`rounded-full`) hasta el 2026-12-20 (docs/design.md §4.3).
func radioFiltroAgenda() float32 { return tema.Forma("radius-control") }

func (f *pildoraFiltroAgenda) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r := &pildoraFiltroRenderer{
		f:      f,
		sombra: ui.NuevaSombra(tema.SombraXS, radioFiltroAgenda()),
		caja:   ui.NuevaCaja(tema.Color("surface", v), tema.Color("border-subtle", v), radioFiltroAgenda()),
		texto:  ui.Texto(f.texto, tema.TextoXS, f.peso(), tema.Color("text-muted", v)),
		aro:    ui.NuevoAro(radioFiltroAgenda(), 0, v),
	}
	objs := append([]fyne.CanvasObject{r.sombra.Objeto()}, r.caja.Objetos()...)
	if f.icono != iconos.Ninguno {
		r.glifo = iconos.Trazo(f.icono, 12, "text-muted", v)
		objs = append(objs, r.glifo.Objeto())
	}
	objs = append(objs, r.texto)
	r.objetos = r.aro.Antes(objs...)
	r.Refresh()
	return r
}

type pildoraFiltroRenderer struct {
	f       *pildoraFiltroAgenda
	sombra  *ui.Sombra
	caja    *ui.Caja
	glifo   *iconos.Dibujo
	texto   *canvas.Text
	aro     *ui.Aro
	objetos []fyne.CanvasObject
}

func (r *pildoraFiltroRenderer) MinSize() fyne.Size           { return r.f.MinSize() }
func (r *pildoraFiltroRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *pildoraFiltroRenderer) Destroy()                     { r.sombra.Soltar() }

func (r *pildoraFiltroRenderer) Layout(t fyne.Size) {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r.sombra.CambiarRadio(radioFiltroAgenda())
	if r.f.activa {
		r.sombra.Ajustar(fyne.NewPos(0, 0), t, v)
		r.sombra.Objeto().Show()
	} else {
		r.sombra.Objeto().Hide()
	}
	r.caja.Redimensionar(t)
	x := tema.Borde + tema.Espacio(2.5)
	if r.glifo != nil {
		r.glifo.Colocar(x, (t.Height-12)/2, 12)
		x += 12 + espacio1
	}
	cabe := max(t.Width-x-tema.Espacio(2.5)-tema.Borde, 0)
	ui.Truncar(r.texto, r.f.texto, tema.TextoXS, r.f.peso(), cabe)
	ui.ColocarTexto(r.texto, tema.TextoXS, x, (t.Height-tema.TextoXS.Linea)/2)
	r.aro.Colocar(t)
}

func (r *pildoraFiltroRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	var relleno, borde color.NRGBA
	tintaTok := "text-muted"
	switch {
	case r.f.activa:
		relleno = tema.Color("selected", v)
		borde = mezclar(tema.Color("border", v), tema.Color("primary", v), 0.35)
		tintaTok = "primary-text"
	case r.f.Encima():
		relleno = tema.Color("surface-sunken", v)
		borde = tema.Color("border", v)
		tintaTok = "text"
	default:
		relleno = tema.Color("surface", v)
		borde = tema.Color("border-subtle", v)
	}
	if r.f.activa {
		if t := r.f.Size(); t.Width > 0 && t.Height > 0 {
			r.sombra.Ajustar(fyne.NewPos(0, 0), t, v)
		}
		r.sombra.Objeto().Show()
	} else {
		r.sombra.Objeto().Hide()
	}
	r.sombra.Objeto().Refresh()
	r.caja.Pintar(relleno, borde)
	r.texto.Color = tema.Color(tintaTok, v)
	if r.f.activa {
		r.texto.FontSource = tema.SemiNegra
	} else {
		r.texto.FontSource = tema.Media
	}
	r.texto.Refresh()
	if r.glifo != nil {
		r.glifo.Tenir(tintaTok, v)
	}
	r.aro.Ver(r.f.Enfocado())
}

// botonUnirseFila es el acceso directo «Unirse» en una fila de agenda o lista del día,
// con glifo de vídeo y suelo táctil de 44 dp en dedo (o fijo con `minLado`).
type botonUnirseFila struct {
	ui.Pulsable
	texto    string
	icono    bool // solo icono en móvil estrecho si conviene
	sinTxt   bool
	minLado  float32 // > 0 impone suelo incondicional (p. ej. 44 en MesCompacto)
	px       float32 // relleno horizontal; 0 usa espacio2 (8 px)
	tamIcono float32 // lado del glifo de vídeo; 0 usa 12
}

func nuevoBotonUnirseFila(texto string, sinTxt bool, alPulsar func()) *botonUnirseFila {
	b := &botonUnirseFila{texto: texto, icono: true, sinTxt: sinTxt}
	b.Nombre, b.AlPulsar = texto, alPulsar
	b.ExtendBaseWidget(b)
	return b
}

func (b *botonUnirseFila) rellenoX() float32 {
	if b.px > 0 {
		return b.px
	}
	return espacio2
}

func (b *botonUnirseFila) ladoIcono() float32 {
	if b.tamIcono > 0 {
		return b.tamIcono
	}
	return 12
}

func (b *botonUnirseFila) MinSize() fyne.Size {
	h := max(ui.SueloTactil(tema.Espacio(7)), b.minLado)
	if b.sinTxt {
		return fyne.NewSize(h, h)
	}
	w := max(2*b.rellenoX()+b.ladoIcono()+espacio1+ui.Medir(b.texto, tema.TextoXS, ui.SemiNegrita).Width, b.minLado)
	return fyne.NewSize(w, h)
}

func (b *botonUnirseFila) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r := &botonUnirseFilaRenderer{
		b:     b,
		fondo: canvas.NewRectangle(color.NRGBA{}),
		glifo: iconos.Trazo(iconos.Video, b.ladoIcono(), "primary-text", v),
		texto: ui.Texto(b.texto, tema.TextoXS, ui.SemiNegrita, tema.Color("primary-text", v)),
		aro:   ui.NuevoAro(tema.RadioMD, 0, v),
	}
	r.fondo.CornerRadius = tema.RadioMD
	r.texto.Hidden = b.sinTxt
	r.objetos = r.aro.Antes(r.fondo, r.glifo.Objeto(), r.texto)
	r.Refresh()
	return r
}

type botonUnirseFilaRenderer struct {
	b       *botonUnirseFila
	fondo   *canvas.Rectangle
	glifo   *iconos.Dibujo
	texto   *canvas.Text
	aro     *ui.Aro
	objetos []fyne.CanvasObject
}

func (r *botonUnirseFilaRenderer) MinSize() fyne.Size           { return r.b.MinSize() }
func (r *botonUnirseFilaRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *botonUnirseFilaRenderer) Destroy()                     {}

func (r *botonUnirseFilaRenderer) Layout(t fyne.Size) {
	r.fondo.Resize(t)
	ico := r.b.ladoIcono()
	if r.b.sinTxt {
		r.texto.Hide()
		r.glifo.Colocar((t.Width-ico)/2, (t.Height-ico)/2, ico)
		r.aro.Colocar(t)
		return
	}
	r.texto.Show()
	px := r.b.rellenoX()
	x := px
	r.glifo.Colocar(x, (t.Height-ico)/2, ico)
	x += ico + espacio1
	ui.Truncar(r.texto, r.b.texto, tema.TextoXS, ui.SemiNegrita, max(t.Width-x-px, 0))
	ui.ColocarTexto(r.texto, tema.TextoXS, x, (t.Height-tema.TextoXS.Linea)/2)
	r.aro.Colocar(t)
}

func (r *botonUnirseFilaRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	p := float32(0.11)
	if r.b.Encima() {
		p = 0.20
	}
	r.fondo.FillColor = mezclar(tema.Color("surface", v), tema.Color("primary", v), p)
	r.fondo.Refresh()
	r.glifo.Tenir("primary-text", v)
	r.texto.Color = tema.Color("primary-text", v)
	r.texto.Refresh()
	r.aro.Ver(r.b.Enfocado())
}

// grupoAgenda es un `<li>` de la agenda: la columna de fecha y las filas del día.
type grupoAgenda struct {
	widget.BaseWidget
	p     *Pantalla
	g     grupoDia
	filas []*filaAgenda
	// filete es el `divide-y`: todos los días menos el primero llevan su borde arriba.
	filete bool
}

func (p *Pantalla) nuevoGrupoAgenda(g grupoDia, filete bool) *grupoAgenda {
	w := &grupoAgenda{p: p, g: g, filete: filete}
	for _, o := range g.dentro {
		w.filas = append(w.filas, p.nuevaFilaAgenda(*o))
	}
	w.ExtendBaseWidget(w)
	return w
}

// MedidaGrupoAgenda es lo que ocupa un día con `n` eventos en escritorio: el filete si lo
// lleva, el `py-2.5` y lo más alto entre la columna de fecha y las filas con su `gap-1.5` (6 px).
func MedidaGrupoAgenda(n int, filete bool) float32 {
	return MedidaGrupoAgendaEn(n, filete, false)
}

// MedidaGrupoAgendaEn calcula el alto de un día en escritorio (`apilada == false`) o
// móvil (`apilada == true`).
func MedidaGrupoAgendaEn(n int, filete, apilada bool) float32 {
	filas := float32(n)*AltoFilaAgendaEn(apilada) + float32(max(n-1, 0))*espacio1p5
	alto := 2*espacio2p5 + max(AltoColumnaDia(), filas)
	if filete {
		alto += tema.Borde
	}
	return alto
}

func (w *grupoAgenda) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	l := w.p.locale()
	dias := i18n.WeekdaysShort(l)
	hoy := esHoy(w.g.dia)
	tintaDia := "text-subtle"
	tintaNum := "text"
	if hoy {
		tintaDia = "primary-text"
		tintaNum = "on-primary"
	}
	r := &grupoAgendaRenderer{
		w:          w,
		hoy:        hoy,
		fondoHoy:   canvas.NewRectangle(color.NRGBA{}),
		circuloHoy: canvas.NewRectangle(color.NRGBA{}),
		linea:      canvas.NewRectangle(tema.Color("border", v)),
		semana:     ui.NuevoVersal(dias[(int(w.g.dia.Weekday())+6)%7], tema.TextoXS, ui.SemiNegrita, tema.Color(tintaDia, v)),
		numero:     ui.Texto(strconv.Itoa(w.g.dia.Day()), tema.TextoLG, ui.SemiNegrita, tema.Color(tintaNum, v)),
		mes:        ui.Texto(i18n.FormatMonthShort(l, w.g.dia), tema.TextoXS, ui.Normal, tema.Color("text-subtle", v)),
	}
	r.circuloHoy.CornerRadius = ladoCirculoHoy / 2
	if hoy {
		r.fondoHoy.FillColor = colorColumnaHoy(v)
		r.circuloHoy.FillColor = tema.Color("primary", v)
		r.sombraHoy = ui.NuevaSombra(tema.SombraXS, ladoCirculoHoy/2)
	}
	r.fondoHoy.Hidden = !hoy
	r.circuloHoy.Hidden = !hoy
	r.linea.Hidden = !w.filete
	r.objetos = []fyne.CanvasObject{r.fondoHoy, r.linea}
	if r.sombraHoy != nil {
		r.objetos = append(r.objetos, r.sombraHoy.Objeto())
	}
	r.objetos = append(r.objetos, r.circuloHoy)
	r.objetos = append(r.objetos, r.semana.Objetos()...)
	r.objetos = append(r.objetos, r.numero, r.mes)
	for _, f := range w.filas {
		r.objetos = append(r.objetos, f)
	}
	r.Refresh()
	return r
}

type grupoAgendaRenderer struct {
	w           *grupoAgenda
	hoy         bool
	fondoHoy    *canvas.Rectangle
	sombraHoy   *ui.Sombra
	circuloHoy  *canvas.Rectangle
	linea       *canvas.Rectangle
	semana      *ui.Versal
	numero, mes *canvas.Text
	objetos     []fyne.CanvasObject
}

func (r *grupoAgendaRenderer) MinSize() fyne.Size {
	return fyne.NewSize(0, MedidaGrupoAgendaEn(len(r.w.filas), r.w.filete, esApiladaAgenda(r.w.p, r.w)))
}
func (r *grupoAgendaRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *grupoAgendaRenderer) Destroy()                     { r.sombraHoy.Soltar() }

func (r *grupoAgendaRenderer) Layout(t fyne.Size) {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	arriba := float32(0)
	if r.w.filete {
		r.linea.Move(fyne.NewPos(0, 0))
		r.linea.Resize(fyne.NewSize(t.Width, tema.Borde))
		arriba = tema.Borde
	}
	r.fondoHoy.Move(fyne.NewPos(0, arriba))
	r.fondoHoy.Resize(fyne.NewSize(t.Width, max(t.Height-arriba, 0)))
	y := arriba + espacio2p5
	x := espacio3
	centrar := func(ancho float32) float32 { return x + (AnchoColumnaDia-ancho)/2 }
	yc := y + espacio0p5
	r.semana.Colocar(centrar(r.semana.Ancho()), yc)
	yc += tema.TextoXS.Linea
	altoNum := max(tema.TextoLG.Linea, ladoCirculoHoy)
	if r.hoy {
		pos := fyne.NewPos(centrar(ladoCirculoHoy), yc+(altoNum-ladoCirculoHoy)/2)
		tam := fyne.NewSize(ladoCirculoHoy, ladoCirculoHoy)
		if r.sombraHoy != nil {
			r.sombraHoy.Ajustar(pos, tam, v)
		}
		r.circuloHoy.Move(pos)
		r.circuloHoy.Resize(tam)
	}
	ui.ColocarTexto(r.numero, tema.TextoLG, centrar(ui.Medir(r.numero.Text, tema.TextoLG, ui.SemiNegrita).Width), yc+(altoNum-tema.TextoLG.Linea)/2)
	yc += altoNum
	ui.ColocarTexto(r.mes, tema.TextoXS, centrar(ui.Medir(r.mes.Text, tema.TextoXS, ui.Normal).Width), yc)

	apilada := esApiladaAgenda(r.w.p, r.w)
	altoFila := AltoFilaAgendaEn(apilada)
	fx := x + AnchoColumnaDia + espacio3
	ancho := max(t.Width-fx-espacio3, 0)
	for _, f := range r.w.filas {
		f.Move(fyne.NewPos(fx, y))
		f.Resize(fyne.NewSize(ancho, altoFila))
		y += altoFila + espacio1p5
	}
}

func (r *grupoAgendaRenderer) Refresh() {
	for _, o := range r.objetos {
		o.Refresh()
	}
}

// filaAgenda es `AgendaRow`: punto del color del evento, hora (o «todo el día»), título
// y, con la ventana de `sm` para arriba, el lugar. Pulsarla abre la vista rápida.
type filaAgenda struct {
	widget.BaseWidget
	p *Pantalla
	o Ocurrencia
	// alAbrir sustituye a `AlAbrirEvento` cuando la fila vive en un panel que tiene que
	// cerrarse antes (la lista de «+N más» del mes).
	alAbrir func(o Ocurrencia, ancla fyne.CanvasObject)

	encima, enfocada bool
	// alEnfocar avisa a la agenda virtual de que la fila tiene el foco.
	alEnfocar func()
	// anchoHora es el de la columna de la hora; 0, el `w-20` de siempre (la lista de
	// «+N más» del mes). Lo pone la agenda, igual para todas sus filas.
	anchoHora float32
}

// columnaHora es el ancho de la columna de la hora de esta fila.
func (f *filaAgenda) columnaHora() float32 {
	if f.anchoHora > 0 {
		return f.anchoHora
	}
	return AnchoHoraAgenda
}

var (
	_ fyne.Tappable     = (*filaAgenda)(nil)
	_ fyne.Focusable    = (*filaAgenda)(nil)
	_ desktop.Hoverable = (*filaAgenda)(nil)
)

func (p *Pantalla) nuevaFilaAgenda(o Ocurrencia) *filaAgenda {
	f := &filaAgenda{p: p, o: o}
	f.ExtendBaseWidget(f)
	return f
}

func (f *filaAgenda) Tapped(*fyne.PointEvent) {
	if f.alAbrir != nil {
		f.alAbrir(f.o, f)
		return
	}
	if f.p.AlAbrirEvento != nil {
		f.p.AlAbrirEvento(f.o, f)
	}
}

func (f *filaAgenda) FocusGained() {
	f.enfocada = true
	f.Refresh()
	if f.alEnfocar != nil {
		f.alEnfocar()
	}
}
func (f *filaAgenda) FocusLost()                     { f.enfocada = false; f.Refresh() }
func (f *filaAgenda) TypedRune(rune)                 {}
func (f *filaAgenda) MouseIn(*desktop.MouseEvent)    { f.encima = true; f.Refresh() }
func (f *filaAgenda) MouseMoved(*desktop.MouseEvent) {}
func (f *filaAgenda) MouseOut()                      { f.encima = false; f.Refresh() }
func (f *filaAgenda) TypedKey(e *fyne.KeyEvent) {
	if ui.SubirEscape(f, e) { // Escape y «atrás» son del diálogo de encima
		return
	}
	if e.Name == fyne.KeyReturn || e.Name == fyne.KeyEnter || e.Name == fyne.KeySpace {
		f.Tapped(nil)
	}
}

// AccessibilityLabel es el `title` de la web: el resumen, con «· No asistirá» si lo he
// rechazado (va tachado).
func (f *filaAgenda) AccessibilityLabel() string {
	return conRechazo(f.titulo(), f.o, f.p.t("guests.status.declined", nil))
}

// AccessibilityRole: `role="button"`.
func (f *filaAgenda) AccessibilityRole() fyne.AccessibleRole { return fyne.AccessibleRoleButton }

func (f *filaAgenda) titulo() string { return resumenDe(f.o, f.p.t("event.untitled", nil)) }

func (f *filaAgenda) hora() string {
	if f.o.Event.AllDay {
		return f.p.t("event.allDay", nil)
	}
	return textoHora(f.p.locale(), f.o.Start.In(f.p.zona()))
}

// horaRango es el rango `inicio – fin` de `CalendarGrid.tsx:1082-1086` para las filas
// apiladas en móvil (`< CorteSM`).
func (f *filaAgenda) horaRango() string {
	if f.o.Event.AllDay {
		return f.p.t("event.allDay", nil)
	}
	l, zona := f.p.locale(), f.p.zona()
	inicio := f.o.Start.In(zona)
	if !f.o.End.IsZero() && f.o.End.After(f.o.Start) {
		return f.p.t("when.timeRange", i18n.Vars{
			"start": textoHora(l, inicio),
			"end":   textoHora(l, f.o.End.In(zona)),
		})
	}
	return textoHora(l, inicio)
}

func (f *filaAgenda) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r := &filaAgendaRenderer{
		f:      f,
		caja:   ui.NuevaCaja(color.NRGBA{}, color.NRGBA{}, tema.RadioMD),
		punto:  canvas.NewRectangle(f.o.Color),
		hora:   ui.Texto(f.hora(), tema.TextoXS, ui.Medio, tema.Color("text-muted", v)),
		titulo: ui.Texto(f.titulo(), tema.TextoSM, ui.Normal, tema.Color("text", v)),
		lugar:  ui.Texto(f.o.Event.Location, tema.TextoXS, ui.Normal, tema.Color("text-subtle", v)),
		// Abierto: la caja de la fila es transparente en reposo, y un aro relleno tapaba
		// la fila entera al enfocarla (se ve al abrir la lista de «+N más» del mes, que
		// enfoca la primera).
		aro: ui.NuevoAro(tema.RadioMD, 0, v).Abierto(),
	}
	r.punto.CornerRadius = AnchoBarraAgenda / 2
	r.objetos = append(r.caja.Objetos(), r.punto, r.hora, r.titulo, r.lugar)
	if enlace := strings.TrimSpace(f.o.Event.ConferenceURL); enlace != "" && f.p.AlAbrirEnlace != nil {
		u := enlace
		r.unirse = nuevoBotonUnirseFila(f.p.t("popover.join", nil), false, func() { f.p.AlAbrirEnlace(u) })
		r.objetos = append(r.objetos, r.unirse)
	}
	r.objetos = append(r.objetos, r.aro.Objetos()...)
	r.Refresh()
	return r
}

type filaAgendaRenderer struct {
	f                   *filaAgenda
	caja                *ui.Caja
	punto               *canvas.Rectangle
	hora, titulo, lugar *canvas.Text
	unirse              *botonUnirseFila
	aro                 *ui.Aro
	objetos             []fyne.CanvasObject
}

func (r *filaAgendaRenderer) MinSize() fyne.Size {
	return fyne.NewSize(0, AltoFilaAgendaEn(esApiladaAgenda(r.f.p, r.f)))
}
func (r *filaAgendaRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *filaAgendaRenderer) Destroy()                     {}

func (r *filaAgendaRenderer) Layout(t fyne.Size) {
	r.caja.Redimensionar(t)
	centro := t.Height / 2
	x := tema.Borde + espacio2
	r.punto.Move(fyne.NewPos(x, centro-AltoBarraAgenda/2))
	r.punto.Resize(fyne.NewSize(AnchoBarraAgenda, AltoBarraAgenda))
	x += AnchoBarraAgenda + HuecoFilaCalendario

	der := t.Width - tema.Borde - espacio2
	if r.unirse != nil {
		r.unirse.sinTxt = ventanaDe(r.f) > 0 && ventanaDe(r.f) < CorteSM
		m := r.unirse.MinSize()
		h := min(m.Height, max(t.Height-2*tema.Borde, 0))
		r.unirse.Move(fyne.NewPos(der-m.Width, centro-h/2))
		r.unirse.Resize(fyne.NewSize(m.Width, h))
		der -= m.Width + HuecoFilaCalendario
	}
	if esApiladaAgenda(r.f.p, r.f) {
		// `< CorteSM`: 2 líneas apiladas (rango horario encima del título).
		r.lugar.Hidden = true
		cabe := max(der-x, 0)
		bloqueH := tema.TextoXS.Linea + HuecoApiladoAgenda + tema.TextoSM.Linea
		y0 := (t.Height - bloqueH) / 2
		ui.Truncar(r.hora, r.f.horaRango(), tema.TextoXS, ui.Medio, cabe)
		ui.ColocarTexto(r.hora, tema.TextoXS, x, y0)
		ui.Truncar(r.titulo, r.f.titulo(), tema.TextoSM, ui.Normal, cabe)
		ui.ColocarTexto(r.titulo, tema.TextoSM, x, y0+tema.TextoXS.Linea+HuecoApiladoAgenda)
		r.aro.Colocar(t)
		return
	}
	ui.Truncar(r.hora, r.f.hora(), tema.TextoXS, ui.Medio, r.f.columnaHora())
	ui.ColocarTexto(r.hora, tema.TextoXS, x, centro-tema.TextoXS.Linea/2)
	x += r.f.columnaHora() + HuecoFilaCalendario

	util := max(t.Width-2*(tema.Borde+espacio2), 0)
	r.lugar.Hidden = r.f.o.Event.Location == "" || ventanaDe(r.f) < CorteSM
	if !r.lugar.Hidden {
		ancho := ui.Truncar(r.lugar, r.f.o.Event.Location, tema.TextoXS, ui.Normal, min(MaxLugarAgenda*util, max(der-x-HuecoFilaCalendario, 0)))
		ui.ColocarTexto(r.lugar, tema.TextoXS, der-ancho, centro-tema.TextoXS.Linea/2)
		der -= ancho + HuecoFilaCalendario
	}
	ui.Truncar(r.titulo, r.f.titulo(), tema.TextoSM, ui.Normal, max(der-x, 0))
	ui.ColocarTexto(r.titulo, tema.TextoSM, x, centro-tema.TextoSM.Linea/2)
	r.aro.Colocar(t)
}

// ventanaDe es el ancho de la ventana donde está montado el widget, que es lo que miran
// los cortes `sm:` de la hoja. Sin ventana —recién construido—, cero.
func ventanaDe(o fyne.CanvasObject) float32 {
	if c := fyne.CurrentApp().Driver().CanvasForObject(o); c != nil {
		return ui.AreaUtil(c).Width
	}
	return 0
}

// Refresh pinta el `hover:border-border hover:bg-bg-subtle` y el foco.
func (r *filaAgendaRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	if r.f.encima {
		r.caja.Pintar(tema.Color("bg-subtle", v), tema.Color("border", v))
	} else {
		r.caja.Pintar(color.NRGBA{}, color.NRGBA{})
	}
	// Lo que ya pasó, en tenue, y lo rechazado, tachado (`apagados.go`). La fila es
	// transparente: el punto se aplana sobre la superficie de debajo.
	fondo := tema.Color("surface", v)
	if r.f.encima {
		fondo = tema.Color("bg-subtle", v)
	}
	r.punto.FillColor = tintaPunto(r.f.o, fondo)
	r.hora.Color = tema.Color("text-muted", v)
	r.titulo.Color = tintaTitulo(r.f.o, v)
	tachar(r.titulo, r.f.o)
	r.lugar.Color = tema.Color("text-subtle", v)
	r.aro.Ver(r.f.enfocada)
	for _, o := range []fyne.CanvasObject{r.punto, r.hora, r.titulo, r.lugar} {
		o.Refresh()
	}
}
