// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"testing"
)

func TestDecodificarTextoPDF(t *testing.T) {
	for _, c := range []struct {
		entrada string
		quiero  string
	}{
		{"Hola", "Hola"},
		{"a\xf1o", "año"},
		// PDFDocEncoding: no es WinAnsi, que leería «„» y «’».
		{"Informe \x84 2025", "Informe — 2025"},
		{"\x8dHola\x8e \x92 \xa0 \x93n \x80", "“Hola” ™ € ﬁn •"},
		{"Espa\xf1a \x18\x1f", "España ˘˜"},
		{"a\x7f\x9f\xad", "a\u007f\u009f\u00ad"},
		// UTF-16BE, con un código de idioma entre ESC («ESC en ESC») que no se enseña.
		{"\xfe\xff\x00a\x00\xf1", "añ"},
		{"\xfe\xff\x00\x1ben\x00\x1b\x00h\x00i", "hi"},
		{"\xfe\xff\x00h\x00\x1bes\x00\x1b\x00o\x00\x1ben", "ho"},
		{"\xfe\xff\x00a\x00", "a"},
		// UTF-16LE, que no es de la norma pero se escribe.
		{"\xff\xfeh\x00\xf1\x00", "hñ"},
		// UTF-8 con su marca (PDF 2.0).
		{"\xef\xbb\xbfa\xc3\xb1", "añ"},
		{"\xef\xbb\xbf\x1ben\x1bhola", "hola"},
		// Una «marca» seguida de UTF-8 roto no era UTF-8: es PDFDocEncoding.
		{"\xef\xbb\xbf\xff", "\u00ef»\u00bf\u00ff"},
	} {
		if got := decodificarTextoPDF(pdfString(c.entrada)); got != c.quiero {
			t.Errorf("%q: %+q; quería %+q", c.entrada, got, c.quiero)
		}
	}
}

// Todo lo que PDFDocEncoding sabe escribir vuelve a sus mismos bytes.
func TestAPDFDocEncodingIdaYVuelta(t *testing.T) {
	todo := []byte{'\t', '\n', '\r', 0x18, 0x19, 0x1A, 0x1B, 0x1C, 0x1D, 0x1E, 0x1F}
	for b := 0x20; b <= 0xFF; b++ {
		if b != 0x7F && b != 0x9F && b != 0xAD {
			todo = append(todo, byte(b))
		}
	}
	s := decodificarTextoPDF(pdfString(todo))
	if got, ok := aPDFDocEncoding(s); !ok || !bytes.Equal(got, todo) {
		t.Errorf("ida y vuelta: %v\n% x\n% x", ok, got, todo)
	}
	// Lo que la tabla no tiene: el espacio duro (el 0xA0 es el euro), el guion blando,
	// los controles (0x18 es el breve) y lo que no es latino.
	for _, s := range []string{"\u00a0", "\u00ad", "\x01", "\x7f", "\u0018", "\u4e2d", "\u0100"} {
		if _, ok := aPDFDocEncoding(s); ok {
			t.Errorf("%+q no está en PDFDocEncoding", s)
		}
	}
}

// Las fuentes simples sin más información siguen en WinAnsi, aunque las cadenas de
// texto vayan en PDFDocEncoding: con la tabla de las cadenas, `standard_fonts.pdf`
// y `ZapfDingbats.pdf` de pdf.js cambiaban de anchos y de texto.
func TestTextoWinAnsiNoEsPDFDocEncoding(t *testing.T) {
	for b, quiero := range map[byte][2]string{
		0x93: {"“", "ﬁ"},
		0x80: {"€", "•"},
		0x84: {"„", "—"},
		0xF1: {"ñ", "ñ"},
	} {
		if got := textoWinAnsi(b); got != quiero[0] {
			t.Errorf("fuente %#x: %+q; quería %+q", b, got, quiero[0])
		}
		if got := decodificarTextoPDF(pdfString{b}); got != quiero[1] {
			t.Errorf("cadena %#x: %+q; quería %+q", b, got, quiero[1])
		}
	}
}
