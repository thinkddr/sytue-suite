// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/bidi"
	"golang.org/x/text/unicode/norm"
)

/*
SASLprep (RFC 4013, el perfil de stringprep de la RFC 3454) es lo que la norma manda
hacer con la contraseña de un PDF AES-256 —revisiones 5 y 6, ISO 32000-2 §7.6.4.3.3—
antes de pasarla a UTF-8. Lo hacen Acrobat y pdf.js; sin él, una contraseña con un
guion blando, una «ª» o un espacio duro no abre lo que Acrobat protegió con ella.

 1. Se quita lo que no se ve (tabla B.1: guion blando, selectores de variante,
    espacios de anchura cero) y los espacios que no son ASCII (C.1.2) pasan a espacio.
 2. NFKC: «ª» es «a» y «Ⅸ» es «IX».
 3. Lo prohibido (C.1.2 a C.9): controles, uso privado, no-caracteres, sustitutos y
    lo que cambia cómo se ve el texto, como las marcas de dirección.
 4. La regla bidi (RFC 3454 §6): si hay letras de derecha a izquierda no puede haber
    de izquierda a derecha, y la primera y la última tienen que ser de las primeras.

Los puntos de código sin asignar se admiten, que es lo que la RFC pide para una
consulta. Sus tablas son de Unicode 3.2 y aquí se usa el de Go: lo que ha cambiado
desde entonces son caracteres nuevos, que la RFC tampoco prohíbe.
*/

// saslprep prepara una contraseña. ok es falso si lleva algo que la norma prohíbe:
// con ella, Acrobat tampoco abriría el documento.
func saslprep(s string) (string, bool) {
	rs := make([]rune, 0, len(s))
	for _, r := range s {
		switch {
		case unicode.Is(seQuitanEnSASLprep, r):
		case unicode.Is(espaciosNoASCII, r):
			rs = append(rs, ' ')
		default:
			rs = append(rs, r)
		}
	}
	out := norm.NFKC.String(string(rs))

	derechaAIzquierda, izquierdaADerecha := false, false
	for _, r := range out {
		if prohibidoEnSASLprep(r) {
			return "", false
		}
		switch {
		case esRandAL(r):
			derechaAIzquierda = true
		case esBidiL(r):
			izquierdaADerecha = true
		}
	}
	if derechaAIzquierda {
		primera, _ := utf8.DecodeRuneInString(out)
		ultima, _ := utf8.DecodeLastRuneInString(out)
		if izquierdaADerecha || !esRandAL(primera) || !esRandAL(ultima) {
			return "", false
		}
	}
	return out, true
}

// esRandAL es la tabla D.1: clase bidi R o AL.
func esRandAL(r rune) bool {
	p, _ := bidi.LookupRune(r)
	return p.Class() == bidi.R || p.Class() == bidi.AL
}

// esBidiL es la tabla D.2: clase bidi L.
func esBidiL(r rune) bool {
	p, _ := bidi.LookupRune(r)
	return p.Class() == bidi.L
}

// prohibidoEnSASLprep son las tablas C.1.2 a C.9 que prohíbe la RFC 4013 §2.3.
func prohibidoEnSASLprep(r rune) bool {
	// C.4: los dos últimos puntos de código de cada plano son no-caracteres.
	return r&0xFFFE == 0xFFFE || unicode.Is(prohibidosEnSASLprep, r)
}

// seQuitanEnSASLprep es la tabla B.1, «lo que se suele quitar».
var seQuitanEnSASLprep = &unicode.RangeTable{R16: []unicode.Range16{
	{Lo: 0x00AD, Hi: 0x00AD, Stride: 1},
	{Lo: 0x034F, Hi: 0x034F, Stride: 1},
	{Lo: 0x1806, Hi: 0x1806, Stride: 1},
	{Lo: 0x180B, Hi: 0x180D, Stride: 1},
	{Lo: 0x200B, Hi: 0x200D, Stride: 1},
	{Lo: 0x2060, Hi: 0x2060, Stride: 1},
	{Lo: 0xFE00, Hi: 0xFE0F, Stride: 1},
	{Lo: 0xFEFF, Hi: 0xFEFF, Stride: 1},
}}

// espaciosNoASCII es la tabla C.1.2, que SASLprep cambia por un espacio. El U+200B
// está también en la B.1, que va antes: se quita.
var espaciosNoASCII = &unicode.RangeTable{R16: []unicode.Range16{
	{Lo: 0x00A0, Hi: 0x00A0, Stride: 1},
	{Lo: 0x1680, Hi: 0x1680, Stride: 1},
	{Lo: 0x2000, Hi: 0x200B, Stride: 1},
	{Lo: 0x202F, Hi: 0x202F, Stride: 1},
	{Lo: 0x205F, Hi: 0x205F, Stride: 1},
	{Lo: 0x3000, Hi: 0x3000, Stride: 1},
}}

// prohibidosEnSASLprep junta las tablas C.1.2, C.2.1, C.2.2, C.3, C.5, C.6, C.7, C.8
// y C.9, con los tramos contiguos fundidos (la C.4 de cada plano va en el código).
var prohibidosEnSASLprep = &unicode.RangeTable{
	R16: []unicode.Range16{
		{Lo: 0x0000, Hi: 0x001F, Stride: 1}, // C.2.1
		{Lo: 0x007F, Hi: 0x00A0, Stride: 1}, // C.2.1, C.2.2 y el espacio duro de la C.1.2
		{Lo: 0x0340, Hi: 0x0341, Stride: 1}, // C.8
		{Lo: 0x06DD, Hi: 0x06DD, Stride: 1}, // C.2.2
		{Lo: 0x070F, Hi: 0x070F, Stride: 1},
		{Lo: 0x1680, Hi: 0x1680, Stride: 1}, // C.1.2
		{Lo: 0x180E, Hi: 0x180E, Stride: 1}, // C.2.2
		{Lo: 0x2000, Hi: 0x200F, Stride: 1}, // C.1.2, C.2.2 y C.8
		{Lo: 0x2028, Hi: 0x202F, Stride: 1}, // C.2.2, C.8 y C.1.2
		{Lo: 0x205F, Hi: 0x2063, Stride: 1}, // C.1.2 y C.2.2
		{Lo: 0x206A, Hi: 0x206F, Stride: 1}, // C.2.2 y C.8
		{Lo: 0x2FF0, Hi: 0x2FFB, Stride: 1}, // C.7
		{Lo: 0x3000, Hi: 0x3000, Stride: 1}, // C.1.2
		{Lo: 0xD800, Hi: 0xF8FF, Stride: 1}, // C.5 y C.3
		{Lo: 0xFDD0, Hi: 0xFDEF, Stride: 1}, // C.4
		{Lo: 0xFEFF, Hi: 0xFEFF, Stride: 1}, // C.2.2
		{Lo: 0xFFF9, Hi: 0xFFFF, Stride: 1}, // C.2.2, C.6 y C.4
	},
	R32: []unicode.Range32{
		{Lo: 0x1D173, Hi: 0x1D17A, Stride: 1}, // C.2.2
		{Lo: 0xE0001, Hi: 0xE0001, Stride: 1}, // C.9
		{Lo: 0xE0020, Hi: 0xE007F, Stride: 1},
		{Lo: 0xF0000, Hi: 0x10FFFF, Stride: 1}, // C.3 y C.4
	},
}
