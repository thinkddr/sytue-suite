// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package drive

import "strings"

// # Dos versiones de un texto, línea a línea (`lib/comparar.ts`)
//
// Los casos, los de la web en `testdata/mejoras.json`.

// LineaComparada es una línea de la comparación.
type LineaComparada struct {
	Tipo  string // igual | quitada | anadida
	Texto string
}

// topeComparacion son las celdas de la tabla que se admiten: unas 2.000 líneas por lado.
const topeComparacion = 4_000_000

// partirLineas da las líneas de un texto; ninguna, si está vacío.
func partirLineas(s string) []string {
	if s == "" {
		return nil
	}
	return strings.Split(strings.ReplaceAll(strings.ReplaceAll(s, "\r\n", "\n"), "\r", "\n"), "\n")
}

// CompararTextos dice qué se quitó, qué se añadió y qué sigue.
func CompararTextos(antes, despues string) []LineaComparada {
	a, b := partirLineas(antes), partirLineas(despues)
	ini := 0
	for ini < len(a) && ini < len(b) && a[ini] == b[ini] {
		ini++
	}
	finA, finB := len(a), len(b)
	for finA > ini && finB > ini && a[finA-1] == b[finB-1] {
		finA, finB = finA-1, finB-1
	}
	var out []LineaComparada
	add := func(tipo string, ls ...string) {
		for _, l := range ls {
			out = append(out, LineaComparada{tipo, l})
		}
	}
	add("igual", a[:ini]...)
	x, y := a[ini:finA], b[ini:finB]
	if len(x)*len(y) > topeComparacion {
		// Demasiado distinto para emparejar línea a línea: un bloque por otro.
		add("quitada", x...)
		add("anadida", y...)
	} else {
		// La subsecuencia común más larga, de atrás hacia delante.
		ancho := len(y) + 1
		largo := make([]uint32, (len(x)+1)*ancho)
		for i := len(x) - 1; i >= 0; i-- {
			for j := len(y) - 1; j >= 0; j-- {
				if x[i] == y[j] {
					largo[i*ancho+j] = largo[(i+1)*ancho+j+1] + 1
				} else {
					largo[i*ancho+j] = max(largo[(i+1)*ancho+j], largo[i*ancho+j+1])
				}
			}
		}
		for i, j := 0, 0; i < len(x) || j < len(y); {
			switch {
			case i < len(x) && j < len(y) && x[i] == y[j]:
				add("igual", x[i])
				i, j = i+1, j+1
			case j >= len(y) || i < len(x) && largo[(i+1)*ancho+j] >= largo[i*ancho+j+1]:
				add("quitada", x[i])
				i++
			default:
				add("anadida", y[j])
				j++
			}
		}
	}
	add("igual", a[finA:]...)
	return out
}
