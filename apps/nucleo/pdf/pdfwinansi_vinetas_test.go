// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"math"
	"strconv"
	"strings"
	"testing"
)

// helveticaCon es una Helvetica sin incrustar ni /Widths con la /Encoding que
// se le pase ("" para ninguna, que en una Type 1 es la estándar).
func helveticaCon(base, encoding string) string {
	return "<< /Font << /F1 << /Type /Font /Subtype /Type1 /BaseFont /" + base + " " + encoding + " >> >> >>"
}

// TestWinAnsiSinAsignarEsVineta: los seis códigos que WinAnsi no asigna por
// encima de 040 son la viñeta (ISO 32000-1, anexo D), también como base de
// /Differences. Así los sacan PDFium y Poppler; antes salían como caracteres
// de control, y la tabla de TCPDF los dibujaba en blanco.
func TestWinAnsiSinAsignarEsVineta(t *testing.T) {
	for _, tc := range []struct{ nombre, encoding, quiero string }{
		{"WinAnsi", "/Encoding /WinAnsiEncoding", "a••••••b"},
		{"base de /Differences", "/Encoding << /BaseEncoding /WinAnsiEncoding /Differences [129 /A] >>", "a•A••••b"},
	} {
		t.Run(tc.nombre, func(t *testing.T) {
			contenido := `BT /F1 10 Tf 5 50 Td (a\177\201\215\217\220\235b) Tj ET`
			d, err := LeerPDF(pdfConContenido(t, contenido, "/Resources "+helveticaCon("Helvetica", tc.encoding)))
			if err != nil {
				t.Fatal(err)
			}
			frags, err := d.TextoDePagina(0)
			if err != nil {
				t.Fatal(err)
			}
			var texto strings.Builder
			for _, f := range frags {
				texto.WriteString(f.Texto)
			}
			if texto.String() != tc.quiero {
				t.Errorf("texto %q, no %q", texto.String(), tc.quiero)
			}
		})
	}
}

// TestCodigoSinLetraMideElEspacio: en una de las 14 estándar sin /Widths, un
// código que su codificación no define avanza lo que el espacio, como en
// PDFium: el 0x95 de una Helvetica sin /Encoding (la estándar no lo tiene) y
// un código de control. Con el ancho por defecto (556) o el de la viñeta de
// WinAnsi (350), lo que venía detrás se corría. Con WinAnsi, el 0x81 es la
// viñeta y mide lo que ella.
//
// Lo mismo un código que /Differences renombra a /.notdef o a un nombre que no
// es de ninguna letra: medía lo que la letra de la codificación base («A», 722
// en Times). Y el espacio renombrado a /.notdef no avanza nada, en Times, Times
// Bold, Helvetica y Arial: así dejaba PDFium juntas las palabras de
// issue4304.pdf (pdf.js), y aquí salían separadas. Courier mide 600 en todo.
func TestCodigoSinLetraMideElEspacio(t *testing.T) {
	for _, tc := range []struct {
		base, encoding, codigos string
		avance                  float64 // de «a» y los códigos, en milésimas del cuerpo
	}{
		{"Helvetica", "", `\225\001`, 556 + 278 + 278},
		{"Times-Roman", "", `\225\001`, 444 + 250 + 250},
		{"Helvetica", "/Encoding /WinAnsiEncoding", `\201\001`, 556 + 350 + 278},
		{"Times-Roman", "/Encoding << /Differences [32 /.notdef] >>", " ", 444 + 0},
		{"Helvetica", "/Encoding << /Differences [32 /.notdef] >>", " ", 556 + 0},
		{"Courier", "/Encoding << /Differences [32 /.notdef] >>", " ", 600 + 600},
		{"Helvetica", "/Encoding << /Differences [32 /foo] >>", " ", 556 + 278},
		{"Times-Roman", "/Encoding << /Differences [65 /.notdef] >>", "A", 444 + 250},
		{"Helvetica", "/Encoding << /Differences [65 /foo] >>", "A", 556 + 278},
		{"Times-Roman", "/Encoding << /Differences [200 /.notdef] >>", `\310`, 444 + 250},
	} {
		// El /Ts sube la «x» a otra línea, para que salga en su fragmento.
		contenido := "BT /F1 10 Tf 5 50 Td (a" + tc.codigos + ") Tj 20 Ts (x) Tj ET"
		d, err := LeerPDF(pdfConContenido(t, contenido, "/Resources "+helveticaCon(tc.base, tc.encoding)))
		if err != nil {
			t.Fatal(err)
		}
		frags, err := d.TextoDePagina(0)
		if err != nil {
			t.Fatal(err)
		}
		x := -1.0
		for _, f := range frags {
			if f.Texto == "x" {
				x = f.X
			}
		}
		if quiero := 5 + tc.avance/100; math.Abs(x-quiero) > 0.01 {
			t.Errorf("%s %q: la «x» empieza en %.2f, no en %.2f", tc.base, tc.encoding, x, quiero)
		}
	}
}

