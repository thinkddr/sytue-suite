// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"image/color"
	"math"
	"strings"
	"testing"
)

// marcadoSinAP devuelve el contenido y la caja de la apariencia que se pinta
// para una anotación de marcado que no trae /AP.
func marcadoSinAP(t *testing.T, anot string) (string, [4]float64, bool) {
	t.Helper()
	d, err := LeerPDF(pdfConContenido(t, "", "/Annots [5 0 R]", "<< /Type /Annot /F 4 "+anot+" >>"))
	if err != nil {
		t.Fatal(err)
	}
	ad, _ := d.resolver(pdfRef{Num: 5}).(pdfDict)
	l := &lienzo{d: d, fuentes: map[string]*fuentePDF{}}
	ap, caja, ok := l.aparienciaDeMarcado(ad)
	if !ok {
		return "", caja, false
	}
	return string(ap.Raw), caja, true
}

// El marcado de texto sin apariencia se dibuja con las medidas de PDFium, que
// no dependen de la altura de la línea: raya de un punto a un punto de la base,
// tachado a media altura y dientes de dos puntos. Las cadenas esperadas son las
// que escribe PDFium al generar la apariencia de cada caso.
func TestMarcadoDeTextoComoPDFium(t *testing.T) {
	cuadro := func(x0, y0, x1, y1 string) string {
		return "/QuadPoints [" + x0 + " " + y1 + " " + x1 + " " + y1 + " " + x0 + " " + y0 + " " + x1 + " " + y0 + "]"
	}
	casos := []struct {
		nombre, anot string
		esperado     []string
		no           []string
	}{
		{
			"subrayado", "/Subtype /Underline " + cuadro("20", "200", "220", "210"),
			[]string{"0 0 0 RG 1 w\n", "20 201 m 220 201 l\nS"},
			nil,
		},
		{
			// La altura de la línea no cambia ni el grosor ni la distancia.
			"subrayado alto", "/Subtype /Underline " + cuadro("20", "100", "220", "150"),
			[]string{"1 w\n", "20 101 m 220 101 l\nS"},
			nil,
		},
		{
			"subrayado con borde", "/Subtype /Underline /Border [0 0 3] " + cuadro("20", "100", "220", "120"),
			[]string{"1 w\n", "20 101 m 220 101 l\nS"},
			[]string{"3 w"},
		},
		{
			"tachado", "/Subtype /StrikeOut " + cuadro("20", "100", "220", "150"),
			[]string{"1 w\n", "20 125 m 220 125 l\nS"},
			nil,
		},
		{
			"ondulado", "/Subtype /Squiggly " + cuadro("20", "100", "220", "120"),
			[]string{"1 w\n20 102 m 22 100 l 24 102 l 26 100 l", "216 102 l 218 100 l 220 102 l\nS"},
			[]string{" j\n"},
		},
		{
			"ondulado que acaba bajando", "/Subtype /Squiggly " + cuadro("20", "100", "221", "120"),
			[]string{"218 100 l 220 102 l 221 101 l\nS"},
			nil,
		},
		{
			"ondulado que acaba subiendo", "/Subtype /Squiggly " + cuadro("20", "100", "219.9", "120"),
			[]string{"216 102 l 218 100 l 219.9 101.9 l\nS"},
			nil,
		},
		{
			"ondulado sin enteros", "/Subtype /Squiggly " + cuadro("20.3", "100.4", "220.1", "120"),
			[]string{"20.3 102.4 m 22.3 100.4 l", "218.3 100.4 l 220.1 102.2 l\nS"},
			nil,
		},
		{
			"resaltado", "/Subtype /Highlight " + cuadro("20", "100", "220", "120"),
			[]string{"1 1 0 rg\n", "20 100 m 220 100 l 220 120 l 20 120 l h\nf"},
			nil,
		},
		{
			"gris", "/Subtype /Underline /C [0.5] " + cuadro("20", "100", "220", "120"),
			[]string{"0.5 0.5 0.5 RG 1 w\n"},
			nil,
		},
		{
			"CMYK", "/Subtype /Squiggly /C [0 1 0 0] " + cuadro("20", "100", "220", "120"),
			[]string{colorDeMK(pdfArray{0.0, 1.0, 0.0, 0.0}) + " RG 1 w\n"},
			nil,
		},
		{
			"resaltado gris", "/Subtype /Highlight /C [0.5] " + cuadro("20", "100", "220", "120"),
			[]string{"0.5 0.5 0.5 rg\n"},
			nil,
		},
		{
			// Dos componentes no son un color: PDFium pinta negro.
			"color de dos componentes", "/Subtype /Highlight /C [1 0] " + cuadro("20", "100", "220", "120"),
			[]string{"0 0 0 rg\n"},
			nil,
		},
		{
			"color de cinco componentes", "/Subtype /Underline /C [1 0 0 0 1] " + cuadro("20", "100", "220", "120"),
			[]string{"0 0 0 RG 1 w\n"},
			nil,
		},
		{
			// Un /C que no es un array cuenta como ausente.
			"color que no es array", "/Subtype /Highlight /C 5 " + cuadro("20", "100", "220", "120"),
			[]string{"1 1 0 rg\n"},
			nil,
		},
		{
			"dos cuadros", "/Subtype /Underline /QuadPoints [20 120 220 120 20 100 220 100 30 80 130 80 30 60 130 60]",
			[]string{"20 101 m 220 101 l\nS\n30 61 m 130 61 l\nS"},
			nil,
		},
		{
			"doce números", "/Subtype /Underline /QuadPoints [20 120 220 120 20 100 220 100 1 2 3 4]",
			[]string{"20 101 m 220 101 l\nS\n"},
			[]string{"1 3 m", "2 m"},
		},
		{
			// Las esquinas en el orden de la norma (antihorario) dan lo mismo.
			// PDFium no lo pinta: toma el rectángulo de la segunda y la tercera,
			// que en este orden no tiene anchura.
			"orden de la norma", "/Subtype /StrikeOut /QuadPoints [20 100 220 100 220 120 20 120]",
			[]string{"20 110 m 220 110 l\nS"},
			nil,
		},
		{
			// La zeta de Acrobat empezando por abajo: el techo sigue de
			// izquierda a derecha y el resaltado cubre todo el cuadro.
			"zeta desde abajo", "/Subtype /Highlight /QuadPoints [20 100 220 100 20 120 220 120]",
			[]string{"20 100 m 220 100 l 220 120 l 20 120 l h\nf"},
			nil,
		},
		{
			"zeta desde abajo ondulada", "/Subtype /Squiggly /QuadPoints [20 100 220 100 20 120 220 120]",
			[]string{"20 102 m 22 100 l", "218 100 l 220 102 l\nS"},
			nil,
		},
		{
			// Un carácter por columnas, como en issue13447.pdf: la primera arista
			// es la altura, no el sentido del texto, y se tacha en horizontal.
			"por columnas", "/Subtype /StrikeOut /QuadPoints [370 270 370 280 376 270 376 280]",
			[]string{"370 275 m 376 275 l\nS"},
			nil,
		},
		{
			// Recto pero del revés: PDFium lo pinta abajo, y aquí igual.
			"recto del revés", "/Subtype /Underline /QuadPoints [220 100 20 100 220 120 20 120]",
			[]string{"20 101 m 220 101 l\nS"},
			nil,
		},
		{
			// Girado 45°: la raya sigue el texto, a un punto de la base.
			"girado", "/Subtype /Underline /QuadPoints [50 50 150 150 36 64 136 164]",
			[]string{numPDF(50-math.Sqrt(0.5)) + " " + numPDF(50+math.Sqrt(0.5)) + " m " +
				numPDF(150-math.Sqrt(0.5)) + " " + numPDF(150+math.Sqrt(0.5)) + " l\nS"},
			nil,
		},
		{
			// El mismo, con las dos últimas esquinas en el orden de la norma.
			"girado en el orden de la norma", "/Subtype /Underline /QuadPoints [50 50 150 150 136 164 36 64]",
			[]string{numPDF(50-math.Sqrt(0.5)) + " " + numPDF(50+math.Sqrt(0.5)) + " m " +
				numPDF(150-math.Sqrt(0.5)) + " " + numPDF(150+math.Sqrt(0.5)) + " l\nS"},
			nil,
		},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			got, _, ok := marcadoSinAP(t, c.anot)
			if !ok {
				t.Fatal("no se dibuja")
			}
			for _, e := range c.esperado {
				if !strings.Contains(got, e) {
					t.Errorf("falta %q en\n%s", e, got)
				}
			}
			for _, e := range c.no {
				if strings.Contains(got, e) {
					t.Errorf("sobra %q en\n%s", e, got)
				}
			}
		})
	}
}

