// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"compress/zlib"
	"fmt"
	"testing"
)

// Un contenido que dice /FlateDecode y viene sin comprimir —lo que dejan las
// herramientas que descomprimen un PDF sin quitar el filtro— se pinta con sus
// bytes, en la página y en un formulario, como PDFium y Foxit: la página salía
// en blanco (shared-images-errors.pdf de qpdf). Lo comprimido o binario sigue
// sin pintarse, y editar sigue exigiendo un contenido que se decodifique.
//
// VISTO EN ROJO (2026-12-14): sin datosParaPintar en contenidoParaPintar la
// página sale en blanco; sin él en formulario, el formulario; con el umbral de
// pareceContenidoEnClaro a cero, la basura binaria se ejecuta.
func TestPintaContenidoEnClaroConFiltroQueNoSeDeshace(t *testing.T) {
	t.Parallel()
	const cuadro = "0 g 10 10 80 80 re f"
	flujo := func(filtro, datos string) string {
		return fmt.Sprintf("<< /Length %d %s >>\nstream\n%s\nendstream", len(datos), filtro, datos)
	}
	pagina := func(contenido string, extra ...string) []byte {
		objs := append([]string{
			`<< /Type /Catalog /Pages 2 0 R >>`,
			`<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
			`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 100 100] /Contents 4 0 R /Resources << /XObject << /Fm1 5 0 R >> >> >>`,
			contenido,
		}, extra...)
		if len(objs) == 4 {
			objs = append(objs, `<< >>`)
		}
		return pdfMinimo(t, fmt.Sprintf(`<< /Size %d /Root 1 0 R >>`, len(objs)+1), objs)
	}
	oscuros := func(pdf []byte) int {
		return pixelesOscuros(decodificarPNG(t, rasterizar(t, pdf, OpcionesRender{Escala: 1})))
	}
	var comprimido bytes.Buffer
	w := zlib.NewWriter(&comprimido)
	_, _ = w.Write([]byte(cuadro))
	_ = w.Close()
	// Si se ejecutara, el cuadro del final se pintaría.
	basura := string(bytes.Repeat([]byte{0x81, 0xC3, 0x9F, 0xE2, '\n'}, 40)) + cuadro

	referencia := oscuros(pagina(flujo("", cuadro)))
	if referencia < 5000 {
		t.Fatalf("el cuadro sin filtro pinta %d píxeles", referencia)
	}
	for _, c := range []struct {
		nombre string
		pdf    []byte
		quiero int
	}{
		{"página", pagina(flujo("/Filter /FlateDecode", cuadro)), referencia},
		{"filtro inventado", pagina(flujo("/Filter /NoExiste", cuadro)), referencia},
		{"formulario", pagina(flujo("", "/Fm1 Do"),
			flujo("/Type /XObject /Subtype /Form /BBox [0 0 100 100] /Filter /FlateDecode", cuadro)), referencia},
		{"comprimido de verdad", pagina(flujo("/Filter /FlateDecode", comprimido.String())), referencia},
		{"basura", pagina(flujo("/Filter /FlateDecode", basura)), 0},
	} {
		if n := oscuros(c.pdf); n != c.quiero {
			t.Errorf("%s: %d píxeles oscuros, quería %d", c.nombre, n, c.quiero)
		}
	}
	d := reabrir(t, pagina(flujo("/Filter /FlateDecode", cuadro)))
	p, err := d.Pagina(0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := d.contenidoDePagina(p); err == nil {
		t.Error("editar acepta un contenido que su filtro no decodifica")
	}
}
