// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"slices"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/render"
	"git.sytue.eu/sytue/one/apps/nucleo/trazo"
)

// CurvaEditable es la curva de tonos (`CurvaEditable.tsx`): a la izquierda las sombras, a la
// derecha las luces. Cada punto se arrastra o, con el foco en él, se mueve con las flechas y se
// quita con Supr; donde no hay, un toque añade otro.
type CurvaEditable struct {
	widget.BaseWidget
	// Puntos son x, y, x, y…, de 0 a 1.
	Puntos []float64
	// AlCambiar recibe los nuevos y una clave que junta los cambios de un mismo punto al
	// deshacer. AlSoltar, que se ha dejado de arrastrar.
	AlCambiar func(puntos []float64, clave string)
	AlSoltar  func()
	// Rotulo es el nombre de cada punto.
	Rotulo func(i int, x, y float64) string
	Inerte bool
	// Recta une los puntos con rectas, que es como se funden dos capas.
	Recta bool

	mandos   []*puntoConFoco
	cogido   int
	arrastra bool
}

const (
	// huecoCurva: dos puntos en la misma vertical no son una curva.
	huecoCurva = 0.01
	// ladoPunto es el disco de cada punto y margenCurva, lo que se sale el de una esquina.
	ladoPunto   = 2.5 * 0.25 * tema.Rem
	margenCurva = 2 * 0.25 * tema.Rem
)

var (
	_ fyne.Widget        = (*CurvaEditable)(nil)
	_ fyne.Tappable      = (*CurvaEditable)(nil)
	_ fyne.Draggable     = (*CurvaEditable)(nil)
	_ desktop.Cursorable = (*CurvaEditable)(nil)
)

// NuevaCurvaEditable la crea con esos puntos.
func NuevaCurvaEditable(puntos []float64) *CurvaEditable {
	c := &CurvaEditable{Puntos: puntos, cogido: -1}
	c.ExtendBaseWidget(c)
	c.repartir()
	return c
}

// Poner cambia los puntos sin avisar.
func (c *CurvaEditable) Poner(puntos []float64) {
	c.Puntos = puntos
	c.repartir()
	c.Refresh()
}

// repartir deja un mando por punto.
func (c *CurvaEditable) repartir() { c.mandos = conPuntos(c.mandos, len(c.Puntos)/2, c) }

// AltoPara: es cuadrada.
func (c *CurvaEditable) AltoPara(ancho float32) float32 { return ancho }

// caja es dónde va la curva: con hueco para el disco de un punto en la esquina.
func (c *CurvaEditable) caja() (fyne.Position, float32) {
	return fyne.NewSquareOffsetPos(margenCurva), max(1, c.Size().Width-2*margenCurva)
}

func (c *CurvaEditable) en(p fyne.Position) (x, y float64) {
	pos, lado := c.caja()
	return float64((p.X - pos.X) / lado), 1 - float64((p.Y-pos.Y)/lado)
}

func (c *CurvaEditable) desde(i int) fyne.Position {
	pos, lado := c.caja()
	return pos.AddXY(float32(c.Puntos[2*i])*lado, float32(1-c.Puntos[2*i+1])*lado)
}

// puntoEn es el que se coge ahí, el más cercano a tiro, o −1.
func (c *CurvaEditable) puntoEn(p fyne.Position) int {
	medio, cual, cerca := ui.SueloTactil(ladoToqueAsa)/2, -1, float32(math.MaxFloat32)
	for i := range len(c.Puntos) / 2 {
		q := c.desde(i)
		dx, dy := p.X-q.X, p.Y-q.Y
		if d := dx*dx + dy*dy; max(dx, -dx, dy, -dy) <= medio && d < cerca {
			cual, cerca = i, d
		}
	}
	return cual
}

func (c *CurvaEditable) cambiar(puntos []float64, clave string) {
	c.Poner(puntos)
	if c.AlCambiar != nil {
		c.AlCambiar(puntos, clave)
	}
}

