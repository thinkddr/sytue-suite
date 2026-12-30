// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package analisis

import (
	"encoding/json"
	"os"
	"reflect"
	"testing"
)

// TestLaDivisionComoLaWeb recorre los vectores que comparte con sheets/division.ts.
func TestLaDivisionComoLaWeb(t *testing.T) {
	datos, err := os.ReadFile("testdata/division.json")
	if err != nil {
		t.Fatal(err)
	}
	var v struct {
		Donde []struct {
			Nota        string
			Sel         struct{ C, R int }
			Cols, Filas EjeVisto
			Sale        *Division
		}
		Sanear []struct {
			Pone any
			Sale *Division
		}
	}
	if err := json.Unmarshal(datos, &v); err != nil {
		t.Fatal(err)
	}
	if len(v.Donde) == 0 || len(v.Sanear) == 0 {
		t.Fatal("sin vectores")
	}
	for _, c := range v.Donde {
		if got := DivisionEn(c.Sel.C, c.Sel.R, c.Cols, c.Filas); !reflect.DeepEqual(got, c.Sale) {
			t.Errorf("%s: %+v, quiero %+v", c.Nota, got, c.Sale)
		}
	}
	for _, c := range v.Sanear {
		if got := SanearDivision(c.Pone); !reflect.DeepEqual(got, c.Sale) {
			t.Errorf("%v: %+v, quiero %+v", c.Pone, got, c.Sale)
		}
	}
}
