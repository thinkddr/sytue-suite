// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"image"
	"image/color"
	"image/draw"
	"math"
	"slices"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/software"
	"github.com/srwiley/rasterx"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

/*
Cómo se ve un campo cambiado y sin guardar: encima del dibujo del documento, con su letra, su
color y su alineación, hasta que el motor lo dibuja de verdad.
*/

// El azul de lo elegido en una lista, con su letra blanca: los del motor al guardar.
var (
	fondoElegida = color.NRGBA{G: 0x33, B: 0x71, A: 255}
	tintaElegida = color.NRGBA{R: 255, G: 255, B: 255, A: 255}
)

// dibujar es lo que tapa el dibujo del documento, ya girado como el campo.
func (z *campoHoja) dibujar() fyne.CanvasObject {
	w, h := z.medidaDerecho()
	zoom := z.h.zoom
	tam := fyne.NewSize(float32(w*zoom), float32(h*zoom))
	// El borde del campo es del dibujo: se deja ver. El de un botón redondo va más adentro.
	borde := float32(zoom)
	if z.marcable() && z.s.Marca == "circulo" {
		borde *= 2
	}
	util := fyne.NewSize(max(tam.Width-2*borde, 0), max(tam.Height-2*borde, 0))
	fondo := canvas.NewRectangle(z.fondo())
	fondo.Resize(util)
	if z.s.Fondo == "" && (z.nuevo || z.s.Imagen != nil && !z.s.Imagen.Hay) {
		fondo.FillColor = color.Transparent // no hay nada que tapar
	}
	c := container.NewWithoutLayout(fondo)
	switch {
	case z.marcable():
		if z.s.Marca == "circulo" {
			fondo.CornerRadius = min(util.Width, util.Height) / 2
		}
		if quedaMarcado(z.x, z.s, z.r.valor(z.x)) {
			c.Add(z.marca(util))
		}
	case z.x.Tipo == "lista":
		z.dibujarLista(c, util)
	case z.s.Imagen != nil && z.r.cambiado(z.x):
		z.dibujarImagen(c, tam, borde)
	case z.x.Peine && z.x.MaxLongitud > 0:
		z.dibujarPeine(c, util)
	default:
		z.dibujarTexto(c, util)
	}
	c.Resize(util)
	var out fyne.CanvasObject = container.NewClip(c)
	if giro := z.giro(); giro != 0 {
		out = girado(c, util, giro)
	}
	out = enMargen(out, borde)
	if z.nuevo && z.s.Borde != "" {
		marco := canvas.NewRectangle(color.Transparent)
		marco.StrokeColor, marco.StrokeWidth = z.h.papel.tenir(colorDePapel(z.s.Borde, ColorPapel)), float32(zoom)
		if fondo.CornerRadius > 0 {
			marco.CornerRadius = min(tam.Width, tam.Height) / 2
		}
		out = container.NewStack(marco, out)
	}
	return out
}

func enMargen(o fyne.CanvasObject, m float32) fyne.CanvasObject {
	return container.New(ui.Margen{Izq: m, Arr: m, Der: m, Abj: m}, o)
}

// conLetraPropia dice si el campo declara su letra en /DA.
func (s SitioDeCampo) conLetraPropia() bool {
	return s.Fuente != "" || s.Negrita || s.Cursiva || s.Remate || s.AnchoFijo
}

// cara es la fuente que pide el /DA del campo; nil usa la normal de la suite.
func (s SitioDeCampo) cara() fyne.Resource {
	if !s.conLetraPropia() {
		return nil
	}
	return caraDe(letra{Negrita: s.Negrita, Cursiva: s.Cursiva, Remate: s.Remate, AnchoFijo: s.AnchoFijo})
}

func (z *campoHoja) medirTexto(s string, e tema.Escalon) float32 {
	if cara := z.s.cara(); cara != nil {
		m, _ := fyne.CurrentApp().Driver().RenderedTextSize(s, e.Tam, fyne.TextStyle{}, cara)
		return m.Width
	}
	return ui.Medir(s, e, ui.Normal).Width
}

// texto pone una línea en (x, y) con la fuente del campo.
func (z *campoHoja) texto(c *fyne.Container, s string, e tema.Escalon, tinta color.Color, x, y float32) {
	t := ui.Texto(s, e, ui.Normal, tinta)
	if cara := z.s.cara(); cara != nil {
		t.FontSource = cara
	}
	ui.ColocarTexto(t, e, x, y)
	c.Add(t)
}

