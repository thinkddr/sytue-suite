// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import "git.sytue.eu/sytue/one/apps/nucleo/formula"

// Al ordenar, cada fórmula va con su fila y se ajusta a ella: `=C2-B2` que baja a la 5 llega
// como `=C5-B5` (`moverFilas` en operaciones.ts y en Calcus de Fyne). Con la hoja protegida,
// «ordenar» concedido y la fórmula bloqueada, ese texto no estaba en la hoja y
// celdasPermitidas lo toma por contenido nuevo.

// celdaMovil es lo que hay en una celda sin decir en qué fila: la columna y, si es una
// fórmula, cómo quedaría en una misma fila de referencia, que es igual para todas sus copias.
type celdaMovil struct {
	columna int
	valor   string
}

// filasOrdenadas: ¿lo que llega a las celdas bloqueadas de `hoja` son filas suyas que han
// cambiado de sitio? Como en celdasPermitidas, el contenido puede moverse —cada celda, una
// vez y por su columna—, pero no aparecer.
func filasOrdenadas(hoja string, pc, nc map[string]string, bloqueada func(string) bool) bool {
	formulas := 0
	movil := func(ref, v string) (celdaMovil, bool) {
		c, f, ok := leerCelda(ref)
		if celdaConFormula(v) {
			formulas++
			if formulas > maxReescriturasAjenas {
				return celdaMovil{}, false // rechazar de más nunca relaja la protección
			}
			// Una fila más abajo del final: así hasta la última se reescribe, y todas
			// salen escritas por el mismo serializador.
			v = formula.MoverConSuFila(v, maxFila+1-f, hoja)
		}
		return celdaMovil{c, v}, ok
	}
	salen := map[celdaMovil]int{}
	for ref, v := range pc {
		if v == "" || nc[ref] == v {
			continue
		}
		m, ok := movil(ref, v)
		if !ok {
			return false
		}
		salen[m]++
	}
	rotas := map[int]int{} // por columna: las que se han quedado en #REF!
	for ref, v := range nc {
		if v == "" || pc[ref] == v || !bloqueada(ref) {
			continue
		}
		m, ok := movil(ref, v)
		switch {
		case !ok:
			return false
		case salen[m] > 0:
			salen[m]--
		case formula.TextoCelda(v) == "#REF!":
			rotas[m.columna]++
		default:
			return false
		}
	}
	// La que miraba más arriba de la primera fila llega como #REF!: vale si en su columna
	// falta la fórmula que era.
	for m, n := range salen {
		if n > 0 && celdaConFormula(m.valor) {
			rotas[m.columna] -= n
		}
	}
	for _, n := range rotas {
		if n > 0 {
			return false
		}
	}
	return true
}
