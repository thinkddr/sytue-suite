// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calendario

import (
	"image/color"
	"math"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/tokens"
)

// Tarjeta «A continuación» bajo el mini-mes del lateral (`ProximoEventoHoy` y
// `siguienteEventoHoy` de CalendarApp.tsx): muestra el evento en curso o el
// siguiente de hoy con enlace directo a la videollamada si lo tiene.

type proximoEvento struct {
	ocurrencia  Ocurrencia
	inicio, fin time.Time
	enCurso     bool
	enMin       int
}

// siguienteEventoHoy devuelve el evento en curso o siguiente del día natural de
// `ahora` (en `loc`), ignorando rechazados y eventos de todo el día. Es el port
// directo de `siguienteEventoHoy` de CalendarApp.tsx.
func siguienteEventoHoy(eventos []Ocurrencia, ahora time.Time, loc *time.Location) *proximoEvento {
	if loc == nil {
		loc = time.Local
	}
	ahoraLoc := ahora.In(loc)
	var mejor *proximoEvento
	for _, o := range eventos {
		if o.Rechazada || o.Event.AllDay {
			continue
		}
		inicio, fin := ocurrenciaInstantes(o, loc)
		if inicio.IsZero() || !mismoDia(inicio, ahoraLoc) {
			continue
		}
		if fin.IsZero() || !fin.After(inicio) {
			fin = inicio.Add(time.Hour)
		}
		if !fin.After(ahora) {
			continue
		}
		enCurso := !inicio.After(ahora)
		enMin := max(0, int(math.Round(inicio.Sub(ahora).Minutes())))
		if mejor == nil || inicio.Before(mejor.inicio) {
			mejor = &proximoEvento{
				ocurrencia: o,
				inicio:     inicio,
				fin:        fin,
				enCurso:    enCurso,
				enMin:      enMin,
			}
		}
	}
	return mejor
}

// proximoEventoVisible filtra los eventos a los calendarios visibles y elige el
// siguiente o en curso de hoy con el reloj de la pantalla (`p.ahora()`).
func (p *Pantalla) proximoEventoVisible() *proximoEvento {
	if len(p.Eventos) == 0 {
		return nil
	}
	visibles := p.Eventos
	if p.Visibles != nil {
		filtrados := make([]Ocurrencia, 0, len(p.Eventos))
		for _, o := range p.Eventos {
			if o.CalendarioID != "" && !p.visible(o.CalendarioID) {
				continue
			}
			filtrados = append(filtrados, o)
		}
		visibles = filtrados
	}
	return siguienteEventoHoy(visibles, p.ahora(), p.zona())
}

// datosProximoEvento calcula los textos listos para pintar y para la clave del menú.
type datosProximoEvento struct {
	proximo        *proximoEvento
	encabezado     string
	etiquetaTiempo string
	titulo         string
	subtitulo      string
	enlace         string
	rotuloUnirse   string
	color          color.NRGBA
}

func (p *Pantalla) datosProximoEvento() *datosProximoEvento {
	pr := p.proximoEventoVisible()
	if pr == nil {
		return nil
	}
	loc := p.locale()
	var etiqueta string
	switch {
	case pr.enCurso:
		etiqueta = p.t("sidebar.happeningNow", nil)
	case pr.enMin <= 90:
		etiqueta = p.t("sidebar.inMinutes", i18n.Vars{"count": max(1, pr.enMin)})
	default:
		etiqueta = i18n.FormatTimeDigits(loc, pr.inicio)
	}
	titulo := resumenDe(pr.ocurrencia, p.t("event.untitled", nil))
	sub := i18n.FormatTimeDigits(loc, pr.inicio)
	if lugar := strings.TrimSpace(pr.ocurrencia.Event.Location); lugar != "" {
		sub += " · " + lugar
	}
	c := pr.ocurrencia.Color
	if c.A == 0 {
		c = AcentoPorDefecto
	}
	enlace := strings.TrimSpace(pr.ocurrencia.Event.ConferenceURL)
	rotuloUnirse := ""
	if enlace != "" && p.AlAbrirEnlace != nil {
		rotuloUnirse = p.t("popover.join", nil)
	}
	return &datosProximoEvento{
		proximo:        pr,
		encabezado:     p.t("sidebar.nextUp", nil),
		etiquetaTiempo: etiqueta,
		titulo:         titulo,
		subtitulo:      sub,
		enlace:         enlace,
		rotuloUnirse:   rotuloUnirse,
		color:          c,
	}
}

