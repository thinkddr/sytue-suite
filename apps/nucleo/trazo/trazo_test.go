// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package trazo

import (
	"image/color"
	"testing"
)

func TestLaCurvaDeLaPresion(t *testing.T) {
	if Ancho(0) != 0 || Ancho(-1) != 0 || Ancho(0.001) != masFino || Ancho(1) != 1 || Ancho(aprietaDelTodo) != 1 {
		t.Error("los extremos no son los que son")
	}
	antes := 0.0
	for p := float32(0.02); p < aprietaDelTodo; p += 0.02 {
		a := Ancho(p)
		if a <= antes && a > masFino {
			t.Fatalf("apretando más (%v) pinta menos: %v tras %v", p, a, antes)
		}
		antes = a
	}
}

func TestApretadoTieneElGrosorDeCadaPunto(t *testing.T) {
	p := Nueva(100, 60)
	p.Empezar()
	p.Apretado([]Punto{{10, 30}, {90, 30}}, []float32{2, 20})
	p.Rellenar(color.NRGBA{A: 255})
	alto := func(x int) (n int) {
		for y := range 60 {
			if p.Img.RGBAAt(x, y).A > 127 {
				n++
			}
		}
		return n
	}
	for x, quiero := range map[int]int{12: 5, 50: 22, 88: 40} {
		if v := alto(x); v < quiero-2 || v > quiero+2 {
			t.Errorf("en %d mide %d y quiero %d", x, v, quiero)
		}
	}
	p.Empezar()
	p.Apretado(nil, nil) // nada que pintar
}
