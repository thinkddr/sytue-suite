// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package aspecto

import (
	"math"
	"slices"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/formula"
)

// # El eje de valores de un gráfico (`sheets/ejeGrafico.ts`)
//
// Con el mínimo o el máximo puestos a mano, en escala logarítmica o en tanto por ciento. Lo que
// cae fuera de unos límites no se pinta, y una línea que sale de ellos se corta en el borde,
// como en Excel. Puro: lo usa `graficos.go`.

// porcentual dice si es un apilado al 100 % (`esPorcentual`).
func (g Grafico) porcentual() bool { return g.Stacked && g.Percent && Apilable(g.Type) }

// AdmiteLimites dice si se le pueden poner límites o la escala logarítmica: un reparto al
// 100 % va de 0 a 100.
func (g Grafico) AdmiteLimites() bool {
	return (EsCartesiano(g.Type) || g.Type == "hbar" || g.Type == "scatter") && !g.porcentual()
}

// holgura es lo que se come el redondeo de un logaritmo o de una marca.
const holgura = 1e-9

// marcasDeEje van de `lo` a `hi`: salen del mínimo, como en Excel.
func marcasDeEje(lo, hi float64, siguiente func(i float64) float64) []float64 {
	var out []float64
	for i := range 100 {
		t := siguiente(float64(i))
		if t > hi+float64(math.Abs(hi-lo)*holgura) {
			break
		}
		out = append(out, aPrecision(t))
	}
	return out
}

func ejeLogaritmico(vals []float64, minimo, maximo *float64) escalaEje {
	pos := slices.DeleteFunc(slices.Clone(vals), func(v float64) bool { return !finito(v) || v <= 0 })
	menor, mayor := 1.0, 10.0
	if len(pos) > 0 {
		menor, mayor = slices.Min(pos), slices.Max(pos)
	}
	lo := math.Pow(10, math.Floor(math.Log10(menor)+holgura))
	if minimo != nil && *minimo > 0 {
		lo = *minimo
	}
	hi := math.Pow(10, math.Ceil(math.Log10(mayor)-holgura))
	if maximo != nil && *maximo > lo {
		hi = *maximo
	}
	if hi <= lo {
		hi = lo * 10
	}
	paso := max(1, math.Ceil((math.Log10(hi/lo)-holgura)/6))
	return escalaEje{Min: lo, Max: hi, Log: true, Fija: true, Marcas: marcasDeEje(lo, hi, func(i float64) float64 { return lo * math.Pow(10, i*paso) })}
}

// ejeDe es el eje de unos valores con lo que pide el gráfico. Un límite que no cabe (el mínimo
// por encima de los datos) no cuenta.
func ejeDe(vals []float64, cero bool, g Grafico) escalaEje {
	if g.porcentual() {
		e := escalaDe(vals, true)
		e.Pct = true
		return e
	}
	if g.Log {
		return ejeLogaritmico(vals, g.Min, g.Max)
	}
	auto := escalaDe(vals, cero)
	if g.Min == nil && g.Max == nil {
		return auto
	}
	valor := func(p *float64, si float64) float64 {
		if p != nil {
			return *p
		}
		return si
	}
	lo, hi := valor(g.Min, auto.Min), valor(g.Max, auto.Max)
	if lo >= hi {
		return auto
	}
	libre := escalaBonita(lo, hi)
	paso := libre.Marcas[1] - libre.Marcas[0]
	a, b := valor(g.Min, libre.Min), valor(g.Max, libre.Max)
	return escalaEje{Min: a, Max: b, Fija: true, Marcas: marcasDeEje(a, b, func(i float64) float64 { return a + float64(i*paso) })}
}

// fraccion es qué parte del eje queda por debajo de `v`: 0 en el mínimo y 1 en el máximo. En uno
// logarítmico, lo que no es positivo cae una década por debajo del mínimo.
func (e escalaEje) fraccion(v float64) float64 {
	if !e.Log {
		return (v - e.Min) / (e.Max - e.Min)
	}
	a := math.Log10(e.Min)
	l := a - 1
	if v > 0 {
		l = math.Log10(v)
	}
	return (l - a) / (math.Log10(e.Max) - a)
}

