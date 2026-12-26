// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"fmt"
	"image"
	"math"
	"strconv"
	"testing"
)

// flujoImagen escribe un XObject de imagen sin filtro.
func flujoImagen(dict string, datos []byte) string {
	return "<< /Type /XObject /Subtype /Image " + dict + " /Length " + strconv.Itoa(len(datos)) +
		" >>\nstream\n" + string(datos) + "\nendstream"
}

// Una máscara con más resolución que su imagen se aplica a SU resolución: una
// banda vertical opaca de 20 de 100 columnas sobre un negro de 2 × 2 deja ver
// solo la banda. Muestreada a 2 × 2, como antes, la mitad derecha entera salía
// negra (las flechas de issue16263.pdf, que PowerPoint exporta así).
func TestMascaraConMasResolucionQueLaImagen(t *testing.T) {
	t.Parallel()
	mascara := make([]byte, 100*10)
	for y := range 10 {
		for x := 40; x < 60; x++ {
			mascara[y*100+x] = 255
		}
	}
	img := pintarPaginaRGBA(t, "q 100 0 0 10 0 45 cm /Im0 Do Q", `<< /XObject << /Im0 5 0 R >> >>`,
		flujoImagen("/Width 2 /Height 2 /ColorSpace /DeviceGray /BitsPerComponent 8 /SMask 6 0 R", make([]byte, 4)),
		flujoImagen("/Width 100 /Height 10 /ColorSpace /DeviceGray /BitsPerComponent 8", mascara))
	for _, c := range []struct {
		x     int
		negro bool
	}{{10, false}, {35, false}, {45, true}, {55, true}, {65, false}, {90, false}} {
		p := img.RGBAAt(c.x, 50)
		if negro := p.R < 64; negro != c.negro {
			t.Errorf("columna %d: %v; ¿negra? quiero %v", c.x, p, c.negro)
		}
	}
}

// Una máscara por encima del tope de píxeles se promedia por bloques en vez de
// descartarse: sin ella la imagen sale opaca.
func TestMascaraEnormeSeReduce(t *testing.T) {
	t.Parallel()
	paso := pasoDeReduccion(34862, 4332)
	if paso < 2 || ceilDiv(34862, paso)*ceilDiv(4332, paso) > maxPixelesComposicion {
		t.Fatalf("paso %d para la máscara de issue16263.pdf", paso)
	}
	if pasoDeReduccion(100, 100) != 1 {
		t.Error("una máscara que cabe se reduce")
	}
	if pasoDeReduccion(maxLadoMascara+1, 100) != 0 {
		t.Error("una máscara de lado absurdo no se rechaza")
	}

	// 8 × 2 a un bit: «11110000» y «11000000». Por bloques de 2 × 2, las medias
	// son 1, 1/2, 0 y 0.
	m := reducirMascara([]byte{0xF0, 0xC0}, 8, 2, 1, 2, byteDe)
	if m.ancho != 4 || m.alto != 1 {
		t.Fatalf("reducida a %d × %d", m.ancho, m.alto)
	}
	for i, q := range []byte{255, 128, 0, 0} {
		if m.datos[i] != q {
			t.Errorf("bloque %d: %d, quiero %d", i, m.datos[i], q)
		}
	}
	// El bloque del borde, incompleto, se promedia por lo que tiene: «111» por
	// bloques de dos es 1 y 1, no 1 y 1/2.
	if m = reducirMascara([]byte{0xE0}, 3, 1, 1, 2, byteDe); m.datos[1] != 255 {
		t.Errorf("bloque del borde: %d, quiero 255", m.datos[1])
	}
	// Con paso 1 es la lectura de siempre, y las filas que faltan cuentan como 0.
	m = reducirMascara([]byte{0x80}, 2, 2, 1, 1, byteDe)
	if m.datos[0] != 255 || m.datos[1] != 0 || m.datos[2] != 0 || m.datos[3] != 0 {
		t.Errorf("sin reducir: %v", m.datos)
	}
}

