// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"fmt"
	"image"
	"strings"
	"testing"
)

// tintaEnMilesimas es la caja de lo pintado, en milésimas de em, de un texto a 100 pt desde (50, 40) en
// una página de 200 × 200. Sin tinta, todo a cero.
func tintaEnMilesimas(img *image.RGBA) [4]int {
	x0, y0, x1, y1 := 200, 200, -1, -1
	for y := range 200 {
		for x := range 200 {
			if img.RGBAAt(x, y).R < 128 {
				x0, y0, x1, y1 = min(x0, x), min(y0, y), max(x1, x), max(y1, y)
			}
		}
	}
	if x1 < 0 {
		return [4]int{}
	}
	return [4]int{(x0 - 50) * 10, (160 - y1 - 1) * 10, (x1 + 1 - 50) * 10, (160 - y0) * 10}
}

// pintarTexto pinta a 100 pt en (50, 40) el texto en hexadecimal con la fuente dada, y lo que
// haga falta detrás a partir del objeto 6.
func pintarTexto(t *testing.T, hex, fuente string, mas ...string) *image.RGBA {
	t.Helper()
	img, err := conTexto(t, hex, fuente, mas...).RenderizarPaginaRGBA(0, OpcionesRender{Escala: 1})
	if err != nil {
		t.Fatal(err)
	}
	return img
}

func conTexto(t *testing.T, hex, fuente string, mas ...string) *PDFDoc {
	t.Helper()
	objs := append([]string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 200 200] /Contents 4 0 R /Resources << /Font << /F1 5 0 R >> >> >>",
		flujoDePrueba("", "BT /F1 100 Tf 50 40 Td <"+hex+"> Tj ET"),
		fuente,
	}, mas...)
	d, err := LeerPDF(pdfMinimo(t, fmt.Sprintf("<< /Size %d /Root 1 0 R >>", len(objs)+1), objs))
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func pintarCodigo(t *testing.T, fuente string, codigo int) [4]int {
	t.Helper()
	return tintaEnMilesimas(pintarTexto(t, fmt.Sprintf("%02X", codigo), fuente))
}

const fuenteSymbol = "<< /Type /Font /Subtype /Type1 /BaseFont /Symbol >>"

// Los 188 dibujos de Symbol ocupan la caja que tienen en PDFium. Antes, 56 —∀ ∃ ⊂ ∈ ⇒ ↵ ℵ, las
// piezas de corchetes grandes— no se pintaban, y los demás salían de una letra de palo seco.
func TestSymbolEnLaCajaDePDFium(t *testing.T) {
	t.Parallel()
	for c := 0x21; c < 0x100; c++ {
		got, quiero := pintarCodigo(t, fuenteSymbol, c), cajasSymbol[c]
		if quiero == ([4]int16{}) {
			if got != ([4]int{}) {
				t.Errorf("0x%02X no está en Symbol y pinta algo en %v", c, got)
			}
			continue
		}
		for k := range 4 {
			if d := got[k] - int(quiero[k]); d < -20 || d > 20 {
				t.Errorf("0x%02X ocupa %v; en PDFium, %v", c, got, quiero)
				break
			}
		}
	}
}

// Lo que dibuja cada código lo dice la codificación de Symbol o el nombre de /Differences, nunca
// un /WinAnsiEncoding, que PDFium no mira: con él, la «α» salía «a».
func TestSymbolQueCodigoPinta(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		que, extra     string
		codigo, dibujo int
	}{
		{"WinAnsi no cuenta", "/Encoding /WinAnsiEncoding", 'a', 'a'},
		{"ni como base", "/Encoding << /BaseEncoding /WinAnsiEncoding >>", 'a', 'a'},
		{"nombre que solo es de Symbol", "/Encoding << /Differences [65 /parenlefttp] >>", 'A', 0xE6},
		{"® de palo seco, no la de remates", "/Encoding << /Differences [65 /registersans] >>", 'A', 0xE2},
		{"nombre de la lista de Adobe", "/Encoding << /Differences [65 /universal] >>", 'A', 0x22},
		{"incremento por delta", "/Encoding << /Differences [65 /increment] >>", 'A', 'D'},
	} {
		got := pintarTexto(t, fmt.Sprintf("%02X", c.codigo), "<< /Type /Font /Subtype /Type1 /BaseFont /SymbolMT "+c.extra+" >>")
		quiero := pintarTexto(t, fmt.Sprintf("%02X", c.dibujo), fuenteSymbol)
		if !bytes.Equal(got.Pix, quiero.Pix) || tintaEnMilesimas(got) == ([4]int{}) {
			t.Errorf("%s: ocupa %v, y el 0x%02X, %v", c.que, tintaEnMilesimas(got), c.dibujo, tintaEnMilesimas(quiero))
		}
	}
	if esSymbolNombre("SegoeUISymbol") || !esSymbolNombre("ABCDEF+SymbolMT,Bold") {
		t.Error("Symbol es la estándar, no cualquiera que lo lleve en el nombre")
	}
}