func (z *campoHoja) dibujarTexto(c *fyne.Container, util fyne.Size) {
	s, alineacion := z.r.visible(z.x), z.x.Alineacion
	switch {
	case z.x.Contrasena:
		s = strings.Repeat("•", len([]rune(s)))
	case z.x.Tipo == "firma":
		return
	case z.x.Tipo == "boton":
		if z.s.Rotulo == nil {
			return // enseña una imagen, que se verá al guardar
		}
		s, alineacion = *z.s.Rotulo, 1
	}
	e := z.escalon(s)
	m := float32(z.h.zoom)
	lineas, y := []string{s}, (util.Height-e.Linea)/2
	if z.x.VariasLineas {
		lineas, y = renglonesDeConCara(s, e, util.Width-2*m, z.s.cara()), m
	}
	for i, l := range lineas {
		x, sobra := m, util.Width-2*m-z.medirTexto(l, e)
		switch alineacion {
		case 1:
			x += sobra / 2
		case 2:
			x += sobra
		}
		z.texto(c, l, e, z.tinta(), x, y+float32(i)*e.Linea)
	}
}

// dibujarPeine pone cada letra en medio de su casilla, con las divisiones entre ellas.
func (z *campoHoja) dibujarPeine(c *fyne.Container, util fyne.Size) {
	s := []rune(z.r.visible(z.x))
	casilla := util.Width / float32(z.x.MaxLongitud)
	tam := z.s.Tamano
	if tam <= 0 {
		_, h := z.medidaDerecho()
		tam = min(letraQueCabe(0, h, "", false), float64(casilla)/z.h.zoom*1.2)
	}
	e := tema.Escalon{Tam: float32(tam * z.h.zoom), Linea: float32(1.15 * tam * z.h.zoom)}
	for i := range z.x.MaxLongitud {
		x := float32(i) * casilla
		if i > 0 {
			raya := canvas.NewRectangle(color.NRGBA{A: 77})
			raya.Move(fyne.NewPos(x, 0))
			raya.Resize(fyne.NewSize(tema.Borde, util.Height))
			c.Add(raya)
		}
		if i < len(s) {
			letra := string(s[i])
			z.texto(c, letra, e, z.tinta(), x+(casilla-z.medirTexto(letra, e))/2, (util.Height-e.Linea)/2)
		}
	}
}

// dibujarLista pone las opciones, desde la primera si caben o desde la primera elegida si no.
func (z *campoHoja) dibujarLista(c *fyne.Container, util fyne.Size) {
	e := z.escalon("")
	if z.s.Tamano <= 0 {
		e = tema.Escalon{Tam: float32(12 * z.h.zoom), Linea: float32(1.15 * 12 * z.h.zoom)}
	}
	elegidas := strings.Split(z.r.valor(z.x), "\n")
	desde := 0
	if caben := int(util.Height / e.Linea); len(z.x.Opciones) > caben {
		primera := slices.IndexFunc(z.x.Opciones, func(o string) bool { return slices.Contains(elegidas, o) })
		desde = max(min(primera, len(z.x.Opciones)-caben), 0)
	}
	for i, o := range z.x.Opciones[desde:] {
		y, tinta := float32(i)*e.Linea, z.tinta()
		if y >= util.Height {
			break
		}
		if slices.Contains(elegidas, o) {
			barra := canvas.NewRectangle(z.h.papel.tenir(fondoElegida))
			barra.Move(fyne.NewPos(0, y))
			barra.Resize(fyne.NewSize(util.Width, e.Linea))
			c.Add(barra)
			tinta = z.h.papel.tenir(tintaElegida)
		}
		z.texto(c, o, e, tinta, float32(z.h.zoom), y)
	}
}

// loQuePide es lo que se ve, con los campos resaltados, en uno vacío en el que no se escribe.
func (z *campoHoja) loQuePide(v tema.Variante) fyne.CanvasObject {
	switch {
	case z.p.sinResaltar:
	case z.x.Tipo == "firma":
		return z.rotuloDeFirma(v)
	case z.s.Imagen != nil && !z.seDibuja() && !z.r.hayImagen(z.x):
		return z.iconoDeImagen(v)
	}
	return nil
}

