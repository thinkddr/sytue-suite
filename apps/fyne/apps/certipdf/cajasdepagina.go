// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"image"
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

/*
Las cajas que tiene puestas cada página —lo que se ve de ella, por dónde se corta, hasta dónde
llega la sangre y dónde está lo suyo—, dibujadas encima: `CajasDePagina` de
`ReglasDelVisor.tsx`. Son de cómo se mira el documento, como las reglas.
*/

// Los nombres con que las conoce el motor; la primera es la que no se escribe.
const (
	cajaRecorte  = "recorte"
	cajaCorte    = "corte"
	cajaSangrado = "sangrado"
	cajaArte     = "arte"
)

// aspectoDeCaja es cómo se ve una: su color, sus rayas —cuánto se pinta y cuánto no, en
// píxeles— y en qué esquina va su nombre. No se distinguen solo por el color.
type aspectoDeCaja struct {
	caja          string
	color         color.NRGBA
	rayas         []float32
	derecha, bajo bool
}

// cajasDePagina son las cuatro, en el orden en que se ofrecen (`CAJAS_DE_PAGINA`).
var cajasDePagina = []aspectoDeCaja{
	{caja: cajaRecorte, color: color.NRGBA{R: 0xb2, G: 0x6a, A: 0xff}, rayas: []float32{12, 4, 2, 4}},
	{caja: cajaCorte, color: color.NRGBA{R: 0x2e, G: 0x9e, B: 0x4f, A: 0xff}, derecha: true},
	{caja: cajaSangrado, color: color.NRGBA{R: 0x2f, G: 0x7f, B: 0xe0, A: 0xff}, rayas: []float32{8, 4}, bajo: true},
	{caja: cajaArte, color: color.NRGBA{R: 0xd6, G: 0x45, B: 0x45, A: 0xff}, rayas: []float32{2, 3}, derecha: true, bajo: true},
}

// rotuloDeCaja es la clave de su nombre.
func rotuloDeCaja(caja string) string { return "pdf.crop.box." + caja }

// conCajas dice si alguna página tiene alguna puesta.
func (p *Pantalla) conCajas() bool {
	if p.Contenido == nil {
		return false
	}
	for _, x := range p.Contenido.Paginas {
		if len(x.Cajas) > 0 {
			return true
		}
	}
	return false
}

// grosorDeCaja es el de su raya, centrada en el borde.
const grosorDeCaja float32 = 2

// cajaPuesta es una sobre su página.
type cajaPuesta struct {
	aspectoDeCaja
	sitio CajaSVG
	// lados son arriba, abajo, izquierda y derecha: cuatro tiras, que un dibujo del tamaño de
	// la página costaría su memoria entera.
	lados  [4]*canvas.Raster
	fondo  *canvas.Rectangle
	nombre *canvas.Text
	rotulo string
}

// cajasPuestas son las de una página, con su nombre ya traducido.
func (p *Pantalla) cajasPuestas(pag Pagina) []*cajaPuesta {
	if !p.medidas.Cajas || p.giro != 0 {
		return nil
	}
	v := sobreElPapel(p.papel, tema.De(fyne.CurrentApp().Settings().ThemeVariant()))
	var out []*cajaPuesta
	for _, a := range cajasDePagina {
		suya, hay := pag.Cajas[a.caja]
		if !hay {
			continue
		}
		c := &cajaPuesta{
			aspectoDeCaja: a, sitio: RectEnSVG(pag, suya), rotulo: p.t(rotuloDeCaja(a.caja)),
			fondo:  canvas.NewRectangle(tema.Color("surface", v)),
			nombre: ui.Texto("", tema.Texto2XS, ui.Normal, tema.Color("text", v)),
		}
		c.fondo.StrokeColor, c.fondo.StrokeWidth = a.color, tema.Borde
		for i := range c.lados {
			c.lados[i] = canvas.NewRaster(c.raya)
			c.lados[i].ScaleMode = canvas.ImageScalePixels
		}
		out = append(out, c)
	}
	return out
}

func (c *cajaPuesta) objetos() []fyne.CanvasObject {
	return []fyne.CanvasObject{c.lados[0], c.lados[1], c.lados[2], c.lados[3], c.fondo, c.nombre}
}

// raya dibuja un lado, tumbado o de pie, a los píxeles que pide el lienzo.
func (c *cajaPuesta) raya(w, h int) image.Image {
	img := image.NewNRGBA(image.Rect(0, 0, max(w, 1), max(h, 1)))
	largo, fino := w, h
	if h > w {
		largo, fino = h, w
	}
	pixel := float32(max(fino, 1)) / grosorDeCaja
	for i := range largo {
		if !c.pinta(float32(i) / pixel) {
			continue
		}
		for j := range fino {
			x, y := i, j
			if h > w {
				x, y = j, i
			}
			img.SetNRGBA(x, y, c.color)
		}
	}
	return img
}

// pinta dice si a esa distancia del principio del lado hay raya o hueco.
func (c *cajaPuesta) pinta(en float32) bool {
	var vuelta float32
	for _, x := range c.rayas {
		vuelta += x
	}
	if vuelta == 0 {
		return true
	}
	en -= float32(int(en/vuelta)) * vuelta
	for i, x := range c.rayas {
		if en < x {
			return i%2 == 0
		}
		en -= x
	}
	return false
}

// colocar la lleva a su sitio en una hoja de ese tamaño. La sangre puede salirse de lo que se
// ve; el nombre, no.
func (c *cajaPuesta) colocar(zoom float64, hoja fyne.Size) {
	const g = grosorDeCaja
	x0, y0 := float32(c.sitio.X*zoom), float32(c.sitio.Y*zoom)
	x1, y1 := x0+float32(c.sitio.Ancho*zoom), y0+float32(c.sitio.Alto*zoom)
	poner := func(o fyne.CanvasObject, x, y, w, h float32) {
		o.Move(fyne.NewPos(x, y))
		o.Resize(fyne.NewSize(max(w, 0), max(h, 0)))
	}
	poner(c.lados[0], x0-g/2, y0-g/2, x1-x0+g, g)
	poner(c.lados[1], x0-g/2, y1-g/2, x1-x0+g, g)
	poner(c.lados[2], x0-g/2, y0-g/2, g, y1-y0+g)
	poner(c.lados[3], x1-g/2, y0-g/2, g, y1-y0+g)

	x0, y0, x1, y1 = max(x0, 0), max(y0, 0), min(x1, hoja.Width), min(y1, hoja.Height)
	relleno := tema.Espacio(1) + tema.Borde
	ancho := ui.Truncar(c.nombre, c.rotulo, tema.Texto2XS, ui.Normal, max((x1-x0)/2-2*relleno, 0)) + 2*relleno
	alto := tema.Texto2XS.Linea + 2*tema.Borde
	x, y := x0, y0
	if c.derecha {
		x = x1 - ancho
	}
	if c.bajo {
		y = y1 - alto
	}
	poner(c.fondo, x, y, ancho, alto)
	poner(c.nombre, x+relleno, y+tema.Borde, ancho-2*relleno, tema.Texto2XS.Linea)
}
