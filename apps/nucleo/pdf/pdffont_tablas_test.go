// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"encoding/binary"
	"fmt"
	"testing"

	"golang.org/x/image/font/sfnt"
)

// cargaConSuPropiaFuente pinta «AH» con el programa dado y dice si el
// rasterizador lo usó o lo cambió por la tipografía de reserva.
func cargaConSuPropiaFuente(t *testing.T, programa []byte) bool {
	t.Helper()
	fuente := `<< /Type /Font /Subtype /TrueType /BaseFont /ABCDEF+Tablas /FirstChar 65 /LastChar 72 /Widths [600 600 600 600 600 600 600 600] /Encoding /WinAnsiEncoding /FontDescriptor 6 0 R >>`
	desc := `<< /Type /FontDescriptor /FontName /ABCDEF+Tablas /Flags 32 /FontBBox [0 0 1000 1000] /ItalicAngle 0 /Ascent 800 /Descent -200 /CapHeight 700 /StemV 80 /FontFile2 7 0 R >>`
	flujo := fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(programa), programa)
	pdf := pdfConContenido(t, `BT /F1 48 Tf 10 30 Td (AH) Tj ET`, `/Resources << /Font << /F1 5 0 R >> >>`, fuente, desc, flujo)
	d, err := LeerPDF(pdf)
	if err != nil {
		t.Fatal(err)
	}
	l, _, err := d.recorrerPagina(0, OpcionesRender{Escala: 1}, &rasterizador{})
	if err != nil {
		t.Fatal(err)
	}
	if len(l.fuentes) == 0 {
		t.Fatal("la página no cargó ninguna fuente")
	}
	for _, f := range l.fuentes {
		f.caraSfnt()
		if f.reserva {
			return false
		}
	}
	return true
}

// Una TrueType con la `maxp` de seis bytes de las CFF (versión 0.5) y una
// OS/2 de versión 1 cuya «H» no se puede leer: FreeType abre las dos, y
// `sfnt` rechazaba la fuente entera, que se pintaba con la de reserva. En
// recursiveCompositGlyf.pdf pasaban las dos cosas a la vez.
func TestTrueTypeConTablasViejasUsaSuPropiaFuente(t *testing.T) {
	base, _ := ttfCuadradoEnGlifo(t)
	be := binary.BigEndian

	t.Run("maxp_de_version_0_5", func(t *testing.T) {
		maxp := make([]byte, 6)
		be.PutUint32(maxp, 0x00005000)
		copy(maxp[4:6], datosTablaSfnt(base, "maxp")[4:6])
		prog, ok := reemplazarTablaSfnt(base, "maxp", maxp)
		if !ok {
			t.Fatal("reemplazar maxp")
		}
		if !cargaConSuPropiaFuente(t, prog) {
			t.Fatal("una maxp 0.5 en una TrueType mandó la fuente entera a la de reserva")
		}
	})

	t.Run("os2_v1_y_una_H_que_no_se_lee", func(t *testing.T) {
		prog := hAncladaPorPuntos(t, base)
		os2 := append([]byte(nil), datosTablaSfnt(prog, "OS/2")[:86]...)
		be.PutUint16(os2[0:2], 1)
		prog, ok := reemplazarTablaSfnt(prog, "OS/2", os2)
		if !ok {
			t.Fatal("reemplazar OS/2")
		}
		if !cargaConSuPropiaFuente(t, prog) {
			t.Fatal("una «H» ilegible con OS/2 v1 mandó la fuente entera a la de reserva")
		}
	})
}

// hAncladaPorPuntos cambia el glifo «H» por un compuesto cuyo componente se
// coloca casando puntos (ARGS_ARE_XY_VALUES a cero), que `sfnt` no sabe leer.
func hAncladaPorPuntos(t *testing.T, fuente []byte) []byte {
	t.Helper()
	cara, err := sfnt.Parse(fuente)
	if err != nil {
		t.Fatal(err)
	}
	var buf sfnt.Buffer
	gidA, errA := cara.GlyphIndex(&buf, 'A')
	gidH, errH := cara.GlyphIndex(&buf, 'H')
	if errA != nil || errH != nil || gidA == 0 || gidH == 0 {
		t.Fatal("la fuente base no trae «A» y «H»")
	}
	be := binary.BigEndian
	head, loca := datosTablaSfnt(fuente, "head"), datosTablaSfnt(fuente, "loca")
	glyf := append([]byte(nil), datosTablaSfnt(fuente, "glyf")...)
	var ini, fin int
	if int16(be.Uint16(head[50:52])) == 0 {
		ini, fin = 2*int(be.Uint16(loca[2*int(gidH):])), 2*int(be.Uint16(loca[2*int(gidH)+2:]))
	} else {
		ini, fin = int(be.Uint32(loca[4*int(gidH):])), int(be.Uint32(loca[4*int(gidH)+4:]))
	}
	compuesto := make([]byte, 16)
	be.PutUint16(compuesto[0:2], 0xFFFF) // un número de contornos negativo: compuesto
	copy(compuesto[2:10], glyf[ini+2:ini+10])
	be.PutUint16(compuesto[12:14], uint16(gidA)) // flags 0: argumentos de un byte, puntos 0 y 0
	if fin-ini < len(compuesto) {
		t.Fatal("el glifo «H» es demasiado corto para reescribirlo")
	}
	clear(glyf[ini:fin])
	copy(glyf[ini:], compuesto)
	out, ok := reemplazarTablaSfnt(fuente, "glyf", glyf)
	if !ok {
		t.Fatal("reemplazar glyf")
	}
	if c, err := sfnt.Parse(out); err == nil {
		if _, err := c.LoadGlyph(&buf, gidH, 1000, nil); err == nil {
			t.Fatal("la «H» reescrita sigue leyéndose: la prueba no prueba nada")
		}
	}
	return out
}