// Lo que no se dibuja: sin /QuadPoints (aunque haya /Rect) o con menos de ocho
// números no hay cuadro que marcar, como en PDFium; con /C [] el color es
// transparente, como dice la norma (PDFium lo pinta negro).
func TestMarcadoDeTextoQueNoSeDibuja(t *testing.T) {
	for nombre, anot := range map[string]string{
		"sin cuadros":     "/Subtype /Underline /Rect [20 100 220 120]",
		"siete números":   "/Subtype /Underline /Rect [20 100 220 120] /QuadPoints [20 120 220 120 20 100 220]",
		"color vacío":     "/Subtype /Highlight /C [] /QuadPoints [20 120 220 120 20 100 220 100]",
		"ondulado vacío":  "/Subtype /Squiggly /C [] /QuadPoints [20 120 220 120 20 100 220 100]",
		"cuadro sin alto": "/Subtype /Underline /QuadPoints [20 100 220 100 20 100 220 100]",
	} {
		if got, _, ok := marcadoSinAP(t, anot); ok {
			t.Errorf("%s: se dibuja\n%s", nombre, got)
		}
	}
}

// La caja de la apariencia es la de los cuadros, sin margen para el trazo: lo
// que sale de ella se recorta, como en PDFium.
func TestCajaDelMarcadoDeTexto(t *testing.T) {
	_, caja, ok := marcadoSinAP(t, "/Subtype /Squiggly /Rect [0 0 612 792] "+
		"/QuadPoints [20 120 220 120 20 100 220 100 30 80 130 80 30 60 130 60]")
	if !ok {
		t.Fatal("no se dibuja")
	}
	if caja != [4]float64{20, 60, 220, 120} {
		t.Errorf("caja %v, se esperaba [20 60 220 120]", caja)
	}
}

// Pintado: los dientes del ondulado no pasan de dos puntos sobre la base y la
// punta de abajo queda recortada en ella, sin manchar la fila de debajo.
func TestOnduladoPintadoComoPDFium(t *testing.T) {
	img := pintarAnotacion(t, "", "/Subtype /Squiggly /QuadPoints [10 40 90 40 10 20 90 20]")
	tinta := func(y int) int {
		n := 0
		for x := 10; x < 90; x++ {
			if g := img.RGBAAt(x, y); g.R < 200 {
				n++
			}
		}
		return n
	}
	// Fila 78: de y = 21 a 22, dentro del diente.
	if n := tinta(78); n < 20 {
		t.Errorf("fila 78: %d píxeles con tinta, se esperaba el diente", n)
	}
	// Fila 80: de y = 19 a 20, bajo la base; y la 75, por encima del diente.
	for _, y := range []int{80, 75} {
		if n := tinta(y); n != 0 {
			t.Errorf("fila %d: %d píxeles con tinta, se esperaba nada", y, n)
		}
	}
	if g := img.RGBAAt(50, 50); g != (color.RGBA{255, 255, 255, 255}) {
		t.Errorf("(50, 50): %v, se esperaba blanco", g)
	}
}
