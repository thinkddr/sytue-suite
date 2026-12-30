// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"slices"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/formula"
)

// Al ordenar, cada fórmula va con su fila y se ajusta a ella: `=C2-B2` que baja a la 5 llega
// como `=C5-B5` (`moverFilas` en operaciones.ts y en Calcus de Fyne). Con la hoja protegida,
// «ordenar» concedido y la fórmula bloqueada, ese texto no estaba en la hoja y
// celdasPermitidas lo toma por contenido nuevo. De izquierda a derecha es lo mismo con las
// columnas (`moverColumnas`).

// celdaMovil es lo que hay en una celda sin decir en qué fila (o en qué columna, si son ellas
// las que se ordenan): la otra coordenada y, si es una fórmula, cómo quedaría en un mismo sitio
// de referencia, que es igual para todas sus copias.
type celdaMovil struct {
	fija  int
	valor string
}

// ejeOrden es lo que cambia de sitio: las filas o las columnas.
type ejeOrden struct {
	columnas bool
	// tras es el puesto de después del último.
	tras int
}

var ejesOrden = []ejeOrden{{tras: maxFila + 1}, {columnas: true, tras: maxColumna + 1}}

// sitio es dónde está una celda: la coordenada que no cambia y la que se ordena.
func (e ejeOrden) sitio(ref string) (fija, movil int, ok bool) {
	c, f, ok := leerCelda(ref)
	if e.columnas {
		return f, c, ok
	}
	return c, f, ok
}

// mover es la celda, `n` puestos más allá.
func (e ejeOrden) mover(html string, n int, hoja string) string {
	if e.columnas {
		return formula.MoverCelda(html, n, 0, hoja)
	}
	return formula.MoverConSuFila(html, n, hoja)
}

// ordenada: ¿lo que llega a las celdas bloqueadas de `hoja` son filas suyas, o columnas, que han
// cambiado de sitio? Como en celdasPermitidas, el contenido puede moverse —cada celda, una vez y
// por su columna, o por su fila—, pero no aparecer.
func ordenada(hoja string, pc, nc map[string]string, bloqueada func(string) bool) bool {
	return slices.ContainsFunc(ejesOrden, func(e ejeOrden) bool { return e.ordenada(hoja, pc, nc, bloqueada) })
}

func (e ejeOrden) ordenada(hoja string, pc, nc map[string]string, bloqueada func(string) bool) bool {
	formulas := 0
	movil := func(ref, v string) (celdaMovil, bool) {
		fija, en, ok := e.sitio(ref)
		if celdaConFormula(v) {
			formulas++
			if formulas > maxReescriturasAjenas {
				return celdaMovil{}, false // rechazar de más nunca relaja la protección
			}
			// Un puesto más allá del final: así hasta la última se reescribe, y todas
			// salen escritas por el mismo serializador.
			v = e.mover(v, e.tras-en, hoja)
		}
		return celdaMovil{fija, v}, ok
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
		_, de, _ := e.sitio(eran[m])
		fija, a, ok := e.sitio(ref)
		return ok && fija == m.fija && formulas <= maxReescriturasAjenas && e.mover(pc[eran[m]], a-de, hoja) == nc[ref]
	})
}

// rotasMovidas: la fórmula que miraba más arriba de la primera fila (o a la izquierda de la
// primera columna) llega con un #REF! donde la miraba. Vale si en su columna (o su fila) falta la
// fórmula que era y aquí queda exactamente así (`igualEn`); cada una de las que faltan vale para
// una sola.
func rotasMovidas(rotas []string, salen map[celdaMovil]int, igualEn func(ref string, m celdaMovil) bool) bool {
	for _, ref := range rotas {
		hallada := false
		for m, n := range salen {
			if n > 0 && celdaConFormula(m.valor) && igualEn(ref, m) {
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
