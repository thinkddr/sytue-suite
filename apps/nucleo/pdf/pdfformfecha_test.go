// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"encoding/json"
	"os"
	"testing"
	"time"
)

// Los mismos casos los pasa la web (fechaDeCampo.test.ts): el calendario lee y escribe igual en
// los dos sitios.
func TestElDiaDeUnCampoDeFecha(t *testing.T) {
	datos, err := os.ReadFile("testdata/fechas.json")
	if err != nil {
		t.Fatal(err)
	}
	var casos []struct{ Patron, Escrito, Fecha, Dia, Queda string }
	if err := json.Unmarshal(datos, &casos); err != nil || len(casos) < 40 {
		t.Fatalf("%d casos: %v", len(casos), err)
	}
	for _, c := range casos {
		f := &FormatoCampo{Clase: "fecha", Patron: c.Patron}
		leida := ""
		if d, ok := f.Dia(c.Escrito); ok {
			leida = d.Format("2006-01-02T15:04:05")
		}
		dia, err := time.Parse(time.DateOnly, c.Dia)
		if err != nil {
			t.Fatal(err)
		}
		if queda := f.ConDia(c.Escrito, dia); leida != c.Fecha || queda != c.Queda {
			t.Errorf("%q con %q: %q y %q, no %q y %q", c.Patron, c.Escrito, leida, queda, c.Fecha, c.Queda)
		}
		if !f.EligeDia() {
			t.Errorf("%q no se elige en un calendario", c.Patron)
		}
	}
	for _, f := range []*FormatoCampo{nil, {Clase: "hora", Patron: "HH:MM"}, {Clase: "fecha", Patron: "HH:MM"}, {Clase: "fecha"}, {Clase: "numero", Patron: "d"}} {
		if f.EligeDia() {
			t.Errorf("%+v no es un día", f)
		}
	}
}
