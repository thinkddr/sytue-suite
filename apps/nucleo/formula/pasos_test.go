// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package formula

import (
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"
)

// TestPasosComoLaWeb: los vectores comunes con packages/formula/src/pasos.test.ts.
func TestPasosComoLaWeb(t *testing.T) {
	t.Parallel()
	crudo, err := os.ReadFile("testdata/pasos.json")
	if err != nil {
		t.Fatal(err)
	}
	var v struct {
		Celdas, Nombres map[string]string
		Casos           []struct {
			F     string
			Pasos [][]string
		}
	}
	if err := json.Unmarshal(crudo, &v); err != nil || len(v.Casos) == 0 {
		t.Fatalf("vectores: %v", err)
	}
	e := New(Options{Sheets: []string{"Hoja1"}})
	for ref, raw := range v.Celdas {
		if err := e.SetCell("Hoja1", ref, raw); err != nil {
			t.Fatal(err)
		}
	}
	for n, d := range v.Nombres {
		e.DefineName(n, d, "Hoja1")
	}
	for _, c := range v.Casos {
		var got [][]string
		for _, p := range e.Pasos("Hoja1", c.F, 5, 5) {
			got = append(got, []string{p.Antes, p.Parte, p.Despues, p.Valor})
		}
		if !slices.EqualFunc(got, c.Pasos, slices.Equal) {
			t.Errorf("%s: %q, quiero %q", c.F, got, c.Pasos)
		}
	}
	largos := e.Pasos("Hoja1", "="+strings.Repeat("A1+", 399)+"A1", 1, 1)
	if n := len(largos); n > maxPasos+1 || largos[n-1].Valor != "4000" || largos[n-1].Antes != "" {
		t.Errorf("una fórmula enorme: %d pasos, %+v", n, largos[n-1])
	}
}
