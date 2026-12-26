// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"compress/zlib"
	"fmt"
	"strings"
	"testing"
)

// Una fuente incrustada de más de 6 MiB —una CJK completa— se pinta con su
// programa en PNG, donde no se reemite nada. En el SVG sigue sustituyéndose,
// porque ahí iría entera en base64 y el navegador tiene fuentes del sistema
// con las que suplirla; las de reserva del PNG no traen ideogramas, y la MS
// Mincho de 10 MB de issue9262_reduced.pdf salía como un «1» suelto.
func TestFuenteIncrustadaGrandeSePintaEnPNG(t *testing.T) {
	t.Parallel()
	base, _ := ttfCuadradoEnGlifo(t)
	name := datosTablaSfnt(base, "name")
	grande, ok := reemplazarTablaSfnt(base, "name", append(append([]byte(nil), name...), make([]byte, 7<<20)...))
	if !ok || len(grande) <= maxFuenteIncrustada {
		t.Fatalf("no se pudo inflar la fuente (%d bytes)", len(grande))
	}
	var z bytes.Buffer
	w := zlib.NewWriter(&z)
	_, _ = w.Write(grande)
	_ = w.Close()
	d, err := LeerPDF(pdfConContenido(t, `BT /F1 48 Tf 10 30 Td (A) Tj ET`,
		`/Resources << /Font << /F1 5 0 R >> >>`,
		`<< /Type /Font /Subtype /TrueType /BaseFont /ABCDEF+Grande /FirstChar 65 /LastChar 65 /Widths [650] /Encoding /WinAnsiEncoding /FontDescriptor 6 0 R >>`,
		`<< /Type /FontDescriptor /FontName /ABCDEF+Grande /Flags 32 /FontBBox [0 0 1000 1000] /ItalicAngle 0 /Ascent 800 /Descent -200 /CapHeight 700 /StemV 80 /FontFile2 7 0 R >>`,
		fmt.Sprintf("<< /Length %d /Filter /FlateDecode >>\nstream\n%s\nendstream", z.Len(), z.Bytes())))
	if err != nil {
		t.Fatal(err)
	}
	l, _, err := d.recorrerPagina(0, OpcionesRender{Escala: 1}, &rasterizador{})
	if err != nil {
		t.Fatal(err)
	}
	if len(l.fuentes) == 0 {
		t.Fatal("no se construyó ninguna fuente")
	}
	for _, f := range l.fuentes {
		f.caraSfnt()
		if f.reserva || f.programa == nil {
			t.Errorf("en PNG la fuente de %d bytes cayó a la de reserva", len(grande))
		}
	}
	// El SVG lleva el contorno que pinta y no la fuente entera.
	if svg := renderizar(t, d.buf); !strings.Contains(svg, "@font-face") || len(svg) > 64<<10 {
		t.Errorf("el SVG mide %d bytes; quería solo la letra que pinta", len(svg))
	}
}
