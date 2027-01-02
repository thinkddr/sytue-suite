// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

import (
	"image/color"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/nucleo/tokens"
)

// # Elegir texto de lectura
//
// En la web todo texto se puede elegir y copiar: lo pone el navegador. En Fyne un
// `canvas.Text` no se elige, y de lo que solo se lee —un correo— no se podía copiar ni una
// frase. El Elector se pone DETRÁS del texto, dentro de su mismo dueño: pinta lo elegido
// por debajo de las letras y, como un `canvas.Text` no atiende al ratón, se lleva él los
// toques. Los que no son suyos (un enlace, un título que se despliega) y el puntero los
// pasa al dueño.
//
// En el teléfono no arrastra —el arrastre es de la página—: mantener pulsado elige el
// párrafo y abre el menú. No coge el foco, para no quitarle el teclado a los atajos de la
// app: Ctrl+C lo pone quien lo aloja, con `AddShortcut`.

// Punto es un sitio de un texto: el bloque y la letra dentro de él.
type Punto struct{ B, O int }

// Antes dice si p va delante de q.
func (p Punto) Antes(q Punto) bool { return p.B < q.B || (p.B == q.B && p.O < q.O) }

// Franja es lo que ocupa en una línea el texto elegido.
type Franja struct {
	Pos fyne.Position
	Tam fyne.Size
}

// TextoElegible es un texto ya colocado del que se puede elegir una parte. Las posiciones
// son las del Elector.
type TextoElegible interface {
	// PuntoEn es la letra más cercana a ese sitio; falso si no hay texto.
	PuntoEn(fyne.Position) (Punto, bool)
	// PalabraEn y ParrafoEn son lo que eligen el doble clic y el triple.
	PalabraEn(Punto) (Punto, Punto)
	ParrafoEn(Punto) (Punto, Punto)
	// Extremos son el principio y el final de todo el texto.
	Extremos() (Punto, Punto)
	Franjas(a, b Punto) []Franja
	TextoEntre(a, b Punto) string
	// HTMLEntre es lo mismo con su formato; vacío, si no lo tiene.
	HTMLEntre(a, b Punto) string
}

// Elector es la capa que elige texto. Se crea con NuevoElector.
type Elector struct {
	widget.BaseWidget

	Texto TextoElegible
	// Detras recibe los toques que no eligen nada y el puntero, en sus coordenadas.
	Detras fyne.CanvasObject
	// AlElegir avisa de que aquí empieza una selección, para quitar la que hubiera en otro.
	AlElegir func(*Elector)
	// AlMover, si está, avisa de que un arrastre ha llevado más allá lo elegido.
	AlMover func()
	// EnlaceEn es el destino del enlace que hay en ese sitio, en las coordenadas de Detras, o
	// vacío. Nil, el texto no tiene enlaces.
	EnlaceEn func(fyne.Position) string
	// Menu son los elementos del menú contextual, sabiendo sobre qué enlace se abre (vacío,
	// ninguno); nil, no hay menú.
	Menu func(enlace string) []fyne.CanvasObject

	ancla, cur Punto
	arrastre   bool
	// toques cuenta los seguidos en el mismo sitio: dos, la palabra; tres, el párrafo.
	toques int
	ultimo time.Time
	donde  fyne.Position
	puntal *canvas.Rectangle // del que cuelga el menú
	// capa es el widget que está en pantalla: este, o el del ratón que lo lleva dentro.
	capa fyne.Widget
}

// electorDeRaton es el Elector del escritorio: además, arrastra.
type electorDeRaton struct{ Elector }

var (
	_ fyne.Tappable          = (*Elector)(nil)
	_ fyne.SecondaryTappable = (*Elector)(nil)
	_ desktop.Hoverable      = (*Elector)(nil)
	_ desktop.Cursorable     = (*Elector)(nil)
	_ fyne.Draggable         = (*electorDeRaton)(nil)
)

// NuevoElector da el Elector y el objeto que hay que colocar: en el escritorio es otro
// widget, que también arrastra. Con `Draggable` en el teléfono, la página no se movería.
func NuevoElector(texto TextoElegible, detras fyne.CanvasObject) (*Elector, fyne.CanvasObject) {
	if EsTactil() {
		e := &Elector{Texto: texto, Detras: detras}
		e.capa = e
		e.ExtendBaseWidget(e)
		return e, e
	}
	e := &electorDeRaton{Elector{Texto: texto, Detras: detras}}
	e.capa = e
	e.ExtendBaseWidget(e)
	return &e.Elector, e
}

