// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package aspecto

import (
	"math"
	"slices"
	"strconv"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/formula"
	"git.sytue.eu/sytue/one/apps/nucleo/numfmt"
)

// # La línea de tendencia de una serie (`sheets/tendencia.ts`)
//
// La recta de mínimos cuadrados; la exponencial, la logarítmica y la potencial, que son la misma
// recta con logaritmos en uno de los ejes o en los dos; la polinómica, y la media móvil. Las
// fórmulas son las de Excel, también la de R², que se mide donde se ajusta la recta. Pura: la
// pinta `graficos.go`.
//
// Las conversiones `float64(…)` de los productos no sobran: sin ellas arm64 funde el
// producto y la suma en una operación y el último bit no es el de la web.

// Tendencias son las de TENDENCIAS, en su orden.
var Tendencias = []string{"linear", "avg", "exp", "log", "power", "poly"}

// MinPeriodo y MaxPeriodo son los puntos de una media móvil; MinGrado y MaxGrado, el grado de
// una polinómica.
const (
	MinPeriodo = 2
	MaxPeriodo = 99
	MinGrado   = 2
	MaxGrado   = 6
)

// AdmiteTendencia dice si a ese gráfico se le puede poner: ni a los circulares ni al radar,
// que no tienen eje, ni a los que calculan lo que pintan, ni a los apilados, donde lo que se ve de cada serie no es su valor.
func AdmiteTendencia(tipo string, apilado bool) bool {
	return (EsCartesiano(tipo) || tipo == "hbar" || tipo == "scatter") && !apilado
}

// ajuste es una línea ajustada: lo que vale en cada x, su R² y sus coeficientes, del término
// independiente en adelante (en la exponencial y la potencial, el primero ya sin el logaritmo).
type ajuste struct {
	Y  func(x float64) float64
	R2 float64
	C  []float64
}

// resolver da la solución de a·x = b por eliminación con pivote; nil si no tiene una sola.
func resolver(a [][]float64, b []float64) []float64 {
	n := len(b)
	for k := range n {
		p := k
		for i := k + 1; i < n; i++ {
			if math.Abs(a[i][k]) > math.Abs(a[p][k]) {
				p = i
			}
		}
		if math.Abs(a[p][k]) < 1e-12 {
			return nil
		}
		a[k], a[p] = a[p], a[k]
		b[k], b[p] = b[p], b[k]
		for i := k + 1; i < n; i++ {
			f := a[i][k] / a[k][k]
			for j := k; j < n; j++ {
				a[i][j] -= float64(f * a[k][j])
			}
			b[i] -= float64(f * b[k])
		}
	}
	x := make([]float64, n)
	for i := n - 1; i >= 0; i-- {
		s := b[i]
		for j := i + 1; j < n; j++ {
			s -= float64(a[i][j] * x[j])
		}
		x[i] = s / a[i][i]
	}
	return x
}

// coeficientes son los de la recta (grado 1) o el polinomio que mejor pasa por los puntos.
func coeficientes(pts [][2]float64, grado int) []float64 {
	n := float64(len(pts))
	mx, my := 0.0, 0.0
	for _, p := range pts {
		mx += p[0]
		my += p[1]
	}
	mx, my = mx/n, my/n
	if grado == 1 {
		sxy, sxx := 0.0, 0.0
		for _, p := range pts {
			sxy += float64((p[0] - mx) * (p[1] - my))
			sxx += float64((p[0] - mx) * (p[0] - mx))
		}
		m := sxy / sxx
		return []float64{my - float64(m*mx), m}
	}
	// Con las equis centradas y a escala, que con años (2024, 2025…) las potencias se comen
	// todos los decimales. Luego se deshace.
	escala := 0.0
	for _, p := range pts {
		escala = max(escala, math.Abs(p[0]-mx))
	}
	sumas, b := make([]float64, 2*grado+1), make([]float64, grado+1)
	for _, p := range pts {
		u, pot := (p[0]-mx)/escala, 1.0
		for k := range sumas {
			sumas[k] += pot
			if k <= grado {
				b[k] += float64(pot * p[1])
			}
			pot *= u
		}
	}
	a := make([][]float64, grado+1)
	for i := range a {
		a[i] = slices.Clone(sumas[i : i+grado+1])
	}
	c := resolver(a, b)
	if c == nil {
		return nil
	}
	// Horner sobre polinomios: de u a x = u·escala + mx.
	out := []float64{c[grado]}
	for k := grado - 1; k >= 0; k-- {
		sig := make([]float64, len(out)+1)
		for i, v := range out {
			sig[i+1] += v / escala
			sig[i] -= float64(v*mx) / escala
		}
		sig[0] += c[k]
		out = sig
	}
	return out
}