// TestCodigoSinLetraNoPintaNada: la sustituta de una Helvetica sin /Encoding
// no pinta nada en el 0x95, ni siquiera la viñeta que /ToUnicode le dé; con
// /WinAnsiEncoding, el 0x81 sí es una viñeta.
func TestCodigoSinLetraNoPintaNada(t *testing.T) {
	tinta := func(contenido, recursos string, objs ...string) int {
		img := pintarPaginaRGBA(t, contenido, recursos, objs...)
		n := 0
		for y := range img.Bounds().Dy() {
			for x := range img.Bounds().Dx() {
				if img.RGBAAt(x, y).R < 128 {
					n++
				}
			}
		}
		return n
	}
	const cmap = "/CIDInit /ProcSet findresource begin 12 dict begin begincmap " +
		"1 begincodespacerange <00> <FF> endcodespacerange " +
		"1 beginbfchar <95> <2022> endbfchar endcmap CMapName currentdict /CMap defineresource pop end end"
	aU := "<< /Length " + strconv.Itoa(len(cmap)) + " >>\nstream\n" + cmap + "\nendstream"
	estandar := "<< /Font << /F1 << /Type /Font /Subtype /Type1 /BaseFont /Helvetica /ToUnicode 5 0 R >> >> >>"
	if n := tinta(`BT /F1 80 Tf 10 30 Td (\225) Tj ET`, estandar, aU); n != 0 {
		t.Errorf("el 0x95 de la estándar pinta %d píxeles", n)
	}
	if n := tinta(`BT /F1 80 Tf 10 30 Td (\201) Tj ET`, helveticaCon("Helvetica", "/Encoding /WinAnsiEncoding")); n == 0 {
		t.Error("el 0x81 de WinAnsi no pinta la viñeta")
	}
	// Un código renombrado a /.notdef, o a un nombre que no es de ninguna letra,
	// tampoco pinta: aquí pintaba la «A» de la codificación base.
	for _, nombre := range []string{"/.notdef", "/foo"} {
		recursos := helveticaCon("Helvetica", "/Encoding << /Differences [65 "+nombre+"] >>")
		if n := tinta(`BT /F1 80 Tf 10 30 Td (A) Tj ET`, recursos); n != 0 {
			t.Errorf("la «A» renombrada a %s pinta %d píxeles", nombre, n)
		}
	}
	if n := tinta(`BT /F1 80 Tf 10 30 Td (A) Tj ET`, helveticaCon("Helvetica", "")); n == 0 {
		t.Error("la «A» de la codificación estándar no pinta")
	}
}

// TestCursivasDeTimesConSusAnchuras: una Times cursiva sin /Widths avanza con
// las métricas AFM de su variante, que no son las de la recta («M» 833 y no
// 889, «w» 667 y no 722). Con la tabla de la recta, «Medicine Bow  936» de
// issue6019.pdf acababa seis píxeles más allá que en PDFium. La Helvetica
// oblicua sí mide lo mismo que la recta.
func TestCursivasDeTimesConSusAnchuras(t *testing.T) {
	for _, tc := range []struct {
		base   string
		avance float64 // de «Mw», en milésimas del cuerpo
	}{
		{"Times-Italic", 833 + 667},
		{"Times-BoldItalic", 889 + 667},
		{"Times-Bold", 944 + 722},
		{"Times-Roman", 889 + 722},
		{"Helvetica-Oblique", 833 + 722},
	} {
		contenido := "BT /F1 10 Tf 5 50 Td (Mw) Tj 20 Ts (x) Tj ET"
		d, err := LeerPDF(pdfConContenido(t, contenido, "/Resources "+helveticaCon(tc.base, "")))
		if err != nil {
			t.Fatal(err)
		}
		frags, err := d.TextoDePagina(0)
		if err != nil {
			t.Fatal(err)
		}
		x := -1.0
		for _, f := range frags {
			if f.Texto == "x" {
				x = f.X
			}
		}
		if quiero := 5 + tc.avance/100; math.Abs(x-quiero) > 0.01 {
			t.Errorf("%s: la «x» empieza en %.2f, no en %.2f", tc.base, x, quiero)
		}
	}
}
