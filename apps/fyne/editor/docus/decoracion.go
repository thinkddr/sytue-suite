// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package docus

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"strconv"
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"golang.org/x/image/draw"
	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/f64"
	"golang.org/x/image/math/fixed"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/editor/docus/rico"
	"git.sytue.eu/sytue/one/apps/nucleo/fuentes"
)

// La MARCA DE AGUA y el BORDE DE PÁGINA en el folio (`pagedecor.ts`): la marca es una
// baldosa de 794 × 1123 —la del SVG de la web— repetida hacia abajo cada 1123 px, centrada
// en el ancho del papel, detrás del texto y con su opacidad; el borde, un marco a medio
// margen del papel. El HTML es de `rico` (decoracion.go).

// Medidas de la baldosa, las del `viewBox` de `watermarkSvg`.
const (
	baldosaAncho float32 = 794
	baldosaAlto  float32 = 1123
	// escalaBaldosa es a cuánto se rasteriza: a ×2, una pantalla HiDPI no la ve borrosa.
	escalaBaldosa = 2
)

// baldosas son las ya rasterizadas, por su ajuste: la marca no cambia al teclear.
var baldosas = struct {
	mu sync.Mutex
	m  map[rico.MarcaAgua]image.Image
}{m: map[rico.MarcaAgua]image.Image{}}

// caraMarca es la letra de la marca: el SVG pide `Inter, system-ui` en negrita; si el
// sistema no tiene Inter, la Figtree negrita de la suite.
// ponytail: el navegador caería en su `system-ui`, que depende de la máquina.
var caraMarca = sync.OnceValue(func() *opentype.Font {
	datos, ok := fuentes.DelSistema("Inter", true, false)
	if !ok {
		datos = fuentes.Leer("Figtree-Bold.ttf")
	}
	f, err := opentype.Parse(datos)
	if err != nil {
		f, _ = opentype.Parse(fuentes.Leer("Figtree-Bold.ttf"))
	}
	return f
})

// baldosaDe es la baldosa de la marca a ×escalaBaldosa, con el texto o la imagen en medio
// y girada −45° si va en diagonal. nil si no se puede dibujar.
func baldosaDe(m rico.MarcaAgua) image.Image {
	baldosas.mu.Lock()
	b, ok := baldosas.m[m]
	baldosas.mu.Unlock()
	if ok {
		return b
	}
	w, h := int(baldosaAncho*escalaBaldosa), int(baldosaAlto*escalaBaldosa)
	recto := image.NewNRGBA(image.Rect(0, 0, w, h))
	if m.Imagen {
		dibujarImagenMarca(recto, m)
	} else {
		dibujarTextoMarca(recto, m)
	}
	var out image.Image = recto
	if m.Diagonal {
		out = girar(recto, -45)
	}
	out = aRGBA(out)
	baldosas.mu.Lock()
	baldosas.m[m] = out
	baldosas.mu.Unlock()
	return out
}

// dibujarTextoMarca es el `<text>` del SVG: en su color, a su tamaño, negrita, con
// `letter-spacing: 0.06em`, centrado (`text-anchor: middle`) y con la línea base a media
// caja (`dominant-baseline: central`).
func dibujarTextoMarca(dst *image.NRGBA, m rico.MarcaAgua) {
	tam := float64(m.Tamano) * escalaBaldosa
	cara, err := opentype.NewFace(caraMarca(), &opentype.FaceOptions{Size: tam, DPI: 72, Hinting: font.HintingNone})
	if err != nil {
		return
	}
	defer cara.Close()
	espacio := fixed.Int26_6(0.06 * tam * 64)
	var ancho fixed.Int26_6
	previa := rune(-1)
	n := 0
	for _, r := range m.Texto {
		if previa >= 0 {
			ancho += cara.Kern(previa, r)
		}
		av, _ := cara.GlyphAdvance(r)
		ancho += av
		previa, n = r, n+1
	}
	ancho += espacio * fixed.Int26_6(n) // el espaciado va detrás de cada letra, también la última
	col, _ := editor.Hex(m.Color)
	d := font.Drawer{Dst: dst, Src: image.NewUniform(col), Face: cara}
	met := cara.Metrics()
	cx, cy := float64(baldosaAncho)*escalaBaldosa/2, float64(baldosaAlto)*escalaBaldosa/2
	base := cy + float64(met.Ascent-met.Descent)/64/2
	d.Dot = fixed.Point26_6{X: fixed.Int26_6((cx - float64(ancho)/64/2) * 64), Y: fixed.Int26_6(base * 64)}
	previa = -1
	for _, r := range m.Texto {
		if previa >= 0 {
			d.Dot.X += cara.Kern(previa, r)
		}
		d.DrawString(string(r))
		d.Dot.X += espacio
		previa = r
	}
}