// mover lleva un punto, sin pasar de los de al lado.
func (c *CurvaEditable) mover(i int, x, y float64) {
	desde, hasta := 0.0, 1.0
	if i > 0 {
		desde = c.Puntos[2*i-2] + huecoCurva
	}
	if 2*i+2 < len(c.Puntos) {
		hasta = c.Puntos[2*i+2] - huecoCurva
	}
	puntos := slices.Clone(c.Puntos)
	puntos[2*i], puntos[2*i+1] = redondeado(acotado(x, desde, hasta)), redondeado(acotado(y, 0, 1))
	c.cambiar(puntos, fmt.Sprintf("punto%d", i))
}

// anyadir pone un punto ahí y dice cuál es, o −1 si no cabe.
func (c *CurvaEditable) anyadir(x, y float64) int {
	n, i := len(c.Puntos)/2, 0
	for i < n && c.Puntos[2*i] < x {
		i++
	}
	if n >= model.MaxPuntosCurva || x < 0 || x > 1 ||
		i > 0 && x-c.Puntos[2*i-2] < huecoCurva || i < n && c.Puntos[2*i]-x < huecoCurva {
		return -1
	}
	c.cambiar(slices.Insert(slices.Clone(c.Puntos), 2*i, redondeado(x), redondeado(acotado(y, 0, 1))), "")
	return i
}

func (c *CurvaEditable) quitar(i int) {
	if len(c.Puntos) > 4 {
		c.cambiar(slices.Delete(slices.Clone(c.Puntos), 2*i, 2*i+2), "")
	}
}

// Tapped añade un punto donde no lo hay, y da el foco al que se toca.
func (c *CurvaEditable) Tapped(e *fyne.PointEvent) {
	if c.Inerte {
		return
	}
	i := c.puntoEn(e.Position)
	if i < 0 {
		i = c.anyadir(c.en(e.Position))
	}
	c.enfocar(i)
	c.soltar()
}

func (c *CurvaEditable) enfocar(i int) {
	if l := fyne.CurrentApp().Driver().CanvasForObject(c); l != nil && i >= 0 && i < len(c.mandos) {
		l.Focus(c.mandos[i])
	}
}

// Dragged mueve el punto cogido, o el que se añade al empezar.
func (c *CurvaEditable) Dragged(e *fyne.DragEvent) {
	if c.Inerte {
		return
	}
	if !c.arrastra {
		desde := e.Position.Subtract(e.Dragged)
		if c.arrastra, c.cogido = true, c.puntoEn(desde); c.cogido < 0 {
			c.cogido = c.anyadir(c.en(desde))
		}
	}
	if c.cogido >= 0 {
		x, y := c.en(e.Position)
		c.mover(c.cogido, x, y)
	}
}

// DragEnd lo suelta.
func (c *CurvaEditable) DragEnd() {
	c.enfocar(c.cogido)
	c.arrastra, c.cogido = false, -1
	c.soltar()
}

func (c *CurvaEditable) soltar() {
	if c.AlSoltar != nil {
		c.AlSoltar()
	}
}

// Arrastrando dice si hay un punto cogido.
func (c *CurvaEditable) Arrastrando() bool { return c.arrastra }

// SinAtras: se arrastra hasta los lados.
func (c *CurvaEditable) SinAtras() bool { return true }

// Cursor es la cruz: un toque añade un punto.
func (c *CurvaEditable) Cursor() desktop.Cursor { return desktop.CrosshairCursor }

// CreateRenderer: el papel con su cuadrícula y la curva, y los puntos encima.
func (c *CurvaEditable) CreateRenderer() fyne.WidgetRenderer {
	r := &curvaRenderer{c: c, papel: canvas.NewRectangle(color.Transparent)}
	r.papel.CornerRadius, r.papel.StrokeWidth = tema.RadioSM, tema.Borde
	r.curva = canvas.NewRaster(func(w, h int) image.Image { return dibujarCurva(c.Puntos, c.Recta, w, h) })
	r.Refresh()
	return r
}

type curvaRenderer struct {
	c     *CurvaEditable
	papel *canvas.Rectangle
	curva *canvas.Raster
}

func (r *curvaRenderer) MinSize() fyne.Size { return fyne.NewSize(0, 0) }
func (r *curvaRenderer) Destroy()           {}

