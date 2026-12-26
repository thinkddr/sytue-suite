// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"encoding/json"
	"math"
	"slices"

	"git.sytue.eu/sytue/one/apps/nucleo/formula"
)

// # Ordenar por varias columnas (`sheets/ordenar.ts`)
//
// Qué filas quedan en qué orden. Puro: el libro mueve las celdas en una sola operación
// (`MoverFilas`). El comparador es el de siempre (compararOrden), y la ordenación es
// estable: lo que empata en todas las claves se queda como estaba.

// maxClaves son las claves como mucho: más no las entiende nadie, y son las de un panel.
const maxClaves = 8

// claveOrden es una columna de la hoja (0 = A) por la que se ordena.
type claveOrden struct {
	Col  int  `json:"col"`
	Desc bool `json:"desc,omitempty"`
}

// ordenFilas es `OrdenFilas`. Con Cabecera, la primera fila no se mueve.
type ordenFilas struct {
	Cabecera bool         `json:"header"`
	Claves   []claveOrden `json:"keys"`
}

// saneaOrden es la orden saneada contra el rango: claves de dentro y sin repetir; false si
// no queda ninguna.
func saneaOrden(texto string, rc formula.Rect) (ordenFilas, bool) {
	var c struct {
		Cabecera any                       `json:"header"`
		Claves   []struct{ Col, Desc any } `json:"keys"`
	}
	if json.Unmarshal([]byte(texto), &c) != nil {
		return ordenFilas{}, false
	}
	o := ordenFilas{Cabecera: c.Cabecera == true}
	for _, k := range c.Claves {
		n, ok := k.Col.(float64)
		if !ok || n != math.Trunc(n) || n < float64(rc.C1) || n > float64(rc.C2) || len(o.Claves) >= maxClaves {
			continue
		}
		col := int(n)
		if !slices.ContainsFunc(o.Claves, func(x claveOrden) bool { return x.Col == col }) {
			o.Claves = append(o.Claves, claveOrden{Col: col, Desc: k.Desc == true})
		}
	}
	return o, len(o.Claves) > 0
}

// filasOrdenadas son las filas dadas, en el orden que piden las claves.
func filasOrdenadas(filas []int, claves []claveOrden, valor func(c, f int) formula.Value) []int {
	type conValores struct {
		f int
		v []formula.Value
	}
	xs := mapear(filas, func(f int) conValores {
		return conValores{f, mapear(claves, func(k claveOrden) formula.Value { return valor(k.Col, f) })}
	})
	slices.SortStableFunc(xs, func(a, b conValores) int {
		for i, k := range claves {
			dir := 1
			if k.Desc {
				dir = -1
			}
			if d := compararOrden(a.v[i], b.v[i], dir); d != 0 {
				return d
			}
		}
		return 0
	})
	return mapear(xs, func(x conValores) int { return x.f })
}

func mapear[A, B any](xs []A, f func(A) B) []B {
	out := make([]B, len(xs))
	for i, x := range xs {
		out[i] = f(x)
	}
	return out
}

// pareceCabecera dice si la primera fila del rango son encabezados: sí cuando es todo texto
// y, en alguna columna, lo de debajo no lo es. Una tabla que es toda texto no se puede
// saber: la persona lo marca.
func pareceCabecera(rc formula.Rect, valor func(c, f int) formula.Value) bool {
	if rc.R2 <= rc.R1 {
		return false
	}
	distinta := false
	for c := rc.C1; c <= rc.C2; c++ {
		if s, ok := valor(c, rc.R1).(string); !ok || s == "" {
			return false
		}
		if _, texto := valor(c, rc.R1+1).(string); !texto {
			distinta = true
		}
	}
	return distinta
}