// rotuloDeFirma es el «Firmar aquí» de un campo de firma vacío.
func (z *campoHoja) rotuloDeFirma(v tema.Variante) fyne.CanvasObject {
	c := RectEnSVG(z.h.pagina, z.s.Rect)
	tam := float32(min(12, c.Alto*0.6) * z.h.zoom)
	e := tema.Escalon{Tam: tam, Linea: 1.15 * tam}
	s := z.p.t("pdf.fields.signHere")
	util := fyne.NewSize(float32(c.Ancho*z.h.zoom), float32(c.Alto*z.h.zoom))
	k := container.NewWithoutLayout()
	t := ui.Texto(s, e, ui.Normal, tema.Color("accent-text", sobreElPapel(z.h.papel, v)))
	ui.ColocarTexto(t, e, (util.Width-ui.Medir(s, e, ui.Normal).Width)/2, (util.Height-e.Linea)/2)
	k.Add(t)
	if z.h.giro != 0 {
		return girado(k, util, z.h.giro)
	}
	return container.NewClip(k)
}

// marcasDeCampo son los dibujos de una casilla marcada, en una caja de 24 de lado.
var marcasDeCampo = map[string][][2]float64{
	"uve":      {{3, 13}, {6, 10}, {10, 15}, {18, 4}, {21, 6}, {10.5, 20.5}},
	"aspa":     {{4, 7}, {7, 4}, {12, 9}, {17, 4}, {20, 7}, {15, 12}, {20, 17}, {17, 20}, {12, 15}, {7, 20}, {4, 17}, {9, 12}},
	"rombo":    {{12, 3}, {21, 12}, {12, 21}, {3, 12}},
	"cuadrado": {{4, 4}, {20, 4}, {20, 20}, {4, 20}},
	"estrella": estrella(5, 10, 4.2),
}

func estrella(puntas int, fuera, dentro float64) [][2]float64 {
	out := make([][2]float64, 2*puntas)
	for i := range out {
		r := fuera
		if i%2 == 1 {
			r = dentro
		}
		a := math.Pi*float64(i)/float64(puntas) - math.Pi/2
		out[i] = [2]float64{12 + r*math.Cos(a), 12.5 + r*math.Sin(a)}
	}
	return out
}

// marca es la de la casilla, en medio de ella.
func (z *campoHoja) marca(util fyne.Size) fyne.CanvasObject {
	lado := min(util.Width, util.Height)
	pos := fyne.NewPos((util.Width-lado)/2, (util.Height-lado)/2)
	if z.s.Marca == "circulo" {
		o := canvas.NewCircle(z.tinta())
		o.Move(pos.AddXY(lado/4, lado/4))
		o.Resize(fyne.NewSize(lado/2, lado/2))
		return o
	}
	puntos, ok := marcasDeCampo[z.s.Marca]
	if !ok {
		puntos = marcasDeCampo["uve"]
	}
	tinta := z.tinta()
	o := canvas.NewRaster(func(w, h int) image.Image {
		p := nuevoPincel(w, h, float64(w)/24, 0, 0)
		p.poligono(puntos, tinta)
		return p.img
	})
	o.Move(pos)
	o.Resize(fyne.NewSize(lado, lado))
	return o
}

// poligono es un `<polygon>` relleno.
func (p pincel) poligono(puntos [][2]float64, c color.Color) {
	b := p.img.Bounds()
	f := rasterx.NewFiller(b.Dx(), b.Dy(), rasterx.NewScannerGV(b.Dx(), b.Dy(), p.img, b))
	f.SetColor(c)
	f.Start(p.punto(puntos[0][0], puntos[0][1]))
	for _, q := range puntos[1:] {
		f.Line(p.punto(q[0], q[1]))
	}
	f.Stop(true)
	f.Draw()
}

// girado pinta `o` aparte y lo entrega girado esos grados con el reloj: Fyne no gira nada.
func girado(o fyne.CanvasObject, tam fyne.Size, grados int) fyne.CanvasObject {
	var hecha image.Image
	r := canvas.NewRaster(func(w, h int) image.Image {
		if hecha != nil && hecha.Bounds().Dx() == w && hecha.Bounds().Dy() == h {
			return hecha
		}
		ancho := w
		if grados%180 != 0 {
			ancho = h
		}
		lienzo := image.NewRGBA(image.Rect(0, 0, w, h))
		draw.Draw(lienzo, lienzo.Bounds(), girarImagen(software.RenderOffscreen(o, tam, float32(ancho)/tam.Width, nil).Image, grados), image.Point{}, draw.Src)
		hecha = lienzo
		return hecha
	})
	r.ScaleMode = canvas.ImageScalePixels
	return r
}
