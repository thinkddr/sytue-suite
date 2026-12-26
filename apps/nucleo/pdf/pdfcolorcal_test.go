// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"testing"
)

// cercano dice si dos colores CSS #rrggbb se separan como mucho `tol` por canal.
func cercano(a, b string, tol int) bool {
	ra, ga, ba := desdeCSS(a)
	rb, gb, bb := desdeCSS(b)
	d := func(x, y byte) int { return max(int(x)-int(y), int(y)-int(x)) }
	return d(ra, rb) <= tol && d(ga, gb) <= tol && d(ba, bb) <= tol
}

func TestEspaciosCalibrados(t *testing.T) {
	d, err := LeerPDF(pdfConContenido(t, "", ""))
	if err != nil {
		t.Fatal(err)
	}
	l := &lienzo{d: d}
	d65 := pdfArray{0.9505, 1.0, 1.089}
	e := pdfArray{1.0, 1.0, 1.0}
	calRGB := func(dict pdfDict) *espacioColor { return l.espacio(pdfArray{pdfName("CalRGB"), dict}, 0) }
	calGray := func(dict pdfDict) *espacioColor { return l.espacio(pdfArray{pdfName("CalGray"), dict}, 0) }

	// El CalRGB que escribe Distiller es sRGB con otro nombre: pinta lo mismo.
	distiller := calRGB(pdfDict{
		"WhitePoint": d65, "Gamma": pdfArray{2.2, 2.2, 2.2},
		"Matrix": pdfArray{0.4124, 0.2126, 0.0193, 0.3576, 0.7152, 0.1192, 0.1805, 0.0722, 0.9505},
	})
	for _, c := range []struct {
		in   []float64
		want string
	}{{[]float64{0.5, 0.5, 0.5}, "#808080"}, {[]float64{1, 0, 0}, "#ff0000"}, {[]float64{0.2, 0.6, 0.9}, "#3399e6"}} {
		if got := distiller.css(c.in); !cercano(got, c.want, 4) {
			t.Errorf("CalRGB de Distiller %v = %s, quería ≈ %s", c.in, got, c.want)
		}
	}

	// Gamma 1 es LINEAL: la mitad de la luz es un gris claro en sRGB, no #808080.
	lineal := calRGB(pdfDict{"WhitePoint": e})
	if got := lineal.css([]float64{0.5, 0.5, 0.5}); !cercano(got, "#bcbcbc", 3) {
		t.Errorf("CalRGB lineal 0,5 = %s, quería ≈ #bcbcbc", got)
	}
	// Y la matriz identidad hace del primer componente la X de CIE, que en sRGB
	// es un rojo con algo de azul (como lo pintan Poppler y pdf.js).
	if got := lineal.css([]float64{0.75, 0, 0}); !cercano(got, "#ff003a", 12) {
		t.Errorf("CalRGB lineal (0,75 0 0) = %s, quería ≈ #ff003a", got)
	}

	// Con un blanco que no es el de sRGB, los colores vivos son los de PDFium, medidos: el D50
	// de un escáner, una lámpara, y dos blancos imposibles de calrgb.pdf.
	for _, c := range []struct {
		que                string
		blanco, gamma, mat pdfArray
		in                 []float64
		want               string
	}{
		{
			"D50",
			pdfArray{0.9642, 1.0, 0.8249},
			pdfArray{2.2, 2.2, 2.2},
			pdfArray{0.4361, 0.2225, 0.0139, 0.3851, 0.7169, 0.0971, 0.1431, 0.0606, 0.7141},
			[]float64{0, 1, 1},
			"#57ffff",
		},
		{
			"lámpara",
			pdfArray{1.0985, 1.0, 0.3558},
			pdfArray{2.2, 2.2, 2.2},
			pdfArray{0.4, 0.2, 0.01, 0.35, 0.7, 0.05, 0.3485, 0.1, 0.2958},
			[]float64{0.75, 1, 0},
			"#95ff00",
		},
		{"azulado", pdfArray{0.7, 1.0, 2.0}, nil, nil, []float64{0, 0, 0.75}, "#ff2aab"},
		{"verde", pdfArray{0.2, 1.0, 0.2}, nil, nil, []float64{0, 0.5, 0.5}, "#ffc7ff"},
		{
			"el blanco es blanco",
			pdfArray{0.2, 1.0, 0.2},
			nil,
			pdfArray{0.1, 0.5, 0.1, 0.05, 0.3, 0.05, 0.05, 0.2, 0.05},
			[]float64{1, 1, 1},
			"#ffffff",
		},
	} {
		ec := calRGB(pdfDict{"WhitePoint": c.blanco, "Gamma": c.gamma, "Matrix": c.mat})
		if got := ec.css(c.in); !cercano(got, c.want, 3) {
			t.Errorf("CalRGB %s, %v = %s, quería ≈ %s", c.que, c.in, got, c.want)
		}
	}
	// CalGray: /Gamma es un número.
	for _, c := range []struct {
		gamma float64
		in    float64
		want  string
	}{{1, 0.5, "#bcbcbc"}, {2.2, 0.5, "#808080"}, {5, 0.8, "#9b9b9b"}} {
		gris := calGray(pdfDict{"WhitePoint": e, "Gamma": c.gamma})
		if gris.componentes() != 1 {
			t.Fatalf("CalGray con %d componentes", gris.componentes())
		}
		if got := gris.css([]float64{c.in}); !cercano(got, c.want, 3) {
			t.Errorf("CalGray gamma %g de %g = %s, quería ≈ %s", c.gamma, c.in, got, c.want)
		}
	}

	// Sin /WhitePoint, que es obligatorio, se queda en el de dispositivo.
	if ec := calRGB(pdfDict{}); ec != espacioRGB {
		t.Errorf("CalRGB sin blanco: %+v", ec)
	}
	if ec := calGray(pdfDict{"Gamma": 2.2}); ec != espacioGris {
		t.Errorf("CalGray sin blanco: %+v", ec)
	}
}

