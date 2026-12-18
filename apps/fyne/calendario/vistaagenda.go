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
	// la VENTANA, no sobre el contenido. Por debajo, el lugar no se pinta.
	CorteSM float32 = 640
)

var (
	espacio3 = tema.Espacio(3) // px-3, gap-3
	espacio1 = tema.Espacio(1) // gap-1 entre filas
)

// AltoFilaAgenda es la medida declarada de una fila, y la única cuenta.
func AltoFilaAgenda() float32 {
	return 2*(tema.Borde+espacio1p5) + max(tema.TextoSM.Linea, tema.TextoXS.Linea, LadoPunto)
}

// AltoColumnaDia es lo que ocupa la columna de fecha: `pt-0.5`, la overline, el número
// en `text-lg` y el mes en `sytue-meta`.
func AltoColumnaDia() float32 {
	return espacio0p5 + tema.TextoXS.Linea + tema.TextoLG.Linea + tema.TextoXS.Linea
}

// grupoDia son las ocurrencias de un mismo día, en orden: punteros a las de la pantalla,
// que no se tocan, en vez de una copia de cada una por repintado.
type grupoDia struct {
	dia    time.Time
	dentro []*Ocurrencia
}

// porDia agrupa por día natural, en orden cronológico y con el filtro del buscador. Un
// evento en curso desde ANTES de la ventana se ancla al primer día, para no encabezar
// la agenda con una fecha pasada: es lo que hace `AgendaView`.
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
		b.Icono = iconos.Buscar
		b.PonerTexto(p.consultaAgenda)
		b.AlCambiar(func(s string) {
			p.consultaAgenda = s
			if l := p.listaAgendaViva; l != nil {
				l.Objects = []fyne.CanvasObject{p.listaAgenda()}
				l.Refresh()
			}
		})
		p.buscadorAgenda, p.buscadorAgendaEn = b, p.locale()
	}
	buscador := p.buscadorAgenda
	lista := container.NewStack(p.listaAgenda())
	p.listaAgendaViva = lista
	altoBuscador := 2*espacio2 + ui.AltoCampo(ui.CampoMD) + tema.Borde
	cabecera := container.New(&conFilete{M: espacio2}, canvas.NewRectangle(tema.Color("border", v)), buscador)
	return container.NewStack(canvas.NewRectangle(tema.Color("surface", v)),
		container.New(&arriba{Alto: altoBuscador}, cabecera, lista))
}

// listaAgenda es la lista de días o, sin ninguno, el vacío con su acción.
func (p *Pantalla) listaAgenda() fyne.CanvasObject {
	grupos := p.porDia(p.consultaAgenda)
	if len(grupos) == 0 {
		options := p.Refresco
		options.Arriba = func() bool { return true }
		return ui.RefrescarAlTirar(p.agendaVacia(strings.TrimSpace(p.consultaAgenda) != ""), &options)
	}
	a := &agendaVirtual{p: p, grupos: grupos, hechos: map[int]*grupoAgenda{}, desde: -1, anchoHora: p.anchoHoraAgenda(grupos)}
	a.c = container.New(a)
	// Con el hueco del «+» flotante al final: el último día se baja por encima de él
	// (`sytue-reserva-flotante` en la agenda de CalendarGrid.tsx).
	scroll, lista := desplazable(ui.ConReservaFlotante(a.c))
	a.s = scroll
	scroll.OnScrolled = func(fyne.Position) { a.alDesplazar() }
	a.ponerVentana()
	options := p.Refresco
	options.Arriba = func() bool { return scroll.Offset.Y <= 0.5 }
	return ui.RefrescarAlTirar(lista, &options)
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
			if o.Event.AllDay || utf8.RuneCountInString(i18n.FormatTimeDigits(l, o.Start.In(zona))) > 5 {
				return AnchoHoraAgenda
			}
		}
	}
	return AnchoHoraCortaAgenda
}

// DiasDeMas son los días que se montan fuera de la vista por cada lado.
const DiasDeMas = 1

