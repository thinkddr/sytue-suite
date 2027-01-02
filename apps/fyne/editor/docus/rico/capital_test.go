// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rico

import (
	"encoding/json"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/office/model"
	"git.sytue.eu/sytue/one/apps/nucleo/webref"
)

// TestLetraCapital: los mismos casos que la web (docus-capital.json).
func TestLetraCapital(t *testing.T) {
	var v struct {
		Medidas []struct {
			Cuerpo, Renglon, Letra, Caja float64
			Renglones                    int
		}
		Ordenes []struct {
			Que, HTML, Valor, Queda string
			En                      int
		}
		Teclas []struct {
			Que, HTML, Queda string
			En               int
		}
	}
	if err := json.Unmarshal([]byte(webref.Read(t, "apps/frontend/packages/office/test/vectores/docus-capital.json")), &v); err != nil {
		t.Fatal(err)
	}
	for _, m := range v.Medidas {
		if letra, caja := (model.Capital{Modo: model.CapitalEnTexto, Renglones: m.Renglones}).Medidas(m.Cuerpo, m.Renglon); letra != m.Letra || caja != m.Caja {
			t.Errorf("%+v: %g y %g", m, letra, caja)
		}
	}
	for _, c := range v.Ordenes {
		d := Parse(c.HTML)
		if sin := d.NoEntendido(); len(sin) > 0 {
			t.Errorf("%s: no se podría editar: %v", c.Que, sin)
		}
		bs := d.Bloques()
		_, _, hecho := d.PonerCapital(&bs[c.En], c.Valor)
		if got := d.HTML(); got != c.Queda || hecho != (c.HTML != c.Queda) {
			t.Errorf("%s (hecho: %v)\nqueda      %s\nse esperaba %s", c.Que, hecho, got, c.Queda)
		}
	}
	for _, c := range v.Teclas {
		d := Parse(c.HTML)
		d.Fundir(d.Bloques(), c.En)
		if d.HTML() != c.Queda {
			t.Errorf("%s\nqueda      %s\nse esperaba %s", c.Que, d.HTML(), c.Queda)
		}
	}
}