// dibujarImagenMarca es el `<image>` del SVG: al `size` % del ancho y alto de la baldosa,
// centrada y sin deformarse (`preserveAspectRatio: meet`).
func dibujarImagenMarca(dst *image.NRGBA, m rico.MarcaAgua) {
	img := imagenDe(m.Src)
	if img == nil || img.Bounds().Dx() == 0 || img.Bounds().Dy() == 0 {
		return
	}
	esc := float64(m.Tamano) / 100
	bw, bh := float64(baldosaAncho)*esc*escalaBaldosa, float64(baldosaAlto)*esc*escalaBaldosa
	iw, ih := float64(img.Bounds().Dx()), float64(img.Bounds().Dy())
	k := math.Min(bw/iw, bh/ih)
	w, h := iw*k, ih*k
	x := (float64(dst.Bounds().Dx()) - w) / 2
	y := (float64(dst.Bounds().Dy()) - h) / 2
	draw.CatmullRom.Scale(dst, image.Rect(int(x), int(y), int(x+w), int(y+h)), img, img.Bounds(), draw.Over, nil)
}

// girar gira la imagen `grados` alrededor de su centro, sin cambiarla de tamaño: lo que se
// sale se pierde, como en la baldosa del SVG.
func girar(src *image.NRGBA, grados float64) image.Image {
	b := src.Bounds()
	dst := image.NewNRGBA(b)
	a := grados * math.Pi / 180
	cx, cy := float64(b.Dx())/2, float64(b.Dy())/2
	cos, sin := math.Cos(a), math.Sin(a)
	// El SVG gira en el sentido de las agujas con ángulo positivo (y hacia abajo): −45 sube
	// por la derecha. La matriz lleva del origen al destino (`s2d`).
	m := f64.Aff3{cos, -sin, cx - cos*cx + sin*cy, sin, cos, cy - sin*cx - cos*cy}
	draw.BiLinear.Transform(dst, m, src, b, draw.Over, nil)
	return dst
}

// pintarDecoracion añade la marca de agua (baldosa a baldosa, detrás del texto) y el borde
// de página, con el papel en `papel` y el zoom z.
func (f *Folio) pintarDecoracion(objs []fyne.CanvasObject, papel fyne.Position, z float32) []fyne.CanvasObject {
	return f.pintarDecoracionVentana(objs, papel, z, map[string]*canvas.Image{}, -1e9, 1e9)
}