// Hay dice si hay algo elegido.
func (e *Elector) Hay() bool { return e.ancla != e.cur }

// Puntos son dónde empezó lo elegido y hasta dónde llega, que puede ser hacia atrás.
func (e *Elector) Puntos() (ancla, cur Punto) { return e.ancla, e.cur }

func (e *Elector) rango() (Punto, Punto) {
	if e.cur.Antes(e.ancla) {
		return e.cur, e.ancla
	}
	return e.ancla, e.cur
}

// Elegido es el texto elegido y, si lo tiene, su HTML.
func (e *Elector) Elegido() (texto, html string) {
	if !e.Hay() {
		return "", ""
	}
	a, b := e.rango()
	return e.Texto.TextoEntre(a, b), e.Texto.HTMLEntre(a, b)
}

// Quitar deja sin nada elegido.
func (e *Elector) Quitar() {
	if e.Hay() {
		e.ancla, e.cur = Punto{}, Punto{}
		e.Refresh()
	}
}

// ElegirTodo elige el texto entero.
func (e *Elector) ElegirTodo() { e.Elegir(e.Texto.Extremos()) }

// Elegir elige lo que va del primer punto al segundo.
func (e *Elector) Elegir(a, b Punto) {
	if e.AlElegir != nil {
		e.AlElegir(e)
	}
	e.ancla, e.cur = a, b
	e.Refresh()
}

// enDetras es ese evento en las coordenadas de lo de detrás: el dueño (el Elector es un
// hijo suyo).
func (e *Elector) enDetras(p fyne.PointEvent) fyne.PointEvent {
	p.Position = p.Position.Add(e.Position())
	return p
}

// Tapped elige la palabra con el segundo toque seguido y el párrafo con el tercero; con
// Mayús, lleva hasta ahí lo elegido. Uno suelto quita lo elegido y es para lo de detrás.
func (e *Elector) Tapped(ev *fyne.PointEvent) {
	ahora := time.Now()
	d := ev.Position.Subtract(e.donde)
	seguido := !e.ultimo.IsZero() && ahora.Sub(e.ultimo) <= fyne.CurrentApp().Driver().DoubleTapDelay() &&
		d.X*d.X+d.Y*d.Y <= holguraToques*holguraToques
	e.ultimo, e.donde = ahora, ev.Position
	if !seguido {
		e.toques = 0
	}
	e.toques++
	p, ok := e.Texto.PuntoEn(ev.Position)
	switch {
	case ok && !EsTactil() && Mayus() && e.Hay():
		e.Elegir(e.ancla, p)
		return
	case ok && !EsTactil() && e.toques == 2:
		e.Elegir(e.Texto.PalabraEn(p))
		return
	case ok && !EsTactil() && e.toques >= 3:
		e.toques = 0
		e.Elegir(e.Texto.ParrafoEn(p))
		return
	}
	e.Quitar()
	if t, ok := e.Detras.(fyne.Tappable); ok {
		q := e.enDetras(*ev)
		t.Tapped(&q)
	}
}

// holguraToques es lo que puede separarse un toque del siguiente para contar juntos, en px.
const holguraToques = 12

// TappedSecondary abre el menú: clic derecho, o mantener pulsado. Con el dedo, fuera de lo
// ya elegido, antes elige el párrafo —salvo sobre un enlace, que como en el navegador es del
// enlace—; en el escritorio lo elegido se queda como estaba.
func (e *Elector) TappedSecondary(ev *fyne.PointEvent) {
	if e.Menu == nil {
		return
	}
	enlace := ""
	if e.EnlaceEn != nil {
		enlace = e.EnlaceEn(e.enDetras(*ev).Position)
	}
	if p, ok := e.Texto.PuntoEn(ev.Position); ok && EsTactil() && enlace == "" && !e.dentro(p) {
		e.Elegir(e.Texto.ParrafoEn(p))
	}
	els := e.Menu(enlace)
	c := fyne.CurrentApp().Driver().CanvasForObject(e.capa)
	if len(els) == 0 || c == nil {
		return
	}
	if e.puntal == nil {
		e.puntal = canvas.NewRectangle(color.Transparent)
	}
	e.puntal.Move(ev.Position)
	e.puntal.Resize(fyne.Size{})
	e.Refresh() // lo mete entre los objetos: `Menu` lo busca en pantalla
	m := NuevoMenu(els...)
	m.AlInicio, m.Ancla = true, e.puntal
	m.Mostrar(e.capa)
}

