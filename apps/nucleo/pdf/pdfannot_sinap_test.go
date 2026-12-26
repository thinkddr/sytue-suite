// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"fmt"
	"image"
	"image/color"
	"testing"
)

// pintarAnotacion pinta una página de 100×100 con `contenido` y una única
// anotación, y devuelve la imagen a escala 1 (un píxel por punto, con el eje Y
// hacia abajo: el punto (x, y) del PDF es el píxel (x, 100−y)).
func pintarAnotacion(t *testing.T, contenido, anot string) *image.RGBA {
	t.Helper()
	return pintarAnotacionEn(t, "", contenido, anot)
}

// pintarWidget pinta un widget en un formulario: sin /AcroForm, PDFium no
// redibuja ninguno (aparienciaRegenerada).
func pintarWidget(t *testing.T, anot string) *image.RGBA {
	t.Helper()
	return pintarAnotacionEn(t, acroFormDelWidget, "", anot)
}

// acroFormDelWidget es el /AcroForm de un documento con un solo campo, el 5.
const acroFormDelWidget = "/AcroForm << /Fields [5 0 R] >>"

func pintarAnotacionEn(t *testing.T, extrasCatalogo, contenido, anot string) *image.RGBA {
	t.Helper()
	d, err := LeerPDF(pdfConCatalogo(t, extrasCatalogo, contenido, "/Annots [5 0 R]", "<< /Type /Annot "+anot+" >>"))
	if err != nil {
		t.Fatal(err)
	}
	img, err := d.RenderizarPaginaRGBA(0, OpcionesRender{Escala: 1})
	if err != nil {
		t.Fatal(err)
	}
	return img
}

