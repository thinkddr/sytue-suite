// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package docus

import (
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/fyne/editor/docus/rico"
	"git.sytue.eu/sytue/one/apps/nucleo/silabas"
)

// papelConGuiones divide las palabras, en español.
const papelConGuiones = `<div data-sytue-page="" data-width="794" data-height="1123" data-margins="96 96 96 96" data-lang="es" data-guiones="auto" contenteditable="false" aria-hidden="true"></div>`

// renglonesDe es lo que se ve en cada uno de un párrafo que solo tiene ese ancho.
func renglonesDe(b rico.Bloque, ancho float32) []string {
	fs := fichas(b, ancho)
	var out []string
	for i := 0; i < len(fs); {
		cur, sig, _, _ := tomar(&fs, i, 0, 0, ancho, &flotantes{}, 0)
		var s strings.Builder
		for _, f := range cur {
			for _, tr := range f.trozos {
				s.WriteString(tr.texto)
			}
		}
		out = append(out, strings.TrimSpace(s.String()))
		i = max(sig, i+1)
	}
	return out
}

// TestLasPalabrasSeDividen: por sus sílabas si el documento lo dice y el párrafo no se queda fuera, y por un
// guion escrito o uno opcional, siempre.
func TestLasPalabrasSeDividen(t *testing.T) {
	for nombre, c := range map[string]struct{ html, cabe, quiero string }{
		"sin dividir":           {`<p>la importancia</p>`, "la importan-", "la|importancia"},
		"dividiendo":            {papelConGuiones + `<p>la importancia</p>`, "la importan-", "la importan-|cia"},
		"el párrafo que no":     {papelConGuiones + `<p style="hyphens:manual">la importancia</p>`, "la importan-", "la|importancia"},
		"un guion escrito":      {`<p>un franco-alemán</p>`, "un franco-", "un franco-|alemán"},
		"uno que no parte":      {`<p>unas cosas franco` + "\u2011" + `alemán</p>`, "unas cosas franco-", "unas cosas|franco-alemán"},
		"uno opcional":          {`<p>un impor` + "\u00ad" + `tancia</p>`, "un impor-", "un impor\u00ad-|tancia"},
		"uno opcional que cabe": {`<p>un impor` + "\u00ad" + `tancia</p>`, "un importancia", "un impor\u00adtancia"},
	} {
		f := folioCon(t, c.html)
		if !f.editable() {
			t.Errorf("%s: el documento queda en solo lectura", nombre)
		}
		b := f.doc.Bloques()[0]
		est := b.Tramos[0].Estilo
		if hay := strings.Join(renglonesDe(b, medidor.ancho(c.cabe, est)+0.5), "|"); hay != c.quiero {
			t.Errorf("%s: %q y no %q", nombre, hay, c.quiero)
		}
		if con, sin := medidor.ancho("impor\u00adtancia", est), medidor.ancho("importancia", est); con-sin > 0.5 || sin-con > 0.5 {
			t.Fatalf("el guion opcional ocupa: %v y no %v", con, sin)
		}
	}
}

// TestLosGuionesSeGuardan: encenderlos fija también el idioma, y los dos especiales se escriben.
func TestLosGuionesSeGuardan(t *testing.T) {
	f := folioCon(t, `<p>uno</p>`)
	p := f.Pagina()
	p.Guiones, p.Idioma = true, "es"
	f.GuardarPagina(p)
	if html := f.doc.HTML(); !strings.Contains(html, `data-lang="es" data-guiones="auto"`) {
		t.Errorf("sale %s", html)
	}
	if !f.Pagina().Guiones {
		t.Error("no se acuerda")
	}
	f.cur, f.anc = punto{0, 1}, punto{0, 1}
	f.escribir(string(silabas.GuionOpcional))
	if html := f.doc.HTML(); !strings.Contains(html, "u\u00adno") {
		t.Errorf("sale %s", html)
	}
	p.Guiones = false
	f.GuardarPagina(p)
	if html := f.doc.HTML(); strings.Contains(html, "guiones") {
		t.Errorf("sale %s", html)
	}
}
