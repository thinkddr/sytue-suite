// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image/png"
	"testing"

	"golang.org/x/image/font/gofont/goregular"
)

// ttfConGlyfDesordenado devuelve Go Regular con sus glifos guardados al revés
// dentro de `glyf`: `loca` dice dónde empieza cada uno, pero ya no va en orden.
// Un glifo vacío apunta donde el siguiente, que es como se dice «vacío». Con
// `larga`, la `loca` va en formato largo.
func ttfConGlyfDesordenado(t *testing.T, larga bool) []byte {
	t.Helper()
	be := binary.BigEndian
	base := goregular.TTF
	ng := int(be.Uint16(datosTablaSfnt(base, "maxp")[4:]))
	offs := offsetsLocaCorta(datosTablaSfnt(base, "loca"), ng)
	glyf := datosTablaSfnt(base, "glyf")
	var nuevo []byte
	nuevos := make([]int, ng+1)
	nuevos[ng] = -1 // el final, que se sabe al acabar
	for i := ng - 1; i >= 0; i-- {
		if offs[i] == offs[i+1] {
			nuevos[i] = nuevos[i+1]
			continue
		}
		nuevos[i] = len(nuevo)
		nuevo = append(nuevo, glyf[offs[i]:offs[i+1]]...)
	}
	for i := ng; i >= 0 && nuevos[i] == -1; i-- {
		nuevos[i] = len(nuevo)
	}
	head := bytes.Clone(datosTablaSfnt(base, "head"))
	var loca []byte
	if larga {
		be.PutUint16(head[50:52], 1)
		loca = make([]byte, 4*(ng+1))
		for i, o := range nuevos {
			be.PutUint32(loca[4*i:], uint32(o)) //nolint:gosec // menos de 128 KiB
		}
	} else {
		loca = make([]byte, 2*(ng+1))
		for i, o := range nuevos {
			be.PutUint16(loca[2*i:], uint16(o/2)) //nolint:gosec // menos de 128 KiB
		}
	}
	datos := bytes.Clone(base)
	for _, tb := range []struct {
		tag   string
		tabla []byte
	}{{"glyf", nuevo}, {"loca", loca}, {"head", head}} {
		var ok bool
		if datos, ok = reemplazarTablaSfnt(datos, tb.tag, tb.tabla); !ok {
			t.Fatalf("reemplazar %s", tb.tag)
		}
	}
	return datos
}

// Una TrueType cuyos glifos no van en orden dentro de `glyf` se pinta con sus
// letras, como en FreeType (PDFium, Poppler). Aplanar los desplazamientos los
// dejaba vacíos: la ArialUnicodeMS recortada de issue11131 de pdf.js salía en
// blanco, en el PNG y en el SVG.
func TestTrueTypeConGlyfDesordenado(t *testing.T) {
	t.Parallel()
	pdfCon := func(programa []byte) []byte {
		fuente := `<< /Type /Font /Subtype /TrueType /BaseFont /GoReg /FirstChar 32 /LastChar 122 ` +
			`/Encoding /WinAnsiEncoding /FontDescriptor 6 0 R >>`
		desc := `<< /Type /FontDescriptor /FontName /GoReg /Flags 32 /FontBBox [0 -200 1000 900] ` +
			`/ItalicAngle 0 /Ascent 800 /Descent -200 /CapHeight 700 /StemV 80 /FontFile2 7 0 R >>`
		flujo := fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(programa), programa)
		return pdfConContenido(t, `BT /F1 24 Tf 4 40 Td (Fa Ry) Tj ET`,
			`/Resources << /Font << /F1 5 0 R >> >>`, fuente, desc, flujo)
	}
	oscurosDe := func(pdf []byte) int {
		img, err := png.Decode(bytes.NewReader(rasterizar(t, pdf, OpcionesRender{Escala: 2})))
		if err != nil {
			t.Fatal(err)
		}
		return pixelesOscuros(img)
	}
	quiero := oscurosDe(pdfCon(goregular.TTF))
	if quiero < 500 {
		t.Fatalf("la referencia casi no pinta: %d píxeles oscuros", quiero)
	}
	for _, larga := range []bool{false, true} {
		t.Run(fmt.Sprintf("loca larga %v", larga), func(t *testing.T) {
			pdf := pdfCon(ttfConGlyfDesordenado(t, larga))
			if n := oscurosDe(pdf); n != quiero {
				t.Errorf("%d píxeles oscuros; con los glifos en orden, %d", n, quiero)
			}
			// Y el SVG pinta ese contorno.
			formaDelSVG(t, renderizar(t, pdf))
		})
	}
}

// Muchos glifos que empiezan en el mismo sitio, cada uno hasta un final
// distinto, no hacen crecer la fuente sin tope: se deja como estaba.
func TestReordenarGlyfTieneTope(t *testing.T) {
	t.Parallel()
	glyf := make([]byte, 64)
	offs := make([]int, 20001)
	for i := range offs {
		if i%2 == 1 {
			offs[i] = 60 // desorden: 0, 60, 0, 60…
		}
	}
	if _, ok := reordenarGlyfSfnt(goregular.TTF, glyf, offs); ok {
		t.Error("reordenó una tabla que crecería sin medida")
	}
	if _, ok := reordenarGlyfSfnt(goregular.TTF, glyf, []int{0, 10, 20, 64}); ok {
		t.Error("una tabla en orden no se toca")
	}
}
