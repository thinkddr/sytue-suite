// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package analisis

import (
	"encoding/json"
	"maps"
	"os"
	"reflect"
	"slices"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/formula"
)

// TestConsolidarComoLaWeb: los vectores comunes con test/sheets-consolidar.test.tsx.
func TestConsolidarComoLaWeb(t *testing.T) {
	crudo, err := os.ReadFile("testdata/consolidar.json")
	if err != nil {
		t.Fatal(err)
	}
	var v struct {
		Hojas  map[string]map[string]string
		Rangos []struct {
			Texto string
			Es    []any
		}
		Casos []struct {
			Nombre string
			Orden  OrdenConsolidar
			Sale   [][]string
		}
	}
	if err := json.Unmarshal(crudo, &v); err != nil || len(v.Casos) == 0 {
		t.Fatalf("vectores: %v", err)
	}
	hojas := slices.Sorted(maps.Keys(v.Hojas))
	for _, c := range v.Rangos {
		var got []any
		if r, ok := LeerRangoDeHoja(c.Texto, "Resumen", hojas); ok {
			got = []any{r.Hoja, float64(r.C1), float64(r.R1), float64(r.C2), float64(r.R2)}
		}
		if !reflect.DeepEqual(got, c.Es) {
			t.Errorf("%q: %v, quiero %v", c.Texto, got, c.Es)
		}
	}
	leer := func(hoja string, c, f int) formula.Value {
		return formula.ValorLiteral(v.Hojas[hoja][extremoA1(c+1, f+1)])
	}
	for _, c := range v.Casos {
		if !c.Orden.Valida() {
			t.Fatalf("%s: la orden no vale", c.Nombre)
		}
		var rangos []RangoDeHoja
		for _, x := range c.Orden.Ranges {
			r, ok := LeerRangoDeHoja(x, "Resumen", hojas)
			if !ok {
				t.Fatalf("%s: no se lee %q", c.Nombre, x)
			}
			rangos = append(rangos, r)
		}
		tabla, _ := Consolidar(c.Orden, rangos, "Resumen", leer)
		var got [][]string
		for _, f := range tabla {
			var fila []string
			for _, x := range f {
				fila = append(fila, x.Texto)
			}
			got = append(got, fila)
		}
		if !reflect.DeepEqual(got, c.Sale) {
			t.Errorf("%s: %q", c.Nombre, got)
		}
	}
}
