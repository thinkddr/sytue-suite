// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
)

// paraDividir es un documento con una página por cada peso, en bytes, y una fuente de `comun`
// bytes que usan todas.
func paraDividir(t *testing.T, comun int, pesos ...int) *PDFDoc {
	t.Helper()
	ruido := rand.New(rand.NewPCG(1, 2)) //nolint:gosec // G404: relleno de prueba, siempre el mismo.
	relleno := func(n int) string {
		b := make([]byte, n)
		for i := range b {
			b[i] = byte('A' + ruido.IntN(26))
		}
		return string(b)
	}
	objs := make([]string, 0, 3+2*len(pesos))
	objs = append(objs,
		"<< /Type /Catalog /Pages 2 0 R >>", "",
		fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", comun, relleno(comun)))
	kids := make([]string, 0, len(pesos))
	for _, n := range pesos {
		contenido := "0 0 10 10 re f %" + relleno(n)
		kids = append(kids, fmt.Sprintf("%d 0 R", len(objs)+1))
		objs = append(objs,
			fmt.Sprintf("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 100 100] /Contents %d 0 R /Resources << /Properties << /P0 << /De 3 0 R >> >> >> >>", len(objs)+2),
			fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(contenido), contenido))
	}
	objs[1] = fmt.Sprintf("<< /Type /Pages /Count %d /Kids [%s] >>", len(kids), strings.Join(kids, " "))
	return reabrir(t, pdfMinimo(t, "<< /Root 1 0 R >>", objs))
}

func partesDichas(p DivisionPropuesta) string {
	out := make([]string, 0, len(p.Partes))
	for _, x := range p.Partes {
		out = append(out, fmt.Sprintf("%d-%d", x.Desde+1, x.Hasta+1))
	}
	return strings.Join(out, " ")
}

// Cada trozo lleva todas las páginas que caben, contando una vez lo que comparten: lo que se
// anuncia es lo que pesa al sacarlo, y una más ya no cabría.
func TestDividirPorTamano(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		que    string
		comun  int
		pesos  []int
		maximo int
		quiero string
	}{
		{"todas iguales", 100, []int{30_000, 30_000, 30_000, 30_000, 30_000}, 70_000, "1-2 3-4 5-5"},
		{"lo que comparten va una vez en cada fichero", 40_000, []int{20_000, 20_000, 20_000, 20_000}, 90_000, "1-2 3-4"},
		{"la que no cabe va sola", 100, []int{5_000, 80_000, 5_000, 5_000}, 40_000, "1-1 2-2 3-4"},
		{"todo cabe", 100, []int{5_000, 5_000}, 40_000, "1-2"},
	} {
		d := paraDividir(t, c.comun, c.pesos...)
		p, err := d.ProponerDivision(DivisionPedida{Por: "tamano", Maximo: c.maximo})
		if err != nil {
			t.Fatalf("%s: %v", c.que, err)
		}
		if got := partesDichas(p); got != c.quiero || p.HayMas {
			t.Errorf("%s: %s; quería %s", c.que, got, c.quiero)
		}
		for _, x := range p.Partes {
			datos, err := ExtraerPaginasPDF(d, tramoDePaginas(x.Desde, x.Hasta))
			if err != nil {
				t.Fatal(err)
			}
			if len(datos) != x.Bytes || len(datos) > c.maximo && x.Desde != x.Hasta {
				t.Errorf("%s: %d-%d dice %d bytes y son %d", c.que, x.Desde+1, x.Hasta+1, x.Bytes, len(datos))
			}
			if x.Hasta+1 == d.NumPaginas() {
				continue
			}
			if datos, err = ExtraerPaginasPDF(d, tramoDePaginas(x.Desde, x.Hasta+1)); err != nil || len(datos) <= c.maximo {
				t.Errorf("%s: en %d-%d cabía una más (%d bytes, %v)", c.que, x.Desde+1, x.Hasta+1, len(datos), err)
			}
		}
	}
}

