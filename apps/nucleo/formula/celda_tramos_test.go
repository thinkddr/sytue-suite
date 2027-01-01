// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package formula

import (
	"encoding/json"
	"os"
	"testing"
)

// TestTramosComoLaWeb recorre los casos que comparte con `sheets/tramos.ts`.
func TestTramosComoLaWeb(t *testing.T) {
	t.Parallel()
	datos, err := os.ReadFile("../../frontend/packages/office/test/vectores/calcus-tramos.json")
	if err != nil {
		t.Fatal(err)
	}
	var v struct {
		Leer []struct {
			HTML string  `json:"html"`
			Sale *string `json:"sale"` // nulo: no se entiende
		} `json:"leer"`
		Escribir []struct{ Antes, Texto, Sale string } `json:"escribir"`
		Letra    []struct {
			HTML         string `json:"html"`
			Desde, Hasta int
			Color        string
			Negrita      bool
			Sale         string
		} `json:"letra"`
	}
	if err := json.Unmarshal(datos, &v); err != nil {
		t.Fatal(err)
	}
	if len(v.Leer) < 16 || len(v.Escribir) < 8 || len(v.Letra) < 4 {
		t.Fatal("faltan casos")
	}
	for _, c := range v.Leer {
		ts, ok := LeerTramos(c.HTML)
		if ok != (c.Sale != nil) {
			t.Errorf("%s: se entiende = %v", c.HTML, ok)
		}
		if h := HTMLDeTramos(LeerCelda(c.HTML).Alinear, ts); ok && h != *c.Sale {
			t.Errorf("%s: %q, no %q", c.HTML, h, *c.Sale)
		}
		junto := ""
		for _, x := range ts {
			junto += x.Texto
		}
		if ok && junto != TextoCelda(c.HTML) {
			t.Errorf("%s: los tramos dan %q y la celda %q", c.HTML, junto, TextoCelda(c.HTML))
		}
	}
	for _, c := range v.Escribir {
		if h := ConTexto(c.Antes, c.Texto); h != c.Sale {
			t.Errorf("%s con %q: %q, no %q", c.Antes, c.Texto, h, c.Sale)
		}
	}
	for _, c := range v.Letra {
		h := LetraEn(c.HTML, c.Desde, c.Hasta, func(l *LetraTramo) {
			l.Negrita = l.Negrita || c.Negrita
			if c.Color != "" {
				l.Tinta = c.Color
			}
		})
		if h != c.Sale {
			t.Errorf("%s [%d,%d): %q, no %q", c.HTML, c.Desde, c.Hasta, h, c.Sale)
		}
	}
}