// Las anotaciones de marcado sin /AP se pintan a partir de su diccionario, como
// hacen Acrobat, Foxit y Poppler. Antes no se pintaban: un documento revisado en
// Okular o anotado con una biblioteca de JavaScript llegaba sin sus marcas
// (los `annotation-*-without-appearance.pdf` de pdf.js, bug1538111, issue20062…).
func TestAnotacionesDeMarcadoSinApariencia(t *testing.T) {
	blanco := color.RGBA{255, 255, 255, 255}
	negro := color.RGBA{0, 0, 0, 255}
	rojo := color.RGBA{255, 0, 0, 255}
	azul := color.RGBA{0, 0, 255, 255}
	verde := color.RGBA{0, 255, 0, 255}
	amarillo := color.RGBA{255, 255, 0, 255}
	type punto struct {
		x, y int
		c    color.RGBA
	}
	casos := []struct {
		nombre, contenido, anot string
		puntos                  []punto
	}{
		{
			"cuadrado con borde y relleno", "",
			"/Subtype /Square /Rect [10 10 90 90] /Border [0 0 4] /C [0 0 1] /IC [1 0 0]",
			[]punto{{11, 50, azul}, {50, 50, rojo}, {5, 50, blanco}},
		},
		{
			"círculo hueco", "",
			"/Subtype /Circle /Rect [10 10 90 90] /BS << /W 4 >> /C [0 0 1]",
			[]punto{{50, 12, azul}, {50, 50, blanco}},
		},
		{
			"/C vacío y sin /IC: nada", "",
			"/Subtype /Square /Rect [10 10 90 90] /Border [0 0 4] /C []",
			[]punto{{11, 50, blanco}},
		},
		{
			"oculta", "",
			"/Subtype /Square /Rect [10 10 90 90] /Border [0 0 4] /C [0 0 1] /F 2",
			[]punto{{11, 50, blanco}},
		},
		{
			"línea con flecha cerrada", "",
			"/Subtype /Line /Rect [0 0 1 1] /L [10 50 90 50] /LE [/None /ClosedArrow] /BS << /W 2 >> /C [0 0 1] /IC [1 0 0]",
			// (83,5, 50,5) cae dentro de la punta, que tapa el final de la línea.
			[]punto{{50, 50, azul}, {83, 49, rojo}, {20, 47, blanco}},
		},
		{
			"línea sin terminaciones", "",
			"/Subtype /Line /Rect [0 0 1 1] /L [10 50 90 50] /BS << /W 2 >> /C [0 0 1] /IC [1 0 0]",
			[]punto{{50, 50, azul}, {83, 49, azul}, {82, 47, blanco}},
		},
		{
			"polígono solo relleno", "",
			"/Subtype /Polygon /Rect [0 0 1 1] /Vertices [10 10 90 10 50 90] /C [] /IC [0 1 0]",
			[]punto{{50, 63, verde}, {12, 20, blanco}},
		},
		{
			// El /Rect no cubre el trazo: se coloca por su geometría.
			"tinta fuera de su /Rect", "",
			"/Subtype /Ink /Rect [0 0 1 1] /InkList [[10 50 90 50]] /BS << /W 3 >> /C [1 0 0]",
			[]punto{{50, 50, rojo}, {50, 40, blanco}},
		},
		{
			// Multiplicar: lo negro de debajo se sigue viendo negro.
			"resaltado en el orden de Acrobat", "0 0 0 rg 40 40 20 20 re f",
			"/Subtype /Highlight /Rect [10 30 90 70] /QuadPoints [10 70 90 70 10 30 90 30] /C [1 1 0]",
			[]punto{{15, 50, amarillo}, {50, 50, negro}, {50, 20, blanco}},
		},
		{
			"resaltado en el orden de la norma", "",
			"/Subtype /Highlight /Rect [10 30 90 70] /QuadPoints [10 30 90 30 90 70 10 70]",
			[]punto{{15, 50, amarillo}, {50, 20, blanco}},
		},
		{
			// La raya, de un punto, va de 21 a 22: llena la fila 78.
			"subrayado", "",
			"/Subtype /Underline /Rect [10 20 90 40] /QuadPoints [10 40 90 40 10 20.5 90 20.5] /C [0 0 0]",
			[]punto{{50, 78, negro}, {50, 70, blanco}},
		},
		{
			"tachado", "",
			"/Subtype /StrikeOut /Rect [10 21 90 40] /QuadPoints [10 40 90 40 10 21 90 21] /C [0 0 0]",
			[]punto{{50, 69, negro}, {50, 78, blanco}},
		},
		{
			// Un /Rect de un punto: el icono va en su esquina de arriba a la izquierda.
			"nota", "",
			"/Subtype /Text /Rect [10 80 10 80] /C [1 1 0]",
			[]punto{{20, 28, amarillo}, {50, 50, blanco}},
		},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			img := pintarAnotacion(t, c.contenido, c.anot)
			for _, p := range c.puntos {
				if got := img.RGBAAt(p.x, p.y); !cercaRGBA(got, p.c) {
					t.Errorf("(%d, %d): %v, se esperaba %v", p.x, p.y, got, p.c)
				}
			}
		})
	}
}

// /CA vela la anotación entera, borde y relleno.
func TestAnotacionDeMarcadoConOpacidad(t *testing.T) {
	img := pintarAnotacion(t, "",
		"/Subtype /Square /Rect [10 10 90 90] /Border [0 0 0] /IC [0 0 1] /CA 0.5")
	if got := img.RGBAAt(50, 50); !cercaRGBA(got, color.RGBA{127, 127, 255, 255}) {
		t.Errorf("relleno con /CA 0.5: %v", got)
	}
}

// Aplanar funde también lo que se pinta sin /AP: si no, al aplanar un documento
// revisado desaparecían sus rectángulos y resaltados, que sí se estaban viendo.
func TestAplanarAnotacionDeMarcadoSinApariencia(t *testing.T) {
	d, err := LeerPDF(pdfConContenido(t, "", "/Annots [5 0 R]",
		"<< /Type /Annot /Subtype /Square /Rect [10 10 90 90] /Border [0 0 4] /C [0 0 1] /IC [1 0 0] /CA 0.5 >>"))
	if err != nil {
		t.Fatal(err)
	}
	plano, err := AplanarAnotacionesPDF(d)
	if err != nil {
		t.Fatal(err)
	}
	d2, err := LeerPDF(plano)
	if err != nil {
		t.Fatal(err)
	}
	if n := len(d2.AnotacionesDelDocumento()); n != 0 {
		t.Fatalf("quedan %d anotaciones tras aplanar", n)
	}
	img, err := d2.RenderizarPaginaRGBA(0, OpcionesRender{Escala: 1})
	if err != nil {
		t.Fatal(err)
	}
	if got := img.RGBAAt(50, 50); !cercaRGBA(got, color.RGBA{255, 127, 127, 255}) {
		t.Errorf("relleno aplanado: %v, se esperaba rojo al 50 %%", got)
	}
	if got := img.RGBAAt(11, 50); !cercaRGBA(got, color.RGBA{127, 127, 255, 255}) {
		t.Errorf("borde aplanado: %v, se esperaba azul al 50 %%", got)
	}
}