func (a *agendaVirtual) alto(i int) float32 {
	return MedidaGrupoAgenda(len(a.grupos[i].dentro), i > 0)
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
	for i := range a.hechos {
		if i < desde || i >= hasta {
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

// conFilete es `p-2 border-b`: el PRIMER hijo es el filete, que va pegado abajo y
// DENTRO de la caja; los demás llevan el mismo margen por los cuatro lados.
type conFilete struct{ M float32 }

func (c *conFilete) MinSize(objs []fyne.CanvasObject) fyne.Size {
	var m fyne.Size
	for _, o := range objs[1:] {
		m = m.Max(o.MinSize())
	}
	return fyne.NewSize(m.Width+2*c.M, m.Height+2*c.M+tema.Borde)
}

func (c *conFilete) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	objs[0].Move(fyne.NewPos(0, t.Height-tema.Borde))
	objs[0].Resize(fyne.NewSize(t.Width, tema.Borde))
	for _, o := range objs[1:] {
		o.Move(fyne.NewPos(c.M, c.M))
		o.Resize(fyne.NewSize(max(t.Width-2*c.M, 0), max(t.Height-2*c.M-tema.Borde, 0)))
	}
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

// MedidaGrupoAgenda es lo que ocupa un día con `n` eventos: el filete si lo lleva, el
// `py-2.5` y lo más alto entre la columna de fecha y las filas con su `gap-1`.
func MedidaGrupoAgenda(n int, filete bool) float32 {
	filas := float32(n)*AltoFilaAgenda() + float32(max(n-1, 0))*espacio1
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
	tinta := "text"
	if esHoy(w.g.dia) {
		tinta = "primary-text"
	}
	r := &grupoAgendaRenderer{
		w:      w,
		linea:  canvas.NewRectangle(tema.Color("border", v)),
		semana: ui.NuevoVersal(dias[(int(w.g.dia.Weekday())+6)%7], tema.TextoXS, ui.SemiNegrita, tema.Color("text-subtle", v)),
		numero: ui.Texto(strconv.Itoa(w.g.dia.Day()), tema.TextoLG, ui.SemiNegrita, tema.Color(tinta, v)),
		mes:    ui.Texto(i18n.FormatMonthShort(l, w.g.dia), tema.TextoXS, ui.Normal, tema.Color("text-subtle", v)),
	}
	r.linea.Hidden = !w.filete
	r.objetos = append([]fyne.CanvasObject{r.linea}, r.semana.Objetos()...)
	r.objetos = append(r.objetos, r.numero, r.mes)
	for _, f := range w.filas {
		r.objetos = append(r.objetos, f)
	}
	return r
}

type grupoAgendaRenderer struct {
	w           *grupoAgenda
	linea       *canvas.Rectangle
	semana      *ui.Versal
	numero, mes *canvas.Text
	objetos     []fyne.CanvasObject
}

func (r *grupoAgendaRenderer) MinSize() fyne.Size {
	return fyne.NewSize(0, MedidaGrupoAgenda(len(r.w.filas), r.w.filete))
}
func (r *grupoAgendaRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *grupoAgendaRenderer) Destroy()                     {}

func (r *grupoAgendaRenderer) Layout(t fyne.Size) {
	arriba := float32(0)
	if r.w.filete {
		r.linea.Move(fyne.NewPos(0, 0))
		r.linea.Resize(fyne.NewSize(t.Width, tema.Borde))
		arriba = tema.Borde
	}
	y := arriba + espacio2p5
	x := espacio3
	centrar := func(ancho float32) float32 { return x + (AnchoColumnaDia-ancho)/2 }
	yc := y + espacio0p5
	r.semana.Colocar(centrar(r.semana.Ancho()), yc)
	yc += tema.TextoXS.Linea
	ui.ColocarTexto(r.numero, tema.TextoLG, centrar(ui.Medir(r.numero.Text, tema.TextoLG, ui.SemiNegrita).Width), yc)
	yc += tema.TextoLG.Linea
	ui.ColocarTexto(r.mes, tema.TextoXS, centrar(ui.Medir(r.mes.Text, tema.TextoXS, ui.Normal).Width), yc)

	fx := x + AnchoColumnaDia + espacio3
	ancho := max(t.Width-fx-espacio3, 0)
	for _, f := range r.w.filas {
		f.Move(fyne.NewPos(fx, y))
		f.Resize(fyne.NewSize(ancho, AltoFilaAgenda()))
		y += AltoFilaAgenda() + espacio1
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
	return i18n.FormatTimeDigits(f.p.locale(), f.o.Start.In(f.p.zona()))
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
	r.punto.CornerRadius = LadoPunto / 2
	r.objetos = append(r.caja.Objetos(), r.punto, r.hora, r.titulo, r.lugar)
	r.objetos = append(r.objetos, r.aro.Objetos()...)
	r.Refresh()
	return r
}

type filaAgendaRenderer struct {
	f                   *filaAgenda
	caja                *ui.Caja
	punto               *canvas.Rectangle
	hora, titulo, lugar *canvas.Text
	aro                 *ui.Aro
	objetos             []fyne.CanvasObject
}

func (r *filaAgendaRenderer) MinSize() fyne.Size           { return fyne.NewSize(0, AltoFilaAgenda()) }
func (r *filaAgendaRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *filaAgendaRenderer) Destroy()                     {}

func (r *filaAgendaRenderer) Layout(t fyne.Size) {
	r.caja.Redimensionar(t)
	centro := t.Height / 2
	x := tema.Borde + espacio2
	r.punto.Move(fyne.NewPos(x, centro-LadoPunto/2))
	r.punto.Resize(fyne.NewSize(LadoPunto, LadoPunto))
	x += LadoPunto + HuecoFilaCalendario
	ui.Truncar(r.hora, r.f.hora(), tema.TextoXS, ui.Medio, r.f.columnaHora())
	ui.ColocarTexto(r.hora, tema.TextoXS, x, centro-tema.TextoXS.Linea/2)
	x += r.f.columnaHora() + HuecoFilaCalendario

	der := t.Width - tema.Borde - espacio2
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
		return c.Size().Width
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
