// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"math"
	"strings"
)

// ladoMinimoMarco es lo menos que puede medir un lado del recorte, en fracción.
const ladoMinimoMarco = 0.05

// marcoEntero es la foto entera: no recorta nada.
var marcoEntero = Marco{X: 0, Y: 0, W: 1, H: 1}

// entero dice si el marco es la foto entera, con el margen de los redondeos.
func (m Marco) entero() bool { return m.W >= 0.999 && m.H >= 0.999 }

// moverMarco aplica un gesto al marco del recorte: «mover» entero, o llevar uno de sus
// lados (n, s, e, o) o de sus esquinas (ne, no, se, so) dx y dy, en fracciones de la foto.
// El lado contrario no se mueve. Con proporción (en píxeles; 0, libre) crece por el eje que
// más se ha movido y se para donde toque el borde. La web hace lo mismo (`editor/marco.ts`),
// con los mismos casos (`testdata/marco-recorte.json`).
func moverMarco(m Marco, gesto string, dx, dy, proporcion, ancho, alto float64) Marco {
	acotar := func(v, desde, hasta float64) float64 { return max(desde, min(v, hasta)) }
	if gesto == "mover" {
		m.X, m.Y = acotar(m.X+dx, 0, 1-m.W), acotar(m.Y+dy, 0, 1-m.H)
		return m
	}
	izquierda, derecha := strings.HasSuffix(gesto, "o"), strings.HasSuffix(gesto, "e")
	arriba, abajo := strings.HasPrefix(gesto, "n"), strings.HasPrefix(gesto, "s")
	x1, y1 := m.X+m.W, m.Y+m.H
	var dw, dh float64
	maxW, maxH := 1-m.X, 1-m.Y
	switch {
	case izquierda:
		dw, maxW = -dx, x1
	case derecha:
		dw = dx
	}
	switch {
	case arriba:
		dh, maxH = -dy, y1
	case abajo:
		dh = dy
	}
	w, h := m.W, m.H
	if proporcion > 0 && ancho > 0 && alto > 0 {
		r := proporcion * alto / ancho
		if math.Abs(dw) < math.Abs(dh*r) {
			dw = dh * r
		}
		w = acotar(m.W+dw, max(ladoMinimoMarco, ladoMinimoMarco*r), min(maxW, maxH*r))
		h = w / r
	} else {
		if izquierda || derecha {
			w = acotar(m.W+dw, ladoMinimoMarco, maxW)
		}
		if arriba || abajo {
			h = acotar(m.H+dh, ladoMinimoMarco, maxH)
		}
	}
	if izquierda {
		m.X = x1 - w
	}
	if arriba {
		m.Y = y1 - h
	}
	m.W, m.H = w, h
	return m
}
