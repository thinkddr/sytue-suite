// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"slices"
	"testing"
)

// conPuntos dibuja en una hoja de 1 bit y 200 ppp de 600×400 puntos de `lado` píxeles en esos
// sitios, y un renglón de «letras» de 20 píxeles de alto arriba.
func conPuntos(lado int, sitios ...image.Point) []byte {
	const w, h = 600, 400
	pix := make([]byte, w/8*h)
	for i := range pix {
		pix[i] = 0xff
	}
	tinta := func(x0, y0, x1, y1 int) {
		for y := y0; y < y1; y++ {
			for x := x0; x < x1; x++ {
				pix[y*w/8+x/8] &^= 0x80 >> (x % 8)
			}
		}
	}
	for x := 40; x < 540; x += 20 {
		tinta(x, 40, x+12, 60)
	}
	for _, p := range sitios {
		tinta(p.X, p.Y, p.X+lado, p.Y+lado)
	}
	return pix
}

func negroEn(pix []byte, w int, p image.Point) bool {
	return pix[p.Y*((w+7)/8)+p.X/8]&(0x80>>(p.X%8)) == 0
}

// Una mota es pequeña y está sola. Lo que está junto a una letra o en fila con otros se queda.
func TestQueEsUnaMota(t *testing.T) {
	t.Parallel()
	const w, h, ppp = 600, 400, 200
	sola, junto := image.Pt(300, 200), image.Pt(145, 33) // sobre una letra, como el punto de una i
	otra, esquina := image.Pt(100, 330), image.Pt(595, 395)
	fila := []image.Point{{X: 200, Y: 300}, {X: 215, Y: 300}, {X: 230, Y: 300}, {X: 245, Y: 301}, {X: 260, Y: 300}}
	todos := append([]image.Point{sola, junto, otra, esquina}, fila...)
	for i, mayor := range []int{1, 2, 4} { // a 200 ppp: 0,17, 0,3 y 0,5 mm
		nivel := i + 1
		for lado := range 6 {
			if lado == 0 {
				continue
			}
			pix := conPuntos(lado, todos...)
			cuantas := quitarMotas(pix, w, h, nivel, ppp)
			for _, p := range []image.Point{sola, otra, esquina} {
				if negroEn(pix, w, p) != (lado > mayor) {
					t.Errorf("nivel %d, punto suelto de %d en %v: se queda=%v", nivel, lado, p, negroEn(pix, w, p))
				}
			}
			for _, p := range append([]image.Point{junto, {X: 40, Y: 40}}, fila...) {
				if !negroEn(pix, w, p) {
					t.Errorf("nivel %d, lado %d: se borra lo de %v, que no está solo", nivel, lado, p)
				}
			}
			if quiere := 3; lado <= mayor && cuantas != quiere || lado > mayor && cuantas != 0 {
				t.Errorf("nivel %d, lado %d: quita %d", nivel, lado, cuantas)
			}
		}
	}
	// En una hoja en negativo, la tinta es el blanco.
	pix := conPuntos(2, todos...)
	for i := range pix {
		pix[i] = ^pix[i]
	}
	if quitarMotas(pix, w, h, 2, ppp) != 3 || !negroEn(pix, w, sola) || negroEn(pix, w, junto) {
		t.Error("en negativo no quita las mismas")
	}
	// Tres puntos en fila con distinto hueco no son una línea de puntos.
	desigual := []image.Point{{X: 200, Y: 300}, {X: 213, Y: 300}, {X: 243, Y: 300}}
	if pix := conPuntos(2, desigual...); quitarMotas(pix, w, h, 2, ppp) != 3 {
		t.Error("tres motas a la misma altura se toman por una línea de puntos")
	}
}

// Una imagen de fax se queda en fax: del mismo tamaño y solo sin las motas.
func TestQuitarMotasDeUnFax(t *testing.T) {
	t.Parallel()
	const w, h = 600, 400
	sola := image.Pt(300, 200)
	pix := conPuntos(2, sola)
	for _, extra := range []string{"/ColorSpace /DeviceGray /BitsPerComponent 1", "/ImageMask true", "/ColorSpace /DeviceGray /BitsPerComponent 1 /Decode [1 0]"} {
		d := reabrir(t, pdfConImagenEn(t, w, h, extra, string(pix)))
		doc, out := mejorado(t, d, MejoraDeEscaneos{Motas: 3})
		if !slices.Equal(out.Limpias, []int{0}) {
			t.Fatalf("%s: limpias %v", extra, out.Limpias)
		}
		im, _ := doc.ImagenesColocadas(0)
		l := &lienzo{d: doc}
		nw, nh, hay, ok := l.imagenDeUnBit(im[0].flujo)
		if !ok || nw != w || nh != h || doc.resolver(im[0].flujo.Dict["Filter"]) != pdfName("CCITTFaxDecode") {
			t.Fatalf("%s: queda %v", extra, im[0].flujo.Dict)
		}
		quiere := conPuntos(2)
		if !slices.Equal(hay, quiere) {
			t.Errorf("%s: cambia algo más que la mota", extra)
		}
		a, b := pintada(t, reabrir(t, pdfConImagenEn(t, w, h, extra, string(quiere))), 0), pintada(t, doc, 0)
		if !slices.Equal(a.Pix, b.Pix) {
			t.Errorf("%s: se ve distinta", extra)
		}
		if _, out := mejorado(t, doc, MejoraDeEscaneos{Motas: 3, Papel: 3}); out.Limpias != nil {
			t.Errorf("%s: limpia dos veces", extra)
		}
	}
}

