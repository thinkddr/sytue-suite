// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"fmt"
	"strings"
	"unicode"

	"golang.org/x/image/font"
	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"
	"golang.org/x/text/unicode/norm"

	"git.sytue.eu/sytue/one/apps/nucleo/pdffuente"
)

/*
La letra de lo que EL VISOR dibuja por su cuenta —un campo con /NeedAppearances, un
comentario sin apariencia— cuando el texto lleva letras que WinAnsi no tiene. No se escribe
en ningún fichero, así que puede contar con lo que haya en el equipo: lo que la Liberation
no trae, el chino o el árabe, lo pone una letra del sistema o, en la web, la del navegador
([ejecucion.emitirLetraDelNavegador]).

Es una compuesta sin incrustar con un código por letra, la que se pinta: en árabe, cada una
en la forma que le toca. Antes iban en los códigos libres de WinAnsi, que son 37: del
trigésimo octavo ideograma distinto en adelante salía «?».
*/

type letraDelVisor struct {
	f       *pdffuente.Fuente
	nombre  string
	codigos map[rune]uint16
	textos  map[uint16]string
	anchos  pdfArray
}

func nuevaLetraDelVisor(f *pdffuente.Fuente, parecida *fuentePDF) *letraDelVisor {
	nombre := "LiberationSans"
	if parecida != nil {
		if parecida.conRemate {
			nombre = "LiberationSerif"
		}
		switch {
		case parecida.negrita && parecida.italica:
			nombre += "-BoldItalic"
		case parecida.negrita:
			nombre += "-Bold"
		case parecida.italica:
			nombre += "-Italic"
		}
	}
	return &letraDelVisor{f: f, nombre: nombre, codigos: map[rune]uint16{}, textos: map[uint16]string{}}
}

func (v *letraDelVisor) codigoDe(r rune) uint16 {
	if r == '\t' {
		r = ' '
	}
	if noSeEscribe(r) {
		return 0
	}
	c, ok := v.codigos[r]
	if !ok {
		if len(v.anchos) == 0xFFFF {
			return 0
		}
		v.anchos = append(v.anchos, v.anchoDe(r))
		c = uint16(len(v.anchos)) //nolint:gosec // G115: acotado arriba
		v.codigos[r], v.textos[c] = c, string(r)
	}
	return c
}

func (v *letraDelVisor) tj(texto string) string {
	var b strings.Builder
	b.WriteByte('<')
	for _, r := range comoSeVe(texto) {
		if c := v.codigoDe(r); c != 0 {
			fmt.Fprintf(&b, "%04X", c)
		}
	}
	b.WriteByte('>')
	return b.String()
}

func (v *letraDelVisor) ancho(texto string) float64 {
	milesimas := 0.0
	for _, r := range comoSeVe(texto) {
		if r == '\t' {
			r = ' '
		}
		if !noSeEscribe(r) {
			milesimas += v.anchoDe(r)
		}
	}
	return milesimas / 1000
}

func (v *letraDelVisor) anchoDe(r rune) float64 {
	if g := v.f.Glifo(r); g != 0 {
		return float64(v.f.Avance(g))
	}
	return anchoSinGlifo(r)
}

func anchoSinGlifo(r rune) float64 {
	if esRunaCJK(r) {
		if (r >= 0xFF61 && r <= 0xFFDC) || r >= 0xFFE8 && r <= 0xFFEE { // de ancho medio
			return 500
		}
		return 1000
	}
	if esMarca(r) {
		return 0
	}
	if cara, gid := caraSistemaConRuna(r); cara != nil {
		const em = 1000
		if a, err := cara.GlyphAdvance(nil, gid, fixed.I(em), font.HintingNone); err == nil {
			return float64(a) / 64
		}
	}
	if esEmojiReserva(r) {
		return 1000
	}
	if unicode.Is(unicode.So, r) { // ✓, ☎
		return 800
	}
	return 500
}

// fuente es su diccionario, que se pide con todo ya escrito.
func (v *letraDelVisor) fuente() pdfDict {
	return pdfDict{
		"Type":     pdfName("Font"),
		"Subtype":  pdfName("Type0"),
		"BaseFont": pdfName(v.nombre),
		"Encoding": pdfName("Identity-H"),
		"DescendantFonts": pdfArray{pdfDict{
			"Type":     pdfName("Font"),
			"Subtype":  pdfName("CIDFontType2"),
			"BaseFont": pdfName(v.nombre),
			"W":        pdfArray{int64(1), v.anchos},
		}},
		"ToUnicode": &pdfStream{Dict: pdfDict{}, Raw: pdffuente.ToUnicode(v.textos), sinCifrar: true},
	}
}

// comoSeVe es un texto, que llega en orden de lectura, con los caracteres que se pintan y en
// el orden en que se ven de izquierda a derecha.
func comoSeVe(texto string) string {
	if !necesitaModelado(texto) {
		return ordenLogico(texto) // es su propia inversa
	}
	piezas, err := piezasArabes(norm.NFC.String(texto), [2]bool{})
	if err != nil {
		return ordenLogico(texto)
	}
	clases := make([]rune, len(piezas))
	for i, p := range piezas {
		clases[i] = primeraRunaDe(p.texto)
	}
	orden, espejada := ordenBidi(clases)
	var b strings.Builder
	for k := range piezas {
		i := k
		if orden != nil {
			i = orden[k]
		}
		p := piezas[i]
		pres := rune(0)
		if p.forma >= 0 {
			pres = formaDePresentacion(p.texto, p.forma)
		}
		for _, r := range p.texto {
			if par, ok := espejo[r]; ok && espejada != nil && espejada[i] {
				r = par
			}
			if pres == 0 {
				b.WriteRune(r)
			}
		}
		if pres != 0 {
			b.WriteRune(pres)
		}
		b.WriteString(string(p.marcas))
	}
	return b.String()
}

// familiasDeReserva son letras del sistema con más escrituras que la de la casa, las de
// Windows, las de macOS y las de Linux y Android, incluidas las de árabe y emojis vectoriales.
var familiasDeReserva = []string{
	"Segoe UI", "Tahoma", "Arabic Typesetting", "Nirmala UI", "Leelawadee UI", "Segoe UI Symbol", "Segoe UI Emoji",
	"Geeza Pro", "Damascus", "Al Nile", "Thonburi", "Kohinoor Devanagari", "Arial Unicode MS",
	"Noto Naskh Arabic", "Noto Sans Arabic", "Amiri", "Vazirmatn", "KacstOne",
	"DejaVu Sans", "FreeSans", "Noto Sans Devanagari", "Noto Sans Thai", "Noto Emoji", "Symbola", "Noto Sans",
}

// caraSistemaConRuna es la primera de ellas que tiene el carácter, y su glifo. Uno de uso
// privado no significa lo mismo en cada letra: no se busca.
func caraSistemaConRuna(r rune) (*sfnt.Font, sfnt.GlyphIndex) {
	if r <= ' ' || unicode.In(r, unicode.Co, unicode.Cc, unicode.Cf) {
		return nil, 0
	}
	for _, n := range familiasDeReserva {
		c, _ := caraSistemaPara(n, false, false)
		if c == nil {
			continue
		}
		if gid, err := c.cara.GlyphIndex(nil, r); err == nil && gid != 0 {
			return c.cara, gid
		}
	}
	return nil, 0
}
