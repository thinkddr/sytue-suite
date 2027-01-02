// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"cmp"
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
)

// parada es el color de un degradado: su sitio, el rojo, el verde, el azul y la opacidad.
type parada [model.NumerosPorParada]float64

// paradasDe son los colores de un degradado, estén en su lista o en sus parámetros
// (`paradasDe` de catalogo.ts).
func paradasDe(params map[string]float64, lista []float64, colores int) []parada {
	if len(lista) > 0 {
		paradas := make([]parada, len(lista)/model.NumerosPorParada)
		for i := range paradas {
			copy(paradas[i][:], lista[i*model.NumerosPorParada:])
		}
		return paradas
	}
	o := func(nombre string, i int, sin float64) float64 {
		if v, hay := params[fmt.Sprint(nombre, i)]; hay {
			return v
		}
		return sin
	}
	paradas := make([]parada, colores)
	for i := range paradas {
		n := float64(i)
		paradas[i] = parada{n / float64(colores-1), o("r", i, n), o("g", i, n), o("b", i, n), o("o", i, 1)}
	}
	return paradas
}

// conParadas son los parámetros y la lista con esos colores: si son los de siempre, sin lista
// (`conParadas` de catalogo.ts).
func conParadas(params map[string]float64, paradas []parada, colores int) (map[string]float64, []float64) {
	_, conOpacidad := params["o0"]
	fijas := len(paradas) == colores
	for i, p := range paradas {
		fijas = fijas && p[0] == float64(i)/float64(colores-1) && (conOpacidad || p[4] == 1)
	}
	if !fijas {
		return params, aLaLista(paradas)
	}
	nuevos := map[string]float64{}
	for i, p := range paradas {
		for j, nombre := range [...]string{"r", "g", "b", "o"} {
			if nombre != "o" || conOpacidad {
				nuevos[fmt.Sprint(nombre, i)] = p[j+1]
			}
		}
	}
	return conParams(model.Paso{Params: params}, nuevos).Params, nil
}

// aLaLista son los colores de un degradado como los guarda la receta.
func aLaLista(paradas []parada) []float64 {
	lista := make([]float64, 0, len(paradas)*model.NumerosPorParada)
	for _, p := range paradas {
		lista = append(lista, p[:]...)
	}
	return lista
}

// colorEntre es el que ya hay en un sitio: añadir ahí otro no cambia nada hasta que se le da
// color.
func colorEntre(paradas []parada, en float64) parada {
	i := slices.IndexFunc(paradas, func(p parada) bool { return p[0] >= en })
	if i < 0 {
		i = len(paradas) - 1
	}
	i = max(1, i)
	a, b, k := paradas[i-1], paradas[i], 0.0
	if b[0] > a[0] {
		k = acotado((en-a[0])/(b[0]-a[0]), 0, 1)
	}
	c := parada{redondeado(en)}
	for j := 1; j < len(c); j++ {
		c[j] = redondeado(a[j] + (b[j]-a[j])*k)
	}
	return c
}

// Degradado son los colores de uno (`Degradado.tsx`). Cada uno se arrastra o se mueve con las
// flechas; donde no hay, un toque añade otro, y Supr lo quita.
type Degradado struct {
	widget.BaseWidget
	Paradas []parada
	// Elegida es la que tiene debajo su color y su opacidad.
	Elegida int
	// AlCambiar recibe las nuevas y una clave que junta los cambios de una misma al deshacer.
	AlCambiar func(paradas []parada, clave string)
	AlElegir  func(i int)
	AlSoltar  func()
	// Rotulo es el nombre de cada una.
	Rotulo func(i int, en float64) string
	Inerte bool

	mandos   []*puntoConFoco
	cogida   int
	arrastra bool
}

const (
	altoDegradado = 5 * 0.25 * tema.Rem // `h-5`
	// cuadroDegradado es el del damero que se ve por lo transparente.
	cuadroDegradado = 5
)

var (
	_ fyne.Widget        = (*Degradado)(nil)
	_ fyne.Tappable      = (*Degradado)(nil)
	_ fyne.Draggable     = (*Degradado)(nil)
	_ desktop.Cursorable = (*Degradado)(nil)
	_ duenyoDePuntos     = (*Degradado)(nil)
	_ duenyoDePuntos     = (*CurvaEditable)(nil)
)

// NuevoDegradado lo crea con esos colores.
func NuevoDegradado(paradas []parada) *Degradado {
	g := &Degradado{Paradas: paradas, cogida: -1}
	g.ExtendBaseWidget(g)
	g.mandos = conPuntos(nil, len(paradas), g)
	return g
}