// Un /Stamp sin /AP se dibuja con el sello de su /Name (Draft si no lo trae),
// como hacen Acrobat y Poppler; un nombre que no es de los de la norma no se
// inventa, y /C [] es «sin color». Uno que trae /AP sin /N, vacío o con solo
// /D o /R, no: ni PDFium ni Poppler pintan nada. Con un /N que no vale, sí,
// como Poppler.
//
// VISTO EN ROJO (2026-12-21): sin mirar /N, «/AP con solo /D» y «/AP vacío»
// salían con el Draft.
func TestSelloSinApariencia(t *testing.T) {
	casos := []struct {
		nombre, anot string
		quiere       func(color.RGBA) bool
		hay          bool
	}{
		{"draft por omisión", "/Rect [5 30 95 70]", func(c color.RGBA) bool { return c.R < 128 && c.R == c.G && c.G == c.B }, true},
		{"aprobado en rojo", "/Rect [5 30 95 70] /Name /Approved /C [1 0 0]", func(c color.RGBA) bool { return c.R > 200 && c.G < 60 && c.B < 60 }, true},
		{"nombre inventado", "/Rect [5 30 95 70] /Name /Inventado", nil, false},
		{"sin color", "/Rect [5 30 95 70] /C []", nil, false},
		{"/AP con solo /D", "/Rect [5 30 95 70] /AP << /D << >> >>", nil, false},
		{"/AP vacío", "/Rect [5 30 95 70] /AP << >>", nil, false},
		{"/N que no vale", "/Rect [5 30 95 70] /AP << /N << >> >>", func(c color.RGBA) bool { return c.R < 128 && c.R == c.G && c.G == c.B }, true},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			img := pintarAnotacion(t, "", "/Subtype /Stamp "+c.anot)
			tinta, buscado := 0, 0
			for y := 0; y < 100; y++ {
				for x := 0; x < 100; x++ {
					p := img.RGBAAt(x, y)
					if p == (color.RGBA{255, 255, 255, 255}) {
						continue
					}
					tinta++
					if y < 30 || y > 70 {
						t.Fatalf("(%d, %d) = %v fuera del /Rect", x, y, p)
					}
					if c.quiere != nil && c.quiere(p) {
						buscado++
					}
				}
			}
			if !c.hay {
				if tinta != 0 {
					t.Fatalf("%d píxeles pintados, no se esperaba ninguno", tinta)
				}
				return
			}
			// El recuadro y el texto: bastante más que un marco de un punto.
			if buscado < 400 {
				t.Fatalf("%d píxeles del color del sello (de %d pintados)", buscado, tinta)
			}
		})
	}
}