// Y el texto que se copia es el de esos dibujos. En una incrustada manda lo que diga la fuente.
func TestSymbolYDingbatsNoSonWinAnsi(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ fuente, hex, quiero string }{
		{"/Subtype /Type1 /BaseFont /Symbol /Encoding /WinAnsiEncoding", "61", "α"},
		{"/Subtype /Type1 /BaseFont /ZapfDingbats /Encoding /WinAnsiEncoding", "34", "✔"},
		{"/Subtype /Type1 /BaseFont /ZapfDingbats /Encoding << /BaseEncoding /WinAnsiEncoding >>", "34", "✔"},
		{"/Subtype /Type1 /BaseFont /ABCDEF+Symbol /Encoding /WinAnsiEncoding /FontDescriptor 6 0 R", "61", "a"},
		{"/Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding", "61", "a"},
	} {
		d := conTexto(t, c.hex, "<< /Type /Font "+c.fuente+" >>",
			"<< /Type /FontDescriptor /FontName /ABCDEF+Symbol /Flags 4 /FontFile 7 0 R >>", flujoDePrueba("", "%!PS"))
		if got, err := d.TextoPlano(0); err != nil || strings.TrimSpace(got) != c.quiero {
			t.Errorf("%s: %q (%v), quería %q", c.fuente, got, err, c.quiero)
		}
	}
}

// Una compuesta que nadie incrusta lleva glifos por códigos: lo que dibuja lo dice /ToUnicode, en
// Unicode o en la zona privada donde Windows guarda la Symbol.
func TestSymbolCompuestaSinIncrustar(t *testing.T) {
	t.Parallel()
	for _, uni := range []string{"2200", "F022"} {
		cmap := "/CIDInit /ProcSet findresource begin begincmap 1 begincodespacerange <0000> <FFFF> endcodespacerange " +
			"1 beginbfchar <0005> <" + uni + "> endbfchar endcmap end"
		got := tintaEnMilesimas(pintarTexto(t, "0005",
			"<< /Type /Font /Subtype /Type0 /BaseFont /SymbolMT /Encoding /Identity-H /ToUnicode 7 0 R /DescendantFonts [6 0 R] >>",
			"<< /Type /Font /Subtype /CIDFontType2 /BaseFont /SymbolMT /DW 713 /CIDSystemInfo << /Registry (Adobe) /Ordering (Identity) /Supplement 0 >> >>",
			flujoDePrueba("", cmap)))
		if quiero := pintarCodigo(t, fuenteSymbol, 0x22); got != quiero {
			t.Errorf("U+%s ocupa %v, y ∀, %v", uni, got, quiero)
		}
	}
}

// ZapfDingbats no define de 0x8E a 0xA0, ni el 0xF0 ni el 0xFF. Ahí salía lo que dice WinAnsi:
// comillas, una «ž», una viñeta (standard_fonts.pdf de TCPDF).
func TestDingbatsSinLetraNoPintaNada(t *testing.T) {
	t.Parallel()
	const zapf = "<< /Type /Font /Subtype /Type1 /BaseFont /ZapfDingbats >>"
	for _, c := range []int{0x8E, 0x91, 0x95, 0x9E, 0xF0, 0xFF} {
		if got := pintarCodigo(t, zapf, c); got != ([4]int{}) {
			t.Errorf("0x%02X pinta algo en %v", c, got)
		}
	}
	if got := pintarCodigo(t, zapf, 0x34); got == ([4]int{}) {
		t.Error("0x34 es ✔ y no se pinta")
	}
}

