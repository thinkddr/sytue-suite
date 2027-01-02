// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package analisis

import (
	"encoding/json"
	"os"
	"slices"
	"testing"
)

// TestRellenoRapido: los vectores comunes con la web (test/sheets-rapido.test.ts).
func TestRellenoRapido(t *testing.T) {
	crudo, err := os.ReadFile("testdata/rapido.json")
	if err != nil {
		t.Fatal(err)
	}
	var v struct {
		Casos []struct {
			Nombre string
			Filas  [][]string
			Sale   []string
		}
		Zonas []struct {
			Hoja   []string
			En, Es []int
		}
	}
	if err := json.Unmarshal(crudo, &v); err != nil || len(v.Casos) == 0 || len(v.Zonas) == 0 {
		t.Fatalf("vectores: %v", err)
	}
	for _, x := range v.Zonas {
		hay := func(c, f int) bool { return f < len(x.Hoja) && c < len(x.Hoja[f]) && x.Hoja[f][c] == 'X' }
		if z := ZonaDeDatos(hay, x.En[0], x.En[1]); !slices.Equal([]int{z.C1, z.R1, z.C2, z.R2}, x.Es) {
			t.Errorf("zona de %v en %q: %v, quiero %v", x.En, x.Hoja, z, x.Es)
		}
	}
	for _, c := range v.Casos {
		filas := make([]FilaRapida, len(c.Filas))
		for i, f := range c.Filas {
			filas[i] = FilaRapida{Origen: f[:len(f)-1], Ejemplo: f[len(f)-1]}
		}
		if got := RellenoRapido(filas); !slices.Equal(got, c.Sale) || (got == nil) != (c.Sale == nil) {
			t.Errorf("%s: %q, quiero %q", c.Nombre, got, c.Sale)
		}
	}
}
