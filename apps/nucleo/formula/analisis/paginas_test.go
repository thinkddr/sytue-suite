// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package analisis

import (
	"reflect"
	"testing"
)

func ejes(medidas ...float64) []Eje {
	out := make([]Eje, len(medidas))
	for i, m := range medidas {
		out[i] = Eje{N: i + 1, Medida: m}
	}
	return out
}

// TestPartirEnPaginas: lo que cabe junto va junto, los títulos solo delante de lo que viene
// después de ellos, y nada se queda sin salir aunque no quepa.
func TestPartirEnPaginas(t *testing.T) {
	numeros := func(paginas []PaginaEje) [][]int {
		out := make([][]int, 0, len(paginas))
		for _, p := range paginas {
			ns := make([]int, 0, len(p.Ejes))
			for _, e := range p.Ejes {
				ns = append(ns, e.N)
			}
			out = append(out, ns)
		}
		return out
	}
	for _, c := range []struct {
		nombre      string
		ejes, fijas []Eje
		saltos      []int
		quiero      [][]int
	}{
		{"cabe", ejes(40, 60), nil, nil, [][]int{{1, 2}}},
		{"se parte", ejes(40, 40, 40, 40, 40), nil, nil, [][]int{{1, 2}, {3, 4}, {5}}},
		{"con títulos", ejes(20, 40, 40, 40, 40), ejes(20), nil, [][]int{{1, 2, 3}, {1, 4, 5}}},
		{"títulos que se comen la página", ejes(90, 40, 40, 40), ejes(90), nil, [][]int{{1}, {2, 3}, {4}}},
		{"con saltos", ejes(10, 10, 10, 10, 90), ejes(10), []int{3, 5}, [][]int{{1, 2}, {1, 3, 4}, {1, 5}}},
		{"una que no cabe", ejes(250, 40), nil, nil, [][]int{{1}, {2}}},
	} {
		if got := numeros(Partir(c.ejes, c.fijas, 100, c.saltos)); !reflect.DeepEqual(got, c.quiero) {
			t.Errorf("%s: %v, quiero %v", c.nombre, got, c.quiero)
		}
	}
	if m := Partir(ejes(250), nil, 100, nil)[0].Ejes[0].Medida; m != 100 {
		t.Errorf("la que no cabe mide %v", m)
	}
}
