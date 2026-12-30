// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package aspecto

import (
	"math"
	"slices"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/formula"
)

// # Las barras de error de una serie (`sheets/errores.ts`)
//
// El error típico, un tanto por ciento de cada valor, unas desviaciones típicas, una cantidad
// fija o las cantidades de un rango. Como en Excel, las de la desviación típica van alrededor de la media de la serie, y las
// demás alrededor de cada punto.

// Errores son los de ERRORES, en su orden.
var Errores = []string{"stderr", "percent", "stdev", "fixed", "custom"}

// ConCantidad es `conCantidad`: el error típico sale de los datos, y los valores propios, de la hoja.
func ConCantidad(tipo string) bool { return tipo != "" && tipo != "stderr" && tipo != "custom" }

// ErrorPorDefecto es la cantidad de la que parte cada una, si no se ha puesto otra.
func ErrorPorDefecto(tipo string) float64 {
	if tipo == "percent" {
		return 5
	}
	return 1
}

// barraDeError es la de un punto; Hay es false en los huecos.
type barraDeError struct {
	Lo, Hi float64
	Hay    bool
	// topes son los extremos que llevan tope; nil, los dos.
	topes []float64
}

// cantidades es lo que mide la barra del punto `i` de la serie `k`, hacia arriba y hacia abajo.
type cantidades struct{ mas, menos func(k, i int) float64 }

// cantidadesDe son las escritas en la hoja. Un rango con varias columnas (o filas, si las series
// van por ellas) trae una por serie, y el de una sola celda vale para todos los puntos. Lo que no
// es un número no mide nada.
func cantidadesDe(mas, menos string, get func(c, f int) formula.Value, porFilas bool) cantidades {
	leer := func(ref string) func(k, i int) float64 {
		r, ok := formula.ParseRangeRef(ref)
		if !ok {
			return func(int, int) float64 { return 0 }
		}
		tumbado := r.R1 == r.R2 || porFilas && r.C1 != r.C2
		a1, a2, b1, b2 := r.R1, r.R2, r.C1, r.C2
		if tumbado {
			a1, a2, b1, b2 = r.C1, r.C2, r.R1, r.R2
		}
		return func(k, i int) float64 {
			a, b := a1, min(b1+k, b2)
			if a1 != a2 {
				a += i
			}
			if a > a2 {
				return 0
			}
			c, f := b, a
			if tumbado {
				c, f = a, b
			}
			if v, ok := numeroFinito(get(c, f)); ok {
				return math.Abs(v)
			}
			return 0
		}
	}
	return cantidades{leer(mas), leer(menos)}
}

// ConRangos es `conRangos`: el gráfico con cada rango suyo donde diga `mover`, que da false si ya
// no está. Sin el de sus datos no hay gráfico, y sin los de unas barras de error no hay barras.
func (g Grafico) ConRangos(mover func(ref string) (string, bool)) (Grafico, bool) {
	var ok bool
	if g.Range, ok = mover(g.Range); !ok {
		return Grafico{}, false
	}
	g.conErroresEn(mover)
	g.SeriesAnalysis = slices.Clone(g.SeriesAnalysis)
	for k, a := range g.SeriesAnalysis {
		if a != nil {
			suyo := *a
			suyo.conErroresEn(mover)
			g.SeriesAnalysis[k] = &suyo
		}
	}
	return g, true
}

func (a *Analisis) conErroresEn(mover func(ref string) (string, bool)) {
	for _, e := range []struct{ tipo, mas, menos *string }{
		{&a.Errors, &a.ErrorPlus, &a.ErrorMinus}, {&a.ErrorsX, &a.ErrorXPlus, &a.ErrorXMinus},
	} {
		for _, p := range []*string{e.mas, e.menos} {
			if *p == "" {
				continue
			}
			ref, ok := mover(*p)
			if !ok {
				ref = ""
			}
			*p = ref
		}
		if *e.tipo == "custom" && *e.mas+*e.menos == "" {
			*e.tipo = ""
		}
	}
}