// Lo que es de todo el documento también pesa: con un título larguísimo en el índice, el trozo que
// iba justo se corrige.
func TestDividirCuentaElIndice(t *testing.T) {
	t.Parallel()
	d := paraDividir(t, 100, 30_000, 30_000, 30_000, 30_000)
	con, err := EscribirIndicePDF(d, []Marcador{{Titulo: strings.Repeat("título ", 1500), Pagina: 0}})
	if err != nil {
		t.Fatal(err)
	}
	d = reabrir(t, con)
	p, err := d.ProponerDivision(DivisionPedida{Por: "tamano", Maximo: 65_000})
	if err != nil {
		t.Fatal(err)
	}
	if got := partesDichas(p); got != "1-1 2-3 4-4" {
		t.Errorf("%s: %+v", got, p.Partes)
	}
}

// Lo que mide justo el tamaño cabe, y con un byte menos ya no.
func TestDividirPorElTamanoJusto(t *testing.T) {
	t.Parallel()
	d := paraDividir(t, 100, 12_000, 12_000, 12_000)
	datos, err := ExtraerPaginasPDF(d, []int{0, 1})
	if err != nil {
		t.Fatal(err)
	}
	for sobra := -40; sobra <= 40; sobra++ {
		p, err := d.ProponerDivision(DivisionPedida{Por: "tamano", Maximo: len(datos) + sobra})
		if err != nil {
			t.Fatal(err)
		}
		quiero := "1-2 3-3"
		if sobra < 0 {
			quiero = "1-1 2-2 3-3"
		}
		if got := partesDichas(p); got != quiero {
			t.Errorf("con %+d bytes: %s; quería %s", sobra, got, quiero)
		}
	}
}

func TestDividirTieneTope(t *testing.T) {
	t.Parallel()
	d := paraDividir(t, 100, slices.Repeat([]int{12_000}, TopeDePartes+3)...)
	p, err := d.ProponerDivision(DivisionPedida{Por: "tamano", Maximo: 15_000})
	if err != nil || len(p.Partes) != TopeDePartes || !p.HayMas {
		t.Errorf("%d trozos, hay más: %v, %v", len(p.Partes), p.HayMas, err)
	}
	for _, x := range []DivisionPedida{{Por: "tamano", Maximo: 9_999}, {Por: "tamano"}, {}, {Por: "capricho", Maximo: 1 << 20}} {
		if _, err := d.ProponerDivision(x); err == nil {
			t.Errorf("%+v tenía que rechazarse", x)
		}
	}
}

// escaneoCon es una hoja escaneada con papel que no es blanco del todo, motas, la sombra del borde
// y lo que dibuje `con`.
func escaneoCon(t *testing.T, con func(*image.Gray)) string {
	t.Helper()
	img := image.NewGray(image.Rect(0, 0, 1240, 1754))
	ruido := rand.New(rand.NewPCG(3, 4)) //nolint:gosec // G404: ruido de prueba, siempre el mismo.
	for i := range img.Pix {
		img.Pix[i] = uint8(228 + ruido.IntN(16)) //nolint:gosec // G115: cabe en un byte.
	}
	for range 60 {
		img.SetGray(80+ruido.IntN(1080), 80+ruido.IntN(1594), color.Gray{Y: 60})
	}
	for i := range 2 * 6 * 6 { // dos migas
		img.SetGray(300+i/36*400+i%6, 700+i%36/6, color.Gray{Y: 60})
	}
	for y := range 1754 {
		for x := range 25 {
			img.SetGray(x, y, color.Gray{Y: 40})
		}
	}
	if con != nil {
		con(img)
	}
	var b bytes.Buffer
	if err := jpeg.Encode(&b, img, nil); err != nil {
		t.Fatal(err)
	}
	return fmt.Sprintf("<< /Type /XObject /Subtype /Image /Width 1240 /Height 1754 /ColorSpace /DeviceGray "+
		"/BitsPerComponent 8 /Filter /DCTDecode /Length %d >>\nstream\n%s\nendstream", b.Len(), b.String())
}

