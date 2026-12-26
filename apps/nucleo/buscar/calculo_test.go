// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package buscar

import (
	"encoding/json"
	"os"
	"testing"
)

// Los casos son los mismos que lee `packages/shell/src/calculo.test.ts`: una cuenta tiene
// que dar lo mismo en el navegador y en la app, y una búsqueda normal, nada en ninguno.
func TestCalcular(t *testing.T) {
	b, err := os.ReadFile("testdata/calculos.json")
	if err != nil {
		t.Fatal(err)
	}
	var casos [][3]*string
	if err := json.Unmarshal(b, &casos); err != nil {
		t.Fatal(err)
	}
	if len(casos) < 80 {
		t.Fatalf("solo hay %d casos", len(casos))
	}
	for _, c := range casos {
		v, ok := Calcular(*c[0], *c[1])
		if c[2] == nil {
			if ok {
				t.Errorf("Calcular(%q) = %v: no es una cuenta", *c[0], v)
			}
			continue
		}
		if got := TextoDelCalculo(v, *c[1]); !ok || got != *c[2] {
			t.Errorf("Calcular(%q) = %q (%v), quiero %q", *c[0], got, ok, *c[2])
		}
	}
}
