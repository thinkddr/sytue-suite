// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package dibujo

import (
	"image"
	"image/color"
	"image/draw"
	"math"
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/office/escena"
	"git.sytue.eu/sytue/one/apps/nucleo/pdfdoc"
	"git.sytue.eu/sytue/one/apps/nucleo/tokens"
)

// Envolvente es el rectángulo que ocupa en pantalla una caja de `tam` girada `grados`
// alrededor de su centro.
func Envolvente(tam fyne.Size, grados float64) fyne.Size {
	s, c := math.Sincos(grados * math.Pi / 180)
	w, h := float64(tam.Width), float64(tam.Height)
	return fyne.NewSize(float32(math.Abs(w*c)+math.Abs(h*s)), float32(math.Abs(w*s)+math.Abs(h*c)))
}

// Aspecto es lo que se le hace al contenido de una caja una vez pintado: volteo, sombra,
// opacidad y giro, en el orden en que lo compone el navegador (`estiloContenido` va en el
// contenido y `rotate`, en el marco).
type Aspecto struct {
	Giro             float64
	VolteoH, VolteoV bool
	Sombra           bool
	// Resplandor («8 #2563EB») y Suave, el radio de los bordes suaves, son los de escena/efectos.go.
	Resplandor string
	Suave      float64
	// Reflejo («55 4») es la copia del revés que asoma por debajo.
	Reflejo string
	// Interior («5 4 45») y Bisel («circle 6») se pintan dentro de la caja.
	Interior, Bisel string
	Opacidad        float64
	// K es la escala con la que se pinta: la sombra mide lo suyo en px sin ella.
	K float32
}

// La sombra: hacia abajo, difuminada, de la tinta al 35 %. Es una sola en toda la suite (px
// del escenario); el .pptx lleva la misma.
const (
	// tinta es el gris de la sombra: `#0A0A0A`.
	tinta = 0x0A

	sombraDY         = 4
	sombraDifuminado = 8
	SombraAlfa       = 0x59
)

func (a Aspecto) deSerie() bool {
	return a.Giro == 0 && !a.VolteoH && !a.VolteoV && !a.Sombra && a.Resplandor == "" && a.Suave == 0 && a.Reflejo == "" && a.Interior == "" && a.Bisel == "" && a.Opacidad >= 1
}

// Aplicar pinta las primitivas de una caja (colocadas en `pos`, de tamaño `tam`) una vez
// y, sobre ese mapa centrado donde estaba la caja, hace lo que diga `a`: girar, voltear,
// sombra y opacidad. Sin nada que hacerle, las primitivas se quedan como están.
func Aplicar(objs []fyne.CanvasObject, pos fyne.Position, tam fyne.Size, a Aspecto) []fyne.CanvasObject {
	if len(objs) == 0 || tam.Width <= 0 || tam.Height <= 0 || a.deSerie() {
		return objs
	}
	// La sombra asoma por fuera de la caja: el mapa lleva ese margen por los cuatro lados.
	var margen float32
	if a.Sombra {
		margen = float32(math.Ceil(float64((sombraDY + 3*sombraDifuminado/2) * a.K)))
	}
	if r, ok := escena.LeerResplandor(a.Resplandor); ok { // dos halos, cada uno con la mitad del radio
		margen = max(margen, float32(math.Ceil(float64(3*float32(r.Radio)*a.K))))
	}
	if r, ok := escena.LeerReflejo(a.Reflejo); ok {
		margen = max(margen, float32(math.Ceil(float64(tam.Height*float32(r.Parte)/100+float32(r.Distancia)*a.K))))
	}
	// Las primitivas vienen en coordenadas del escenario: se llevan a las del mapa.
	for _, o := range objs {
		o.Move(o.Position().Subtract(pos).AddXY(margen, margen))
	}
	lleno := tam.AddWidthHeight(2*margen, 2*margen)
	cont := container.NewWithoutLayout(objs...)
	cont.Resize(lleno)
	env := Envolvente(lleno, a.Giro)
	g := &capaGirada{cont: cont, env: env, a: a, margen: margen}
	r := canvas.NewRaster(g.generar)
	r.ScaleMode = canvas.ImageScaleSmooth
	r.Resize(env)
	r.Move(pos.AddXY((tam.Width-env.Width)/2, (tam.Height-env.Height)/2))
	return []fyne.CanvasObject{r}
}