// erroresPropios son las barras de una serie con las cantidades de la hoja.
func erroresPropios(ys []float64, propias cantidades, k int) []barraDeError {
	out := make([]barraDeError, len(ys))
	for i, v := range ys {
		mas, menos := propias.mas(k, i), propias.menos(k, i)
		if !finito(v) || mas == 0 && menos == 0 {
			continue
		}
		b := barraDeError{Lo: v - menos, Hi: v + mas, Hay: true}
		if mas == 0 {
			b.topes = []float64{b.Lo}
		}
		if menos == 0 {
			b.topes = []float64{b.Hi}
		}
		out[i] = b
	}
	return out
}

// erroresDe es la barra de cada punto; nil si no hay de qué (una sola cifra no tiene
// desviación).
func erroresDe(ys []float64, tipo string, cantidad *float64) []barraDeError {
	c := ErrorPorDefecto(tipo)
	if cantidad != nil {
		c = *cantidad
	}
	vs := finitos(ys)
	n := float64(len(vs))
	media := 0.0
	for _, v := range vs {
		media += v
	}
	media /= n
	e := c
	if tipo == "stderr" || tipo == "stdev" {
		if len(vs) < 2 {
			return nil
		}
		suma := 0.0
		for _, v := range vs {
			suma += float64((v - media) * (v - media))
		}
		tipica := math.Sqrt(suma / (n - 1))
		if e = float64(tipica * c); tipo == "stderr" {
			e = tipica / math.Sqrt(n)
		}
	}
	return mapear(ys, func(v float64) barraDeError {
		if !finito(v) {
			return barraDeError{}
		}
		centro, d := v, e
		switch tipo {
		case "stdev":
			centro = media
		case "percent":
			d = float64(math.Abs(v)*c) / 100
		}
		return barraDeError{Lo: centro - d, Hi: centro + d, Hay: true}
	})
}

// erroresPorSerie son las barras de cada serie; nil la que no lleva.
func erroresPorSerie(g Grafico, series []Serie) [][]barraDeError {
	out := make([][]barraDeError, len(series))
	if !AdmiteTendencia(g.Type, g.Stacked) {
		return out
	}
	for k, s := range series {
		if g := g.deSerie(k); g.Errors != "" {
			out[k] = g.barrasDe(s.Valores, g.Errors, g.ErrorValue, g.ErrorPlus, g.ErrorMinus, k)
		}
	}
	return out
}

func (g Grafico) barrasDe(vs []float64, tipo string, cantidad *float64, mas, menos string, k int) []barraDeError {
	if tipo != "custom" {
		return erroresDe(vs, tipo, cantidad)
	}
	if g.cantidades == nil {
		return nil
	}
	return erroresPropios(vs, g.cantidades(mas, menos), k)
}

// extremosDe son hasta dónde llegan unas barras.
func extremosDe(bs []barraDeError) []float64 {
	var out []float64
	for _, b := range bs {
		if b.Hay {
			out = append(out, b.Lo, b.Hi)
		}
	}
	return out
}

// marcasDeError son las barras de una serie, en un solo trazo: `donde` coloca un valor a lo
// largo del eje y `centro` un punto a lo ancho. Un extremo fuera de los límites no lleva tope.
func marcasDeError(bs []barraDeError, e escalaEje, donde func(v float64) float64, centro func(i int) float64, tumbadas bool) []Marca {
	const tope = 3
	var d strings.Builder
	linea := func(a1, c1, a2, c2 float64) {
		if tumbadas {
			a1, c1, a2, c2 = c1, a1, c2, a2
		}
		d.WriteString("M" + Num(cent(c1)) + " " + Num(cent(a1)) + "L" + Num(cent(c2)) + " " + Num(cent(a2)))
	}
	for i, b := range bs {
		c := centro(i)
		if !b.Hay || !finito(c) || e.Fija && (b.Hi < e.Min || b.Lo > e.Max) {
			continue
		}
		linea(donde(e.acotar(b.Lo)), c, donde(e.acotar(b.Hi)), c)
		topes := b.topes
		if topes == nil {
			topes = []float64{b.Lo, b.Hi}
		}
		for _, v := range topes {
			if e.dentro(v) {
				linea(donde(v), c-tope, donde(v), c+tope)
			}
		}
	}
	if d.Len() == 0 {
		return nil
	}
	return []Marca{{K: "path", D: d.String(), Fill: "none", Stroke: Apagado, SW: 1}}
}
