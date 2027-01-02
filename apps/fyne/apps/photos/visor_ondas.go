// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"image"
	"image/color"
	"math"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/nucleo/trazo"
)

// VisorDeOndas enseña las de una foto (`Ondas` de MandoDeFiltro.tsx), con un círculo en las que
// ya se quitan. Cada una sale dos veces, a los dos lados del centro. Con el teclado están el
// botón de añadir y sus deslizadores.
type VisorDeOndas struct {
	widget.BaseWidget
	// AlTocar recibe dónde, de 0 a 1.
	AlTocar func(en punto)
	Inerte  bool

	espectro *image.NRGBA
	cuantas  float64
	// puestas son u, v, radio, u, v…, en ondas de lado a lado; abierta, la que se retoca.
	puestas []float64
	abierta int
}

var (
	_ fyne.Widget        = (*VisorDeOndas)(nil)
	_ fyne.Tappable      = (*VisorDeOndas)(nil)
	_ desktop.Cursorable = (*VisorDeOndas)(nil)
)

// NuevoVisorDeOndas lo crea vacío.
func NuevoVisorDeOndas() *VisorDeOndas {
	x := &VisorDeOndas{abierta: -1}
	x.ExtendBaseWidget(x)
	return x
}

// Poner cambia lo que enseña. Sin espectro es que aún se está contando.
func (x *VisorDeOndas) Poner(espectro *image.NRGBA, cuantas float64, puestas []float64, abierta int) {
	x.espectro, x.cuantas, x.puestas, x.abierta = espectro, cuantas, puestas, abierta
	x.Refresh()
}

// AltoPara: es cuadrado.
func (x *VisorDeOndas) AltoPara(ancho float32) float32 { return ancho }

// Cursor es la cruz.
func (x *VisorDeOndas) Cursor() desktop.Cursor { return desktop.CrosshairCursor }

// Tapped elige la onda de ahí.
func (x *VisorDeOndas) Tapped(e *fyne.PointEvent) {
	if lado := float64(x.Size().Width); x.AlTocar != nil && !x.Inerte && x.espectro != nil && lado > 0 {
		x.AlTocar(punto{float64(e.Position.X) / lado, float64(e.Position.Y) / lado})
	}
}

const (
	// cercaDeOnda es lo que se busca alrededor de donde se toca, en píxeles del espectro: con el
	// dedo no se acierta con un punto de uno.
	cercaDeOnda = 6
	// radioDeOnda es el del círculo más pequeño que se dibuja, y toqueDeOnda, a cuánto de su
	// centro se coge, en partes del lado.
	radioDeOnda = 1.0 / 60
	toqueDeOnda = 0.03
)

// ondaEn es la más fuerte de alrededor de ese sitio, de 0 a 1 (`editor/espectro.ts`).
func ondaEn(espectro *image.NRGBA, cuantas float64, en punto) punto {
	n := espectro.Rect.Dx()
	entre := func(v int) int { return min(n-1, max(0, v)) }
	cx, cy := entre(int(math.Floor(en[0]*float64(n)))), entre(int(math.Floor(en[1]*float64(n))))
	mejor, suya := image.Pt(cx, cy), -1.0
	for y := entre(cy - cercaDeOnda); y <= entre(cy+cercaDeOnda); y++ {
		for x := entre(cx - cercaDeOnda); x <= entre(cx+cercaDeOnda); x++ {
			lejos := math.Hypot(float64(x-cx), float64(y-cy))
			// A igual fuerza, la de más cerca.
			if v := float64(espectro.NRGBAAt(x, y).R) - lejos; lejos <= cercaDeOnda && v > suya {
				suya, mejor = v, image.Pt(x, y)
			}
		}
	}
	onda := func(v int) float64 { return redondeado((float64(v) - float64(n)/2) / float64(n) * cuantas) }
	return punto{onda(mejor.X), onda(mejor.Y)}
}

// sitioDeOnda es dónde se ve una, de 0 a 1.
func sitioDeOnda(cuantas float64, onda punto) punto {
	return punto{onda[0]/cuantas + 0.5, onda[1]/cuantas + 0.5}
}

// puestaEn es la que ya se quita y se ve ahí, o −1.
func (x *VisorDeOndas) puestaEn(en punto) int {
	for i := 0; i+2 < len(x.puestas); i += 3 {
		for _, lado := range []float64{1, -1} {
			c := sitioDeOnda(x.cuantas, punto{lado * x.puestas[i], lado * x.puestas[i+1]})
			if math.Hypot(c[0]-en[0], c[1]-en[1]) <= max(toqueDeOnda, x.puestas[i+2]/x.cuantas) {
				return i / 3
			}
		}
	}
	return -1
}

// CreateRenderer: el espectro y, encima, los círculos.
func (x *VisorDeOndas) CreateRenderer() fyne.WidgetRenderer {
	r := &ondasRenderer{x: x, fondo: canvas.NewRectangle(color.Transparent), foto: canvas.NewImageFromImage(nil)}
	r.foto.FillMode, r.fondo.CornerRadius = canvas.ImageFillStretch, tema.RadioSM
	r.circulos = canvas.NewRaster(func(w, h int) image.Image { return x.dibujar(w, h) })
	r.Refresh()
	return r
}

type ondasRenderer struct {
	x        *VisorDeOndas
	fondo    *canvas.Rectangle
	foto     *canvas.Image
	circulos *canvas.Raster
}

func (r *ondasRenderer) MinSize() fyne.Size { return fyne.NewSize(0, 0) }
func (r *ondasRenderer) Destroy()           {}

func (r *ondasRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.fondo, r.foto, r.circulos}
}

func (r *ondasRenderer) Layout(t fyne.Size) {
	for _, o := range r.Objects() {
		o.Resize(t)
	}
}

func (r *ondasRenderer) Refresh() {
	r.fondo.FillColor = tema.Color("bg-subtle", tema.De(fyne.CurrentApp().Settings().ThemeVariant()))
	if r.foto.Hidden = r.x.espectro == nil; !r.foto.Hidden {
		r.foto.Image = r.x.espectro
	}
	r.circulos.Hidden = r.foto.Hidden
	for _, o := range r.Objects() {
		o.Refresh()
	}
}

// dibujar pone los círculos en una imagen de w×h píxeles.
func (x *VisorDeOndas) dibujar(w, h int) *image.RGBA {
	p := &pluma{Pluma: trazo.Nueva(w, h), escala: 1}
	if ancho := x.Size().Width; ancho > 0 {
		p.escala = float32(w) / ancho
	}
	for i := 0; i+2 < len(x.puestas); i += 3 {
		tinta := color.NRGBA{R: 255, G: 255, B: 255, A: 255}
		if i/3 == x.abierta {
			tinta = tema.Color("primary", tema.De(fyne.CurrentApp().Settings().ThemeVariant()))
		}
		for _, lado := range []float64{1, -1} {
			c := sitioDeOnda(x.cuantas, punto{lado * x.puestas[i], lado * x.puestas[i+1]})
			e := elipse{x: c[0] * float64(w), y: c[1] * float64(h), k: punto{float64(w), float64(h)}}
			e.rx = max(radioDeOnda, x.puestas[i+2]/x.cuantas)
			e.ry = e.rx
			borde := e.borde()
			linea := make([][2]float32, len(borde))
			for j, q := range borde {
				linea[j] = [2]float32{float32(q[0]), float32(q[1])}
			}
			p.trazar(linea, 2*p.escala, tinta, false)
		}
	}
	return p.Img
}
