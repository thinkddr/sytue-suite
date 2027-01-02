// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package efectos

import (
	"encoding/json"
	"os"
	"reflect"
	"testing"
)

// TestComoEnLaWeb mira los casos que escribe `packages/office/test/efectos.test.ts`.
func TestComoEnLaWeb(t *testing.T) {
	crudo, err := os.ReadFile("../../../frontend/packages/office/test/vectores/efectos.json")
	if err != nil {
		t.Fatal(err)
	}
	var v struct {
		Muestras []Muestra
		Ordenes  []struct {
			Orden string
			Da    [][2]string
		}
		Contornos []struct {
			V  string
			Da *Contorno
		}
		Sombras []struct {
			V  string
			Da *Sombra
		}
	}
	if err := json.Unmarshal(crudo, &v); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(v.Muestras, Muestras) || len(v.Ordenes) == 0 || len(v.Contornos) == 0 || len(v.Sombras) == 0 {
		t.Errorf("la galería: %v y %v", v.Muestras, Muestras)
	}
	for _, c := range v.Ordenes {
		if ds, ok := Declaraciones(c.Orden); ok != (c.Da != nil) || !reflect.DeepEqual(ds, c.Da) {
			t.Errorf("%q: %v, y la web %v", c.Orden, ds, c.Da)
		}
	}
	for _, c := range v.Contornos {
		if got, _ := LeerContorno(c.V); c.Da == nil && got.Px != 0 || c.Da != nil && got != *c.Da {
			t.Errorf("%q: %v, y la web %v", c.V, got, c.Da)
		}
	}
	for _, c := range v.Sombras {
		if got, ok := LeerSombra(c.V); c.Da == nil && ok && got.Color != "" || c.Da != nil && got != *c.Da {
			t.Errorf("%q: %v, y la web %v", c.V, got, c.Da)
		}
	}
}

func TestSeEscribeLoQueSeLee(t *testing.T) {
	for _, m := range Muestras {
		if c, ok := LeerContorno(m.Contorno); m.Contorno != "" && (!ok || c.CSS() != m.Contorno) {
			t.Errorf("%s: %q", m.ID, c.CSS())
		}
		if s, ok := LeerSombra(m.Sombra); m.Sombra != "" && (!ok || s.CSS() != m.Sombra) {
			t.Errorf("%s: %q", m.ID, s.CSS())
		}
	}
}