// Un dibujo por estados sin decir en cuál está: el apagado, como PDFium y Poppler
// (isartor-6-5-3-t04-fail-d.pdf). Con uno solo no hay duda.
func TestDibujoPorEstadosSinDecirCual(t *testing.T) {
	conDirectoriosFuentes(t)
	deColor := func(c string) string {
		return flujoPDF("/Type /XObject /Subtype /Form /BBox [0 0 40 20]", []byte(c+" rg 0 0 40 20 re f"))
	}
	for estados, quiere := range map[string]string{
		"/N << /Si 5 0 R /Off 6 0 R >>":                   "verde",
		"/N << /Si 5 0 R /No 6 0 R >>":                    "nada",
		"/N << /Si 5 0 R >>":                              "rojo",
		"/N << /Si 5 0 R /Off 6 0 R >> >> /AS /Si /MK <<": "rojo",
	} {
		d := reabrir(t, pdfDe200(t, "", "", "/Annots [<< /Type /Annot /Subtype /Widget /FT /Btn /T (a) /F 4 /Rect [20 20 60 40] /AP << "+estados+" >> >>]", deColor("1 0 0"), deColor("0 1 0")))
		im, err := d.RenderizarPaginaRGBA(0, OpcionesRender{Escala: 1})
		if err != nil {
			t.Fatal(err)
		}
		se := "nada"
		switch c := im.RGBAAt(40, 170); {
		case c.R > 200 && c.G < 50:
			se = "rojo"
		case c.G > 200 && c.R < 50:
			se = "verde"
		}
		if se != quiere {
			t.Errorf("%s: se ve %s, y era %s", estados, se, quiere)
		}
	}
}

// Un widget sin /AP y sin valor que escribir enseña al menos el recuadro de su
// /MK, como en Acrobat y Poppler: el botón sin rótulo y el campo de firma vacío
// de los `6-9-t01-fail-*.pdf` de veraPDF salían en blanco.
func TestWidgetSinAparienciaEnseñaSuRecuadro(t *testing.T) {
	gris := color.RGBA{192, 192, 192, 255}
	amarillo := color.RGBA{255, 255, 170, 255}
	blanco := color.RGBA{255, 255, 255, 255}
	casos := []struct {
		nombre, anot, mk string
		quiere           color.RGBA
	}{
		{"botón", "/FT /Btn /Ff 65536", "<< /BG [0.75293] /BC [0 0 0] >>", gris},
		{"firma", "/FT /Sig /BS << /W 2 >>", "<< /BG [1 1 0.666656] /BC [0 0 0] >>", amarillo},
		{"texto vacío", "/FT /Tx", "<< /BG [0.75293] >>", gris},
		{"botón sin /MK", "/FT /Btn /Ff 65536", "<< >>", blanco},
		// Una casilla sin /AP ni /AS está en «Off», y PDFium la dibuja con su
		// fondo (pdfformcasilla.go).
		{"casilla", "/FT /Btn", "<< /BG [0.75293] >>", gris},
	}
	for _, c := range casos {
		for _, indirecto := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/%v", c.nombre, indirecto), func(t *testing.T) {
				objs := []string{"<< /Type /Annot /Subtype /Widget /Rect [10 10 90 50] /T (C) " + c.anot + " /MK " + c.mk + " >>"}
				if indirecto {
					objs = []string{"<< /Type /Annot /Subtype /Widget /Rect [10 10 90 50] /T (C) " + c.anot + " /MK 6 0 R >>", c.mk}
				}
				d, err := LeerPDF(pdfConCatalogo(t, acroFormDelWidget, "", "/Annots [5 0 R]", objs...))
				if err != nil {
					t.Fatal(err)
				}
				img, err := d.RenderizarPaginaRGBA(0, OpcionesRender{Escala: 1})
				if err != nil {
					t.Fatal(err)
				}
				if got := img.RGBAAt(50, 70); !cercaRGBA(got, c.quiere) {
					t.Errorf("dentro: %v, se esperaba %v", got, c.quiere)
				}
				if got := img.RGBAAt(50, 20); got != blanco {
					t.Errorf("fuera: %v", got)
				}
			})
		}
	}
}

