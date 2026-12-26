// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"encoding/binary"
	"fmt"
	"testing"
)

// Un glifo de la TrueType incrustada cuyos datos no se pueden leer se pinta
// con la letra de reserva en vez de dejar su hueco. En bug1050040.pdf (pdf.js)
// falta un byte dentro de `glyf` y la «g» de «Bug» no salía. Aquí la «A» de la
// Go Regular se queda con dos bytes, menos de la cabecera de un glifo.
func TestGlifoIlegibleSePintaConLaReserva(t *testing.T) {
	t.Parallel()
	base, gidA := ttfCuadradoEnGlifo(t)
	be := binary.BigEndian
	cortoLoca := be.Uint16(datosTablaSfnt(base, "head")[50:52]) == 0
	loca := append([]byte(nil), datosTablaSfnt(base, "loca")...)
	if cortoLoca {
		be.PutUint16(loca[2*(gidA+1):], be.Uint16(loca[2*gidA:])+1)
	} else {
		be.PutUint32(loca[4*(int(gidA)+1):], be.Uint32(loca[4*int(gidA):])+2)
	}
	rota, ok := reemplazarTablaSfnt(base, "loca", loca)
	if !ok {
		t.Fatal("reemplazar loca")
	}
	tintaCon := func(programa []byte, recorte string) int {
		fuente := `<< /Type /Font /Subtype /TrueType /BaseFont /ABCDEF+Rota /FirstChar 65 /LastChar 65 /Widths [650] /Encoding /WinAnsiEncoding /FontDescriptor 6 0 R >>`
		desc := `<< /Type /FontDescriptor /FontName /ABCDEF+Rota /Flags 32 /FontBBox [0 0 1000 1000] /ItalicAngle 0 /Ascent 800 /Descent -200 /CapHeight 700 /StemV 80 /FontFile2 7 0 R >>`
		flujo := fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(programa), programa)
		img := pintarPaginaRGBA(t, recorte+`BT /F1 48 Tf 10 30 Td (A) Tj ET`, `<< /Font << /F1 5 0 R >> >>`, fuente, desc, flujo)
		return pixelesOscuros(img)
	}
	tinta := func(programa []byte) int { return tintaCon(programa, "") }
	sana := tinta(base)
	if sana < 50 {
		t.Fatalf("la «A» sana pinta %d píxeles", sana)
	}
	if n := tinta(rota); n < sana/3 {
		t.Errorf("la «A» ilegible pinta %d píxeles (la sana, %d)", n, sana)
	}
	// Con su origen fuera del recorte y el cuerpo dentro: que no se sepa leer
	// el glifo no lo da por fuera (`glifoFueraDe`).
	if n := tintaCon(rota, "0 40 100 60 re W n "); n == 0 {
		t.Error("la «A» ilegible que asoma al recorte no pinta nada")
	}
}