// claveProximoEvento resume la tarjeta del lateral en campos comparables para `claveMenu`.
type claveProximoEvento struct {
	activo, enCurso, conUnirse            bool
	id, encabezado, etiqueta, titulo, sub string
	enlace, rotuloUnirse                  string
	color                                 color.NRGBA
}

func (p *Pantalla) claveProximoEvento() claveProximoEvento {
	d := p.datosProximoEvento()
	if d == nil {
		return claveProximoEvento{}
	}
	return claveProximoEvento{
		activo:       true,
		enCurso:      d.proximo.enCurso,
		conUnirse:    d.rotuloUnirse != "",
		id:           d.proximo.ocurrencia.Event.ID,
		encabezado:   d.encabezado,
		etiqueta:     d.etiquetaTiempo,
		titulo:       d.titulo,
		sub:          d.subtitulo,
		enlace:       d.enlace,
		rotuloUnirse: d.rotuloUnirse,
		color:        d.color,
	}
}

// proximoEventoHoy construye la tarjeta del lateral cuando hay evento en curso o próximo hoy.
func (p *Pantalla) proximoEventoHoy() *ProximoEventoHoy {
	d := p.datosProximoEvento()
	if d == nil {
		return nil
	}
	o := d.proximo.ocurrencia
	var alUnirse func()
	if d.rotuloUnirse != "" {
		u := d.enlace
		alUnirse = func() {
			p.cerrarCajonSiAbierto()
			if p.AlAbrirEnlace != nil {
				p.AlAbrirEnlace(u)
			}
		}
	}
	return NuevoProximoEventoHoy(
		d.encabezado,
		d.etiquetaTiempo,
		d.titulo,
		d.subtitulo,
		d.rotuloUnirse,
		d.proximo.enCurso,
		d.color,
		func(ancla fyne.CanvasObject) {
			p.cerrarCajonSiAbierto()
			if p.AlAbrirEvento != nil {
				p.AlAbrirEvento(o, ancla)
			}
		},
		alUnirse,
	)
}

func (p *Pantalla) cerrarCajonSiAbierto() {
	if p.cajonAbierto && p.AlConmutarCajon != nil {
		p.AlConmutarCajon()
	} else {
		p.cajonAbierto = false
	}
}

// Medidas de `ProximoEventoHoy` (CalendarApp.tsx:1951-1994):
//
//	tarjeta   `p-2.5 rounded-lg border`              → relleno 10, radio LG, borde 1
//	cabecera  `mb-1` sobre overline + píldora        → 18 de alto + 4 de hueco
//	barra     `w-[3px] h-6 rounded-full`             → 3×24
//	evento    `py-1 gap-2` + suelo táctil 44         → max(40, 44 táctil)
//	unirse    `mt-1.5 h-7 rounded-md` + suelo 44     → 6 de hueco + max(28, 44 táctil)
var (
	rellenoProximoEvento  = tema.Espacio(2.5)
	margenProximoEvento   = tema.Espacio(4) // `mb-4` bajo la tarjeta
	altoPildoraTiempoProx = tema.Texto2XS.Linea + 2
	altoCabeceraProximo   = max(tema.TextoXS.Linea, altoPildoraTiempoProx)
	huecoCabeceraProximo  = tema.Espacio(1)
	huecoUnirseProximo    = tema.Espacio(1.5)
)

const (
	anchoBarraProximo float32 = 3
	altoBarraProximo  float32 = 6 * 0.25 * tema.Rem // h-6 = 24
	tamIconoUnirse    float32 = 13
)

func altoBotonEventoProximo() float32 {
	return ui.SueloTactil(2*tema.Espacio(1) + tema.TextoXS.Linea + tema.Texto2XS.Linea)
}

func altoBotonUnirseProximo() float32 {
	return ui.SueloTactil(tema.Espacio(7))
}