// acotar es `v`, o el límite que ha pasado.
func (e escalaEje) acotar(v float64) float64 {
	if !e.Fija {
		return v
	}
	return min(e.Max, max(e.Min, v))
}

// dentro dice si está entre los límites.
func (e escalaEje) dentro(v float64) bool { return !e.Fija || v >= e.Min && v <= e.Max }

// rotulo es `rotuloDeMarca`: el de una marca del eje.
func (e escalaEje) rotulo(t float64, g Grafico) string {
	switch {
	case e.Pct:
		return g.num(t) + " %"
	case e.Log && t < 0.01: // las décadas pequeñas no caben en dos decimales
		return conDecimal(formula.FormatNumber(t), g.region)
	}
	return g.num(t)
}

// conDecimal pone la coma de esa región en un número ya escrito con punto.
func conDecimal(s string, r *formula.Region) string {
	if r != nil {
		return strings.Replace(s, ".", r.Decimal, 1)
	}
	return strings.Replace(s, ".", ",", 1)
}

// conCortes son los puntos de una línea, con uno más allí donde cruza un borde de la franja.
// `lado` es 0 (las equis) o 1 (las íes).
func conCortes(pts [][2]float64, lado int, lo, hi float64) [][2]float64 {
	var out [][2]float64
	for i, p := range pts {
		if i > 0 {
			a := pts[i-1]
			var cruces []float64
			for _, l := range []float64{lo, hi} {
				if (a[lado]-l)*(p[lado]-l) < 0 {
					cruces = append(cruces, (l-a[lado])/(p[lado]-a[lado]))
				}
			}
			slices.Sort(cruces)
			for _, c := range cruces {
				out = append(out, [2]float64{a[0] + float64((p[0]-a[0])*c), a[1] + float64((p[1]-a[1])*c)})
			}
		}
		out = append(out, p)
	}
	return out
}

// tramosDentro son los trozos de una línea que quedan dentro de la franja.
func tramosDentro(pts [][2]float64, lado int, lo, hi float64) [][][2]float64 {
	var out [][][2]float64
	sigue := false
	cs := conCortes(pts, lado, lo, hi)
	for i := 1; i < len(cs); i++ {
		medio := (cs[i-1][lado] + cs[i][lado]) / 2
		if medio < lo || medio > hi {
			sigue = false
			continue
		}
		if !sigue {
			out, sigue = append(out, [][2]float64{cs[i-1]}), true
		}
		out[len(out)-1] = append(out[len(out)-1], cs[i])
	}
	return out
}

// enPorcentaje da los valores de cada categoría en tantos por ciento de lo que suma (sin signo).
func enPorcentaje(series []Serie) []Serie {
	out := make([]Serie, len(series))
	for k, s := range series {
		out[k] = Serie{Nombre: s.Nombre, Valores: make([]float64, len(s.Valores))}
		for i, v := range s.Valores {
			total := 0.0
			for _, x := range series {
				if i < len(x.Valores) {
					total += math.Abs(x.Valores[i])
				}
			}
			if total != 0 {
				out[k].Valores[i] = v / total * 100
			}
		}
	}
	return out
}

// Huecos es lo que puede hacer una línea donde falta un número, además de bajar a cero: dejar un
// hueco o unir los puntos de los lados.
var Huecos = []string{"gap", "span"}

// AdmiteHuecos dice si el tipo tiene líneas que puedan saltarse una celda vacía.
func AdmiteHuecos(tipo string) bool { return tipo == "line" || tipo == "combo" }

// conDatos es una línea partida donde le falta un punto o, con `unir`, de una pieza.
func conDatos(pts [][2]float64, unir bool) [][][2]float64 {
	var out [][][2]float64
	sigue := false
	for _, p := range pts {
		switch {
		case math.IsNaN(p[1]):
			sigue = sigue && unir
		case sigue:
			out[len(out)-1] = append(out[len(out)-1], p)
		default:
			out, sigue = append(out, [][2]float64{p}), true
		}
	}
	return out
}
