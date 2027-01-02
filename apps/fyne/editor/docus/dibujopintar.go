// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package docus

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/color"
	"image/png"
	"log/slog"
	"math"
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/software"
	"golang.org/x/image/draw"
	"golang.org/x/image/math/f64"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/office/escena"
)

// La escena de un dibujo (`nucleo/office/escena`) pintada a un mapa de bits: en el folio, en
// el lienzo de su editor y en la imagen de respaldo que leen los ficheros exportados.

// escenas son las ya leídas, por su `data-escena`: la maqueta las pregunta en cada tecla.
var escenas = struct {
	mu sync.Mutex
	m  map[string]*escena.Escena
}{m: map[string]*escena.Escena{}}

// escenaLeida es la escena saneada, o nil si no se entiende (rota, o de una versión que este
// editor aún no conoce).
func escenaLeida(cruda string) *escena.Escena {
	if cruda == "" {
		return nil
	}
	escenas.mu.Lock()
	defer escenas.mu.Unlock()
	e, ok := escenas.m[cruda]
	if !ok {
		e, _ = escena.Leer(cruda)
		if len(escenas.m) >= 128 {
			clear(escenas.m)
		}
		escenas.m[cruda] = e
	}
	return e
}

// pintarEscena pinta la escena a w × h píxeles sobre transparente. `tinta` es la de lo que no
// fija color. Va en el hilo de la interfaz: los renglones con emoji o letras que la fuente de
// la casa no trae los pinta Fyne.
func pintarEscena(e *escena.Escena, tinta color.NRGBA, w, h int) (img *image.RGBA) {
	if w <= 0 || h <= 0 {
		return nil
	}
	img = image.NewRGBA(image.Rect(0, 0, w, h))
	defer func() {
		// El rasterizador revienta con lo que no sabe leer: mejor un dibujo a medias que
		// llevarse el documento por delante.
		if r := recover(); r != nil {
			slog.Warn("docus: un trozo del dibujo no se puede pintar", "motivo", r)
		}
	}()
	aPixeles := escena.Matriz{float64(w) / e.Ancho, 0, 0, float64(h) / e.Alto, 0, 0}
	for _, p := range escena.Partes(e, hexDe(tinta)) {
		switch {
		case p.SVG != "":
			pintarVector(img, p, aPixeles)
		case p.Imagen != "":
			pintarImagen(img, p, aPixeles)
		default:
			pintarRenglon(img, p, aPixeles)
		}
	}
	return img
}

// pintarVector rasteriza la figura en su recuadro de píxeles y no en todo el lienzo: con
// sesenta objetos es la diferencia entre seguir al ratón y no.
func pintarVector(dst *image.RGBA, p escena.Parte, aPixeles escena.Matriz) {
	sx, sy, c := aPixeles[0], aPixeles[3], p.Caja
	r := image.Rect(
		int(math.Floor(c.X*sx))-1, int(math.Floor(c.Y*sy))-1,
		int(math.Ceil((c.X+c.W)*sx))+1, int(math.Ceil((c.Y+c.H)*sy))+1,
	).Intersect(dst.Bounds())
	if r.Empty() {
		return
	}
	trozo := escena.Rect{X: float64(r.Min.X) / sx, Y: float64(r.Min.Y) / sy, W: float64(r.Dx()) / sx, H: float64(r.Dy()) / sy}
	draw.Draw(dst, r, iconos.RasterizarSVG([]byte(p.Documento(trozo)), r.Dx(), r.Dy()), image.Point{}, draw.Over)
}

// pintarImagen encaja la imagen en su caja, centrada y sin deformarla (`xMidYMid meet`). Una
// de fuera (http) no se pide: ver [imagenDe].
func pintarImagen(dst *image.RGBA, p escena.Parte, aPixeles escena.Matriz) {
	src := imagenDe(p.Imagen)
	if src == nil || src.Bounds().Empty() {
		return
	}
	b := src.Bounds()
	iw, ih := float64(b.Dx()), float64(b.Dy())
	k := min(p.W/iw, p.H/ih)
	local := escena.Matriz{k, 0, 0, k, (p.W - iw*k) / 2, (p.H - ih*k) / 2}
	transformar(dst, src, aPixeles.Por(p.M).Por(local), p.Opacidad)
}

// pintarRenglon escribe con Fyne el texto que no se pudo pasar a contornos.
func pintarRenglon(dst *image.RGBA, p escena.Parte, aPixeles escena.Matriz) {
	col, ok := editor.Hex(p.Color)
	if !ok {
		return
	}
	peso := ui.Normal
	if p.Negrita {
		peso = ui.Negrita
	}
	esc := tema.Escalon{Tam: float32(p.Tam), Linea: float32(p.Tam)}
	t := ui.Texto(p.Linea, esc, peso.Documento(), col) // es contenido: va con la letra del documento
	tam, base := fyne.CurrentApp().Driver().RenderedTextSize(p.Linea, t.TextSize, t.TextStyle, t.FontSource)
	x := p.X
	switch p.Ancla {
	case "middle":
		x -= float64(tam.Width) / 2
	case "end":
		x -= float64(tam.Width)
	}
	m := aPixeles.Por(p.M)
	k := max(math.Hypot(m[0], m[1]), 0.01) // píxeles por unidad, para que no salga borroso
	src := software.RenderOffscreen(t, tam, float32(k), nil).Image
	transformar(dst, src, m.Por(escena.Matriz{1 / k, 0, 0, 1 / k, x, p.Y - float64(base)}), 1)
}

// transformar pinta src en dst con la matriz de píxeles a píxeles.
func transformar(dst *image.RGBA, src image.Image, m escena.Matriz, opacidad float64) {
	var o *draw.Options
	if opacidad < 1 {
		o = &draw.Options{SrcMask: image.NewUniform(color.Alpha16{A: uint16(max(opacidad, 0) * 0xffff)})}
	}
	origen := src.Bounds().Min
	m = m.Por(escena.Matriz{1, 0, 0, 1, -float64(origen.X), -float64(origen.Y)})
	draw.BiLinear.Transform(dst, f64.Aff3{m[0], m[2], m[4], m[1], m[3], m[5]}, src, src.Bounds(), draw.Over, o)
}

// Medidas de la imagen de respaldo: a 2× para que no salga blanda al imprimir, sin pasar de
// ese lado.
const (
	escalaRespaldo = 2
	ladoRespaldo   = 4096
)

// respaldoPNG es `rasterizar`: el PNG en `data:` que leen los exportadores del servicio, en
// negro lo que no fija color. Vacío si no se puede hacer.
func respaldoPNG(e *escena.Escena) string {
	k := min(escalaRespaldo, ladoRespaldo/e.Ancho, ladoRespaldo/e.Alto)
	lado := func(v float64) int { return max(1, int(math.Round(v*k))) }
	img := pintarEscena(e, color.NRGBA{A: 0xff}, lado(e.Ancho), lado(e.Alto))
	if img == nil {
		return ""
	}
	var b bytes.Buffer
	if err := (&png.Encoder{CompressionLevel: png.BestCompression}).Encode(&b, img); err != nil {
		return ""
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(b.Bytes())
}
