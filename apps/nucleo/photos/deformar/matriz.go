// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package deformar es la geometría de lo que cambia una foto de forma en Sytue Photos: la malla, la
// perspectiva de uno o dos cuadros, la esfera de una foto de 360°, las anclas y las vistas de una
// proyección. Sabe de dónde sale cada punto y qué pasa al tirar de un asa; pintar es cosa de `render`.
//
// Todos los puntos van en partes del marco, de 0 a 1.
package deformar

import (
	"math"

	"git.sytue.eu/sytue/one/apps/nucleo/photos/marco"
)

// Punto son dos coordenadas.
type Punto = marco.Punto

func mas(a, b Punto) Punto              { return Punto{a[0] + b[0], a[1] + b[1]} }
func menos(a, b Punto) Punto            { return Punto{a[0] - b[0], a[1] - b[1]} }
func por(a Punto, k float64) Punto      { return Punto{a[0] * k, a[1] * k} }
func entre(a, b Punto, t float64) Punto { return Punto{a[0] + (b[0]-a[0])*t, a[1] + (b[1]-a[1])*t} }
func cruz(o, a, b Punto) float64        { return (a[0]-o[0])*(b[1]-o[1]) - (a[1]-o[1])*(b[0]-o[0]) }

// Matriz es una homografía 3×3, por filas.
type Matriz [9]float64

// Por hace primero `b`, y luego `a`.
func (a Matriz) Por(b Matriz) (c Matriz) {
	for f := range 3 {
		for k := range 3 {
			c[3*f+k] = a[3*f]*b[k] + a[3*f+1]*b[3+k] + a[3*f+2]*b[6+k]
		}
	}
	return c
}

// Aplicar lleva un punto.
func (a Matriz) Aplicar(x, y float64) (float64, float64) {
	w := a[6]*x + a[7]*y + a[8]
	return (a[0]*x + a[1]*y + a[2]) / w, (a[3]*x + a[4]*y + a[5]) / w
}

// delante lleva un punto, y dice si está del lado del horizonte que se ve. Solo con las de
// [DelCuadro] y sus vueltas.
func (a Matriz) delante(p Punto) (Punto, bool) {
	w := a[6]*p[0] + a[7]*p[1] + a[8]
	if w < 1e-9 {
		return Punto{}, false
	}
	return Punto{(a[0]*p[0] + a[1]*p[1] + a[2]) / w, (a[3]*p[0] + a[4]*p[1] + a[5]) / w}, true
}

// Inversa va sin normalizar: es una homografía, y la escala da igual.
func (a Matriz) Inversa() Matriz {
	return Matriz{
		a[4]*a[8] - a[5]*a[7], a[2]*a[7] - a[1]*a[8], a[1]*a[5] - a[2]*a[4],
		a[5]*a[6] - a[3]*a[8], a[0]*a[8] - a[2]*a[6], a[2]*a[3] - a[0]*a[5],
		a[3]*a[7] - a[4]*a[6], a[1]*a[6] - a[0]*a[7], a[0]*a[4] - a[1]*a[3],
	}
}

// vuelta es la inversa con el signo que hace que lo que se ve quede delante.
func (a Matriz) vuelta() Matriz {
	v := a.Inversa()
	if a[0]*v[0]+a[1]*v[3]+a[2]*v[6] < 0 { // el determinante
		for i := range v {
			v[i] = -v[i]
		}
	}
	return v
}

// Quieta dice si no mueve nada de su píxel.
func (a Matriz) Quieta() bool {
	for i, v := range (Matriz{1, 0, 0, 0, 1, 0, 0, 0, 1}) {
		if math.Abs(a[i]/a[8]-v) > 1e-9 {
			return false
		}
	}
	return true
}

// Cuadro son las cuatro esquinas de uno, desde la de arriba a la izquierda y en el sentido del reloj.
type Cuadro [4]Punto

// Entero es el del marco.
var Entero = Cuadro{{0, 0}, {1, 0}, {1, 1}, {0, 1}}

// Convexo dice si se puede ver en perspectiva: sin esquinas hacia dentro, ni lados que se crucen.
func (c Cuadro) Convexo() bool {
	de := 0.0
	for i := range c {
		v := cruz(c[i], c[(i+1)%4], c[(i+2)%4])
		if math.Abs(v) < 1e-7 || v*de < 0 {
			return false
		}
		de = v
	}
	return true
}

// DelCuadro lleva el marco entero a un cuadro.
func DelCuadro(c Cuadro) Matriz {
	x0, y0, x1, y1, x2, y2, x3, y3 := c[0][0], c[0][1], c[1][0], c[1][1], c[2][0], c[2][1], c[3][0], c[3][1]
	dx1, dy1, dx2, dy2 := x1-x2, y1-y2, x3-x2, y3-y2
	sx, sy := x0-x1+x2-x3, y0-y1+y2-y3
	det := dx1*dy2 - dx2*dy1
	g, i := (sx*dy2-dx2*sy)/det, (dx1*sy-sx*dy1)/det
	return Matriz{x1 - x0 + g*x1, x3 - x0 + i*x3, x0, y1 - y0 + g*y1, y3 - y0 + i*y3, y0, g, i, 1}
}
