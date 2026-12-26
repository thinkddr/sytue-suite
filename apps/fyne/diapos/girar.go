// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package diapos

import (
	"image"
	"image/draw"
	"math"
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// # Cajas giradas, volteadas, con sombra o con opacidad
//
// `SlideBox.rot` gira la caja alrededor de su centro (slides/girar.ts de la web, la
// propiedad `rotate` de CSS). Fyne no gira objetos, así que una caja girada se pinta como
// el navegador la compone: su contenido, pintado una vez con el pintor de software a la
// resolución de la pantalla (ui.Instantanea), y ese mapa girado (iconos.GirarImagen) en un
// `canvas.Raster` del tamaño de su envolvente. El raster lo genera a los píxeles que le
// toquen, así que no se pinta a una escala y se estira a otra (ver
// TestElEscenarioEscalaSinRasterizar). Aquí solo se PINTA girada: el editor de Fyne aún
// no la gira ni la redimensiona sobre sus ejes. El volteo, la sombra y la opacidad van por el
// mismo camino, sobre el mismo mapa.

// GiroDe es el giro de una caja tal y como se pinta, en [0, 360): 0 si no lleva o no es
// un número (`giroDe` de la web).
func GiroDe(c Caja) float64 {
	g := c.Giro
	if math.IsNaN(g) || math.IsInf(g, 0) {
		return 0
	}
	g = math.Round(math.Mod(math.Mod(g, 360)+360, 360)*1000) / 1000
	if g >= 360 {
		return 0
	}
	return g
}

// envolventeGirada es el rectángulo que ocupa en pantalla una caja de `tam` girada `grados`
// alrededor de su centro.
func envolventeGirada(tam fyne.Size, grados float64) fyne.Size {
	s, c := math.Sincos(grados * math.Pi / 180)
	w, h := float64(tam.Width), float64(tam.Height)
	return fyne.NewSize(float32(math.Abs(w*c)+math.Abs(h*s)), float32(math.Abs(w*s)+math.Abs(h*c)))
}

// aspecto es lo que se le hace al contenido de una caja una vez pintado: volteo, sombra,
// opacidad y giro, en el orden en que lo compone el navegador (`estiloContenido` va en el
// contenido y `rotate`, en el marco).
type aspecto struct {
	giro             float64
	volteoH, volteoV bool
	sombra           bool
	opacidad         float64
	// k es la escala del escenario: la sombra mide lo suyo en px del escenario.
	k float32
}

func aspectoDe(c Caja, k float32) aspecto {
	h, v := VolteoDe(c)
	return aspecto{giro: GiroDe(c), volteoH: h, volteoV: v, sombra: cierto(c.Sombra), opacidad: OpacidadDe(c), k: k}
}

func (a aspecto) deSerie() bool {
	return a.giro == 0 && !a.volteoH && !a.volteoV && !a.sombra && a.opacidad >= 1
}

// conAspecto pinta las primitivas de una caja (colocadas en `pos`, de tamaño `tam`) una vez
// y, sobre ese mapa centrado donde estaba la caja, hace lo que diga `a`: girar, voltear,
// sombra y opacidad. Sin nada que hacerle, las primitivas se quedan como están.
func conAspecto(objs []fyne.CanvasObject, pos fyne.Position, tam fyne.Size, a aspecto) []fyne.CanvasObject {
	if len(objs) == 0 || tam.Width <= 0 || tam.Height <= 0 || a.deSerie() {
		return objs
	}
	// La sombra asoma por fuera de la caja: el mapa lleva ese margen por los cuatro lados.
	var margen float32
	if a.sombra {
		margen = float32(math.Ceil(float64((sombraDY + 3*sombraDifuminado/2) * a.k)))
	}
	// Las primitivas vienen en coordenadas del escenario: se llevan a las del mapa.
	for _, o := range objs {
		o.Move(o.Position().Subtract(pos).AddXY(margen, margen))
	}
	lleno := tam.AddWidthHeight(2*margen, 2*margen)
	cont := container.NewWithoutLayout(objs...)
	cont.Resize(lleno)
	env := envolventeGirada(lleno, a.giro)
	g := &capaGirada{cont: cont, env: env, a: a}
	r := canvas.NewRaster(g.generar)
	r.ScaleMode = canvas.ImageScaleSmooth
	r.Resize(env)
	r.Move(pos.AddXY((tam.Width-env.Width)/2, (tam.Height-env.Height)/2))
	return []fyne.CanvasObject{r}
}

// capaGirada es el contenido de una caja con su aspecto, que se repinta solo si cambian los
// píxeles que pide el raster.
type capaGirada struct {
	cont *fyne.Container
	env  fyne.Size
	a    aspecto

	mu     sync.Mutex
	w, h   int
	ultimo image.Image
}

func (g *capaGirada) generar(w, h int) image.Image {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.ultimo != nil && g.w == w && g.h == h {
		return g.ultimo
	}
	esc := float32(1)
	if g.env.Width > 0 {
		esc = float32(w) / g.env.Width
	}
	g.w, g.h = w, h
	img := aNRGBA(ui.Instantanea(g.cont, esc))
	if g.a.volteoH || g.a.volteoV {
		img = voltearImagen(img, g.a.volteoH, g.a.volteoV)
	}
	if g.a.sombra {
		img = conSombra(img, float64(g.a.k*esc))
	}
	if g.a.opacidad < 1 {
		for i := 3; i < len(img.Pix); i += 4 {
			img.Pix[i] = uint8(redondoJS(float64(img.Pix[i]) * g.a.opacidad))
		}
	}
	g.ultimo = img
	if g.a.giro != 0 {
		g.ultimo = iconos.GirarImagen(img, g.a.giro)
	}
	return g.ultimo
}

// aNRGBA es la imagen en NRGBA, con el origen en (0, 0) y suya: se va a escribir encima.
func aNRGBA(img image.Image) *image.NRGBA {
	b := img.Bounds()
	n := image.NewNRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(n, n.Bounds(), img, b.Min, draw.Src)
	return n
}

// voltearImagen la refleja en horizontal, en vertical o en los dos.
func voltearImagen(img *image.NRGBA, h, v bool) *image.NRGBA {
	b := img.Bounds()
	n := image.NewNRGBA(b)
	for y := range b.Dy() {
		de := y
		if v {
			de = b.Dy() - 1 - y
		}
		fila := img.Pix[de*img.Stride : de*img.Stride+4*b.Dx()]
		if !h {
			copy(n.Pix[y*n.Stride:], fila)
			continue
		}
		for x := range b.Dx() {
			copy(n.Pix[y*n.Stride+4*x:], fila[4*(b.Dx()-1-x):4*(b.Dx()-x)])
		}
	}
	return n
}

// conSombra es el `drop-shadow` de la web: la silueta de la imagen, en la tinta al 35 %,
// difuminada y un poco más abajo, con la imagen encima. `k` son los px por px del escenario.
func conSombra(img *image.NRGBA, k float64) *image.NRGBA {
	b := img.Bounds()
	// DesenfocarImagen es de imágenes opacas: la silueta va como color, y vuelve a ser alfa.
	silueta := image.NewNRGBA(b)
	baja := int(redondoJS(sombraDY * k))
	for y := baja; y < b.Dy(); y++ {
		for x := range b.Dx() {
			silueta.Pix[silueta.PixOffset(x, y)] = uint8(int(img.Pix[img.PixOffset(x, y-baja)+3]) * sombraAlfa / 255) //nolint:gosec // G115: un alfa por otro entre 255 no pasa de 255
		}
	}
	// El `drop-shadow` de CSS lleva la desviación típica, la mitad del difuminado.
	fuera := ui.DesenfocarImagen(silueta, sombraDifuminado/2*k)
	for i := 0; i < len(fuera.Pix); i += 4 {
		fuera.Pix[i+3] = fuera.Pix[i]
		fuera.Pix[i], fuera.Pix[i+1], fuera.Pix[i+2] = tinta.R, tinta.G, tinta.B
	}
	draw.Draw(fuera, b, img, b.Min, draw.Over)
	return fuera
}