// El /S de /BS de un widget sin /AP manda en su recuadro (§12.5.4), como en
// Acrobat y PDFium: biselado (/B) y hundido (/I) llevan por dentro del borde un
// bisel de su mismo grosor, a trazos (/D) el borde va a trazos y subrayado (/U)
// es solo el lado de abajo. Antes los cinco eran un recuadro liso.
func TestBiselesDeWidgetSinApariencia(t *testing.T) {
	rojo, fondo := color.RGBA{255, 0, 0, 255}, color.RGBA{204, 204, 255, 255}
	blanco, gris, plata := color.RGBA{255, 255, 255, 255}, color.RGBA{128, 128, 128, 255}, color.RGBA{191, 191, 191, 255}
	pinta := func(t *testing.T, bs, mk string) *image.RGBA {
		t.Helper()
		// [10 10 90 50] con 4 de grosor: el borde ocupa de 10 a 14 desde cada
		// lado y el bisel, de 14 a 18. En píxeles, la caja va de (10, 50) a (90, 90).
		return pintarWidget(t, "/Subtype /Widget /FT /Tx /T (C) /Rect [10 10 90 50] /BS << /W 4 "+bs+
			" >> /MK "+mk)
	}
	type punto struct {
		x, y  int
		color color.RGBA
	}
	casos := []struct {
		nombre, bs, mk string
		puntos         []punto
	}{
		{"biselado", "/S /B", "<< /BC [1 0 0] /BG [0.8 0.8 1] >>", []punto{
			{50, 52, rojo},
			{50, 56, blanco},
			{16, 70, blanco},
			{50, 84, color.RGBA{102, 102, 128, 255}},
			{84, 70, color.RGBA{102, 102, 128, 255}},
			{50, 70, fondo},
			{88, 70, rojo},
		}},
		{"hundido", "/S /I", "<< /BC [1 0 0] /BG [0.8 0.8 1] >>", []punto{
			{50, 52, rojo}, {50, 56, gris}, {16, 70, gris}, {50, 84, plata}, {84, 70, plata}, {50, 70, fondo},
		}},
		{"biselado sin fondo", "/S /B", "<< /BC [0 0 1] >>", []punto{{50, 56, blanco}, {50, 84, gris}, {84, 70, gris}}},
		{"biselado sin borde", "/S /B", "<< /BG [0.8 0.8 1] >>", []punto{
			{50, 52, fondo}, {50, 56, blanco}, {50, 84, color.RGBA{102, 102, 128, 255}},
		}},
		{"liso", "/S /S", "<< /BC [1 0 0] /BG [0.8 0.8 1] >>", []punto{{50, 52, rojo}, {50, 56, fondo}, {50, 84, fondo}}},
		{"subrayado", "/S /U", "<< /BC [1 0 0] /BG [0.8 0.8 1] >>", []punto{
			{50, 52, fondo}, {12, 70, fondo}, {88, 70, fondo}, {50, 88, rojo},
		}},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			img := pinta(t, c.bs, c.mk)
			for _, p := range c.puntos {
				if got := img.RGBAAt(p.x, p.y); !cercaRGBA(got, p.color) {
					t.Errorf("(%d, %d) = %v; quería %v", p.x, p.y, got, p.color)
				}
			}
		})
	}
	t.Run("a trazos", func(t *testing.T) {
		// Trazos de 3 y huecos de 3, digan lo que digan los /D: es lo que
		// escribe PDFium al redibujar un widget. Empiezan abajo a la izquierda
		// y suben, como en PDFium.
		izquierda := []punto{{12, 87, rojo}, {12, 84, fondo}, {12, 81, rojo}}
		for _, c := range []struct {
			bs        string
			trazo     int
			izquierda []punto
		}{
			{"/S /D", 3, izquierda},
			{"/S /D /D [6 2]", 3, izquierda},
			{"/S /D /D [-1 2]", 3, izquierda},
		} {
			img := pinta(t, c.bs, "<< /BC [1 0 0] /BG [0.8 0.8 1] >>")
			// Lo más largo seguido de rojo por arriba es un trazo.
			largo, mayor := 0, 0
			for x := 14; x < 86; x++ {
				if cercaRGBA(img.RGBAAt(x, 52), rojo) {
					largo++
					mayor = max(mayor, largo)
				} else {
					largo = 0
				}
			}
			if c.trazo == 0 && mayor != 72 || c.trazo > 0 && (mayor < c.trazo-1 || mayor > c.trazo+1) {
				t.Errorf("%s: trazo de %d px", c.bs, mayor)
			}
			for _, p := range c.izquierda {
				if got := img.RGBAAt(p.x, p.y); !cercaRGBA(got, p.color) {
					t.Errorf("%s: (%d, %d) = %v; quería %v", c.bs, p.x, p.y, got, p.color)
				}
			}
		}
	})
}