// limpios son los coeficientes sin los que solo son el redondeo de las cuentas: los que, en el
// punto más lejano, no llegan a la diezmilmillonésima parte del que más pesa.
func limpios(c []float64, pts [][2]float64) []float64 {
	lejos := 0.0
	for _, p := range pts {
		lejos = max(lejos, math.Abs(p[0]))
	}
	pesos, tope := make([]float64, len(c)), 0.0
	for k, v := range c {
		pesos[k] = math.Abs(v) * math.Pow(lejos, float64(k))
		tope = max(tope, pesos[k]*1e-10)
	}
	out := slices.Clone(c)
	for k := range out {
		if pesos[k] < tope {
			out[k] = 0
		}
	}
	return out
}

// puntosDeAjuste son los puntos por los que pasa la línea, con el logaritmo de lo que lo lleve, y
// cuántas equis distintas tienen; false si algo que lleva logaritmo no es positivo.
func puntosDeAjuste(xs, ys []float64, enX, enY bool) (pts [][2]float64, distintas int, ok bool) {
	vistas := map[float64]bool{}
	for i, x := range xs {
		if i >= len(ys) || !finito(x) || !finito(ys[i]) {
			continue
		}
		y := ys[i]
		if enX && x <= 0 || enY && y <= 0 {
			return nil, 0, false
		}
		if enX {
			x = math.Log(x)
		}
		if enY {
			y = math.Log(y)
		}
		pts = append(pts, [2]float64{x, y})
		vistas[x] = true
	}
	return pts, len(vistas), true
}

// ajustar da la línea que mejor se ajusta; false si no hay de qué: menos de dos equis distintas, o
// un valor que no es positivo donde hace falta su logaritmo. Una polinómica no pasa del grado que
// admiten sus puntos (`grado` 0 es el de siempre).
func ajustar(xs, ys []float64, tipo string, grado int) (ajuste, bool) {
	enX, enY := tipo == "log" || tipo == "power", tipo == "exp" || tipo == "power"
	pts, distintas, ok := puntosDeAjuste(xs, ys, enX, enY)
	if !ok || distintas < 2 {
		return ajuste{}, false
	}
	if tipo != "poly" {
		grado = 1
	}
	if grado == 0 {
		grado = MinGrado
	}
	c := coeficientes(pts, min(grado, distintas-1))
	if c == nil {
		return ajuste{}, false
	}
	recta := func(x float64) float64 {
		s := 0.0
		for _, k := range slices.Backward(c) {
			s = float64(s*x) + k
		}
		return s
	}
	my := 0.0
	for _, p := range pts {
		my += p[1]
	}
	my /= float64(len(pts))
	sobra, total := 0.0, 0.0
	for _, p := range pts {
		e := p[1] - recta(p[0])
		sobra += float64(e * e)
		total += float64((p[1] - my) * (p[1] - my))
	}
	a := ajuste{R2: 1, C: slices.Clone(c), Y: func(x float64) float64 {
		if enX {
			x = math.Log(x)
		}
		if enY {
			return math.Exp(recta(x))
		}
		return recta(x)
	}}
	if total != 0 {
		a.R2 = 1 - sobra/total
	}
	if enY {
		a.C[0] = math.Exp(a.C[0])
	}
	a.C = limpios(a.C, pts)
	return a, true
}

// tendencia es el valor de la línea en cada x de `en` (nil: las de `xs`); NaN donde no la
// hay (los primeros puntos de una media móvil). Los huecos de `ys` son NaN y no cuentan.
// Nil entera si no hay de qué (`ajustar`). `periodo` son los puntos de la media móvil, que solo
// existe en sus propios puntos, y en una polinómica, su grado.
func tendencia(xs, ys []float64, tipo string, periodo int, en []float64) []float64 {
	if tipo == "avg" {
		return mediaMovil(xs, ys, max(MinPeriodo, periodo))
	}
	a, ok := ajustar(xs, ys, tipo, periodo)
	if !ok {
		return nil
	}
	if en == nil {
		en = xs
	}
	return mapear(en, a.Y)
}