// MedidaProximoEventoHoy es la única fuente de verdad del tamaño de la tarjeta.
func MedidaProximoEventoHoy(conUnirse bool) fyne.Size {
	alto := 2*(tema.Borde+rellenoProximoEvento) + altoCabeceraProximo + huecoCabeceraProximo + altoBotonEventoProximo()
	if conUnirse {
		alto += huecoUnirseProximo + altoBotonUnirseProximo()
	}
	return fyne.NewSize(0, alto)
}

// ProximoEventoHoy es la tarjeta discreta del lateral con el evento en curso o siguiente de hoy.
type ProximoEventoHoy struct {
	widget.BaseWidget

	Encabezado     string
	EtiquetaTiempo string
	Titulo         string
	Subtitulo      string
	RotuloUnirse   string
	EnCurso        bool
	Color          color.NRGBA
	AlAbrir        func(ancla fyne.CanvasObject)
	AlUnirse       func()

	botonEvento *botonEventoProximo
	botonUnirse *botonUnirseProximo
}

var _ fyne.Widget = (*ProximoEventoHoy)(nil)

// NuevoProximoEventoHoy construye la tarjeta del próximo evento de hoy.
func NuevoProximoEventoHoy(
	encabezado, etiquetaTiempo, titulo, subtitulo, rotuloUnirse string,
	enCurso bool,
	colorEvento color.NRGBA,
	alAbrir func(ancla fyne.CanvasObject),
	alUnirse func(),
) *ProximoEventoHoy {
	if colorEvento.A == 0 {
		colorEvento = AcentoPorDefecto
	}
	t := &ProximoEventoHoy{
		Encabezado:     encabezado,
		EtiquetaTiempo: etiquetaTiempo,
		Titulo:         titulo,
		Subtitulo:      subtitulo,
		RotuloUnirse:   rotuloUnirse,
		EnCurso:        enCurso,
		Color:          colorEvento,
		AlAbrir:        alAbrir,
		AlUnirse:       alUnirse,
	}
	t.botonEvento = nuevoBotonEventoProximo(titulo, subtitulo, colorEvento, alAbrir)
	if rotuloUnirse != "" && alUnirse != nil {
		t.botonUnirse = nuevoBotonUnirseProximo(rotuloUnirse, alUnirse)
	}
	t.ExtendBaseWidget(t)
	return t
}

func (t *ProximoEventoHoy) conUnirse() bool { return t.botonUnirse != nil }

func (t *ProximoEventoHoy) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r := &proximoEventoRenderer{
		t:          t,
		caja:       ui.NuevaCaja(color.NRGBA{}, color.NRGBA{}, tema.RadioLG),
		encabezado: ui.Texto(t.Encabezado, tema.TextoXS, ui.SemiNegrita, tema.Color("sidebar-fg-muted", v)),
		pildora:    canvas.NewRectangle(color.NRGBA{}),
		etiqueta:   ui.Texto(t.EtiquetaTiempo, tema.Texto2XS, ui.SemiNegrita, tema.Color("sidebar-fg", v)),
	}
	r.pildora.CornerRadius = tema.RadioSM // una etiqueta: `rounded-sm` (2026-12-20)
	r.objetos = append(r.caja.Objetos(), r.encabezado, r.pildora, r.etiqueta, t.botonEvento)
	if t.botonUnirse != nil {
		r.objetos = append(r.objetos, t.botonUnirse)
	}
	r.Refresh()
	return r
}

type proximoEventoRenderer struct {
	t                    *ProximoEventoHoy
	caja                 *ui.Caja
	encabezado, etiqueta *canvas.Text
	pildora              *canvas.Rectangle
	objetos              []fyne.CanvasObject
}

func (r *proximoEventoRenderer) MinSize() fyne.Size {
	return MedidaProximoEventoHoy(r.t.conUnirse())
}
func (r *proximoEventoRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *proximoEventoRenderer) Destroy()                     {}

