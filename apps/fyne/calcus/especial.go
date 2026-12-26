// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"cmp"
	"slices"

	"git.sytue.eu/sytue/one/apps/nucleo/formula"
)

// # Ir a especial (`sheets/especial.ts`)
//
// Las celdas vacías, con fórmula, con error o con un dato escrito a mano. La selección de
// la rejilla es un único rectángulo, así que no se eligen todas a la vez: se recorren una a
// una, como en «Buscar».

// ClasesEspecial son las de CLASES_ESPECIAL, en su orden.
var ClasesEspecial = []string{"blank", "formula", "error", "constant"}

// limiteEspecial son las que se recorren como mucho: a partir de ahí ya no se van mirando
// una a una.
const limiteEspecial = 1000

// celdasEspeciales son las celdas de esa clase dentro del rango, por filas. `esError` mira
// el resultado; `saltar`, las que no se ven, y las de fórmula oculta: que ahí hay una
// fórmula es justo lo que la protección esconde.
func celdasEspeciales(celdas map[Celda]string, rc formula.Rect, clase string, esError, saltar func(c, f int) bool) []Celda {
	out := []Celda{}
	if clase == "blank" {
		for f := rc.R1; f <= rc.R2; f++ {
			for c := rc.C1; c <= rc.C2; c++ {
				k := Celda{C: c, F: f}
				if textoPlano(celdas[k]) != "" || saltar(c, f) {
					continue
				}
				if out = append(out, k); len(out) >= limiteEspecial {
					return out
				}
			}
		}
		return out
	}
	for k, html := range celdas {
		if k.C < rc.C1 || k.C > rc.C2 || k.F < rc.R1 || k.F > rc.R2 || textoPlano(html) == "" || saltar(k.C, k.F) {
			continue
		}
		vale := false
		switch clase {
		case "formula":
			vale = esFormula(html)
		case "constant":
			vale = !esFormula(html)
		case "error":
			vale = esError(k.C, k.F)
		}
		if vale {
			out = append(out, k)
		}
	}
	slices.SortFunc(out, compararCeldas)
	return out[:min(len(out), limiteEspecial)]
}

// compararCeldas las ordena por filas.
func compararCeldas(a, b Celda) int { return cmp.Or(a.F-b.F, a.C-b.C) }

// vecinaEspecial es la siguiente (dir 1) o la anterior (-1) a la celda `desde`, dando la
// vuelta; -1 si no hay ninguna.
func vecinaEspecial(celdas []Celda, desde Celda, dir int) int {
	if len(celdas) == 0 {
		return -1
	}
	if dir > 0 {
		return max(0, slices.IndexFunc(celdas, func(x Celda) bool { return compararCeldas(x, desde) > 0 }))
	}
	for i := len(celdas) - 1; i >= 0; i-- {
		if compararCeldas(celdas[i], desde) < 0 {
			return i
		}
	}
	return len(celdas) - 1
}
