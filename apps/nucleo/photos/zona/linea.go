// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package zona

import (
	"math"
	"slices"

	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// Simplificada es la misma línea con los puntos que hacen falta (Ramer-Douglas-Peucker): una
// receta tiene un tope, y un trazo largo llega con cientos. `tolerancia`, en las unidades de
// los puntos.
func Simplificada(puntos []Punto, tolerancia float64) []Punto {
	if len(puntos) < 3 {
		return slices.Clone(puntos)
	}
	a, b := puntos[0], puntos[len(puntos)-1]
	dx, dy := b[0]-a[0], b[1]-a[1]
	largo := float64(dx*dx) + float64(dy*dy)
	lejos, donde := 0.0, 0
	for i, p := range puntos[1 : len(puntos)-1] {
		px, py, s := p[0]-a[0], p[1]-a[1], 0.0
		if largo > 0 {
			s = min(1, max(0, (float64(px*dx)+float64(py*dy))/largo))
		}
		ex, ey := px-float64(s*dx), py-float64(s*dy)
		if d := math.Sqrt(float64(ex*ex) + float64(ey*ey)); d > lejos {
			lejos, donde = d, i+1
		}
	}
	if lejos <= tolerancia {
		return []Punto{a, b}
	}
	antes := Simplificada(puntos[:donde+1], tolerancia)
	return append(antes[:len(antes)-1], Simplificada(puntos[donde:], tolerancia)...)
}

// ConPresion es [Simplificada] para un trazo de lápiz: se queda además con los puntos en los que
// cambia lo que se aprieta. `presion` es una por punto, y lo que se nota de ella, su parte del radio.
func ConPresion(puntos []Punto, presion []float64, radio, tolerancia float64) ([]Punto, []float64) {
	if len(puntos) < 3 {
		return slices.Clone(puntos), slices.Clone(presion)
	}
	n := len(puntos) - 1
	a, b := puntos[0], puntos[n]
	dx, dy := b[0]-a[0], b[1]-a[1]
	largo := dx*dx + dy*dy
	lejos, donde := 0.0, 0
	for i := 1; i < n; i++ {
		px, py, s := puntos[i][0]-a[0], puntos[i][1]-a[1], 0.0
		if largo > 0 {
			s = min(1, max(0, (px*dx+py*dy)/largo))
		}
		d := max(math.Hypot(px-s*dx, py-s*dy), radio*math.Abs(presion[i]-presion[0]-s*(presion[n]-presion[0])))
		if d > lejos {
			lejos, donde = d, i
		}
	}
	if lejos <= tolerancia {
		return []Punto{a, b}, []float64{presion[0], presion[n]}
	}
	antes, suya := ConPresion(puntos[:donde+1], presion[:donde+1], radio, tolerancia)
	luego, otra := ConPresion(puntos[donde:], presion[donde:], radio, tolerancia)
	return append(antes[:len(antes)-1], luego...), append(suya[:len(suya)-1], otra...)
}

// AlAlcance es una medida como va en la receta. Fuera de la foto también se puede pintar, si el
// lienzo es mayor.
func AlAlcance(v float64) float64 {
	return math.Floor(min(model.MaxAlcance+1, max(-model.MaxAlcance, v))*1e4+0.5) / 1e4
}

// EnTrazo son los puntos como van en la receta.
func EnTrazo(puntos []Punto) (sueltos []float64) {
	for _, p := range puntos {
		for _, v := range p {
			sueltos = append(sueltos, AlAlcance(v))
		}
	}
	return sueltos
}