// Los colores de un /Lab, medidos en PDFium: el blanco no cambia nada, y el /Range, solo
// lo que dice una paleta.
func TestEspacioLabComoPDFium(t *testing.T) {
	d, err := LeerPDF(pdfConContenido(t, "", ""))
	if err != nil {
		t.Fatal(err)
	}
	l := &lienzo{d: d}
	for _, dict := range []pdfDict{
		{"WhitePoint": pdfArray{0.9642, 1.0, 0.8249}, "Range": pdfArray{int64(-20), int64(20), int64(-20), int64(20)}},
		{"WhitePoint": pdfArray{0.9505, 1.0, 1.089}},
		{"WhitePoint": pdfArray{1.0985, 1.0, 0.3558}, "Range": pdfArray{int64(-128), int64(127), int64(-128), int64(127)}},
	} {
		ec := l.espacio(pdfArray{pdfName("Lab"), dict}, 0)
		for _, c := range []struct {
			lab  []float64
			want string
		}{
			{[]float64{60, 60, 60}, "#fe5825"},
			{[]float64{40, 60, -60}, "#8730c2"},
			{[]float64{80, -60, 20}, "#24e19f"},
			{[]float64{60, -20, -60}, "#009ffb"},
			{[]float64{95, 20, -60}, "#d2e9ff"},
			{[]float64{40, 0, 0}, "#5f5e5e"},
		} {
			if got := ec.css(c.lab); !cercano(got, c.want, 3) {
				t.Errorf("Lab %v con %v = %s; PDFium, %s", c.lab, dict, got, c.want)
			}
		}
	}
	paleta := pdfString([]byte{185, 55, 25, 188, 132, 60, 228, 220, 100})
	for _, c := range []struct {
		rango pdfObj
		want  [3]string
	}{
		{pdfArray{int64(-128), int64(127), int64(-128), int64(127)}, [3]string{"#00dbff", "#25b9ff", "#ff88ff"}},
		{pdfArray{int64(-20), int64(90), int64(-70), int64(30)}, [3]string{"#50b5ff", "#cf9fff", "#ffa2ff"}},
		{nil, [3]string{"#00d3ff", "#6eb8ff", "#ffa3ff"}},
	} {
		dict := pdfDict{"WhitePoint": pdfArray{0.9642, 1.0, 0.8249}, "Range": c.rango}
		ec := l.espacio(pdfArray{pdfName("Indexed"), pdfArray{pdfName("Lab"), dict}, int64(2), paleta}, 0)
		for i, want := range c.want {
			if got := ec.css([]float64{float64(i)}); !cercano(got, want, 3) {
				t.Errorf("paleta Lab con /Range %v, %d = %s; PDFium, %s", c.rango, i, got, want)
			}
		}
	}
}