func (f *Folio) pintarDecoracionVentana(objs []fyne.CanvasObject, papel fyne.Position, z float32, usadas map[string]*canvas.Image, yMinPapel, yMaxPapel float32) []fyne.CanvasObject {
	marca, borde := f.doc.MarcaAguaDe(), f.doc.BordeDe()
	var baldosa image.Image
	if marca != nil {
		baldosa = baldosaDe(*marca)
	}
	// poner añade una baldosa de ese ancho, cortada a esa parte de su alto.
	poner := func(x, y, ancho, parte float32) {
		altoPx := int(parte * baldosaAlto * escalaBaldosa)
		clave := fmt.Sprintf("marca\x00%v\x00%s\x00%s\x00%s\x00%.3f\x00%d\x00%v\x00%d",
			marca.Imagen, marca.Texto, marca.Src, marca.Color, marca.Opacidad, marca.Tamano, marca.Diagonal, altoPx)
		img := f.reutilizar(usadas, clave, func() image.Image {
			if s, ok := baldosa.(interface {
				SubImage(image.Rectangle) image.Image
			}); ok && parte < 1 {
				return s.SubImage(image.Rect(0, 0, baldosa.Bounds().Dx(), altoPx))
			}
			return baldosa
		})
		img.Translucency = 1 - marca.Opacidad
		img.Move(fyne.NewPos(papel.X+x*z, papel.Y+y*z))
		img.Resize(fyne.NewSize(ancho*z, ancho*baldosaAlto/baldosaAncho*parte*z))
		objs = append(objs, img)
	}
	if len(f.hojas) > 0 {
		// Una en cada hoja, a su tamaño, y el borde de cada una a medio margen suyo.
		desde, hasta := f.visibles(yMinPapel, yMaxPapel)
		for i := desde; i < hasta; i++ {
			h := &f.hojas[i]
			p := &f.papeles[h.Hoja]
			y := float32(h.Y)
			if baldosa != nil {
				ancho := baldosaAncho * min(p.ancho/baldosaAncho, p.alto/baldosaAlto)
				poner(p.x+(p.ancho-ancho)/2, y+(p.alto-ancho*baldosaAlto/baldosaAncho)/2, ancho, 1)
			}
			if borde != nil {
				en := fyne.NewPos(papel.X+p.x*z, papel.Y+y*z)
				objs = append(objs, pintarBordeVentana(borde, en, p.ancho, float32(h.Alto), p.m[3], z, yMinPapel-y, yMaxPapel-y)...)
			}
		}
		return objs
	}
	anchoPag, _ := f.pagina.medidas()
	alto := f.altoPapel()
	if baldosa != nil {
		for y := float32(0); y < alto; y += baldosaAlto {
			// La última baldosa se corta en el pie del papel, como un fondo.
			visible := min(baldosaAlto, alto-y)
			if y+visible < yMinPapel || y > yMaxPapel {
				continue
			}
			poner((anchoPag-baldosaAncho)/2, y, baldosaAncho, visible/baldosaAlto)
		}
	}
	if borde != nil {
		objs = append(objs, pintarBordeVentana(borde, papel, anchoPag, alto, f.pagina.margenes()[3], z, yMinPapel, yMaxPapel)...)
	}
	return objs
}

// pintarBordeVentana es `border: <grosor>px <estilo> <color>` a `margen / 2` de cada lado del
// papel, recortando los lados verticales discontinuos a [yMinPapel, yMaxPapel].
func pintarBordeVentana(b *rico.BordePagina, papel fyne.Position, ancho, alto, margen, z, yMinPapel, yMaxPapel float32) []fyne.CanvasObject {
	col, _ := editor.Hex(b.Color)
	g := float32(b.Grosor)
	x0, y0 := margen/2, margen/2
	w, h := ancho-margen, alto-margen
	var objs []fyne.CanvasObject
	marco := func(x, y, mw, mh, grueso, trazo, hueco float32) {
		objs = pintarLadoBorde(objs, col, papel, z, x, y, mw, grueso, true, trazo, hueco, yMinPapel, yMaxPapel)
		objs = pintarLadoBorde(objs, col, papel, z, x, y+mh-grueso, mw, grueso, true, trazo, hueco, yMinPapel, yMaxPapel)
		objs = pintarLadoBorde(objs, col, papel, z, x, y, mh, grueso, false, trazo, hueco, yMinPapel, yMaxPapel)
		objs = pintarLadoBorde(objs, col, papel, z, x+mw-grueso, y, mh, grueso, false, trazo, hueco, yMinPapel, yMaxPapel)
	}
	switch b.Estilo {
	case "dashed":
		marco(x0, y0, w, h, g, 3*g, 3*g)
	case "dotted":
		marco(x0, y0, w, h, g, g, g)
	case "double":
		t := float32(math.Round(float64(g) / 3))
		if t < 1 {
			marco(x0, y0, w, h, g, 0, 0)
			break
		}
		marco(x0, y0, w, h, t, 0, 0)
		marco(x0+g-t, y0+g-t, w-2*(g-t), h-2*(g-t), t, 0, 0)
	default:
		marco(x0, y0, w, h, g, 0, 0)
	}
	return objs
}

func pintarLadoBorde(objs []fyne.CanvasObject, col color.Color, papel fyne.Position, z, x, y, largo, grueso float32, horizontal bool, trazo, hueco, yMinPapel, yMaxPapel float32) []fyne.CanvasObject {
	rect := func(rx, ry, rw, rh float32) {
		r := canvas.NewRectangle(col)
		r.Move(fyne.NewPos(papel.X+rx*z, papel.Y+ry*z))
		r.Resize(fyne.NewSize(max(rw*z, 1), max(rh*z, 1)))
		objs = append(objs, r)
	}
	if horizontal && (y+grueso < yMinPapel || y > yMaxPapel) {
		return objs
	}
	if trazo <= 0 {
		if horizontal {
			rect(x, y, largo, grueso)
		} else {
			rect(x, y, grueso, largo)
		}
		return objs
	}
	inicio, fin, ok := tramoVisibleBorde(y, largo, horizontal, trazo+hueco, yMinPapel, yMaxPapel)
	if !ok {
		return objs
	}
	for p := inicio; p < fin; p += trazo + hueco {
		l := min(trazo, largo-p)
		if l <= 0 {
			continue
		}
		if horizontal {
			rect(x+p, y, l, grueso)
		} else {
			rect(x, y+p, grueso, l)
		}
	}
	return objs
}