func (r *curvaRenderer) Objects() []fyne.CanvasObject {
	objs := append(make([]fyne.CanvasObject, 0, 2+len(r.c.mandos)), r.papel, r.curva)
	for _, m := range r.c.mandos {
		objs = append(objs, m)
	}
	return objs
}

func (r *curvaRenderer) Layout(fyne.Size) {
	pos, lado := r.c.caja()
	for _, o := range []fyne.CanvasObject{r.papel, r.curva} {
		o.Move(pos)
		o.Resize(fyne.NewSquareSize(lado))
	}
	for i, m := range r.c.mandos {
		m.Resize(fyne.NewSquareSize(ladoPunto + 4))
		m.Move(r.c.desde(i).SubtractXY(ladoPunto/2+2, ladoPunto/2+2))
	}
}

func (r *curvaRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r.papel.FillColor, r.papel.StrokeColor = tema.Color("bg-subtle", v), tema.Color("border", v)
	r.Layout(r.c.Size())
	for _, o := range r.Objects() {
		o.Refresh()
	}
}

// dibujarCurva es la cuadrícula en cuartos, la diagonal y la curva.
func dibujarCurva(puntos []float64, recta bool, w, h int) image.Image {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	p := &pluma{Pluma: trazo.Nueva(w, h), escala: 1}
	en := func(x, y float64) [2]float32 { return [2]float32{float32(x) * float32(w), float32(1-y) * float32(h)} }
	fino, tinta := max(1, float32(w)/256), tema.Color("border", v)
	for i := 1; i < 4; i++ {
		k := float64(i) / 4
		p.trazar([][2]float32{en(k, 0), en(k, 1)}, fino, tinta, false)
		p.trazar([][2]float32{en(0, k), en(1, k)}, fino, tinta, false)
	}
	p.trazar([][2]float32{en(0, 0), en(1, 1)}, fino, tinta, false)
	if recta {
		linea := append(make([][2]float32, 0, 2+len(puntos)/2), en(0, puntos[1])) // de lado a lado
		for par := range slices.Chunk(puntos, 2) {
			linea = append(linea, en(par[0], par[1]))
		}
		p.trazar(append(linea, en(1, puntos[len(puntos)-1])), 2*fino, tema.Color("primary", v), false)
		return p.Img
	}
	tabla := render.TablaDeCurva(puntos)
	const tramos = 64
	linea := make([][2]float32, tramos+1)
	for i := range linea {
		linea[i] = en(float64(i)/tramos, float64(tabla[i*(len(tabla)-1)/tramos]))
	}
	p.trazar(linea, 2*fino, tema.Color("primary", v), false)
	return p.Img
}

// nombreDelPunto es «Punto 2 de la curva: 25, 30».
func (c *CurvaEditable) nombreDelPunto(i int) string {
	if c.Rotulo == nil || 2*i+1 >= len(c.Puntos) {
		return ""
	}
	return c.Rotulo(i, c.Puntos[2*i], c.Puntos[2*i+1])
}

func (c *CurvaEditable) tintaDelPunto(_ int, v tema.Variante) (relleno, borde color.NRGBA) {
	return tema.Color("primary", v), tema.Color("surface", v)
}

// teclaEnPunto: las flechas lo mueven y Supr lo quita.
//
//nolint:exhaustive // el linter quiere las ochenta teclas y aquí hay seis con sentido.
func (c *CurvaEditable) teclaEnPunto(i int, k fyne.KeyName, paso float64) {
	if c.Inerte || 2*i+1 >= len(c.Puntos) {
		return
	}
	x, y := c.Puntos[2*i], c.Puntos[2*i+1]
	switch k {
	case fyne.KeyLeft:
		x -= paso
	case fyne.KeyRight:
		x += paso
	case fyne.KeyUp:
		y += paso
	case fyne.KeyDown:
		y -= paso
	case fyne.KeyDelete, fyne.KeyBackspace:
		c.quitar(i)
		return
	default:
		return
	}
	c.mover(i, x, y)
}

func (c *CurvaEditable) puntoEnfocado(int) {}

func (c *CurvaEditable) puntoTocado(en fyne.Position) { c.Tapped(&fyne.PointEvent{Position: en}) }
