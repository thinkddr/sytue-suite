// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package analisis

import (
	"encoding/json"
	"os"
	"reflect"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/formula"
)

// TestLaPrevisionComoLaWeb: los vectores comunes con test/sheets-prevision.test.tsx.
func TestLaPrevisionComoLaWeb(t *testing.T) {
	crudo, err := os.ReadFile("testdata/prevision.json")
	if err != nil {
		t.Fatal(err)
	}
	var v struct {
		Rotulos RotulosPrevision
		Casos   []struct {
			Nombre        string
			Filas         [][2]string
			Orden         OrdenPrevision
			Mal           string
			Estacion, Hay int
			Sale, Medidas [][]string
		}
		Zonas []struct {
			Hoja [][]string
			Es   []int
		}
		Ordenes []struct{ Orden, Queda OrdenPrevision }
	}
	if err := json.Unmarshal(crudo, &v); err != nil || len(v.Casos) == 0 {
		t.Fatalf("vectores: %v", err)
	}
	for _, c := range v.Casos {
		var cols [2][]formula.Value
		for _, f := range c.Filas {
			for i := range cols {
				cols[i] = append(cols[i], formula.ValorLiteral(f[i]))
			}
		}
		o := c.Orden.Sanear()
		s, mal := LeerSerie(cols[0], cols[1], o.Agg)
		if mal != c.Mal {
			t.Errorf("%s: falla %q; debe ser %q", c.Nombre, mal, c.Mal)
		}
		if mal != "" {
			continue
		}
		x := TablaPrevision(o, s, v.Rotulos)
		if len(c.Medidas) == 0 {
			c.Medidas = nil
		}
		if s.MaxEstacion() != c.Estacion || x.Hay != c.Hay || !reflect.DeepEqual(x.Filas, c.Sale) || !reflect.DeepEqual(x.Medidas, c.Medidas) {
			t.Errorf("%s: %d, %d, %q, %q", c.Nombre, s.MaxEstacion(), x.Hay, x.Filas, x.Medidas)
		}
	}
	for i, z := range v.Zonas {
		var got []int
		r := formula.Rect{C2: len(z.Hoja[0]) - 1, R2: len(z.Hoja) - 1}
		if a, b, ok := ColumnasDePrevision(r, func(c, f int) formula.Value { return formula.ValorLiteral(z.Hoja[f][c]) }); ok {
			got = []int{a, b}
		}
		if !reflect.DeepEqual(got, z.Es) {
			t.Errorf("zona %d: %v; debe ser %v", i, got, z.Es)
		}
	}
	for i, c := range v.Ordenes {
		if got := c.Orden.Sanear(); !reflect.DeepEqual(got, c.Queda) {
			t.Errorf("orden %d: %+v; debe ser %+v", i, got, c.Queda)
		}
	}
}
