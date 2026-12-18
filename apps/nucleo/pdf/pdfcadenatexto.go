// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"encoding/binary"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

/*
Las cadenas de texto del PDF (ISO 32000-2 §7.9.2.2): títulos, marcadores, valores de
formulario, comentarios, nombres de fichero. Van en UTF-16BE con su marca, en UTF-8
con la suya (PDF 2.0) o en PDFDocEncoding.

PDFDocEncoding NO es WinAnsi: coincide con Latin-1 salvo en 0x18-0x1F y 0x80-0xA0, y
ahí están las comillas tipográficas, la raya y el euro, pero en otro orden (0x84 es
«—» y no «„»). Es como leen estas cadenas Acrobat, Foxit (PDFium), pdf.js y poppler.

Dentro de una cadena Unicode, un código de idioma va entre dos ESC (U+001B: «ESC es
ESC»); marca el idioma del texto que sigue y no se enseña.
*/

// decodificarTextoPDF pasa una cadena de texto del PDF a UTF-8.
func decodificarTextoPDF(s pdfString) string {
	switch {
	case len(s) >= 2 && s[0] == 0xFE && s[1] == 0xFF:
		return sinCodigosDeIdioma(utf16DeBytes(s[2:], binary.BigEndian))
	case len(s) >= 2 && s[0] == 0xFF && s[1] == 0xFE:
		// UTF-16LE no está en la norma, pero hay programas que lo escriben y los
		// lectores de referencia lo leen.
		return sinCodigosDeIdioma(utf16DeBytes(s[2:], binary.LittleEndian))
	case len(s) >= 3 && s[0] == 0xEF && s[1] == 0xBB && s[2] == 0xBF && utf8.Valid(s[3:]):
		return sinCodigosDeIdioma(string(s[3:]))
	}
	var sb strings.Builder
	sb.Grow(len(s))
	for _, b := range s {
		if r, ok := pdfDocEspecial[b]; ok {
			sb.WriteRune(r)
			continue
		}
		// El resto coincide con Latin-1. Lo que la tabla deja sin definir (0x7F,
		// 0x9F, 0xAD) también se lee así, como hacen los demás.
		sb.WriteRune(rune(b))
	}
	return sb.String()
}

func utf16DeBytes(b []byte, orden binary.ByteOrder) string {
	u := make([]uint16, 0, len(b)/2)
	for i := 0; i+1 < len(b); i += 2 {
		u = append(u, orden.Uint16(b[i:i+2]))
	}
	return string(utf16.Decode(u))
}

// sinCodigosDeIdioma quita los «ESC idioma ESC»; uno sin cerrar llega hasta el final.
func sinCodigosDeIdioma(s string) string {
	if !strings.ContainsRune(s, 0x1B) {
		return s
	}
	var sb strings.Builder
	for {
		i := strings.IndexByte(s, 0x1B)
		if i < 0 {
			sb.WriteString(s)
			return sb.String()
		}
		sb.WriteString(s[:i])
		j := strings.IndexByte(s[i+1:], 0x1B)
		if j < 0 {
			return sb.String()
		}
		s = s[i+1+j+1:]
	}
}

// aPDFDocEncoding escribe un texto en PDFDocEncoding; ok es falso si lleva algo que
// esa tabla no tiene. Lo usan las contraseñas de las revisiones 2 a 4, que la norma
// pasa a PDFDocEncoding (§7.6.4.3.2, algoritmo 2) y Acrobat también.
func aPDFDocEncoding(s string) ([]byte, bool) {
	out := make([]byte, 0, len(s))
	for _, r := range s {
		if b, ok := pdfDocDeRuna[r]; ok {
			out = append(out, b)
			continue
		}
		if r >= 0x20 && r < 0x7F || r == '\t' || r == '\n' || r == '\r' || r >= 0xA1 && r <= 0xFF && r != 0xAD {
			out = append(out, byte(r)) //nolint:gosec // G115: la condición deja r por debajo de 0x100
			continue
		}
		return nil, false
	}
	return out, true
}

// pdfDocEspecial son los códigos en los que PDFDocEncoding se separa de Latin-1
// (ISO 32000-2, tabla D.2).
var pdfDocEspecial = map[byte]rune{
	0x18: '˘', 0x19: 'ˇ', 0x1A: 'ˆ', 0x1B: '˙', 0x1C: '˝', 0x1D: '˛', 0x1E: '˚', 0x1F: '˜',
	0x80: '•', 0x81: '†', 0x82: '‡', 0x83: '…', 0x84: '—', 0x85: '–', 0x86: 'ƒ', 0x87: '⁄',
	0x88: '‹', 0x89: '›', 0x8A: '−', 0x8B: '‰', 0x8C: '„', 0x8D: '“', 0x8E: '”', 0x8F: '‘',
	0x90: '’', 0x91: '‚', 0x92: '™', 0x93: 'ﬁ', 0x94: 'ﬂ', 0x95: 'Ł', 0x96: 'Œ', 0x97: 'Š',
	0x98: 'Ÿ', 0x99: 'Ž', 0x9A: 'ı', 0x9B: 'ł', 0x9C: 'œ', 0x9D: 'š', 0x9E: 'ž',
	0xA0: '€',
}

var pdfDocDeRuna = func() map[rune]byte {
	m := make(map[rune]byte, len(pdfDocEspecial))
	for b, r := range pdfDocEspecial {
		m[r] = b
	}
	return m
}()
