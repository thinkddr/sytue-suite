// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
)

// # Los enlaces de un texto, con el teclado
//
// En la web un enlace dentro de un párrafo es un `<a>`: se llega a él con Tab, se ve cuál es,
// Intro lo abre y el lector de pantalla dice que lo es. Aquí es un trozo de `canvas.Text` con su
// diana, que solo existía para el puntero. Esta capa va ENCIMA del texto y le pone lo demás.
//
// Las paradas del tabulador no miden nada: el driver da el clic a lo enfocable más alto que haya
// debajo del puntero, y con su tamaño se quedarían el clic, el arrastre que elige texto y el
// menú contextual. El sitio de cada enlace lo sabe la capa, que pinta el anillo.

// EnlaceColocado es un enlace ya pintado: qué dice, a dónde lleva y sus cajas, una por línea, en
// las coordenadas de la capa.
type EnlaceColocado struct {
	Texto, Destino string
	Cajas          []Franja
	// Asomar, si está, lo trae a la vista dentro de lo que se desplaza de lado con él.
	Asomar func()
}

// Caja es la que abarca todas las suyas.
func (e EnlaceColocado) Caja() Franja {
	if len(e.Cajas) == 0 {
		return Franja{}
	}
	a := e.Cajas[0].Pos
	b := a.Add(e.Cajas[0].Tam)
	for _, c := range e.Cajas[1:] {
		f := c.Pos.Add(c.Tam)
		a = fyne.NewPos(min(a.X, c.Pos.X), min(a.Y, c.Pos.Y))
		b = fyne.NewPos(max(b.X, f.X), max(b.Y, f.Y))
	}
	return Franja{Pos: a, Tam: fyne.NewSize(b.X-a.X, b.Y-a.Y)}
}

// EnlacesDeTexto es la capa. El dueño del texto la pone la última y llama a Colocar cada vez que
// lo recoloca.
type EnlacesDeTexto struct {
	widget.BaseWidget

	// AlAbrir es Intro: lo mismo que pulsarlo.
	AlAbrir func(destino string)
	// AlEnfocar lo trae a la vista; AlCambiar dice a dónde lleva el enfocado, y "" al dejarlo:
	// lo que el navegador escribe abajo.
	AlEnfocar func(EnlaceColocado)
	AlCambiar func(destino string)
	// Menu es el menú contextual, con su tecla o con Mayús+F10; nil, no hay.
	Menu func(destino string) []fyne.CanvasObject

	puestos  []EnlaceColocado
	paradas  []*paradaDeEnlace
	enfocada *paradaDeEnlace
	aros     []*Aro
	puntal   *canvas.Rectangle // del que cuelga el menú
}

// NuevosEnlacesDeTexto crea la capa, sin enlaces.
func NuevosEnlacesDeTexto() *EnlacesDeTexto {
	e := &EnlacesDeTexto{puntal: canvas.NewRectangle(color.Transparent)}
	e.ExtendBaseWidget(e)
	return e
}

// Colocar pone los enlaces en su orden de lectura, que es el del tabulador, en una capa de ese
// tamaño. Las paradas son las mismas de una vez a otra: al llegar una imagen todo se recoloca, y
// el foco se queda en el mismo enlace.
func (e *EnlacesDeTexto) Colocar(enlaces []EnlaceColocado, tam fyne.Size) {
	if p := e.enfocada; p != nil && p.i >= len(enlaces) {
		// Ese enlace ya no está (la tarjeta se pliega): el foco no puede quedarse en él.
		if c := p.Lienzo(); c != nil && c.Focused() == fyne.Focusable(p) {
			c.Unfocus()
		}
		e.soltar(p)
	}
	e.puestos = enlaces
	for i := len(e.paradas); i < len(enlaces); i++ {
		p := &paradaDeEnlace{de: e, i: i}
		p.ExtendBaseWidget(p)
		e.paradas = append(e.paradas, p)
	}
	e.paradas = e.paradas[:len(enlaces)]
	for i, x := range enlaces {
		e.paradas[i].Nombre = x.Texto
		e.paradas[i].Move(x.Caja().Pos)
	}
	e.Resize(tam)
	e.ponerAros()
}

// ponerAros rodea las cajas del enlace enfocado: uno que parte de línea lleva un anillo en cada
// una, como lo pinta el navegador.
func (e *EnlacesDeTexto) ponerAros() {
	if e.enfocada == nil && e.aros == nil {
		return
	}
	e.aros = nil
	if e.enfocada != nil {
		v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
		x := e.puestos[e.enfocada.i]
		for _, c := range x.Cajas {
			aro := NuevoAro(tema.RadioSM, SinHueco, v).Abierto()
			aro.ColocarEn(c.Pos, c.Tam)
			aro.Ver(true)
			e.aros = append(e.aros, aro)
		}
		e.puntal.Move(x.Caja().Pos)
		e.puntal.Resize(x.Caja().Tam)
	}
	e.Refresh()
}