// Poner cambia los colores sin avisar.
func (g *Degradado) Poner(paradas []parada) {
	g.Paradas, g.Elegida = paradas, min(g.Elegida, len(paradas)-1)
	g.mandos = conPuntos(g.mandos, len(paradas), g)
	g.Refresh()
}

// AltoPara: la barra y, debajo, el sitio de los que se cogen.
func (g *Degradado) AltoPara(float32) float32 {
	return altoDegradado + ui.SueloTactil(ladoPunto+4)
}

func (g *Degradado) en(p fyne.Position) float64 {
	return float64((p.X - margenCurva) / max(1, g.Size().Width-2*margenCurva))
}

func (g *Degradado) desde(i int) float32 {
	return margenCurva + float32(g.Paradas[i][0])*(g.Size().Width-2*margenCurva)
}

// paradaEn es la que se coge ahí, o −1.
func (g *Degradado) paradaEn(p fyne.Position) int {
	cual, cerca := -1, max(ladoPunto, ui.SueloTactil(ladoToqueAsa)/2)
	for i := range g.Paradas {
		if d := float32(math.Abs(float64(p.X - g.desde(i)))); d < cerca {
			cual, cerca = i, d
		}
	}
	return cual
}

func (g *Degradado) cambiar(paradas []parada, clave string) {
	g.Poner(paradas)
	if g.AlCambiar != nil {
		g.AlCambiar(paradas, clave)
	}
}

func (g *Degradado) elegir(i int) {
	if i != g.Elegida && i >= 0 {
		g.Elegida = i
		g.Refresh()
		if g.AlElegir != nil {
			g.AlElegir(i)
		}
	}
}

// mover la lleva sin pasar de las de al lado.
func (g *Degradado) mover(i int, en float64) {
	antes, despues := 0.0, 1.0
	if i > 0 {
		antes = g.Paradas[i-1][0]
	}
	if i+1 < len(g.Paradas) {
		despues = g.Paradas[i+1][0]
	}
	nuevas := slices.Clone(g.Paradas)
	nuevas[i][0] = redondeado(acotado(en, antes, despues))
	g.cambiar(nuevas, fmt.Sprintf("parada%d", i))
}

// anyadir pone otra ahí y dice cuál es, o −1 si no cabe.
func (g *Degradado) anyadir(en float64) int {
	if len(g.Paradas) >= model.MaxParadas {
		return -1
	}
	nueva := colorEntre(g.Paradas, acotado(en, 0, 1))
	i, _ := slices.BinarySearchFunc(g.Paradas, nueva, func(p, q parada) int { return cmp.Or(cmp.Compare(p[0], q[0]), -1) })
	g.cambiar(slices.Insert(slices.Clone(g.Paradas), i, nueva), "")
	return i
}

func (g *Degradado) quitar(i int) {
	if len(g.Paradas) > 2 {
		g.elegir(max(0, i-1))
		g.cambiar(slices.Delete(slices.Clone(g.Paradas), i, i+1), "")
	}
}

// Tapped elige la que se toca, o añade otra.
func (g *Degradado) Tapped(e *fyne.PointEvent) {
	if g.Inerte {
		return
	}
	i := g.paradaEn(e.Position)
	if i < 0 {
		i = g.anyadir(g.en(e.Position))
	}
	g.enfocar(i)
	g.soltar()
}

func (g *Degradado) enfocar(i int) {
	g.elegir(i)
	if l := fyne.CurrentApp().Driver().CanvasForObject(g); l != nil && i >= 0 && i < len(g.mandos) {
		l.Focus(g.mandos[i])
	}
}

// Dragged mueve la cogida, o la que se añade al empezar.
func (g *Degradado) Dragged(e *fyne.DragEvent) {
	if g.Inerte {
		return
	}
	if !g.arrastra {
		desde := e.Position.Subtract(e.Dragged)
		if g.arrastra, g.cogida = true, g.paradaEn(desde); g.cogida < 0 {
			g.cogida = g.anyadir(g.en(desde))
		}
		g.elegir(g.cogida)
	}
	if g.cogida >= 0 {
		g.mover(g.cogida, g.en(e.Position))
	}
}

// DragEnd la suelta.
func (g *Degradado) DragEnd() {
	g.enfocar(g.cogida)
	g.arrastra, g.cogida = false, -1
	g.soltar()
}

func (g *Degradado) soltar() {
	if g.AlSoltar != nil {
		g.AlSoltar()
	}
}