// Un /FileAttachment o un /Sound sin /AP llevan el icono de su /Name sobre un
// cuadro del color de /C, como en Poppler; un /Caret, el signo de inserción
// relleno del color de /C, y sin /C ninguno. Antes no se veía nada.
func TestIconosYCircunflejoSinApariencia(t *testing.T) {
	blanco := color.RGBA{255, 255, 255, 255}
	rojo := color.RGBA{255, 0, 0, 255}
	azul := color.RGBA{0, 0, 255, 255}
	type punto struct {
		x, y int
		c    color.RGBA
	}
	casos := []struct {
		nombre, anot string
		caja         image.Rectangle // donde puede haber tinta; vacía, ninguna
		puntos       []punto
		blancos      int // píxeles blancos dentro del cuadro, como mínimo: el icono
	}{
		{
			"adjunto con color", "/Subtype /FileAttachment /Rect [10 70 30 90] /C [0 0 1] /Name /Paperclip",
			image.Rect(10, 10, 30, 30),
			[]punto{{12, 12, azul}},
			15,
		},
		{
			"adjunto sin color", "/Subtype /FileAttachment /Rect [10 70 30 90]",
			image.Rect(10, 10, 30, 30),
			[]punto{{12, 12, blanco}},
			0,
		},
		{
			"adjunto en un punto", "/Subtype /FileAttachment /Rect [10 90 10 90] /C [1 0 0] /Name /Tag",
			image.Rect(10, 10, 30, 30),
			[]punto{{12, 12, rojo}},
			12,
		},
		{
			"adjunto sin color de /C []", "/Subtype /FileAttachment /Rect [10 70 30 90] /C []",
			image.Rectangle{},
			nil, 0,
		},
		{
			"micrófono", "/Subtype /Sound /Rect [10 70 30 90] /C [1 0 0] /Name /Mic",
			image.Rect(10, 10, 30, 30),
			[]punto{{12, 12, rojo}},
			15,
		},
		// El vértice arriba y la base hundida: en el centro, por debajo de un
		// tercio de la altura, no hay tinta.
		{
			"circunflejo", "/Subtype /Caret /Rect [20 20 80 80] /C [1 0 0]",
			image.Rect(20, 20, 80, 80),
			[]punto{{50, 40, rojo}, {50, 27, rojo}, {50, 75, blanco}, {42, 70, blanco}, {58, 70, blanco}},
			0,
		},
		{
			"circunflejo con /RD", "/Subtype /Caret /Rect [0 0 100 100] /RD [20 20 20 20] /C [0 0 1]",
			image.Rect(20, 20, 80, 80),
			[]punto{{50, 40, azul}, {50, 75, blanco}},
			0,
		},
		{
			"circunflejo con /C []", "/Subtype /Caret /Rect [20 20 80 80] /C []",
			image.Rectangle{},
			nil, 0,
		},
		{
			"circunflejo sin /C", "/Subtype /Caret /Rect [20 20 80 80]",
			image.Rectangle{},
			nil, 0,
		},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			img := pintarAnotacion(t, "", c.anot)
			tinta, blancos := 0, 0
			for y := 0; y < 100; y++ {
				for x := 0; x < 100; x++ {
					p := img.RGBAAt(x, y)
					dentro := (image.Point{X: x, Y: y}).In(c.caja)
					if p == blanco {
						// El cuadro deja un punto de margen: lo blanco de
						// dentro es el icono.
						if (image.Point{X: x, Y: y}).In(c.caja.Inset(2)) {
							blancos++
						}
						continue
					}
					tinta++
					if !dentro {
						t.Fatalf("(%d, %d) = %v fuera de %v", x, y, p, c.caja)
					}
				}
			}
			if c.caja.Empty() {
				return
			}
			if tinta < 40 {
				t.Errorf("solo %d píxeles pintados", tinta)
			}
			if blancos < c.blancos {
				t.Errorf("%d píxeles blancos dentro: falta el icono sobre el cuadro", blancos)
			}
			for _, p := range c.puntos {
				if got := img.RGBAAt(p.x, p.y); !cercaRGBA(got, p.c) {
					t.Errorf("(%d, %d) = %v, se esperaba %v", p.x, p.y, got, p.c)
				}
			}
		})
	}
}