func (e *Elector) dentro(p Punto) bool {
	a, b := e.rango()
	return e.Hay() && !p.Antes(a) && !b.Antes(p)
}

// Dragged elige desde donde empezó el arrastre hasta el puntero.
func (e *electorDeRaton) Dragged(ev *fyne.DragEvent) {
	en := ev.Position
	if !ev.AbsolutePosition.IsZero() {
		// La del evento cuenta desde donde estaba el texto al empezar, y si entretanto se
		// desplaza ya no es esa.
		en = ev.AbsolutePosition.Subtract(fyne.CurrentApp().Driver().AbsolutePositionForObject(e))
	}
	if !e.arrastre {
		p, ok := e.Texto.PuntoEn(en.SubtractXY(ev.Dragged.DX, ev.Dragged.DY))
		if !ok {
			return
		}
		e.arrastre = true
		e.Elegir(p, p)
	}
	if p, ok := e.Texto.PuntoEn(en); ok && p != e.cur {
		e.cur = p
		e.Refresh()
		if e.AlMover != nil {
			e.AlMover()
		}
	}
}

// DragEnd acaba el arrastre; lo elegido se queda.
func (e *electorDeRaton) DragEnd() { e.arrastre, e.ultimo = false, time.Time{} }

// MouseIn, MouseMoved y MouseOut son del dueño, que enciende sus enlaces.
func (e *Elector) MouseIn(ev *desktop.MouseEvent) {
	if h, ok := e.Detras.(desktop.Hoverable); ok {
		h.MouseIn(e.raton(ev))
	}
}

// MouseMoved: ver MouseIn.
func (e *Elector) MouseMoved(ev *desktop.MouseEvent) {
	if h, ok := e.Detras.(desktop.Hoverable); ok {
		h.MouseMoved(e.raton(ev))
	}
}

// MouseOut: ver MouseIn.
func (e *Elector) MouseOut() {
	if h, ok := e.Detras.(desktop.Hoverable); ok {
		h.MouseOut()
	}
}

func (e *Elector) raton(ev *desktop.MouseEvent) *desktop.MouseEvent {
	x := *ev
	x.PointEvent = e.enDetras(ev.PointEvent)
	return &x
}

// Cursor es el de texto, salvo donde el dueño pone otro: la mano de un enlace.
func (e *Elector) Cursor() desktop.Cursor {
	if c, ok := e.Detras.(desktop.Cursorable); ok {
		if x := c.Cursor(); x != desktop.DefaultCursor {
			return x
		}
	}
	return desktop.TextCursor
}

// CreateRenderer pinta lo elegido.
func (e *Elector) CreateRenderer() fyne.WidgetRenderer { return &electorRenderer{e: e} }

type electorRenderer struct {
	e       *Elector
	objetos []fyne.CanvasObject
}

func (r *electorRenderer) MinSize() fyne.Size           { return fyne.Size{} }
func (r *electorRenderer) Destroy()                     {}
func (r *electorRenderer) Objects() []fyne.CanvasObject { return r.objetos }

func (r *electorRenderer) Layout(fyne.Size) {
	r.objetos = r.objetos[:0:0]
	if r.e.puntal != nil {
		r.objetos = append(r.objetos, r.e.puntal)
	}
	if !r.e.Hay() {
		return
	}
	tinte := TinteElegido(tema.De(fyne.CurrentApp().Settings().ThemeVariant()))
	a, b := r.e.rango()
	for _, f := range r.e.Texto.Franjas(a, b) {
		x := canvas.NewRectangle(tinte)
		x.Move(f.Pos)
		x.Resize(f.Tam)
		r.objetos = append(r.objetos, x)
	}
}

func (r *electorRenderer) Refresh() {
	r.Layout(r.e.Size())
	canvas.Refresh(r.e.capa)
}

// TinteElegido es el fondo del texto elegido, el mismo del editor de Notes.
func TinteElegido(v tema.Variante) color.NRGBA { return tokens.ConAlfa(tema.Color("primary", v), 0.25) }
