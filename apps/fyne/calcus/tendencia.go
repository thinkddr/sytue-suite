// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import "math"

// # La línea de tendencia de una serie (`sheets/tendencia.ts`)
//
// La recta de mínimos cuadrados, la exponencial (la misma recta sobre los logaritmos) y la
// media móvil, con las fórmulas de Excel. Pura: la pinta `graficos.go`.
//
// Las conversiones `float64(…)` de los productos no sobran: sin ellas arm64 funde el
// producto y la suma en una operación y el último bit no es el de la web.

// Tendencias son las de TENDENCIAS, en su orden.
var Tendencias = []string{"linear", "avg", "exp"}

// minPeriodo y maxPeriodo son los puntos de una media móvil.
const (
	minPeriodo = 2
	maxPeriodo = 99
)

// admiteTendencia dice si a ese gráfico se le puede poner: ni a los circulares ni al radar,
// que no tienen eje, ni a los apilados, donde lo que se ve de cada serie no es su valor.
func admiteTendencia(tipo string, apilado bool) bool {
	return tipo != "pie" && tipo != "donut" && tipo != "radar" && !apilado
}

// tendencia es el valor de la línea en cada x de `en` (nil: las de `xs`); NaN donde no la
// hay (los primeros puntos de una media móvil). Los huecos de `ys` son NaN y no cuentan.
// Nil entera si no hay de qué: menos de dos puntos, o una exponencial con algún valor que no
// es positivo. La media móvil solo existe en sus propios puntos.
func tendencia(xs, ys []float64, tipo string, periodo int, en []float64) []float64 {
	exp := tipo == "exp"
	vale := func(i int) bool { return i < len(ys) && finito(xs[i]) && finito(ys[i]) }
	alto := func(i int) float64 {
		if exp {
			return math.Log(ys[i])
		}
		return ys[i]
	}
	var pts []int
	for i := range xs {
		if vale(i) {
			pts = append(pts, i)
		}
	}
	if len(pts) < 2 {
		return nil
	}
	if tipo == "avg" {
		return mediaMovil(xs, ys, max(minPeriodo, periodo), len(pts))
	}
	mx, my := 0.0, 0.0
	for _, i := range pts {
		if exp && ys[i] <= 0 {
			return nil
		}
		mx += xs[i]
		my += alto(i)
	}
	mx, my = mx/float64(len(pts)), my/float64(len(pts))
	sxy, sxx := 0.0, 0.0
	for _, i := range pts {
		sxy += float64((xs[i] - mx) * (alto(i) - my))
		sxx += float64((xs[i] - mx) * (xs[i] - mx))
	}
	if sxx == 0 {
		return nil // todos en la misma x: no hay recta
	}
	m := sxy / sxx
	b := my - float64(m*mx)
	if en == nil {
		en = xs
	}
	return mapear(en, func(x float64) float64 {
		y := b + float64(m*x)
		if exp {
			return math.Exp(y)
		}
		return y
	})
}

func mediaMovil(xs, ys []float64, periodo, puntos int) []float64 {
	if puntos < periodo {
		return nil
	}
	out := make([]float64, len(xs))
	for i := range out {
		out[i] = math.NaN()
		if i < periodo-1 || i >= len(ys) || !finito(ys[i]) {
			continue
		}
		suma, n := 0.0, 0
		for _, v := range ys[i-periodo+1 : i+1] {
			if finito(v) {
				suma += v
				n++
			}
		}
		out[i] = suma / float64(n)
	}
	return out
}