// La tabla corta se lee también del revés, para escribir: una letra con dos nombres («Euro» y
// «euro») salía cada vez con uno, y la fuente solo tiene el primero.
func TestCadaLetraUnSoloNombreDeGlifo(t *testing.T) {
	t.Parallel()
	nombres := map[rune]string{}
	for nombre, letra := range nombresDeGlifo {
		if otro, ya := nombres[letra]; ya {
			t.Errorf("%q se llama %s y %s", letra, otro, nombre)
		}
		nombres[letra] = nombre
	}
	if s, ok := textoDeNombreGlifo("euro"); !ok || s != "€" {
		t.Errorf("euro es %q", s)
	}
}

// Dos glifos de una fuente pueden decir el mismo carácter («increment» y «uni2206»): sale siempre
// el primero, y no uno distinto cada vez que se abre el documento.
func TestGlifoDeDosNombresSiempreElMismo(t *testing.T) {
	t.Parallel()
	for range 64 {
		f := &tablasCrudasSfnt{nombreAGid: map[string]uint16{"increment": 9, "uni2206": 4, "increment.alt": 7, "A": 1, "uni0041": 2, "Delta": 0}}
		if gid := f.buscarPorRunaEnNombres('∆', 0); gid != 4 {
			t.Fatalf("∆ sale del glifo %d, quería el 4", gid)
		}
		if gid := f.buscarPorRunaEnNombres('A', 0); gid != 1 {
			t.Fatalf("la A, por su nombre de siempre, sale del glifo %d", gid)
		}
	}
	for n, r := range nombresDeGlifo {
		if otro := nombreDeASCII()[r]; r < 0x80 && otro != n {
			t.Errorf("%q se llama %q y %q: saldría uno cada vez", r, n, otro)
		}
	}
	if gid := (&tablasCrudasSfnt{nombreAGid: map[string]uint16{"nada": 3}}).buscarPorRunaEnNombres(0, 0); gid != 0 {
		t.Errorf("sin carácter sale el glifo %d", gid)
	}
}

// Los nombres de glifo son los de la lista entera de Adobe, no solo los corrientes.
func TestNombresDeLaListaDeAdobe(t *testing.T) {
	t.Parallel()
	for nombre, quiero := range map[string]string{
		"A": "A", "universal": "∀", "aleph": "ℵ", "alphatonos": "ά", "nahiragana": "な", "zukatakana": "ズ",
		"asteriskmath": "∗", "reflexsubset": "⊆", "dalethatafpatah": "דֲ", "universal.alt": "∀", "existential_universal": "∃∀",
		"parenlefttp": "⎛", "registerserif": "®", "angleleft": "⟨", "a20": "✔", "uni2200": "∀",
	} {
		if got, ok := textoDeNombreGlifo(nombre); !ok || got != quiero {
			t.Errorf("%s es %q (%v), quería %q", nombre, got, ok, quiero)
		}
	}
	for _, nombre := range []string{"", "Asmall", "centoldstyle", "universall", "g23", "~", "zzz", "."} {
		if got, ok := textoDeListaAdobe(nombre); ok {
			t.Errorf("%q no está en la lista y sale %q", nombre, got)
		}
	}
	// La búsqueda llega a todos, y en el orden en que están.
	anterior, n := "", 0
	for linea := range strings.Lines(glifosAdobe) {
		nombre, _, _ := strings.Cut(linea, ";")
		if nombre <= anterior {
			t.Fatalf("%q va detrás de %q", nombre, anterior)
		}
		if s, ok := textoDeListaAdobe(nombre); !ok || s == "" {
			t.Errorf("%q está en la lista y no se encuentra", nombre)
		}
		anterior = nombre
		n++
	}
	if n != 4089 {
		t.Errorf("%d nombres, quería 4089", n)
	}
}