// capaGirada es el contenido de una caja con su Aspecto, que se repinta solo si cambian los
// píxeles que pide el raster.
type capaGirada struct {
	cont *fyne.Container
	env  fyne.Size
	a    Aspecto
	// margen es lo que el mapa asoma alrededor de la caja.
	margen float32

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
	if g.a.VolteoH || g.a.VolteoV {
		img = voltearImagen(img, g.a.VolteoH, g.a.VolteoV)
	}
	k := float64(g.a.K * esc)
	pdfdoc.SombrasDentro(img, escena.SombrasDentro(g.a.Interior, g.a.Bisel), k)
	if g.a.Suave > 0 {
		img = conBordesSuaves(img, g.a.Suave/2*k)
	}
	reflejar := g.reflejo(img, esc)
	if r, ok := escena.LeerResplandor(g.a.Resplandor); ok {
		c, _ := tokens.ParseColor(r.Color) // lo acaba de mirar la expresión
		for range 2 {                      // los dos `drop-shadow` de la web
			img = conHalo(img, 0, float64(r.Radio)/2*k, c, 255)
		}
	}
	if g.a.Sombra {
		img = ConSombra(img, k)
	}
	reflejar(img)
	if g.a.Opacidad < 1 {
		for i := 3; i < len(img.Pix); i += 4 {
			img.Pix[i] = uint8(Redondo(float64(img.Pix[i]) * g.a.Opacidad))
		}
	}
	g.ultimo = img
	if g.a.Giro != 0 {
		g.ultimo = iconos.GirarImagen(img, g.a.Giro)
	}
	return g.ultimo
}

// reflejo saca el de la caja tal como está —sin el resplandor ni la sombra— y devuelve quien lo pone
// debajo de ella. `esc` son los píxeles por unidad.
func (g *capaGirada) reflejo(img *image.NRGBA, esc float32) func(*image.NRGBA) {
	r, ok := escena.LeerReflejo(g.a.Reflejo)
	if !ok {
		return func(*image.NRGBA) {}
	}
	b, m := img.Bounds(), int(Redondo(float64(g.margen*esc)))
	caja := image.Rect(b.Min.X, b.Min.Y+m, b.Max.X, b.Max.Y-m)
	copia := r.De(img.SubImage(caja))
	en := image.Pt(b.Min.X, caja.Max.Y+int(Redondo(float64(float32(r.Distancia)*g.a.K*esc))))
	return func(img *image.NRGBA) {
		draw.Draw(img, copia.Rect.Add(en), copia, image.Point{}, draw.Over)
	}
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

// ConSombra es el `drop-shadow` de la web: la silueta de la imagen, en la tinta al 35 %,
// difuminada y un poco más abajo, con la imagen encima. `k` son los px por px del escenario.
func ConSombra(img *image.NRGBA, k float64) *image.NRGBA {
	// El `drop-shadow` de CSS lleva la desviación típica, la mitad del difuminado.
	return conHalo(img, int(Redondo(sombraDY*k)), sombraDifuminado/2*k, color.NRGBA{tinta, tinta, tinta, 255}, SombraAlfa)
}

// conHalo pone debajo de la imagen su silueta: de un color, con esa opacidad, `baja` px más abajo y
// difuminada con esa desviación típica.
func conHalo(img *image.NRGBA, baja int, sigma float64, c color.NRGBA, alfa int) *image.NRGBA {
	b := img.Bounds()
	// DesenfocarImagen es de imágenes opacas: la silueta va como color, y vuelve a ser alfa.
	silueta := image.NewNRGBA(b)
	for y := baja; y < b.Dy(); y++ {
		for x := range b.Dx() {
			silueta.Pix[silueta.PixOffset(x, y)] = uint8(int(img.Pix[img.PixOffset(x, y-baja)+3]) * alfa / 255) //nolint:gosec // G115: un alfa por otro entre 255 no pasa de 255
		}
	}
	fuera := ui.DesenfocarImagen(silueta, sigma)
	for i := 0; i < len(fuera.Pix); i += 4 {
		fuera.Pix[i+3] = fuera.Pix[i]
		fuera.Pix[i], fuera.Pix[i+1], fuera.Pix[i+2] = c.R, c.G, c.B
	}
	draw.Draw(fuera, b, img, b.Min, draw.Over)
	return fuera
}

// conBordesSuaves deja de la imagen la mitad de dentro de su borde difuminado (`filtroSuave`).
func conBordesSuaves(img *image.NRGBA, sigma float64) *image.NRGBA {
	b := img.Bounds()
	aire := int(math.Ceil(3 * sigma)) // el borde del mapa también es un borde
	silueta := image.NewNRGBA(image.Rect(0, 0, b.Dx()+2*aire, b.Dy()+2*aire))
	for y := range b.Dy() {
		for x := range b.Dx() {
			silueta.Pix[silueta.PixOffset(x+aire, y+aire)] = img.Pix[img.PixOffset(b.Min.X+x, b.Min.Y+y)+3]
		}
	}
	borrosa := ui.DesenfocarImagen(silueta, sigma)
	out := aNRGBA(img)
	for y := range b.Dy() {
		for x := range b.Dx() {
			a := &out.Pix[out.PixOffset(x, y)+3]
			dentro := max(0, 2*int(borrosa.Pix[borrosa.PixOffset(x+aire, y+aire)])-255)
			*a = uint8(int(*a) * dentro / 255) //nolint:gosec // G115: un alfa por otro entre 255 no pasa de 255
		}
	}
	return out
}