// Una máscara que no cabe en lo que el lector descomprime no se lee: el lector
// la truncaría y lo que no leyó saldría transparente.
func TestMascaraQueNoCabeEnUnFlujoNoSeUsa(t *testing.T) {
	t.Parallel()
	if cabeEnUnFlujo(12608, 16806, 8) {
		t.Error("la máscara de issue19517.pdf, de 202 MiB, se lee")
	}
	if !cabeEnUnFlujo(8192, 16384, 8) {
		t.Error("una máscara que mide justo el tope se descarta")
	}
	if !cabeEnUnFlujo(34862, 4332, 1) {
		t.Error("la silueta de issue16263.pdf se descarta")
	}
	// De punta a punta: una máscara de 9000 × 15000 a 8 bits (129 MiB) en
	// run-length no se descomprime, y la imagen se pinta opaca.
	l := &lienzo{d: &PDFDoc{}}
	sm := &pdfStream{Dict: pdfDict{
		"Width": int64(9000), "Height": int64(15000), "BitsPerComponent": int64(8),
		"Filter": pdfName("RunLengthDecode"),
	}, Raw: []byte{0x81, 0xff, 0x80}}
	if m := l.mascaraDeGris(sm); m != nil {
		t.Errorf("máscara de %d × %d leída a medias", m.ancho, m.alto)
	}
}

// Una imagen dibujada mucho más pequeña de lo que es se promedia por bloques
// antes del filtro, y la reducida se reutiliza al volver a dibujarla igual. Un
// damero de un píxel queda en gris medio, sin muaré.
func TestImagenGrandeSePromediaAntesDelFiltro(t *testing.T) {
	t.Parallel()
	damero := image.NewNRGBA(image.Rect(0, 0, 1000, 1000))
	for y := range 1000 {
		for x := range 1000 {
			o := y*damero.Stride + x*4
			v := byte(255 * ((x + y) & 1))
			damero.Pix[o], damero.Pix[o+1], damero.Pix[o+2], damero.Pix[o+3] = v, v, v, 255
		}
	}
	r, err := nuevoRasterizador(100, 100, 1)
	if err != nil {
		t.Fatal(err)
	}
	for range 2 {
		r.imagen(damero, matriz{50, 0, 0, 50, 0, 0}, nil, 1, false)
	}
	if len(r.reducidas) != 1 {
		t.Errorf("se guardaron %d reducidas; la segunda vez tenía que reutilizar la primera", len(r.reducidas))
	}
	for _, p := range [][2]int{{10, 10}, {25, 25}, {40, 30}} {
		if c := r.dst.RGBAAt(p[0], p[1]); c.R < 120 || c.R > 135 || c.A != 255 {
			t.Errorf("(%d,%d) = %v; quiero gris medio", p[0], p[1], c)
		}
	}

	// Con alfa premultiplicado: medio bloque blanco opaco y medio transparente
	// es blanco a media opacidad (128, 128, 128, 128), no gris oscuro.
	mitad := image.NewNRGBA(image.Rect(0, 0, 2, 1))
	copy(mitad.Pix, []byte{255, 255, 255, 255, 0, 0, 0, 0})
	red := reducirPorBloques(mitad, 2, 1)
	if got := red.RGBAAt(0, 0); got.R != 128 || got.A != 128 {
		t.Errorf("media premultiplicada: %v", got)
	}
}

// La caché de imágenes no confunde una imagen cuyo /ColorSpace es un nombre de
// los recursos: dibujada desde la página y desde un formulario con otros
// recursos, sale con el color de cada uno.
func TestImagenConEspacioDeLosRecursosNoSeGuarda(t *testing.T) {
	t.Parallel()
	img := pintarPaginaRGBA(t, "q 40 0 0 40 5 30 cm /Im0 Do Q /Fm0 Do",
		`<< /XObject << /Im0 5 0 R /Fm0 6 0 R >> /ColorSpace << /CS0 [/Indexed /DeviceRGB 1 <FF000000FF00>] >> >>`,
		flujoImagen("/Width 1 /Height 1 /ColorSpace /CS0 /BitsPerComponent 8", []byte{1}),
		"<< /Type /XObject /Subtype /Form /BBox [0 0 100 100] /Resources << /XObject << /Im0 5 0 R >> "+
			"/ColorSpace << /CS0 [/Indexed /DeviceRGB 1 <FF00000000FF>] >> >> /Length 26 >>\n"+
			"stream\nq 40 0 0 40 55 30 cm /Im0 Do Q\nendstream")
	if p := img.RGBAAt(25, 50); p.G < 200 || p.B > 50 {
		t.Errorf("la de la página tenía que ser verde: %v", p)
	}
	if p := img.RGBAAt(75, 50); p.B < 200 || p.G > 50 {
		t.Errorf("la del formulario tenía que ser azul: %v", p)
	}
}

