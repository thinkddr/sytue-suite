// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdfoficina

import (
	"slices"
	"strings"
)

// deCorrido reparte por hojas las piezas de un documento que no va en páginas: cada una en la hoja en
// la que empieza, y al final de la suya lo girado. La cabecera y el pie, que se repiten, van una vez;
// una marca de agua, también.
func deCorrido(d Documento, ps, giradas []*puesta) [][]*puesta {
	out := make([][]*puesta, len(d.Hojas))
	delPapel := func(i int, cual Papel) (hay bool) {
		for _, p := range d.Hojas[i].Piezas {
			if p.Papel == cual {
				out[i], hay = append(out[i], colocada(p, i)), true
			}
		}
		return hay
	}
	for i := 0; i < len(out) && !delPapel(i, Cabecera); i++ {
	}
	van := 0
	for _, p := range ps {
		desde := p.hoja
		// De una tabla que ocupa varias, la suya es la última.
		for i := van; p.Clase == Tabla && i < p.hoja; i++ {
			if slices.ContainsFunc(d.Hojas[i].Piezas, func(q Pieza) bool { return q.Clase == Tabla && q.Caja == p.Caja }) {
				desde = i
				break
			}
		}
		out[desde] = append(out[desde], p)
		van = p.hoja
	}
	dichas := map[string]bool{}
	for _, p := range giradas {
		t := p.Texto()
		if p.Cruzada() && t != "" && dichas[t] {
			continue
		}
		dichas[t] = true
		out[p.hoja] = append(out[p.hoja], p)
	}
	for i := len(out) - 1; i >= 0 && !delPapel(i, Pie); i-- {
	}
	return out
}

// partir separa unos tramos por donde llevan sep.
func partir(ts []Tramo, sep string) [][]Tramo {
	var out [][]Tramo
	var va []Tramo
	for _, t := range ts {
		for k, s := range strings.Split(t.Texto, sep) {
			if k > 0 {
				out, va = append(out, va), nil
			}
			t.Texto = s
			va = append(va, t)
		}
	}
	return append(out, va)
}