func mediaMovil(xs, ys []float64, periodo int) []float64 {
	puntos := 0
	for i := range xs {
		if i < len(ys) && finito(xs[i]) && finito(ys[i]) {
			puntos++
		}
	}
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

// cifra es un número de la ecuación: cuatro decimales, o en potencias de diez si no se vería.
func cifra(n float64, r *formula.Region) string {
	abs := math.Abs(n)
	if abs != 0 && (abs < 0.00005 || abs >= 1e9) {
		e := math.Floor(math.Log10(abs) + 1e-9)
		signo := "+"
		if e < 0 {
			signo = "-"
		}
		return conDecimal(Num(numfmt.RedondearJS(float64(n/math.Pow(10, e)*100))/100), r) + "E" + signo + strconv.Itoa(int(math.Abs(e)))
	}
	return conDecimal(Num(numfmt.RedondearJS(float64(n*10000))/10000), r)
}

// ecuacion es «y = 2x + 1» y «R² = 0,98», como las rotula Excel.
func (a ajuste) ecuacion(tipo string, r *formula.Region) string {
	cifra := func(n float64) string { return cifra(n, r) }
	por := func(x float64) string { // 1 no se escribe
		switch s := cifra(x); s {
		case "1":
			return ""
		case "-1":
			return "-"
		default:
			return s
		}
	}
	var y string
	switch tipo {
	case "exp":
		y = por(a.C[0]) + "e^(" + por(a.C[1]) + "x)"
	case "power":
		y = por(a.C[0]) + "x^" + cifra(a.C[1])
	case "log":
		y = por(a.C[1]) + "ln(x)"
		if b := a.C[0]; cifra(math.Abs(b)) != "0" {
			y += map[bool]string{true: " - ", false: " + "}[b < 0] + cifra(math.Abs(b))
		}
	default:
		y = polinomio(a.C, por, cifra)
	}
	return "y = " + y + " · R² = " + cifra(a.R2)
}

// polinomio escribe los términos que no son cero, del de más grado al independiente.
func polinomio(c []float64, por, cifra func(float64) string) string {
	superindices := []string{"", "", "²", "³", "⁴", "⁵", "⁶"}
	var y strings.Builder
	for k, v := range slices.Backward(c) {
		if cifra(math.Abs(v)) == "0" {
			continue
		}
		switch {
		case y.Len() > 0 && v < 0:
			y.WriteString(" - ")
		case y.Len() > 0:
			y.WriteString(" + ")
		case v < 0:
			y.WriteString("-")
		}
		if k == 0 {
			y.WriteString(cifra(math.Abs(v)))
		} else {
			y.WriteString(por(math.Abs(v)) + "x" + superindices[k])
		}
	}
	if y.Len() == 0 {
		return "0"
	}
	return y.String()
}

// maxProlongadas son las categorías de más que caben en un gráfico al prolongar su tendencia.
const maxProlongadas = 100

// Alcance es `alcance`: cuánto se prolonga la tendencia hacia atrás y hacia delante. En un gráfico de
// categorías, hacia atrás solo cabe la media que hay delante de la primera, como en Excel.
func (g Grafico) Alcance() (atras, delante float64) {
	if g.Trend == "" || g.Trend == "avg" || !AdmiteTendencia(g.Type, g.Stacked) {
		return 0, 0
	}
	if g.Type == "scatter" {
		return g.TrendBackward, g.TrendForward
	}
	return min(g.TrendBackward, 0.5), min(g.TrendForward, maxProlongadas)
}

// deSerie es el gráfico con la tendencia y las barras de error de la serie `k`: las suyas, si las
// tiene (`analisisDe`).
func (g Grafico) deSerie(k int) Grafico {
	if k < len(g.SeriesAnalysis) && g.SeriesAnalysis[k] != nil {
		g.Analisis = *g.SeriesAnalysis[k]
	}
	return g
}

// prolongadas son las categorías vacías que hay que añadir detrás para que quepa lo que se prolongan
// esas series: hasta media, cabe en el sitio de la última.
func (g Grafico) prolongadas(series int) int {
	n := 0
	for k := range series {
		_, delante := g.deSerie(k).Alcance()
		n = max(n, int(math.Ceil(delante-0.5)))
	}
	return n
}

// categoriasDe es dónde se dibuja la tendencia de `n` categorías (1, 2, 3…, como Excel), con lo
// prolongado.
func (g Grafico) categoriasDe(n int) []float64 {
	atras, delante := g.Alcance()
	fin := float64(n) + delante
	out := make([]float64, 0, n+int(delante)+3)
	if atras > 0 && n > 0 {
		out = append(out, 1-atras)
	}
	for i := 1.0; i <= float64(n) || i < fin; i++ {
		out = append(out, i)
	}
	if delante > 0 {
		out = append(out, fin)
	}
	return out
}
