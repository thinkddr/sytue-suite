// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package iconos

import (
	"image/color"
	"testing"
)

// TestElRellenoNoLlevaTrazo: el play de 16 px en la web ocupa de x=7 a x=19 de su
// rejilla de 24, o sea de 4,67 a 12,67 px. Con el trazo de Icon.tsx encima se sale un
// píxel por cada lado, que es justo lo que este glifo no tiene que hacer.
func TestElRellenoNoLlevaTrazo(t *testing.T) {
	negro := color.NRGBA{A: 255}
	img := rasteriza(RellenoDeRuta("M7 5v14l12-7z", 16, negro).svg(pintura{tinta: negro, lado: 16}), 16, 16)
	tinta := func(x, y int) bool { return img.NRGBAAt(x, y).A > 128 }
	if tinta(3, 8) {
		t.Error("hay tinta en x=3, a la izquierda del borde del triángulo (x=4,67): el glifo lleva trazo")
	}
	if !tinta(6, 8) {
		t.Error("no hay tinta en x=6, dentro del triángulo: el glifo no se ha rellenado")
	}
}

// Una forma viene en partes de uno: rellena, con sus agujeros, y si es una línea, solo su trazo.
func TestUnaFormaSeRellenaPorLaReglaParImpar(t *testing.T) {
	rojo := color.NRGBA{R: 255, A: 255}
	const marco = "M0 0L1 0L1 1L0 1ZM0.25 0.25L0.75 0.25L0.75 0.75L0.25 0.75Z"
	hay := func(d string, soloLinea bool, x, y int) bool {
		p := rasteriza(DeFigura(d, soloLinea, 112, rojo).svg(pintura{tinta: rojo, lado: 112}), 112, 112).NRGBAAt(x, y)
		if p.A > 0 && (p.R < 250 || p.G > 5) {
			t.Errorf("sale de otro color: %v", p)
		}
		return p.A > 128
	}
	for _, c := range []struct {
		que        string
		d          string
		soloLinea  bool
		x, y       int
		quiereAlgo bool
	}{
		{"el margen", marco, false, 3, 56, false},
		{"el marco", marco, false, 15, 56, true},
		{"el agujero", marco, false, 56, 56, false},
		{"la línea", "M0 0.5L1 0.5", true, 56, 56, true},
		{"al lado de la línea", "M0 0.5L1 0.5", true, 56, 64, false},
		{"dentro de lo que solo es línea", marco, true, 18, 56, false},
	} {
		if hay(c.d, c.soloLinea, c.x, c.y) != c.quiereAlgo {
			t.Errorf("%s: %v", c.que, !c.quiereAlgo)
		}
	}
}
