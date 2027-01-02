// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package numeracion

import (
	"encoding/json"
	"os"
	"slices"
	"testing"
)

// TestLineas: los mismos casos que la web (docs-lineas.test.ts).
func TestLineas(t *testing.T) {
	crudo, err := os.ReadFile("../../../frontend/packages/office/test/vectores/docus-lineas.json")
	if err != nil {
		t.Fatal(err)
	}
	var v struct {
		Atributos [][2]*string
		Casos     []struct {
			Nombre    string
			Secciones []string
			Renglones [][2]int
			Numeros   []int
		}
	}
	if err := json.Unmarshal(crudo, &v); err != nil || len(v.Casos) == 0 {
		t.Fatal(err)
	}
	for _, a := range v.Atributos {
		quiere := ""
		if a[1] != nil {
			quiere = *a[1]
		}
		if sale := LeerLineas(*a[0]).Valor(); sale != quiere {
			t.Errorf("«%s»: sale «%s» y no «%s»", *a[0], sale, quiere)
		}
	}
	for _, c := range v.Casos {
		var secciones []Lineas
		for _, s := range c.Secciones {
			secciones = append(secciones, LeerLineas(s))
		}
		var renglones []SitioDeLinea
		for _, r := range c.Renglones {
			renglones = append(renglones, SitioDeLinea{r[0], r[1]})
		}
		if sale := NumerarLineas(secciones, renglones); !slices.Equal(sale, c.Numeros) {
			t.Errorf("%s: sale %v y no %v", c.Nombre, sale, c.Numeros)
		}
	}
}
