// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"strings"
	"testing"
)

// TestLaComparacionVaYVuelveDeWord: los párrafos, los elementos de lista, las filas, las rayas y
// las imágenes que entran o salen enteros son revisiones de Word —la marca del párrafo, la de la
// fila—, y de vuelta son las mismas marcas: aceptarlo todo da el documento nuevo y rechazarlo, el
// original, como si hubieran ido ellos.
func TestLaComparacionVaYVuelveDeWord(t *testing.T) {
	t.Parallel()
	const px = `<img src="data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg==" alt="sello">`
	const (
		viejo = `<h1>Contrato</h1><p>El plazo es de treinta días.</p><p>El transporte lo paga el comprador.</p>` +
			`<ul><li>Material</li><li>Montaje</li></ul>` +
			`<table><tbody><tr><td>Concepto</td><td>Importe</td></tr><tr><td>Portes</td><td>120</td></tr></tbody></table>` +
			`<p>Final del contrato</p><hr><p>En Madrid</p>`
		nuevo = `<h1>Contrato</h1><p>El plazo es de cuarenta días.</p>` +
			`<ul><li>Material</li><li>Montaje</li><li>Garantía de dos años</li></ul>` +
			`<table><tbody><tr><td>Concepto</td><td>Importe</td></tr><tr><td>Seguro</td><td>80</td></tr></tbody></table>` +
			`<p>Final del contrato</p><p>En Madrid ` + px + `</p><p>Firmado por las dos partes</p>`
	)
	sale, n := CompararHTML(viejo, nuevo, OpcionesComparar{Autor: autorPrueba, Dueno: true})
	partes, vuelta := idaYVueltaDocx(t, "", sale)
	doc := partes["word/document.xml"]
	for _, trozo := range []string{
		`<w:rPr><w:del w:id="`, `<w:rPr><w:ins w:id="`, `<w:trPr><w:ins w:id="`, `<w:trPr><w:del w:id="`,
		`w:author="Ana" w:date="2023-11-14T22:13:20Z"/>`,
	} {
		if !strings.Contains(doc, trozo) {
			t.Errorf("falta %s en %s", trozo, doc)
		}
	}
	if m := Marcas(raizCruda(vuelta)); len(m) != n {
		t.Errorf("vuelven %d cambios de %d: %s", len(m), n, vuelta)
	}
	for aceptar, solo := range map[bool]string{true: nuevo, false: viejo} {
		_, quiero := idaYVueltaDocx(t, "", solo)
		quiero = resolverTodas(quiero, true) // lo escribe el mismo serializador
		if got := resolverTodas(vuelta, aceptar); got != quiero {
			t.Errorf("aceptar %v:\n%s\ny era\n%s", aceptar, got, quiero)
		}
	}
}

// TestUnIntroRevisadoNoEsUnParrafoEntero: en Word, partir un párrafo que ya estaba marca la marca
// del primero y no su texto, y ese texto no es nuevo.
func TestUnIntroRevisadoNoEsUnParrafoEntero(t *testing.T) {
	t.Parallel()
	const rev = ` w:id="1" w:author="Eva" w:date="2026-01-02T03:04:05Z"`
	p := func(marca, tramos string) string {
		return `<w:p><w:pPr><w:rPr>` + marca + `</w:rPr></w:pPr>` + tramos + `</w:p>`
	}
	tramo := `<w:r><w:t>uno</w:t></w:r>`
	for nombre, c := range map[string]struct{ xml, quiero string }{
		"el Intro": {p(`<w:ins`+rev+`/>`, tramo), "<p>uno</p>"},
		"el párrafo": {
			p(`<w:ins`+rev+`/>`, `<w:ins`+rev+`>`+tramo+`</w:ins>`),
			`<p data-track-nodo="ins" data-author="Eva" data-author-id="Eva" data-ts="1767323045000" data-track-color="3">uno</p>`,
		},
		"vacío": {p(`<w:del`+rev+`/>`, ``), `<p data-track-nodo="del" data-author="Eva" data-author-id="Eva" data-ts="1767323045000" data-track-color="3"></p>`},
	} {
		if got := sinCapa(importarDocx(t, c.xml, nil)); got != c.quiero {
			t.Errorf("%s: %s", nombre, got)
		}
	}
}

// TestUnParrafoMarcadoEnPDF: en un PDF no hay revisiones, y lo que sale va tachado.
func TestUnParrafoMarcadoEnPDF(t *testing.T) {
	t.Parallel()
	doc := parseHTMLDoc(`<p data-track-nodo="del" data-author="Ana">fuera</p><table><tbody><tr data-track-nodo="ins"><td>dentro</td></tr></tbody></table>`, false)
	if r := doc.blocks[0].para.runs[0]; !r.strike || r.track != nil {
		t.Errorf("el borrado: %+v", r)
	}
	if r := doc.blocks[1].table.rows[0][0].paras[0].runs[0]; !r.u || r.track != nil {
		t.Errorf("la fila nueva: %+v", r)
	}
}

// TestLaListaSinSuUltimoElementoSeVa: ni una lista vacía ni una tabla sin filas son nada. El mismo
// caso está en trackchanges.test.ts.
func TestLaListaSinSuUltimoElementoSeVa(t *testing.T) {
	t.Parallel()
	const h = `<ul><li data-track-nodo="del">uno</li> <li data-track-nodo="del">dos</li></ul><p>sigue</p>` +
		`<table><tbody><tr data-track-nodo="ins"><td>nueva</td></tr></tbody></table>`
	if got := resolverTodas(h, true); got != `<p>sigue</p><table><tbody><tr><td>nueva</td></tr></tbody></table>` {
		t.Errorf("aceptar: %s", got)
	}
	if got := resolverTodas(h, false); got != `<ul><li>uno</li> <li>dos</li></ul><p>sigue</p>` {
		t.Errorf("rechazar: %s", got)
	}
}