func (r *proximoEventoRenderer) Layout(s fyne.Size) {
	r.caja.Redimensionar(s)
	x0 := tema.Borde + rellenoProximoEvento
	y := tema.Borde + rellenoProximoEvento
	util := max(s.Width-2*x0, 0)

	// Fila 1: sobrerrótulo a la izquierda y píldora de tiempo a la derecha.
	pxPildora := tema.Espacio(1.5)
	anchoTxtPildora := ui.Medir(r.t.EtiquetaTiempo, tema.Texto2XS, ui.SemiNegrita).Width
	anchoPildora := min(anchoTxtPildora+2*pxPildora, util)
	xp := x0 + util - anchoPildora
	yp := y + (altoCabeceraProximo-altoPildoraTiempoProx)/2
	r.pildora.Move(fyne.NewPos(xp, yp))
	r.pildora.Resize(fyne.NewSize(anchoPildora, altoPildoraTiempoProx))
	ui.Truncar(r.etiqueta, r.t.EtiquetaTiempo, tema.Texto2XS, ui.SemiNegrita, max(anchoPildora-2*pxPildora, 0))
	ui.ColocarTexto(r.etiqueta, tema.Texto2XS, xp+pxPildora, yp+(altoPildoraTiempoProx-tema.Texto2XS.Linea)/2)

	maxEnc := max(util-anchoPildora-tema.Espacio(2), 0)
	ui.Truncar(r.encabezado, r.t.Encabezado, tema.TextoXS, ui.SemiNegrita, maxEnc)
	ui.ColocarTexto(r.encabezado, tema.TextoXS, x0, y+(altoCabeceraProximo-tema.TextoXS.Linea)/2)
	y += altoCabeceraProximo + huecoCabeceraProximo

	// Fila 2: botón del evento.
	altoEv := altoBotonEventoProximo()
	r.t.botonEvento.Move(fyne.NewPos(x0, y))
	r.t.botonEvento.Resize(fyne.NewSize(util, altoEv))
	y += altoEv

	// Fila 3 opcional: botón «Unirse».
	if r.t.botonUnirse != nil {
		y += huecoUnirseProximo
		r.t.botonUnirse.Move(fyne.NewPos(x0, y))
		r.t.botonUnirse.Resize(fyne.NewSize(util, altoBotonUnirseProximo()))
	}
}

func (r *proximoEventoRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	carril := ui.FondoCarril(v)
	fondoHover := tema.Color("sidebar-hover-bg", v)
	fondoHover.A = uint8(float32(fondoHover.A)*0.7 + 0.5)
	relleno := tokens.SobreSRGB(fondoHover, carril)
	borde := tema.Color("sidebar-fg-muted", v)
	borde.A = uint8(float32(borde.A)*0.2 + 0.5)
	r.caja.Pintar(relleno, tokens.SobreSRGB(borde, carril))

	r.encabezado.Color = tema.Color("sidebar-fg-muted", v)
	r.encabezado.Refresh()
	if r.t.EnCurso {
		r.pildora.FillColor = tema.Color("danger", v)
		r.etiqueta.Color = tema.Color("neutral-0", v)
	} else {
		r.pildora.FillColor = tokens.SobreSRGB(tema.Color("sidebar-hover-bg", v), relleno)
		r.etiqueta.Color = tema.Color("sidebar-fg", v)
	}
	r.pildora.Refresh()
	r.etiqueta.Refresh()
	r.t.botonEvento.Refresh()
	if r.t.botonUnirse != nil {
		r.t.botonUnirse.Refresh()
	}
}

// botonEventoProximo es la fila pulsable del evento dentro de `ProximoEventoHoy`.
type botonEventoProximo struct {
	widget.BaseWidget
	titulo, subtitulo string
	color             color.NRGBA
	alAbrir           func(ancla fyne.CanvasObject)
	encima, enfocado  bool
}

var (
	_ fyne.Tappable     = (*botonEventoProximo)(nil)
	_ fyne.Focusable    = (*botonEventoProximo)(nil)
	_ desktop.Hoverable = (*botonEventoProximo)(nil)
)

func nuevoBotonEventoProximo(titulo, subtitulo string, c color.NRGBA, alAbrir func(fyne.CanvasObject)) *botonEventoProximo {
	b := &botonEventoProximo{titulo: titulo, subtitulo: subtitulo, color: c, alAbrir: alAbrir}
	b.ExtendBaseWidget(b)
	return b
}

