// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package aspecto

import (
	"math"
	"slices"
)

// # Los minigráficos: `sparklineGeom` y `sparklineSvg`
//
// Un gráfico diminuto dentro de su celda, arriba del todo y a todo su ancho.

// Las medidas de `format.ts`: el lienzo de 84×18 con 2 de aire arriba y abajo.
const (
	anchoMini float64 = 84
	AltoMini  float64 = 18
	aireMini  float64 = 2
)

// Los colores: `SPARK_BLUE` por defecto y `SPARK_RED` para las pérdidas.
const (
	azulMini = "#2563EB"
	rojoMini = "#DC2626"
)

// BarraMini es una barra de columnas o de ganancia/pérdida.
type BarraMini struct {
	X, Y, W, H float64
	Neg        bool
}

// GeoMini es `SparkGeom`: los puntos de la línea o las barras, en el lienzo 84×18.
type GeoMini struct {
	Puntos [][2]float64
	Barras []BarraMini
}

// GeometriaMini es `sparklineGeom`: lo no finito cuenta 0.
func GeometriaMini(valores []float64, tipo string) GeoMini {
	vals := make([]float64, len(valores))
	for i, v := range valores {
		if !math.IsNaN(v) && !math.IsInf(v, 0) {
			vals[i] = v
		}
	}
	n := len(vals)
	dentro := AltoMini - aireMini*2
	var out GeoMini
	if n == 0 {
		return out
	}
	if tipo == "line" {
		lo, hi := slices.Min(vals), slices.Max(vals)
		tramo := hi - lo
		if tramo == 0 {
			tramo = 1
		}
		paso := 0.0
		if n > 1 {
			paso = anchoMini / float64(n-1)
		}
		for i, v := range vals {
			x := anchoMini / 2
			if n > 1 {
				x = float64(i) * paso
			}
			out.Puntos = append(out.Puntos, [2]float64{cent(x), cent(aireMini + float64((1-(v-lo)/tramo)*dentro))})
		}
		return out
	}
	hueco := anchoMini / float64(n)
	bw := max(1, hueco*0.7)
	if tipo == "winloss" {
		medio, bh := AltoMini/2, dentro/2
		for i, v := range vals {
			b := BarraMini{X: cent(float64(float64(i)*hueco) + (hueco-bw)/2), Y: cent(medio - bh), W: cent(bw), H: cent(bh), Neg: v < 0}
			if v < 0 {
				b.Y = cent(medio)
			}
			if v == 0 {
				b.H = 0
			}
			out.Barras = append(out.Barras, b)
		}
		return out
	}
	lo, hi := min(0, slices.Min(vals)), max(0, slices.Max(vals))
	tramo := hi - lo
	if tramo == 0 {
		tramo = 1
	}
	cero := aireMini + float64((hi/tramo)*dentro)
	for i, v := range vals {
		vy := aireMini + float64(((hi-v)/tramo)*dentro)
		out.Barras = append(out.Barras, BarraMini{
			X: cent(float64(float64(i)*hueco) + (hueco-bw)/2), Y: cent(min(vy, cero)),
			W: cent(bw), H: cent(math.Abs(vy - cero)), Neg: v < 0,
		})
	}
	return out
}

// MarcasMini es `sparklineSvg` en marcas, en un cuadro de `ancho` × AltoMini: las x se estiran
// como las estira `preserveAspectRatio="none"`.
func MarcasMini(valores []float64, tipo, color string, ancho float64) []Marca {
	g := GeometriaMini(valores, tipo)
	principal := azulMini
	if reHex.MatchString(color) {
		principal = color
	}
	ex := ancho / anchoMini
	if tipo == "line" {
		if len(g.Puntos) == 0 {
			return nil
		}
		pts := mapear(g.Puntos, func(p [2]float64) [2]float64 { return [2]float64{p[0] * ex, p[1]} })
		return []Marca{{K: "path", D: trazo(pts), Fill: "none", Stroke: principal, SW: 1.25, Round: true}}
	}
	var out []Marca
	for _, b := range g.Barras {
		if b.H <= 0 {
			continue
		}
		col := principal
		if tipo == "winloss" && b.Neg {
			col = rojoMini
		}
		out = append(out, Marca{K: "rect", X: b.X * ex, Y: b.Y, W: b.W * ex, H: b.H, Fill: col})
	}
	return out
}
