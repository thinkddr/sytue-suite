// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package docus

import (
	"strings"
	"testing"
)

// TestLosInterruptoresDePaginacion: cada uno escribe lo mismo que en la web y lo deshace.
func TestLosInterruptoresDePaginacion(t *testing.T) {
	for _, c := range []struct{ html, si, no string }{
		{`<p>Uno</p>`, "break-after: avoid|break-inside: avoid|break-before: page|", "|||orphans: 1; widows: 1"},
		{`<h2>Uno</h2>`, "||break-before: page|", "break-after: auto|break-inside: auto||orphans: 1; widows: 1"},
	} {
		for i := range 4 {
			for v, escrito := range map[bool]string{true: c.si, false: c.no} {
				f := folioCon(t, c.html)
				f.conCursor = true
				f.PanelAjustes(nil)
				m := f.ajustes.flujo[i].mando
				m.AlCambiar(!v)
				m.AlCambiar(v)
				quiero := strings.Split(escrito, "|")[i]
				if hay := f.doc.HTML(); strings.Contains(hay, "style=") != (quiero != "") || !strings.Contains(hay, quiero) {
					t.Errorf("%s, el %d a %v: %s", c.html, i, v, hay)
				}
				if m.Encendido != v {
					t.Errorf("%s, el %d no se queda como se deja", c.html, i)
				}
			}
		}
	}
}

// TestElPasoDePaginaReparte: lo que dice un párrafo cambia la página en la que cae.
func TestElPasoDePaginaReparte(t *testing.T) {
	en := func(html string, i int) int {
		f := folioCon(t, html)
		return f.hojaEn(f.cajas[i].y)
	}
	caben := 0
	for en(parrafos(caben+1), caben) == 0 {
		caben++
	}
	for _, c := range []struct {
		antes, estilo, detras string
		quiero                int
	}{
		{parrafos(1), "", "", 0},
		{parrafos(1), "break-before: page", "", 1},
		{"", "break-before: page", "", 0}, // ya la empieza
		{parrafos(caben - 1), "", "<p>Detrás</p>", 0},
		{parrafos(caben - 1), "break-after: avoid", "<p>Detrás</p>", 1},
	} {
		html := c.antes + `<p style="` + c.estilo + `">El párrafo</p>` + c.detras
		if hay := en(html, strings.Count(c.antes, "<p>")); hay != c.quiero {
			t.Errorf("con %q detrás de %d cae en la hoja %d", c.estilo, strings.Count(c.antes, "<p>"), hay+1)
		}
	}
}