// enPapel es la hoja escrita sobre un papel de ese color, más oscuro cuanto más a la izquierda,
// con un sello rojo.
func enPapel(t *testing.T, papel color.RGBA, sombra float64) *image.RGBA {
	t.Helper()
	g := hojaEscrita(t)
	o := image.NewRGBA(g.Rect)
	for y := range g.Rect.Dy() {
		for x := range g.Rect.Dx() {
			luz := float64(g.Pix[y*g.Stride+x]) / 255 * (1 - sombra*float64(g.Rect.Dx()-x)/float64(g.Rect.Dx()))
			c := color.RGBA{R: uint8(float64(papel.R) * luz), G: uint8(float64(papel.G) * luz), B: uint8(float64(papel.B) * luz), A: 255}
			if x > 600 && x < 700 && y > 1000 && y < 1060 {
				c = color.RGBA{R: 190, G: 30, B: 40, A: 255}
			}
			o.SetRGBA(x, y, c)
		}
	}
	return o
}

func TestBlanquearElPapel(t *testing.T) {
	t.Parallel()
	amarillo := enPapel(t, color.RGBA{R: 235, G: 220, B: 190, A: 255}, 0.35)
	b := amarillo.Bounds()
	w, h := b.Dx(), b.Dy()
	d := reabrir(t, pdfConImagenEn(t, w, h, "/ColorSpace /DeviceRGB /BitsPerComponent 8 /Filter /DCTDecode", jpegDe(t, amarillo, 92)))
	blancos := make([]float64, 4)
	for nivel := 1; nivel <= 3; nivel++ {
		doc, out := mejorado(t, d, MejoraDeEscaneos{Papel: nivel})
		if !slices.Equal(out.Limpias, []int{0}) {
			t.Fatalf("nivel %d: limpias %v", nivel, out.Limpias)
		}
		im, _ := doc.ImagenesColocadas(0)
		l := &lienzo{d: doc}
		img, _, ok := l.muestrasParaJPEG(im[0].flujo)
		if !ok || img.Bounds() != b {
			t.Fatalf("nivel %d: la imagen no se lee o mide otra cosa", nivel)
		}
		f, gris := fotoDe(img), hojaEscrita(t)
		papel, blanco, negras, oscuras := 0, 0, 0, 0
		for y := range h {
			for x := range w {
				luz := f.luz(y*f.salto + x*f.paso)
				switch v := gris.Pix[y*gris.Stride+x]; {
				case x > 590 && x < 710 && y > 990 && y < 1070:
				case v == 255:
					papel++
					if luz >= 250 {
						blanco++
					}
				case v < 40:
					oscuras++
					if luz < 110 {
						negras++
					}
				}
			}
		}
		blancos[nivel] = float64(blanco) / float64(papel)
		if parte := float64(negras) / float64(oscuras); parte < 0.97 {
			t.Errorf("nivel %d: solo sigue oscura la letra en un %.0f %%", nivel, 100*parte)
		}
		if i := 1030*f.salto + 650*f.paso; f.pix[i] < 170 || f.pix[i+1] > 70 || f.pix[i+2] > 80 {
			t.Errorf("nivel %d: el sello queda de color %v", nivel, f.pix[i:i+3])
		}
	}
	// El primero no quita la sombra; los otros, sí.
	if blancos[1] > 0.7 || blancos[2] < 0.97 || blancos[3] < 0.985 {
		t.Errorf("queda en blanco el %.3f del papel", blancos[1:])
	}
}

func TestLoQueNoSeBlanquea(t *testing.T) {
	t.Parallel()
	const w, h = 400, 400
	pinta := func(f func(x, y int) color.RGBA) *image.RGBA {
		o := image.NewRGBA(image.Rect(0, 0, w, h))
		for y := range h {
			for x := range w {
				o.SetRGBA(x, y, f(x, y))
			}
		}
		return o
	}
	for nombre, foto := range map[string]*image.RGBA{
		"una foto": pinta(func(x, y int) color.RGBA {
			v := 128 + 100*math.Sin(float64(x)/40)*math.Cos(float64(y)/55)
			return color.RGBA{R: uint8(v), G: uint8(v * 0.8), B: uint8(255 - v), A: 255}
		}),
		"un fondo oscuro": pinta(func(int, int) color.RGBA { return color.RGBA{R: 30, G: 40, B: 90, A: 255} }),
	} {
		d := reabrir(t, pdfConImagenEn(t, w, h, "/ColorSpace /DeviceRGB /BitsPerComponent 8", crudoDe(foto, 3)))
		if _, out := mejorado(t, d, MejoraDeEscaneos{Papel: 3, Motas: 3}); out.Limpias != nil || !slices.Equal(out.Escaneadas, []int{0}) {
			t.Errorf("%s: limpias %v de %v", nombre, out.Limpias, out.Escaneadas)
		}
	}
}

