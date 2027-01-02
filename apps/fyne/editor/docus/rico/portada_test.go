// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rico

import (
	"encoding/json"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/webref"
)

// TestPortadas: los mismos casos que la web (docus-portadas.json).
func TestPortadas(t *testing.T) {
	var casos []struct {
		Que, HTML, Queda string
		Valor            json.RawMessage
	}
	if err := json.Unmarshal([]byte(webref.Read(t, "apps/frontend/packages/office/test/vectores/docus-portadas.json")), &casos); err != nil {
		t.Fatal(err)
	}
	for _, c := range casos {
		valor := string(c.Valor)
		if valor == `""` {
			valor = ""
		}
		d := Parse(c.HTML)
		_, hecho := d.PonerPortada(valor)
		if got := d.HTML(); got != c.Queda || !hecho || d.TienePortada() != (valor != "") {
			t.Errorf("%s (hecho: %v)\nqueda      %s\nse esperaba %s", c.Que, hecho, got, c.Queda)
		}
		// La portada no añade nada que el editor no sepa editar.
		if sin := Parse(c.Queda).NoEntendido(); len(sin) > len(Parse(c.HTML).NoEntendido()) {
			t.Errorf("%s: no se podría editar: %v", c.Que, sin)
		}
	}
	d := Parse(`<p>Uno</p>`)
	for _, valor := range []string{`{"id":"otra"}`, `{`, ""} {
		if _, hecho := d.PonerPortada(valor); hecho || d.HTML() != `<p>Uno</p>` {
			t.Errorf("con %q queda %s", valor, d.HTML())
		}
	}
}