func (b *botonEventoProximo) Tapped(*fyne.PointEvent) {
	if b.alAbrir != nil {
		b.alAbrir(b)
	}
}
func (b *botonEventoProximo) FocusGained()   { b.enfocado = true; b.Refresh() }
func (b *botonEventoProximo) FocusLost()     { b.enfocado = false; b.Refresh() }
func (b *botonEventoProximo) TypedRune(rune) {}
func (b *botonEventoProximo) TypedKey(e *fyne.KeyEvent) {
	pulsarConTecla(b, e, func() { b.Tapped(nil) })
}
func (b *botonEventoProximo) MouseIn(*desktop.MouseEvent)    { b.encima = true; b.Refresh() }
func (b *botonEventoProximo) MouseMoved(*desktop.MouseEvent) {}
func (b *botonEventoProximo) MouseOut()                      { b.encima = false; b.Refresh() }

func (b *botonEventoProximo) AccessibilityLabel() string {
	if b.subtitulo != "" {
		return b.titulo + ", " + b.subtitulo
	}
	return b.titulo
}

func (b *botonEventoProximo) AccessibilityRole() fyne.AccessibleRole {
	return fyne.AccessibleRoleButton
}

func (b *botonEventoProximo) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r := &botonEventoProximoRenderer{
		b:      b,
		fondo:  canvas.NewRectangle(color.NRGBA{}),
		barra:  canvas.NewRectangle(b.color),
		titulo: ui.Texto(b.titulo, tema.TextoXS, ui.SemiNegrita, tema.Color("sidebar-fg", v)),
		sub:    ui.Texto(b.subtitulo, tema.Texto2XS, ui.Normal, tema.Color("sidebar-fg-muted", v)),
		aro:    ui.NuevoAroCon("sidebar-focus", tema.RadioMD, ui.SinHueco, v).Abierto(),
	}
	r.fondo.CornerRadius = tema.RadioMD
	r.barra.CornerRadius = anchoBarraProximo / 2
	r.objetos = append([]fyne.CanvasObject{r.fondo, r.barra, r.titulo, r.sub}, r.aro.Objetos()...)
	r.Refresh()
	return r
}

type botonEventoProximoRenderer struct {
	b           *botonEventoProximo
	fondo       *canvas.Rectangle
	barra       *canvas.Rectangle
	titulo, sub *canvas.Text
	aro         *ui.Aro
	objetos     []fyne.CanvasObject
}

func (r *botonEventoProximoRenderer) MinSize() fyne.Size {
	return fyne.NewSize(0, altoBotonEventoProximo())
}
func (r *botonEventoProximoRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *botonEventoProximoRenderer) Destroy()                     {}

func (r *botonEventoProximoRenderer) Layout(s fyne.Size) {
	r.fondo.Resize(s)
	r.barra.Move(fyne.NewPos(0, (s.Height-altoBarraProximo)/2))
	r.barra.Resize(fyne.NewSize(anchoBarraProximo, altoBarraProximo))
	x := anchoBarraProximo + tema.Espacio(2)
	anchoTxt := max(s.Width-x, 0)
	altoTxt := tema.TextoXS.Linea + tema.Texto2XS.Linea
	y0 := (s.Height - altoTxt) / 2
	ui.Truncar(r.titulo, r.b.titulo, tema.TextoXS, ui.SemiNegrita, anchoTxt)
	ui.ColocarTexto(r.titulo, tema.TextoXS, x, y0)
	ui.Truncar(r.sub, r.b.subtitulo, tema.Texto2XS, ui.Normal, anchoTxt)
	ui.ColocarTexto(r.sub, tema.Texto2XS, x, y0+tema.TextoXS.Linea)
	r.aro.Colocar(s)
}

func (r *botonEventoProximoRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	if r.b.encima {
		r.fondo.FillColor = tema.Color("sidebar-hover-bg", v)
	} else {
		r.fondo.FillColor = color.NRGBA{}
	}
	r.fondo.Refresh()
	r.barra.FillColor = r.b.color
	r.barra.Refresh()
	r.titulo.Color = tema.Color("sidebar-fg", v)
	r.titulo.Refresh()
	r.sub.Color = tema.Color("sidebar-fg-muted", v)
	r.sub.Refresh()
	r.aro.Ver(r.b.enfocado)
}

// botonUnirseProximo es el enlace «Unirse» a todo ancho bajo el evento del lateral.
type botonUnirseProximo struct {
	widget.BaseWidget
	rotulo           string
	alUnirse         func()
	encima, enfocado bool
}