func tramoVisibleBorde(y, largo float32, horizontal bool, paso, yMinPapel, yMaxPapel float32) (inicio, fin float32, ok bool) {
	if horizontal {
		return 0, largo, true
	}
	if y+largo < yMinPapel || y > yMaxPapel {
		return 0, 0, false
	}
	fin = largo
	if y < yMinPapel {
		inicio = max(float32(math.Floor(float64((yMinPapel-y)/paso)))*paso, 0)
	}
	if y+fin > yMaxPapel {
		fin = yMaxPapel - y
	}
	return inicio, fin, true
}

// Las órdenes de Disposición que escriben en el folio; en la web no pasan por `exec`.
const (
	cmdMarcaAgua editor.Comando = "watermark"  // valor: la marca, «kind|texto|src|color|opacidad|tamaño|diagonal», o "" para quitarla
	cmdBorde     editor.Comando = "pageBorder" // valor: «estilo|grosor|color», o "" para quitarlo
	cmdColumnas  editor.Comando = "columns"    // valor: «1», «2» o «3»
)

// ordenDecoracion ejecuta las órdenes de Disposición. Devuelve false si no es una.
func (f *Folio) ordenDecoracion(c editor.Comando, valor string) bool {
	switch c {
	case cmdMarcaAgua:
		f.antesDeCambiar(false)
		f.doc.PonerMarcaAgua(leerMarca(valor))
		f.reestructurado()
	case cmdBorde:
		f.antesDeCambiar(false)
		f.doc.PonerBorde(leerBorde(valor))
		f.reestructurado()
	case cmdColumnas:
		n, _ := strconv.Atoi(valor)
		a, b := f.orden()
		f.antesDeCambiar(false)
		l, ok := f.doc.Columnas(f.bloques, a.b, b.b, n)
		if !ok {
			f.hist.atras = f.hist.atras[:len(f.hist.atras)-1]
			return true
		}
		if l != (rico.Lugar{}) {
			f.irA(l, 0)
		}
		f.reestructurado()
	default:
		return false
	}
	return true
}

// leerMarca y leerBorde deshacen el valor de sus órdenes, saneado como en la web.
func leerMarca(v string) *rico.MarcaAgua {
	p := partes(v, 7)
	if p == nil {
		return nil
	}
	return rico.SanearMarcaAgua(p[0] == "image", p[1], p[2], p[3], p[4], p[5], p[6])
}

func leerBorde(v string) *rico.BordePagina {
	p := partes(v, 3)
	if p == nil {
		return nil
	}
	return rico.SanearBorde(p[0], p[1], p[2])
}

// partes parte un valor por «\x1f» (el separador de unidades: no sale en un texto
// tecleado) en exactamente n trozos; nil si no.
func partes(v string, n int) []string {
	if v == "" {
		return nil
	}
	var out []string
	ini := 0
	for i := 0; i < len(v); i++ {
		if v[i] == 0x1f {
			out = append(out, v[ini:i])
			ini = i + 1
		}
	}
	out = append(out, v[ini:])
	if len(out) != n {
		return nil
	}
	return out
}

// valorMarca y valorBorde escriben el valor de sus órdenes.
func valorMarca(m *rico.MarcaAgua) string {
	if m == nil {
		return ""
	}
	kind := "text"
	if m.Imagen {
		kind = "image"
	}
	diag := "0"
	if m.Diagonal {
		diag = "1"
	}
	return kind + "\x1f" + m.Texto + "\x1f" + m.Src + "\x1f" + m.Color + "\x1f" +
		strconv.FormatFloat(m.Opacidad, 'f', -1, 64) + "\x1f" + strconv.Itoa(m.Tamano) + "\x1f" + diag
}

func valorBorde(b *rico.BordePagina) string {
	if b == nil {
		return ""
	}
	return b.Estilo + "\x1f" + strconv.Itoa(b.Grosor) + "\x1f" + b.Color
}