// Una imagen más fina que un píxel se pinta con uno, centrada: una máscara de
// 1 × 1 estirada a 180 × 0,48 pt es la raya de issue4436r.pdf de pdf.js, y
// muestreada sin más no tocaba el centro de ningún píxel.
func TestImagenMasFinaQueUnPixelSePinta(t *testing.T) {
	t.Parallel()
	// De y = 50,1 a 50,4 en el PNG: entre dos centros de píxel (49,5 y 50,5).
	img := pintarPaginaRGBA(t, "0 g q 80 0 0 -0.3 10 49.9 cm BI /IM true /W 1 /H 1 /BPC 1 ID \x00 EI Q",
		`<< >>`)
	var filas []int
	for y := 45; y < 56; y++ {
		if img.RGBAAt(50, y).R < 128 {
			filas = append(filas, y)
		}
	}
	// Centrada en 50,25, la fila de un píxel es la 50; ensanchada desde un
	// borde, sería la 49.
	if len(filas) != 1 || filas[0] != 50 {
		t.Errorf("la raya ocupa las filas %v; quiero solo la 50", filas)
	}
	// Una que ya mide un píxel o más no cambia.
	m := matriz{80, 0, 0, 3, 10, 50}
	if alMenosUnPixel(m, 1) != m {
		t.Error("se tocó una imagen de tres píxeles de alto")
	}
	// Girada 90°, el grosor es el del otro eje.
	if g := alMenosUnPixel(matriz{0, 0.2, 80, 0, 10, 50}, 1); math.Abs(math.Hypot(g[0], g[1])-1) > 1e-9 {
		t.Errorf("girada: %v", g)
	}
}

// Una imagen derecha pinta todas las columnas que toca, también las que solo
// cubre en parte: PDFium y Poppler (medido con sus binarios) pintan de la 10 a
// la 20 una imagen que va de 10,2 a 20,5, y muestreada en el centro de cada
// píxel salían de la 10 a la 19. Girada un cuarto de vuelta, igual; torcida,
// no se toca.
func TestImagenDerechaOcupaLosPixelesQueToca(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		cm       string
		desde    int
		hasta    int
		queEsEso string
	}{
		{"10.3 0 0 5 10.2 40", 10, 20, "de 10,2 a 20,5"},
		{"10.7 0 0 5 10.6 40", 10, 21, "de 10,6 a 21,3"},
		{"1.6 0 0 5 5.5 40", 5, 7, "de 5,5 a 7,1"},
		{"0.4 0 0 5 5.5 40", 5, 5, "de 5,5 a 5,9"},
		{"-10.3 0 0 5 20.5 40", 10, 20, "volteada, de 20,5 a 10,2"},
		{"0 5 10.3 0 10.2 40", 10, 20, "girada, de 10,2 a 20,5"},
	} {
		img := pintarPaginaRGBA(t, "q "+c.cm+" cm BI /W 1 /H 1 /CS /RGB /BPC 8 ID \xff\x00\x00 EI Q", `<< >>`)
		var cols []int
		for x := range 30 {
			if p := img.RGBAAt(x, 57); p.G < 128 {
				cols = append(cols, x)
			}
		}
		if len(cols) == 0 || cols[0] != c.desde || cols[len(cols)-1] != c.hasta || len(cols) != c.hasta-c.desde+1 {
			t.Errorf("%s: columnas %v; quiero de la %d a la %d", c.queEsEso, cols, c.desde, c.hasta)
		}
	}
	if m := (matriz{10, 2, 1, 5, 10.2, 40}); alPixelEntero(m, 1) != m {
		t.Error("se estiró una imagen torcida")
	}
	// La que dibuja un glifo Type 3, no: PDFium la coloca como glifo, y las
	// letras de mapa de bits de perf_text_type3_bitmap.pdf se pegaban.
	glifo := "1000 0 d0 1000 0 0 1000 0 0 cm BI /IM true /W 1 /H 1 /BPC 1 ID \x00 EI"
	img := pintarPaginaRGBA(t, "0 g BT /T3 10.3 Tf 1 0 0 0.485 10.2 40 Tm (a) Tj ET",
		"<< /Font << /T3 << /Type /Font /Subtype /Type3 /FontBBox [0 0 1000 1000]"+
			" /FontMatrix [0.001 0 0 0.001 0 0] /CharProcs << /a 5 0 R >>"+
			" /Encoding << /Differences [97 /a] >> /FirstChar 97 /LastChar 97 /Widths [1000] >> >> >>",
		fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(glifo), glifo))
	var cols []int
	for x := range 30 {
		if p := img.RGBAAt(x, 57); p.R < 128 {
			cols = append(cols, x)
		}
	}
	if len(cols) != 10 || cols[0] != 10 {
		t.Errorf("glifo Type 3 de 10,2 a 20,5: columnas %v; quiero de la 10 a la 19", cols)
	}
}
