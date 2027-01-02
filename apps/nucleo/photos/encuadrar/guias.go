// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package encuadrar

import (
	"image"
	"math"
)

// Guias son las que ayudan a componer dentro del marco del recorte, en el orden en que pasan con la
// tecla O. El navegador dibuja las mismas (`editor/guias.ts`), con los casos de `testdata/guias.json`.
var Guias = []string{"tercios", "aurea", "espiral", "diagonales", "cuadricula", "ninguna"}

const (
	aureo         = 1.618033988749895
	arcosDeGuia   = 8
	tramosPorArco = 24
	casillas      = 8 // las de la cuadrícula en el lado largo
)

// LineasDeGuia son las suyas en un marco que mide `mide`, cada una con sus puntos en partes de él.
func LineasDeGuia(guia string, mide image.Point) [][][2]float64 {
	cruzadas := func(x, y []float64) (l [][][2]float64) {
		for _, v := range x {
			l = append(l, [][2]float64{{v, 0}, {v, 1}})
		}
		for _, v := range y {
			l = append(l, [][2]float64{{0, v}, {1, v}})
		}
		return l
	}
	w, h := float64(max(1, mide.X)), float64(max(1, mide.Y))
	switch guia {
	case "tercios":
		return cruzadas([]float64{1.0 / 3, 2.0 / 3}, []float64{1.0 / 3, 2.0 / 3})
	case "aurea":
		return cruzadas([]float64{2 - aureo, aureo - 1}, []float64{2 - aureo, aureo - 1})
	case "cuadricula":
		casilla := max(w, h) / casillas
		desdeElCentro := func(lado float64) (en []float64) {
			for k := -casillas; k <= casillas; k++ {
				if v := 0.5 + float64(k)*casilla/lado; v > 1e-6 && v < 1-1e-6 {
					en = append(en, v)
				}
			}
			return en
		}
		return cruzadas(desdeElCentro(w), desdeElCentro(h))
	case "diagonales":
		// De esquina a esquina, y las que parten cada una por la mitad.
		k := min(w, h)
		x, y := k/w, k/h
		return [][][2]float64{
			{{0, 0}, {1, 1}},
			{{1, 0}, {0, 1}},
			{{0, 0}, {x, y}},
			{{1, 0}, {1 - x, y}},
			{{0, 1}, {x, 1 - y}},
			{{1, 1}, {1 - x, 1 - y}},
		}
	case "espiral":
		return [][][2]float64{espiral()}
	}
	return nil
}

// espiral es la de un rectángulo áureo, estirada al marco: un cuarto de vuelta en el cuadrado que cabe
// a la izquierda, otro en el que cabe arriba de lo que queda, y así, a la derecha y abajo.
func espiral() [][2]float64 {
	x0, y0, x1, y1 := 0.0, 0.0, aureo, 1.0
	camino := [][2]float64{{0, 1}}
	for arco := range arcosDeGuia {
		var cx, cy, r, desde float64
		switch arco % 4 {
		case 0:
			r = y1 - y0
			cx, cy, desde, x0 = x0+r, y1, 180, x0+r
		case 1:
			r = x1 - x0
			cx, cy, desde, y0 = x0, y0+r, 270, y0+r
		case 2:
			r = y1 - y0
			cx, cy, desde, x1 = x1-r, y0, 0, x1-r
		default:
			r = x1 - x0
			cx, cy, desde, y1 = x1, y1-r, 90, y1-r
		}
		for i := 1; i <= tramosPorArco; i++ {
			sen, cos := math.Sincos((desde + 90*float64(i)/tramosPorArco) * math.Pi / 180)
			camino = append(camino, [2]float64{(cx + r*cos) / aureo, cy + r*sen})
		}
	}
	return camino
}