// Un montón de papeles escaneados de una vez se separa por las hojas en blanco que se metieron
// entre ellos: ni las motas ni la sombra del borde son contenido, y un número suelto sí.
func TestDividirPorLasHojasEnBlanco(t *testing.T) {
	t.Parallel()
	bloque := func(x0, y0, x1, y1 int, v uint8) func(*image.Gray) {
		return func(img *image.Gray) {
			for y := y0; y < y1; y++ {
				for x := x0; x < x1; x++ {
					img.SetGray(x, y, color.Gray{Y: v})
				}
			}
		}
	}
	escaneo := func(n int) string { return fmt.Sprintf("q 595 0 0 842 0 0 cm /I%d Do Q", n) }
	hojas := []struct{ contenido, mas string }{
		{"", ""},                            // 1: nada
		{"0 0 100 100 re f", ""},            // 2: algo
		{escaneo(4), ""},                    // 3: un escaneo con el número de la página
		{escaneo(3), ""},                    // 4: un escaneo en blanco
		{"1 1 1 rg 0 0 300 300 re f", ""},   // 5: solo blanco
		{escaneo(5), ""},                    // 6: una hoja negra
		{"", "/Annots [6 0 R]"},             // 7: un enlace
		{"q 40 0 0 40 9 9 cm /I3 Do Q", ""}, // 8: un sello pequeño con esa imagen
		{"0.97 g 0 0 595 842 re f", ""},     // 9: fondo casi blanco, que no es un escaneo
		{"  \n", ""},                        // 10: nada
	}
	objs := make([]string, 0, 6+2*len(hojas))
	objs = append(objs,
		"<< /Type /Catalog /Pages 2 0 R >>", "",
		escaneoCon(t, nil), escaneoCon(t, bloque(600, 1500, 624, 1526, 30)), escaneoCon(t, bloque(0, 0, 1240, 1754, 90)),
		"<< /Type /Annot /Subtype /Link /Rect [10 10 20 20] /Border [0 0 0] >>")
	kids := make([]string, 0, len(hojas))
	for _, x := range hojas {
		kids = append(kids, fmt.Sprintf("%d 0 R", len(objs)+1))
		objs = append(objs,
			fmt.Sprintf("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 595 842] /Contents %d 0 R %s /Resources << /XObject << /I3 3 0 R /I4 4 0 R /I5 5 0 R >> >> >>", len(objs)+2, x.mas),
			fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(x.contenido), x.contenido))
	}
	objs[1] = fmt.Sprintf("<< /Type /Pages /Count %d /Kids [%s] >>", len(kids), strings.Join(kids, " "))
	r, err := ApplyEditOperation(reabrir(t, pdfMinimo(t, "<< /Root 1 0 R >>", objs)), EditOperationInput{Fields: map[string]string{
		"op": "proponer-division", "division": `{"por":"blancas"}`,
	}})
	if err != nil {
		t.Fatal(err)
	}
	var p DivisionPropuesta
	if err := json.Unmarshal(r.Data, &p); err != nil {
		t.Fatal(err)
	}
	if got := partesDichas(p); got != "2-3 6-9" || !slices.Equal(p.Blancas, []int{0, 3, 4, 9}) {
		t.Errorf("%s, en blanco %v", got, p.Blancas)
	}
}

// Con más trozos de los que se proponen de una vez, se dice.
func TestDividirPorLasHojasEnBlancoTieneTope(t *testing.T) {
	t.Parallel()
	const hojas = 2 * (TopeDePartes + 1)
	objs := make([]string, 0, 3+hojas)
	objs = append(objs, "<< /Type /Catalog /Pages 2 0 R >>", "", "<< /Length 16 >>\nstream\n0 0 100 100 re f\nendstream")
	var kids strings.Builder
	for i := range hojas {
		objs = append(objs, "<< /Type /Page /Parent 2 0 R /MediaBox [0 0 595 842] "+[]string{"/Contents 3 0 R", ""}[i%2]+" >>")
		fmt.Fprintf(&kids, "%d 0 R ", len(objs))
	}
	objs[1] = fmt.Sprintf("<< /Type /Pages /Count %d /Kids [%s] >>", hojas, kids.String())
	p, err := reabrir(t, pdfMinimo(t, "<< /Root 1 0 R >>", objs)).ProponerDivision(DivisionPedida{Por: "blancas"})
	if err != nil || len(p.Partes) != TopeDePartes || !p.HayMas {
		t.Errorf("%d trozos, hay más: %v, %v", len(p.Partes), p.HayMas, err)
	}
}
