// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package dibujo

import (
	"math"

	"git.sytue.eu/sytue/one/apps/nucleo/office/aspecto"
)

// El recorte y el encuadre de una imagen son los del papel (apps/nucleo/office/aspecto).
type (
	Recorte = aspecto.Recorte
	Rect    = aspecto.Rect
)

var (
	SanearRecorte = aspecto.SanearRecorte
	Encuadre      = aspecto.Encuadre
)

// Recortar es la caja `c` (en px) y su aspecto `a` después de recortar: la imagen no cambia de
// escala ni de sitio, y la caja se ciñe a lo que queda, como en PowerPoint.
func Recortar(c Rect, a Aspecto, antes *Recorte, nw, nh float64, recorte Recorte) (Rect, *Recorte) {
	antes = antes.Limpio()
	ventana, imagen := Encuadre(nw, nh, c.W, c.H, antes)
	r := SanearRecorte(recorte)
	if antes == nil {
		antes = &Recorte{}
	}
	// Con la caja volteada, lo que se quita por la izquierda del original sale por la derecha.
	izq, izq0 := r.L, antes.L
	if a.VolteoH {
		izq, izq0 = r.R, antes.R
	}
	arr, arr0 := r.T, antes.T
	if a.VolteoV {
		arr, arr0 = r.B, antes.B
	}
	w, h := imagen.W*(1-r.L-r.R), imagen.H*(1-r.T-r.B)
	// Lo que se mueve el centro va en los ejes de la caja: si está girada, se gira con ella.
	dx := ventana.X + (izq-izq0)*imagen.W + w/2 - c.W/2
	dy := ventana.Y + (arr-arr0)*imagen.H + h/2 - c.H/2
	sen, cos := math.Sincos(a.Giro * math.Pi / 180)
	cx := c.X + c.W/2 + dx*cos - dy*sen
	cy := c.Y + c.H/2 + dx*sen + dy*cos
	return Rect{X: cx - w/2, Y: cy - h/2, W: w, H: h}, r.Limpio()
}
