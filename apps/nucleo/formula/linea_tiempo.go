// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package formula

import (
	"cmp"
	"math"
	"slices"
	"strconv"
)

// La LÍNEA DE TIEMPO de una serie: juntar los valores de un mismo instante y ver cada cuánto va.
// La usan FORECAST.ETS y su familia (fn_ets.go) y la hoja de previsión de Calcus, que la sigue.
// Espejo de packages/formula/src/linea-tiempo.ts.

// Instante es el valor de un momento.
type Instante struct{ X, V float64 }

func mediana(v []float64) float64 {
	s := slices.Sorted(slices.Values(v))
	m := len(s) >> 1
	if len(s)%2 == 1 {
		return s[m]
	}
	return (s[m-1] + s[m]) / 2
}

// agregarInstantes junta los valores de un mismo instante: 0 y 1 media, 2 y 3 cuenta, 4 máximo,
// 5 mediana, 6 mínimo, 7 suma.
func agregarInstantes(v []float64, modo int) float64 {
	switch modo {
	case 2, 3:
		return float64(len(v))
	case 4:
		return slices.Max(v)
	case 5:
		return mediana(v)
	case 6:
		return slices.Min(v)
	}
	s := 0.0
	for _, x := range v {
		s += x
	}
	if modo == 7 {
		return s
	}
	return s / float64(len(v))
}

// JuntarInstantes ordena los valores por su instante y junta los del mismo.
func JuntarInstantes(pares []Instante, agregacion int) (xs, ys []float64) {
	orden := slices.Clone(pares)
	slices.SortStableFunc(orden, func(a, b Instante) int { return cmp.Compare(a.X, b.X) })
	for i := 0; i < len(orden); {
		j := i
		var grupo []float64
		for j < len(orden) && orden[j].X == orden[i].X {
			grupo = append(grupo, orden[j].V)
			j++
		}
		xs = append(xs, orden[i].X)
		ys = append(ys, agregarInstantes(grupo, agregacion))
		i = j
	}
	return xs, ys
}

// LineaTiempo dice cada cuánto va una serie.
type LineaTiempo struct {
	paso    float64 // en meses si mensual
	origen  float64 // el primer instante (o su índice de mes si mensual)
	mensual bool    // avanza por meses (el día del mes es el mismo) y no por días
	dia     float64 // día del mes de todos los puntos (0 si todos son fin de mes)
	// Posiciones es qué paso ocupa cada instante; el primero, el 0.
	Posiciones []int
}

type mesDeSerie struct {
	mes, dia float64
	fin      bool
}

func mesDeInstante(serial float64) mesDeSerie {
	f := ymdFromSerial(serial)
	sig := ymdFromSerial(serial + 1)
	return mesDeSerie{mes: f.y*12 + f.m - 1, dia: f.d, fin: sig.d == 1}
}

// pasoConstante es la menor diferencia entre vecinos, si las demás son múltiplos enteros suyos.
func pasoConstante(v []float64) (paso float64, ok bool) {
	paso = math.Inf(1)
	for i := 1; i < len(v); i++ {
		paso = math.Min(paso, v[i]-v[i-1])
	}
	for i := 1; i < len(v); i++ {
		q := (v[i] - v[i-1]) / paso
		if math.Abs(q-math.Round(q)) > 1e-6*math.Max(1, q) {
			return paso, false
		}
	}
	return paso, true
}

func posicionesDe(v []float64, paso float64) []int {
	out := make([]int, len(v))
	for i, x := range v {
		out[i] = int(math.Round((x - v[0]) / paso))
	}
	return out
}

// LineaDeTiempo dice cada cuánto van esos instantes, ya en orden y sin repetir; false si son
// menos de tres o no llevan un paso constante (los que faltan no cuentan).
func LineaDeTiempo(xs []float64) (LineaTiempo, bool) {
	if len(xs) < 3 {
		return LineaTiempo{}, false
	}
	if paso, ok := pasoConstante(xs); ok {
		return LineaTiempo{paso: paso, origen: xs[0], Posiciones: posicionesDe(xs, paso)}, true
	}
	// Pasos de un mes (o de varios): los días de cada mes difieren, pero el día del mes no.
	ms := make([]float64, len(xs))
	fin, mismoDia, dia := true, true, 0.0
	for i, x := range xs {
		if x != math.Trunc(x) {
			return LineaTiempo{}, false
		}
		m := mesDeInstante(x)
		if i == 0 {
			dia = m.dia
		}
		ms[i] = m.mes
		fin, mismoDia = fin && m.fin, mismoDia && m.dia == dia
	}
	paso, ok := pasoConstante(ms)
	if (!fin && !mismoDia) || !ok || paso < 1 {
		return LineaTiempo{}, false
	}
	if fin {
		dia = 0
	}
	return LineaTiempo{paso: paso, origen: ms[0], mensual: true, dia: dia, Posiciones: posicionesDe(ms, paso)}, true
}

// Instante es el del paso p de la línea, también más allá del último.
func (l LineaTiempo) Instante(p int) float64 {
	v := l.origen + float64(float64(p)*l.paso)
	if !l.mensual {
		v, _ = strconv.ParseFloat(strconv.FormatFloat(v, 'g', 15, 64), 64)
		return v
	}
	y := math.Floor(v / 12)
	m := v - float64(y*12) + 1
	dia := daysInMonth(y, m)
	if l.dia > 0 {
		dia = math.Min(l.dia, dia)
	}
	return serialFromYMD(y, m, dia)
}