// Arrastrando dice si hay una cogida.
func (g *Degradado) Arrastrando() bool { return g.arrastra }

// SinAtras: se arrastra hasta los lados.
func (g *Degradado) SinAtras() bool { return true }

// Cursor es la cruz: un toque añade un color.
func (g *Degradado) Cursor() desktop.Cursor { return desktop.CrosshairCursor }

func (g *Degradado) nombreDelPunto(i int) string {
	if g.Rotulo == nil || i >= len(g.Paradas) {
		return ""
	}
	return g.Rotulo(i, g.Paradas[i][0])
}

func (g *Degradado) tintaDelPunto(i int, v tema.Variante) (relleno, borde color.NRGBA) {
	borde = tema.Color("surface", v)
	if i == g.Elegida {
		borde = tema.Color("primary", v)
	}
	if i < len(g.Paradas) {
		p := g.Paradas[i]
		relleno = deCanales([3]float64{p[1], p[2], p[3]})
	}
	return relleno, borde
}

//nolint:exhaustive // de las ochenta teclas, cuatro tienen sentido aquí.
func (g *Degradado) teclaEnPunto(i int, k fyne.KeyName, paso float64) {
	if g.Inerte || i >= len(g.Paradas) {
		return
	}
	switch k {
	case fyne.KeyLeft:
		g.mover(i, g.Paradas[i][0]-paso)
	case fyne.KeyRight:
		g.mover(i, g.Paradas[i][0]+paso)
	case fyne.KeyDelete, fyne.KeyBackspace:
		g.quitar(i)
	}
}

func (g *Degradado) puntoEnfocado(i int) { g.elegir(i) }

func (g *Degradado) puntoTocado(en fyne.Position) { g.Tapped(&fyne.PointEvent{Position: en}) }

// CreateRenderer: la barra con su borde y los colores que se cogen.
func (g *Degradado) CreateRenderer() fyne.WidgetRenderer {
	r := &degradadoRenderer{g: g, borde: canvas.NewRectangle(color.Transparent)}
	r.borde.CornerRadius, r.borde.StrokeWidth = tema.RadioSM, tema.Borde
	r.barra = canvas.NewRaster(func(w, h int) image.Image { return dibujarDegradado(g.Paradas, w, h, g.Size().Width) })
	r.Refresh()
	return r
}

type degradadoRenderer struct {
	g     *Degradado
	barra *canvas.Raster
	borde *canvas.Rectangle
}

func (r *degradadoRenderer) MinSize() fyne.Size { return fyne.NewSize(0, r.g.AltoPara(0)) }
func (r *degradadoRenderer) Destroy()           {}

func (r *degradadoRenderer) Objects() []fyne.CanvasObject {
	objs := append(make([]fyne.CanvasObject, 0, 2+len(r.g.mandos)), r.barra, r.borde)
	for _, m := range r.g.mandos {
		objs = append(objs, m)
	}
	return objs
}

func (r *degradadoRenderer) Layout(t fyne.Size) {
	for _, o := range []fyne.CanvasObject{r.barra, r.borde} {
		o.Move(fyne.NewPos(margenCurva, 0))
		o.Resize(fyne.NewSize(max(1, t.Width-2*margenCurva), altoDegradado))
	}
	for i, m := range r.g.mandos {
		m.Resize(fyne.NewSquareSize(ladoPunto + 4))
		m.Move(fyne.NewPos(r.g.desde(i)-ladoPunto/2-2, altoDegradado+2))
	}
}

func (r *degradadoRenderer) Refresh() {
	r.borde.StrokeColor = tema.Color("border", tema.De(fyne.CurrentApp().Settings().ThemeVariant()))
	r.Layout(r.g.Size())
	for _, o := range r.Objects() {
		o.Refresh()
	}
}

// dibujarDegradado es la barra: los colores y, por donde son transparentes, un damero.
func dibujarDegradado(paradas []parada, w, h int, ancho float32) image.Image {
	m := image.NewNRGBA(image.Rect(0, 0, w, h))
	lado := max(1, int(math.Round(float64(cuadroDegradado*float32(w)/max(1, ancho)))))
	for x := range w {
		c := colorEntre(paradas, (float64(x)+0.5)/float64(w))
		for y := range h {
			fondo := 1.0
			if (x/lado+y/lado)%2 == 0 {
				fondo = 0.73
			}
			var p [3]float64
			for i := range p {
				p[i] = c[i+1]*c[4] + fondo*(1-c[4])
			}
			m.SetNRGBA(x, y, deCanales(p))
		}
	}
	return m
}
