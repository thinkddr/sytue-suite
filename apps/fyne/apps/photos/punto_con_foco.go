// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// puntoConFoco es lo que recibe el foco de cada punto de una curva, de cada color de un degradado o de
// cada nudo de una malla; el puntero es de la curva, del degradado o del lienzo, que saben cuál está
// más cerca.
type puntoConFoco struct {
	widget.BaseWidget
	de       duenyoDePuntos
	i        int
	enfocado bool
	mayus    bool
}

// duenyoDePuntos es quien los reparte por su sitio.
type duenyoDePuntos interface {
	nombreDelPunto(i int) string
	tintaDelPunto(i int, v tema.Variante) (relleno, borde color.NRGBA)
	// teclaEnPunto recibe también cuánto mueve una flecha: con Mayúsculas, a zancadas.
	teclaEnPunto(i int, k fyne.KeyName, paso float64)
	puntoEnfocado(i int)
	// puntoTocado es un toque encima de él, en el sitio que dice de quien los reparte: el toolkit se lo
	// da a lo que puede llevar el foco.
	puntoTocado(en fyne.Position)
}

// formaDePunto es cómo se dibuja uno que no llena su sitio.
type formaDePunto struct {
	lado, filo float32
	cuadrado   bool
}

// conFormaPropia es quien no los dibuja como discos del tamaño de siempre.
type conFormaPropia interface{ formaDelPunto(i int) formaDePunto }

var (
	_ fyne.Widget     = (*puntoConFoco)(nil)
	_ fyne.Tappable   = (*puntoConFoco)(nil)
	_ fyne.Focusable  = (*puntoConFoco)(nil)
	_ fyne.Accessible = (*puntoConFoco)(nil)
	_ desktop.Keyable = (*puntoConFoco)(nil)
)

// conPuntos deja `n`, aprovechando los que hay: el que tiene el foco no lo pierde.
func conPuntos(hay []*puntoConFoco, n int, de duenyoDePuntos) []*puntoConFoco {
	for i := len(hay); i < n; i++ {
		m := &puntoConFoco{de: de, i: i}
		m.ExtendBaseWidget(m)
		hay = append(hay, m)
	}
	return hay[:n]
}

// poner lo centra ahí, o lo esconde. Al que se va estando enfocado se le quita el foco: los atajos vuelven
// a la ventana.
func (m *puntoConFoco) poner(en fyne.Position, lado float32, ver bool) {
	if ver {
		m.Resize(fyne.NewSquareSize(lado))
		m.Move(en.SubtractXY(lado/2, lado/2))
		m.Show()
		m.Refresh()
		return
	}
	m.Hide()
	if !m.enfocado {
		return
	}
	if c := fyne.CurrentApp().Driver().CanvasForObject(m); c != nil {
		c.Unfocus()
	}
}

// AccessibilityRole es el de un botón, como en la web.
func (m *puntoConFoco) AccessibilityRole() fyne.AccessibleRole { return fyne.AccessibleRoleButton }

// AccessibilityLabel dice cuál es y dónde está.
func (m *puntoConFoco) AccessibilityLabel() string { return m.de.nombreDelPunto(m.i) }

// Tapped es de quien los reparte.
func (m *puntoConFoco) Tapped(e *fyne.PointEvent) { m.de.puntoTocado(m.Position().Add(e.Position)) }

// FocusGained enciende su aro.
func (m *puntoConFoco) FocusGained() { m.enfocado = true; m.Refresh(); m.de.puntoEnfocado(m.i) }

// FocusLost lo apaga, y suelta Mayúsculas.
func (m *puntoConFoco) FocusLost() { m.enfocado, m.mayus = false, false; m.Refresh() }

// TypedRune deja pasar los atajos del editor.
func (m *puntoConFoco) TypedRune(r rune) {
	ui.SubirRuna(fyne.CurrentApp().Driver().CanvasForObject(m), r)
}

// KeyDown apunta Mayúsculas, que `TypedKey` no trae.
func (m *puntoConFoco) KeyDown(e *fyne.KeyEvent) {
	m.mayus = m.mayus || e.Name == desktop.KeyShiftLeft || e.Name == desktop.KeyShiftRight
}

// KeyUp la suelta.
func (m *puntoConFoco) KeyUp(e *fyne.KeyEvent) {
	m.mayus = m.mayus && e.Name != desktop.KeyShiftLeft && e.Name != desktop.KeyShiftRight
}

// TypedKey se la da a quien reparte los puntos.
func (m *puntoConFoco) TypedKey(k *fyne.KeyEvent) {
	if ui.SubirEscape(m, k) {
		return
	}
	paso := 0.01
	if m.mayus {
		paso = 0.05
	}
	m.de.teclaEnPunto(m.i, k.Name, paso)
}

// CreateRenderer es el disco, con su aro si tiene el foco.
func (m *puntoConFoco) CreateRenderer() fyne.WidgetRenderer {
	r := &puntoRenderer{m: m, disco: canvas.NewRectangle(color.Transparent), forma: formaDePunto{filo: 2}}
	lado := float32(ladoPunto + 4)
	if _, propia := m.de.(conFormaPropia); propia {
		lado = ui.SueloTactil(ladoToqueAsa)
	}
	r.aro = ui.NuevoAro(lado/2, ui.SinHueco, tema.De(fyne.CurrentApp().Settings().ThemeVariant())).Abierto()
	r.Refresh()
	return r
}

type puntoRenderer struct {
	m     *puntoConFoco
	disco *canvas.Rectangle
	forma formaDePunto
	aro   *ui.Aro
}

func (r *puntoRenderer) MinSize() fyne.Size { return fyne.NewSquareSize(ladoPunto + 4) }
func (r *puntoRenderer) Destroy()           {}

func (r *puntoRenderer) Objects() []fyne.CanvasObject {
	return append([]fyne.CanvasObject{r.disco}, r.aro.Objetos()...)
}

func (r *puntoRenderer) Layout(t fyne.Size) {
	lado := t.Width
	if r.forma.lado > 0 {
		lado = r.forma.lado
	}
	r.disco.CornerRadius = lado / 2
	if r.forma.cuadrado {
		r.disco.CornerRadius = 0
	}
	r.disco.Move(fyne.NewPos((t.Width-lado)/2, (t.Height-lado)/2))
	r.disco.Resize(fyne.NewSquareSize(lado))
	r.aro.Colocar(t)
}

func (r *puntoRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r.disco.FillColor, r.disco.StrokeColor = r.m.de.tintaDelPunto(r.m.i, v)
	if de, propia := r.m.de.(conFormaPropia); propia {
		r.forma = de.formaDelPunto(r.m.i)
		r.Layout(r.m.Size())
	}
	r.disco.StrokeWidth = r.forma.filo
	r.aro.Pintar(v)
	r.aro.Ver(r.m.enfocado)
	r.disco.Refresh()
}