// Cada /Name tiene su icono, y uno que no es de la norma para su tipo toma el
// de omisión: PushPin en un adjunto, Speaker en un sonido.
func TestIconoSegunElNombre(t *testing.T) {
	pintar := func(sub, nombre string) string {
		img := pintarAnotacion(t, "", "/Subtype /"+sub+" /Rect [0 0 100 100] /Name /"+nombre)
		return string(img.Pix)
	}
	vistos := map[string]string{}
	for _, c := range [][2]string{
		{"FileAttachment", "PushPin"},
		{"FileAttachment", "Paperclip"},
		{"FileAttachment", "Graph"},
		{"FileAttachment", "Tag"},
		{"Sound", "Speaker"},
		{"Sound", "Mic"},
	} {
		px := pintar(c[0], c[1])
		if otro, ok := vistos[px]; ok {
			t.Errorf("%s /%s se pinta igual que %s", c[0], c[1], otro)
		}
		vistos[px] = c[0] + " /" + c[1]
	}
	if pintar("FileAttachment", "Mic") != pintar("FileAttachment", "PushPin") {
		t.Error("un adjunto con un /Name de sonido debería llevar la chincheta")
	}
	if pintar("Sound", "Paperclip") != pintar("Sound", "Speaker") {
		t.Error("un sonido con un /Name de adjunto debería llevar el altavoz")
	}
}

// Un /FreeText sin /AP lleva, como en Poppler y PDFium, el fondo de /C y el
// borde de /BS o /Border (1 pt si no dicen nada) en el color del texto de /DA,
// todo con la opacidad de /CA. Antes salía solo el texto, sin su cuadro.
func TestCuadroDeTextoLibreSinApariencia(t *testing.T) {
	blanco := color.RGBA{255, 255, 255, 255}
	negro := color.RGBA{0, 0, 0, 255}
	rojo := color.RGBA{255, 0, 0, 255}
	azul := color.RGBA{0, 0, 255, 255}
	// El cuadro va de x 10 a 90 y, en la imagen, de y 50 a 90: (85, 85) es
	// fondo sin texto, (10, 70) el borde de la izquierda y (50, 50) el de arriba.
	casos := []struct {
		nombre, extra      string
		fondo, izq, arriba color.RGBA
	}{
		{"fondo y borde", "/C [1 0 0]", rojo, negro, negro},
		{"sin color de fondo", "/C []", blanco, negro, negro},
		{"sin borde", "/C [1 0 0] /BS << /W 0 >>", rojo, rojo, rojo},
		{"/Border sin grosor", "/C [1 0 0] /Border [0 0 0]", rojo, rojo, rojo},
		{"borde del color del texto", "/DA (0 0 1 rg /Helv 12 Tf)", blanco, azul, azul},
		{"borde subrayado", "/C [1 0 0] /BS << /S /U >>", rojo, rojo, rojo},
		{"fondo gris", "/C [0.5]", color.RGBA{128, 128, 128, 255}, negro, negro},
		// Cada cosa se compone con /CA, como en Poppler: el borde, sobre el
		// fondo ya velado.
		{"opacidad", "/C [1 0 0] /CA 0.5", color.RGBA{255, 128, 128, 255}, color.RGBA{128, 64, 64, 255}, color.RGBA{128, 64, 64, 255}},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			img := pintarAnotacion(t, "", "/Subtype /FreeText /Rect [10 10 90 50] /Contents (Hola) "+c.extra)
			for _, p := range []struct {
				x, y int
				c    color.RGBA
			}{{85, 85, c.fondo}, {10, 70, c.izq}, {50, 50, c.arriba}, {9, 70, blanco}, {50, 49, blanco}} {
				if got := img.RGBAAt(p.x, p.y); !cercaRGBA(got, p.c) {
					t.Errorf("(%d, %d) = %v, se esperaba %v", p.x, p.y, got, p.c)
				}
			}
		})
	}
}
