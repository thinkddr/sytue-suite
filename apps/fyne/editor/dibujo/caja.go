// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package dibujo

import (
	"math"
	"strings"
)

// PasoGiro es `PASO_GIRO`: el del giro con Mayús, el de PowerPoint.
const PasoGiro = 15

// MaxAlt es `MAX_ALT_CHARS` de slides/textoAlt.ts: el techo del texto alternativo.
const MaxAlt = 1000

// LimpiarAlt es `altDe`: el texto alternativo en una sola línea, recortado y con techo.
func LimpiarAlt(s string) string {
	r := []rune(strings.Join(strings.Fields(s), " "))
	if len(r) > MaxAlt {
		r = r[:MaxAlt]
	}
	return strings.TrimSpace(string(r))
}

// Giro son unos grados en [0, 360), a milésimas (`normalizarGiro`); 0 si no es un número.
func Giro(g float64) float64 {
	if math.IsNaN(g) || math.IsInf(g, 0) {
		return 0
	}
	g = Redondo(math.Mod(math.Mod(g, 360)+360, 360)*1000) / 1000
	if g >= 360 {
		return 0
	}
	return g
}

// Girar lleva el punto (x, y) a donde queda tras girar esos grados, en sentido horario,
// alrededor del origen.
func Girar(x, y, grados float64) (gx, gy float64) {
	sen, cos := math.Sincos(grados * math.Pi / 180)
	return float64(x*cos) - float64(y*sen), float64(x*sen) + float64(y*cos)
}

// AnguloDelPuntero es el que forma un punto con el centro de la caja, desde «arriba», donde
// está el asa de giro, y en sentido horario.
func AnguloDelPuntero(cx, cy, x, y float64) float64 {
	return Giro(math.Atan2(x-cx, cy-y) * 180 / math.Pi)
}

// RedimensionarGirada es `redimensionarGirada`, en px: la caja al arrastrar su esquina inferior
// derecha (dx, dy) px de pantalla, con ese giro y sin bajar de esos lados. La esquina opuesta no se
// mueve. Con `proporcion` (alto entre ancho; 0, ninguna), el alto sale del ancho.
func RedimensionarGirada(c Rect, giro, dx, dy, minW, minH, proporcion float64) Rect {
	lx, ly := Girar(dx, dy, -giro)
	w, h := max(minW, c.W+lx), max(minH, c.H+ly)
	if proporcion > 0 {
		h = w * proporcion
	}
	x0, y0 := Girar(-c.W/2, -c.H/2, giro)
	x1, y1 := Girar(w/2, h/2, giro)
	cx, cy := c.X+c.W/2+x0+x1, c.Y+c.H/2+y0+y1
	return Rect{X: R3(cx - w/2), Y: R3(cy - h/2), W: R3(w), H: R3(h)}
}
