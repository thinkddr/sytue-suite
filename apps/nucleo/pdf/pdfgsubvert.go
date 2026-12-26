// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"encoding/binary"

	"golang.org/x/image/font/sfnt"
)

// Formas verticales de la tabla GSUB (OpenType, «vert» y «vrt2»).
//
// Un texto japonés en escritura vertical (una CMap -V) pide para ー, 〜, ― o
// los paréntesis su forma vertical: el CID de la CMap ya es el de esa forma.
// Una fuente que no viene incrustada se pinta con una letra CJK del sistema,
// buscando el carácter por Unicode, y ahí se pierde: salía la forma horizontal,
// tumbada en la columna (vertical_rotated_fallback_glyphs.pdf de pdf.js).
// PDFium pinta la vertical. La letra la trae en su GSUB, como una sustitución
// simple de la característica «vert»; aquí se lee esa tabla y nada más.

// topeBusquedasVert acota lo que se recorre de una GSUB: una letra del sistema
// no es hostil, pero un fichero dañado no debe colgar el pintado.
const topeBusquedasVert = 4096

// formasVerticales da, para una tabla GSUB, el glifo vertical de cada glifo
// que tiene uno: las búsquedas de sustitución simple (tipo 1, también dentro
// de una extensión de tipo 7) de la característica «vert», o de «vrt2» si la
// letra no trae «vert». Nil si no hay ninguna.
func formasVerticales(gsub []byte) map[sfnt.GlyphIndex]sfnt.GlyphIndex {
	if len(gsub) < 10 || binary.BigEndian.Uint16(gsub) != 1 {
		return nil
	}
	be := binary.BigEndian
	lista := int(be.Uint16(gsub[6:]))
	busquedas := int(be.Uint16(gsub[8:]))
	indices := busquedasDeCaracteristica(gsub, lista, "vert")
	if len(indices) == 0 {
		indices = busquedasDeCaracteristica(gsub, lista, "vrt2")
	}
	if len(indices) == 0 || busquedas+2 > len(gsub) {
		return nil
	}
	n := int(be.Uint16(gsub[busquedas:]))
	out := map[sfnt.GlyphIndex]sfnt.GlyphIndex{}
	for _, i := range indices {
		if i >= n || busquedas+2+2*i+2 > len(gsub) {
			continue
		}
		b := busquedas + int(be.Uint16(gsub[busquedas+2+2*i:]))
		if b+6 > len(gsub) {
			continue
		}
		tipo := be.Uint16(gsub[b:])
		subtablas := int(be.Uint16(gsub[b+4:]))
		for k := 0; k < subtablas && b+6+2*k+2 <= len(gsub); k++ {
			sub, tipoSub := b+int(be.Uint16(gsub[b+6+2*k:])), tipo
			if tipo == 7 && sub+8 <= len(gsub) && be.Uint16(gsub[sub:]) == 1 {
				tipoSub = be.Uint16(gsub[sub+2:])
				sub += int(be.Uint32(gsub[sub+4:]))
			}
			if tipoSub == 1 {
				sustitucionSimple(gsub, sub, out)
			}
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// busquedasDeCaracteristica son los índices de búsqueda de todas las
// características con esa etiqueta, de cualquier escritura e idioma.
func busquedasDeCaracteristica(gsub []byte, lista int, etiqueta string) []int {
	be := binary.BigEndian
	if lista <= 0 || lista+2 > len(gsub) {
		return nil
	}
	var out []int
	n := int(be.Uint16(gsub[lista:]))
	for i := 0; i < n && lista+2+6*i+6 <= len(gsub); i++ {
		rec := lista + 2 + 6*i
		if string(gsub[rec:rec+4]) != etiqueta {
			continue
		}
		c := lista + int(be.Uint16(gsub[rec+4:]))
		if c+4 > len(gsub) {
			continue
		}
		m := int(be.Uint16(gsub[c+2:]))
		for k := 0; k < m && c+4+2*k+2 <= len(gsub) && len(out) < topeBusquedasVert; k++ {
			out = append(out, int(be.Uint16(gsub[c+4+2*k:])))
		}
	}
	return out
}

// sustitucionSimple añade a out lo que dice una subtabla de tipo 1: en el
// formato 1, cada glifo de la cobertura más un delta; en el 2, el glifo que
// le toca de la lista. Lo que ya estaba no se pisa: manda la primera búsqueda.
func sustitucionSimple(gsub []byte, sub int, out map[sfnt.GlyphIndex]sfnt.GlyphIndex) {
	be := binary.BigEndian
	if sub < 0 || sub+6 > len(gsub) {
		return
	}
	cobertura := glifosDeCobertura(gsub, sub+int(be.Uint16(gsub[sub+2:])))
	poner := func(de, a uint16) {
		if _, ya := out[sfnt.GlyphIndex(de)]; !ya && a != 0 {
			out[sfnt.GlyphIndex(de)] = sfnt.GlyphIndex(a)
		}
	}
	switch be.Uint16(gsub[sub:]) {
	case 1:
		delta := be.Uint16(gsub[sub+4:])
		for _, g := range cobertura {
			poner(g, g+delta)
		}
	case 2:
		n := int(be.Uint16(gsub[sub+4:]))
		for i, g := range cobertura {
			if i >= n || sub+6+2*i+2 > len(gsub) {
				break
			}
			poner(g, be.Uint16(gsub[sub+6+2*i:]))
		}
	}
}

// glifosDeCobertura lee una tabla de cobertura, en el orden de sus índices.
func glifosDeCobertura(gsub []byte, c int) []uint16 {
	be := binary.BigEndian
	if c < 0 || c+4 > len(gsub) {
		return nil
	}
	n := int(be.Uint16(gsub[c+2:]))
	var out []uint16
	switch be.Uint16(gsub[c:]) {
	case 1:
		for i := 0; i < n && c+4+2*i+2 <= len(gsub); i++ {
			out = append(out, be.Uint16(gsub[c+4+2*i:]))
		}
	case 2:
		for i := 0; i < n && c+4+6*i+6 <= len(gsub); i++ {
			r := c + 4 + 6*i
			desde, hasta := be.Uint16(gsub[r:]), be.Uint16(gsub[r+2:])
			for g := uint32(desde); g <= uint32(hasta) && len(out) < 1<<16; g++ {
				out = append(out, uint16(g)) //nolint:gosec // G115: g <= hasta <= 0xFFFF
			}
		}
	}
	return out
}
