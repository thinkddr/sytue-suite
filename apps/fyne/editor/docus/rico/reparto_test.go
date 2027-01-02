// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rico

import "testing"

// TestElPasoDePaginaSeLee: con los nombres de ahora y los de antes, y sin que un valor que no se
// entiende deje el documento en solo lectura.
func TestElPasoDePaginaSeLee(t *testing.T) {
	for html, quiero := range map[string]Reparto{
		`<p>a</p>`: {},
		`<p style="break-after: avoid; break-inside: avoid; break-before: page; orphans: 1; widows: 1;">a</p>`: {Siguiente: true, Juntas: true, Antes: true, Sueltas: true},
		`<p style="page-break-after: avoid; page-break-before: always; orphans: 1">a</p>`:                      {Siguiente: true, Antes: true},
		`<h2>a</h2>`: {Siguiente: true, Juntas: true},
		`<h2 style="break-after: auto; break-inside: auto">a</h2>`: {},
		`<p style="break-after: left">a</p>`:                       {},
		`<p style="hyphens: manual">a</p>`:                         {Enteras: true},
		`<p style="hyphens: auto">a</p>`:                           {},
		`<ul><li style="break-before: page">a</li></ul>`:           {Antes: true},
	} {
		d := Parse(html)
		if hay := d.Bloques()[0].Reparto(); hay != quiero || !d.Editable() {
			t.Errorf("%s: %+v (se edita: %v)", html, hay, d.Editable())
		}
	}
	// No se hereda: la cita entera cambia de página, sus párrafos no.
	bs := Parse(`<blockquote style="break-after: avoid"><p>a</p><p>b</p></blockquote>`).Bloques()
	if bs[0].Reparto().Siguiente || bs[1].Reparto().Siguiente {
		t.Error("los párrafos de la cita lo han heredado")
	}
}
