// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/formula"
)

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
	eran := map[celdaMovil]string{} // por cada una, una celda en la que estaba
	for ref, v := range pc {
		if v == "" || nc[ref] == v {
			continue
		}
		m, ok := movil(ref, v)
		if !ok {
			return false
		}
		salen[m]++
		eran[m] = ref
	}
	var rotas []string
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
		case strings.Contains(formula.TextoCelda(v), formula.RefRota):
			rotas = append(rotas, ref)
		default:
			return false
		}
	}
	return rotasMovidas(rotas, salen, func(ref string, m celdaMovil) bool {
		formulas++
		_, f0, _ := leerCelda(eran[m])
		_, f, _ := leerCelda(ref)
		return formulas <= maxReescriturasAjenas && formula.MoverConSuFila(pc[eran[m]], f-f0, hoja) == nc[ref]
	})
}

// rotasMovidas: la fórmula que miraba más arriba de la primera fila llega con un #REF! donde
// la miraba. Vale si en su columna falta la fórmula que era y en esta fila queda exactamente
// así (`igualEn`); cada una de las que faltan vale para una sola.
func rotasMovidas(rotas []string, salen map[celdaMovil]int, igualEn func(ref string, m celdaMovil) bool) bool {
	for _, ref := range rotas {
		hallada := false
		for m, n := range salen {
			if n > 0 && celdaConFormula(m.valor) && mismaColumna(ref, m.columna) && igualEn(ref, m) {
				hallada = true
				salen[m]--
				break
			}
		}
		if !hallada {
			return false
		}
	}
	return true
}

func mismaColumna(ref string, columna int) bool {
	c, _, ok := leerCelda(ref)
	return ok && c == columna
}