// Una paleta o cuatro bits por punto pasan a gris o a RGB, y la de los dos sale igual de limpia.
func TestLimpiarUnaImagenDePocosTonos(t *testing.T) {
	t.Parallel()
	g := hojaEscrita(t)
	w, h := g.Rect.Dx()/2*2, g.Rect.Dy()
	cuatro, ocho := make([]byte, 0, w*h/2), make([]byte, 0, w*h)
	for y := range h {
		for x := range w {
			v := g.Pix[y*g.Stride+x] >> 4
			if ocho = append(ocho, v); x%2 == 0 {
				cuatro = append(cuatro, v<<4)
			} else {
				cuatro[len(cuatro)-1] |= v
			}
		}
	}
	paleta := func(r, g, b float64) string {
		s := ""
		for i := range 16 {
			v := float64(i) / 15
			s += fmt.Sprintf("%02x%02x%02x", int(v*r), int(v*g), int(v*b))
		}
		return "[/Indexed /DeviceRGB 15 <" + s + ">]"
	}
	for _, c := range []struct{ nombre, extra, datos, espacio string }{
		{"cuatro bits", "/ColorSpace /DeviceGray /BitsPerComponent 4 /Decode [0 0.8]", string(cuatro), "DeviceGray"},
		{"paleta de grises", "/ColorSpace " + paleta(200, 200, 200) + " /BitsPerComponent 8", string(ocho), "DeviceGray"},
		{"paleta amarillenta", "/ColorSpace " + paleta(230, 220, 180) + " /BitsPerComponent 4", string(cuatro), "DeviceRGB"},
	} {
		doc, out := mejorado(t, reabrir(t, pdfConImagenEn(t, w, h, c.extra, c.datos)), MejoraDeEscaneos{Papel: 2})
		im, _ := doc.ImagenesColocadas(0)
		if dict := im[0].flujo.Dict; !slices.Equal(out.Limpias, []int{0}) || dict["ColorSpace"] != pdfName(c.espacio) || dict["Decode"] != nil {
			t.Fatalf("%s: limpias %v y queda %v", c.nombre, out.Limpias, dict)
		}
		img := pintada(t, doc, 0)
		if v := img.RGBAAt(2, 2); v.R < 253 || v.G < 253 || v.B < 253 {
			t.Errorf("%s: el papel queda %v", c.nombre, v)
		}
	}
	// Con el color de una máscara por clave no se toca: el que se quita dejaría de ser ese.
	d := reabrir(t, pdfConImagenEn(t, w, h, "/ColorSpace "+paleta(200, 200, 200)+" /BitsPerComponent 8 /Mask [3 3]", string(ocho)))
	if _, out := mejorado(t, d, MejoraDeEscaneos{Papel: 2}); out.Limpias != nil {
		t.Error("ha tocado una imagen con clave de color")
	}
}

// La misma imagen en dos páginas se limpia una vez; y con motas y papel, las dos cosas.
func TestLimpiarUnaHojaDeGrises(t *testing.T) {
	t.Parallel()
	sucia := sobre(hojaEscrita(t), func(x, y int, v uint8) uint8 {
		if (x == 700 || x == 701) && (y == 40 || y == 41) { // lejos de la letra
			return 30
		}
		return uint8(int(v) * 200 / 255)
	})
	d := escaneada(t, []*image.Gray{sucia, sucia}, "", "")
	d.paginas[1].dict["Resources"] = d.paginas[0].dict["Resources"]
	for _, c := range []struct {
		m     MejoraDeEscaneos
		papel uint8
	}{{MejoraDeEscaneos{Motas: 3}, 200}, {MejoraDeEscaneos{Motas: 3, Papel: 2, Enderezar: true}, 255}} {
		doc, out := mejorado(t, d, c.m)
		if !slices.Equal(out.Limpias, []int{0, 1}) || len(out.Giradas) != 0 {
			t.Fatalf("limpias %v, giradas %v", out.Limpias, out.Giradas)
		}
		im, _ := doc.ImagenesColocadas(0)
		l := &lienzo{d: doc}
		img, _, _ := l.muestrasParaJPEG(im[0].flujo)
		g, ok := img.(*image.Gray)
		if !ok {
			t.Fatalf("la de grises queda en %T", img)
		}
		for _, p := range []image.Point{{X: 700, Y: 40}, {X: 702, Y: 41}, {X: 400, Y: 30}} {
			if v := g.GrayAt(p.X, p.Y).Y; v < c.papel-4 || v > c.papel && c.papel < 255 && v > c.papel+4 {
				t.Errorf("%+v: en %v queda %d", c.m, p, v)
			}
		}
	}
	if doc, out := mejorado(t, d, MejoraDeEscaneos{Motas: 1, Paginas: []int{1}}); len(out.Escaneadas) != 1 || doc.NumPaginas() != 2 {
		t.Errorf("solo la segunda: %v", out.Escaneadas)
	}
}