// enfocar es que esa parada gane el foco.
func (e *EnlacesDeTexto) enfocar(p *paradaDeEnlace) {
	if p.i >= len(e.puestos) {
		return
	}
	e.enfocada = p
	e.ponerAros()
	if e.AlCambiar != nil {
		e.AlCambiar(e.puestos[p.i].Destino)
	}
	if f := e.puestos[p.i].Asomar; f != nil {
		f() // lo recoloca todo
	}
	if e.AlEnfocar != nil && p.i < len(e.puestos) {
		e.AlEnfocar(e.puestos[p.i])
	}
}

// soltar es que lo pierda.
func (e *EnlacesDeTexto) soltar(p *paradaDeEnlace) {
	if e.enfocada != p {
		return
	}
	e.enfocada = nil
	e.ponerAros()
	if e.AlCambiar != nil {
		e.AlCambiar("")
	}
}

// menu abre el contextual debajo del enlace enfocado. Dice si lo tiene.
func (e *EnlacesDeTexto) menu(p *paradaDeEnlace) bool {
	if e.Menu == nil || p.i >= len(e.puestos) {
		return false
	}
	els := e.Menu(e.puestos[p.i].Destino)
	if len(els) == 0 {
		return false
	}
	m := NuevoMenu(els...)
	m.AlInicio, m.Ancla = true, e.puntal
	m.Mostrar(p)
	return true
}

// CreateRenderer: las paradas, los anillos y el puntal.
func (e *EnlacesDeTexto) CreateRenderer() fyne.WidgetRenderer { return &enlacesDeTextoRenderer{e} }

type enlacesDeTextoRenderer struct{ e *EnlacesDeTexto }

func (r *enlacesDeTextoRenderer) MinSize() fyne.Size { return fyne.Size{} }
func (r *enlacesDeTextoRenderer) Layout(fyne.Size)   {}
func (r *enlacesDeTextoRenderer) Destroy()           {}
func (r *enlacesDeTextoRenderer) Refresh()           { canvas.Refresh(r.e) }

func (r *enlacesDeTextoRenderer) Objects() []fyne.CanvasObject {
	out := make([]fyne.CanvasObject, 0, len(r.e.paradas)+1)
	for _, p := range r.e.paradas {
		out = append(out, p)
	}
	for _, a := range r.e.aros {
		out = append(out, a.Objetos()...)
	}
	if r.e.puntal != nil {
		out = append(out, r.e.puntal)
	}
	return out
}

// paradaDeEnlace es la del enlace i: su nombre, su papel y sus teclas.
type paradaDeEnlace struct {
	Pulsable
	de *EnlacesDeTexto
	i  int
}

var (
	_ fyne.Focusable  = (*paradaDeEnlace)(nil)
	_ fyne.Accessible = (*paradaDeEnlace)(nil)
)

// AccessibilityRole es el de un `<a>`.
func (p *paradaDeEnlace) AccessibilityRole() fyne.AccessibleRole { return fyne.AccessibleRoleLink }

// Tapped lo abre: es como lo activa un lector de pantalla.
func (p *paradaDeEnlace) Tapped(*fyne.PointEvent) { p.abrir() }

func (p *paradaDeEnlace) abrir() {
	if p.de.AlAbrir != nil && p.i < len(p.de.puestos) {
		p.de.AlAbrir(p.de.puestos[p.i].Destino)
	}
}

// FocusGained enciende el anillo y lo trae a la vista.
func (p *paradaDeEnlace) FocusGained() {
	p.Pulsable.FocusGained()
	p.de.enfocar(p)
}

// FocusLost lo apaga.
func (p *paradaDeEnlace) FocusLost() {
	p.Pulsable.FocusLost()
	p.de.soltar(p)
}

// TypedRune sube las letras, que son atajos de la app, y también el espacio: a diferencia de un
// botón, un `<a>` no se activa con él.
func (p *paradaDeEnlace) TypedRune(r rune) { SubirRuna(p.Lienzo(), r) }

// TypedKey abre con Intro y saca el menú con su tecla; lo demás sube a la ventana.
func (p *paradaDeEnlace) TypedKey(k *fyne.KeyEvent) {
	switch {
	case k.Name == fyne.KeyReturn || k.Name == fyne.KeyEnter:
		p.abrir()
	case (k.Name == desktop.KeyMenu || (k.Name == fyne.KeyF10 && Mayus())) && p.de.menu(p):
	default:
		p.Pulsable.TypedKey(k)
	}
}

// CreateRenderer: no pinta nada.
func (p *paradaDeEnlace) CreateRenderer() fyne.WidgetRenderer {
	return &enlacesDeTextoRenderer{&EnlacesDeTexto{}}
}
