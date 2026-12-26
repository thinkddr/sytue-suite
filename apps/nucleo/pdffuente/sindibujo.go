// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdffuente

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// SinDibujo es la letra de un texto que no se ve: la capa que lleva encima un
// escaneo reconocido. Sirve para cualquier escritura —no dibuja nada, solo dice
// qué texto hay— y todas sus letras miden AvanceSinDibujo de ancho por un cuerpo
// de alto, desde la línea base: quien escribe sabe exactamente qué caja ocupa una
// palabra. Va incrustada, que son medio kilobyte.
type SinDibujo struct {
	codigos map[rune]uint16
	textos  map[uint16]string
}

// AvanceSinDibujo es lo que avanza cada letra, en cuerpos.
const AvanceSinDibujo = 0.5

// Hex son los códigos de `s` en hexadecimal, como van en el flujo de contenido.
func (l *SinDibujo) Hex(s string) string {
	if l.codigos == nil {
		l.codigos, l.textos = map[rune]uint16{}, map[uint16]string{}
	}
	var b strings.Builder
	for _, r := range s {
		c, ya := l.codigos[r]
		if !ya && len(l.codigos) < 0xFFFE {
			c = uint16(len(l.codigos) + 1) //nolint:gosec // G115: acotado en la línea de arriba.
			l.codigos[r], l.textos[c] = c, string(r)
		}
		fmt.Fprintf(&b, "%04X", c)
	}
	return b.String()
}

// Escribir emite la fuente con lo que se haya pedido a Hex y devuelve su número.
func (l *SinDibujo) Escribir(w Escritor) int {
	prog := programaSinDibujo()
	fichero := w.Flujo("/Length1 "+strconv.Itoa(len(prog)), prog)
	desc := w.Objeto(fmt.Sprintf("<< /Type /FontDescriptor /FontName /SytueSinDibujo /Flags 5 /FontBBox [0 0 500 1000] "+
		"/ItalicAngle 0 /Ascent 1000 /Descent 0 /CapHeight 1000 /StemV 80 /FontFile2 %d 0 R >>", fichero))
	tou := w.Flujo("", ToUnicode(l.textos))
	glifos := w.Flujo("", make([]byte, 2*(len(l.codigos)+1))) // todos, el único que hay
	cid := w.Objeto(fmt.Sprintf("<< /Type /Font /Subtype /CIDFontType2 /BaseFont /SytueSinDibujo "+
		"/CIDSystemInfo << /Registry (Adobe) /Ordering (Identity) /Supplement 0 >> /FontDescriptor %d 0 R "+
		"/CIDToGIDMap %d 0 R /DW 500 >>", desc, glifos))
	return w.Objeto(fmt.Sprintf("<< /Type /Font /Subtype /Type0 /BaseFont /SytueSinDibujo /Encoding /Identity-H "+
		"/DescendantFonts [%d 0 R] /ToUnicode %d 0 R >>", cid, tou))
}

// programaSinDibujo es un TrueType de un solo glifo: un rectángulo del tamaño de
// la letra. No vacío: el texto invisible no lo pinta nadie, pero PDFium da a la
// selección el alto del glifo, y con uno vacío el resaltado medía cero.
func programaSinDibujo() []byte {
	corto := func(vs ...int) []byte {
		out := make([]byte, 2*len(vs))
		for i, v := range vs {
			ponerU16(out, 2*i, v&0xFFFF)
		}
		return out
	}
	glyf := slices.Concat(
		corto(1, 0, 0, 500, 1000, 3, 0), // un contorno, su caja, el último punto y sin instrucciones
		[]byte{1, 1, 1, 1},              // cuatro puntos del contorno, con las diferencias en dos bytes
		corto(0, 0, 500, 0),             // Δx
		corto(0, 1000, 0, -1000),        // Δy
	)
	head := make([]byte, 54)
	ponerU32(head, 0, 0x00010000)
	ponerU32(head, 12, 0x5F0F3CF5)
	copy(head[16:], corto(0, 1000))               // unitsPerEm
	copy(head[36:], corto(0, 0, 500, 1000, 0, 8)) // caja, estilo y tamaño mínimo
	hhea := make([]byte, 36)
	ponerU32(hhea, 0, 0x00010000)
	copy(hhea[4:], corto(1000, 0, 0, 500, 0, 0, 500, 1))
	ponerU16(hhea, 34, 1)
	maxp := make([]byte, 32)
	ponerU32(maxp, 0, 0x00010000)
	copy(maxp[4:], corto(1, 4, 1))
	ponerU16(maxp, 14, 1) // maxZones
	return Ensamblar(0x00010000, map[string][]byte{
		"head": head, "hhea": hhea, "maxp": maxp, "hmtx": corto(500, 0), "loca": corto(0, len(glyf)/2), "glyf": glyf,
	})
}
