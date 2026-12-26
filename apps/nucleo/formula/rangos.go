// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package formula

import "math"

// Los rangos que leen las fórmulas de un motor: qué fórmulas hay que recalcular cuando cambia
// una de sus celdas, y sus valores mientras no cambie ninguna. Apuntar cada celda de cada rango
// costaba, con 3.000 BUSCARV sobre la misma tabla de 3.000 filas, 27 millones de apuntes. Es
// `packages/formula/src/rangos.ts`.

// rangoLeido es uno de ellos. Un eje entero acaba en sinFin.
type rangoLeido struct {
	RefRange
	// lectoras son las fórmulas que lo leen.
	lectoras map[clave]struct{}
	// avisado: ninguna de ellas está calculada, ya se avisó de un cambio.
	avisado bool
	// lecturas son las veces que se han pedido sus valores desde que cambió algo.
	lecturas int
	valores  Matrix
}

const (
	sinFin = math.MaxInt
	// Con más de maxColumnasRango, el rango se busca por la hoja y no por cada columna.
	maxColumnasRango = 64
	// maxGuardadas es el tope de celdas con sus valores guardados entre todos los rangos.
	maxGuardadas = 1_000_000
	// celdasSueltas son las de un rango que sale mejor apuntar una a una.
	celdasSueltas = 64
)

// sitio es una columna de una hoja, o la hoja (col -1) para los rangos muy anchos.
type sitio struct {
	hoja string
	col  int
}

// celdasDe son las celdas de un rango, por filas.
func celdasDe(rr RefRange) []clave {
	var out []clave
	for f := rr.R1; f <= rr.R2; f++ {
		for c := rr.C1; c <= rr.C2; c++ {
			out = append(out, celdaK(rr.Sheet, c, f))
		}
	}
	return out
}

type rangos struct {
	todos     map[RefRange]*rangoLeido
	porSitio  map[sitio]map[*rangoLeido]struct{}
	guardadas int
}

func nuevosRangos() rangos {
	return rangos{todos: map[RefRange]*rangoLeido{}, porSitio: map[sitio]map[*rangoLeido]struct{}{}}
}

func sitiosDe(rr RefRange) []sitio {
	n, ok := dimensionRango(rr.C1, rr.C2, maxColumnasRango)
	if !ok {
		if rr.C2 < rr.C1 {
			return nil
		}
		return []sitio{{rr.Sheet, -1}}
	}
	out := make([]sitio, 0, n)
	for i := range n {
		out = append(out, sitio{rr.Sheet, rr.C1 + i})
	}
	return out
}

// de es el rango, que se da de alta si no estaba.
func (rs *rangos) de(rr RefRange) *rangoLeido {
	r := rs.todos[rr]
	if r == nil {
		r = &rangoLeido{RefRange: rr, lectoras: map[clave]struct{}{}}
		rs.todos[rr] = r
		for _, s := range sitiosDe(rr) {
			if rs.porSitio[s] == nil {
				rs.porSitio[s] = map[*rangoLeido]struct{}{}
			}
			rs.porSitio[s][r] = struct{}{}
		}
	}
	return r
}

// cada llama a f con cada rango que contiene la celda.
func (rs *rangos) cada(hoja string, col, fila int, f func(*rangoLeido)) {
	if len(rs.todos) == 0 {
		return
	}
	for _, s := range [...]sitio{{hoja, col}, {hoja, -1}} {
		for r := range rs.porSitio[s] {
			if fila >= r.R1 && fila <= r.R2 && col >= r.C1 && col <= r.C2 {
				f(r)
			}
		}
	}
}

// guardar guarda los valores de un rango que se está leyendo más de una vez.
func (rs *rangos) guardar(r *rangoLeido, m Matrix) {
	filas, cols := dims(m)
	if n := filas * cols; r.lecturas >= 2 && r.valores == nil && rs.guardadas+n <= maxGuardadas {
		rs.guardadas += n
		r.valores = m
	}
}

// olvidar es que ha cambiado algo del rango: se olvidan sus valores, y él si no lo lee
// ninguna fórmula.
func (rs *rangos) olvidar(r *rangoLeido) {
	filas, cols := dims(r.valores)
	rs.guardadas -= filas * cols
	r.valores, r.lecturas = nil, 0
	if len(r.lectoras) > 0 {
		return
	}
	delete(rs.todos, r.RefRange)
	for _, s := range sitiosDe(r.RefRange) {
		delete(rs.porSitio[s], r)
	}
}

// soltar es que la fórmula k ya no lee el rango.
func (rs *rangos) soltar(r *rangoLeido, k clave) {
	delete(r.lectoras, k)
	if len(r.lectoras) == 0 {
		rs.olvidar(r)
	}
}

func (rs *rangos) olvidarTodos() {
	for _, r := range rs.todos {
		rs.olvidar(r)
	}
}