var (
	_ fyne.Tappable     = (*botonUnirseProximo)(nil)
	_ fyne.Focusable    = (*botonUnirseProximo)(nil)
	_ desktop.Hoverable = (*botonUnirseProximo)(nil)
)

func nuevoBotonUnirseProximo(rotulo string, alUnirse func()) *botonUnirseProximo {
	b := &botonUnirseProximo{rotulo: rotulo, alUnirse: alUnirse}
	b.ExtendBaseWidget(b)
	return b
}

func (b *botonUnirseProximo) Tapped(*fyne.PointEvent) {
	if b.alUnirse != nil {
		b.alUnirse()
	}
}
func (b *botonUnirseProximo) FocusGained()   { b.enfocado = true; b.Refresh() }
func (b *botonUnirseProximo) FocusLost()     { b.enfocado = false; b.Refresh() }
func (b *botonUnirseProximo) TypedRune(rune) {}
func (b *botonUnirseProximo) TypedKey(e *fyne.KeyEvent) {
	pulsarConTecla(b, e, func() { b.Tapped(nil) })
}
func (b *botonUnirseProximo) MouseIn(*desktop.MouseEvent)    { b.encima = true; b.Refresh() }
func (b *botonUnirseProximo) MouseMoved(*desktop.MouseEvent) {}
func (b *botonUnirseProximo) MouseOut()                      { b.encima = false; b.Refresh() }
func (b *botonUnirseProximo) AccessibilityLabel() string     { return b.rotulo }
func (b *botonUnirseProximo) AccessibilityRole() fyne.AccessibleRole {
	return fyne.AccessibleRoleButton
}

func (b *botonUnirseProximo) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r := &botonUnirseProximoRenderer{
		b:     b,
		fondo: canvas.NewRectangle(tema.Color("sidebar-primary", v)),
		icono: iconos.Trazo(iconos.Video, tamIconoUnirse, "sidebar-on-primary", v),
		texto: ui.Texto(b.rotulo, tema.TextoXS, ui.SemiNegrita, tema.Color("sidebar-on-primary", v)),
		aro:   ui.NuevoAroCon("sidebar-focus", tema.RadioMD, ui.SinHueco, v).Abierto(),
	}
	r.fondo.CornerRadius = tema.RadioMD
	r.objetos = append([]fyne.CanvasObject{r.fondo, r.icono.Objeto(), r.texto}, r.aro.Objetos()...)
	r.Refresh()
	return r
}

type botonUnirseProximoRenderer struct {
	b       *botonUnirseProximo
	fondo   *canvas.Rectangle
	icono   *iconos.Dibujo
	texto   *canvas.Text
	aro     *ui.Aro
	objetos []fyne.CanvasObject
}

func (r *botonUnirseProximoRenderer) MinSize() fyne.Size {
	return fyne.NewSize(0, altoBotonUnirseProximo())
}
func (r *botonUnirseProximoRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *botonUnirseProximoRenderer) Destroy()                     {}

func (r *botonUnirseProximoRenderer) Layout(s fyne.Size) {
	r.fondo.Resize(s)
	px := tema.Espacio(2)
	hueco := tema.Espacio(1.5)
	maxTxt := max(s.Width-2*px-tamIconoUnirse-hueco, 0)
	anchoTxt := ui.Truncar(r.texto, r.b.rotulo, tema.TextoXS, ui.SemiNegrita, maxTxt)
	total := tamIconoUnirse + hueco + anchoTxt
	x := max((s.Width-total)/2, px)
	r.icono.Colocar(x, (s.Height-tamIconoUnirse)/2, tamIconoUnirse)
	ui.ColocarTexto(r.texto, tema.TextoXS, x+tamIconoUnirse+hueco, (s.Height-tema.TextoXS.Linea)/2)
	r.aro.Colocar(s)
}

func (r *botonUnirseProximoRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	if r.b.encima {
		r.fondo.FillColor = tema.Color("sidebar-primary-hover", v)
	} else {
		r.fondo.FillColor = tema.Color("sidebar-primary", v)
	}
	r.fondo.Refresh()
	r.icono.Tenir("sidebar-on-primary", v)
	r.texto.Color = tema.Color("sidebar-on-primary", v)
	r.texto.Refresh()
	r.aro.Ver(r.b.enfocado)
}
