// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package docus

import (
	"encoding/json"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/webref"
)

// TestDondeCaeUnCuadro son los vectores de la web (docs-cuadros.test.ts), sin los de las flechas.
func TestDondeCaeUnCuadro(t *testing.T) {
	var v struct {
		Sitios []struct {
			Que, Flecha, Queda string
			Vecinos            [][5]any
			Paginas            [][3]float32
			Ancho, Alto, X, Y  float32
		}
	}
	if err := json.Unmarshal([]byte(webref.Read(t, "apps/frontend/packages/office/test/vectores/docus-cuadro-texto.json")), &v); err != nil {
		t.Fatal(err)
	}
	vistos := 0
	for _, c := range v.Sitios {
		if c.Flecha != "" {
			continue
		}
		vistos++
		s := sueltaCuadro{ancho: c.Ancho, alto: c.Alto, x: c.X, y: c.Y}
		for _, x := range c.Vecinos {
			n := func(i int) float32 { return float32(x[i].(float64)) }
			s.vecinos = append(s.vecinos, vecinoCuadro{i: int(n(0)), arriba: n(1), abajo: n(2), aire: n(3), conTexto: x[4].(bool), x: 96, ancho: 602})
		}
		for _, p := range c.Paginas {
			s.paginas = append(s.paginas, hojaTexto{y: p[0], arriba: p[1], abajo: p[2]})
		}
		queda := ""
		if sitio, ok := s.elegir(); ok {
			queda = sitio.String()
		}
		if queda != c.Queda {
			t.Errorf("%s: queda %q y se esperaba %q", c.Que, queda, c.Queda)
		}
	}
	if vistos < 15 {
		t.Errorf("solo hay %d vectores", vistos)
	}
}
