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

// limites es hasta dónde llega el marco, a lo ancho y a lo alto: la foto, o una más a cada lado.
type limites [2]float64

var (
	soloLaFoto = limites{0, 1}
	masAlla    = limites{-1, 2}
)

// entero dice si el marco es la foto entera, con el margen de los redondeos: recortar por él no
// quita ni pone nada.
func (m Marco) entero() bool {
	return max(math.Abs(m.X), math.Abs(m.Y), math.Abs(m.W-1), math.Abs(m.H-1)) <= 0.001
}

// nada es un toque sin arrastrar, que no es un marco.
func (m Marco) nada() bool { return m.W < marcoNada || m.H < marcoNada }

// moverMarco aplica un gesto al marco del recorte: «mover» entero, o llevar uno de sus
// lados (n, s, e, o) o de sus esquinas (ne, no, se, so) dx y dy, en fracciones de la foto.
// El lado contrario no se mueve. Con proporción (en píxeles; 0, libre) crece por el eje que
// más se ha movido y se para donde toque su límite. La web hace lo mismo (`editor/marco.ts`),
// con los mismos casos (`testdata/marco-recorte.json`).
func moverMarco(m Marco, gesto string, dx, dy, proporcion, ancho, alto float64, l limites) Marco {
	if gesto == "mover" {
		m.X, m.Y = acotado(m.X+dx, l[0], l[1]-m.W), acotado(m.Y+dy, l[0], l[1]-m.H)
		return m
	}
	izquierda, derecha := strings.HasSuffix(gesto, "o"), strings.HasSuffix(gesto, "e")
	arriba, abajo := strings.HasPrefix(gesto, "n"), strings.HasPrefix(gesto, "s")
	x1, y1 := m.X+m.W, m.Y+m.H
	var dw, dh float64
	maxW, maxH := l[1]-m.X, l[1]-m.Y
	switch {
	case izquierda:
		dw, maxW = -dx, x1-l[0]
	case derecha:
		dw = dx
	}
	switch {
	case arriba:
		dh, maxH = -dy, y1-l[0]
	case abajo:
		dh = dy
	}
	w, h := m.W, m.H
	if proporcion > 0 && ancho > 0 && alto > 0 {
		r := proporcion * alto / ancho
		if math.Abs(dw) < math.Abs(dh*r) {
			dw = dh * r
		}
		w = acotado(m.W+dw, max(ladoMinimoMarco, ladoMinimoMarco*r), min(maxW, maxH*r))
		h = w / r
	} else {
		if izquierda || derecha {
			w = acotado(m.W+dw, ladoMinimoMarco, maxW)
		}
		if arriba || abajo {
			h = acotado(m.H+dh, ladoMinimoMarco, maxH)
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

// conAncho deja el marco con ese ancho en píxeles, sin moverlo de su centro si cabe; con proporción,
// el alto lo sigue. conAlto, lo mismo con el alto (`conLado` en `editor/marco.ts`, con los casos de
// `testdata/marco-medida.json`).
func (m Marco) conAncho(px, proporcion, ancho, alto float64, l limites) Marco {
	h := m.H
	if proporcion > 0 && alto > 0 {
		h = px / proporcion / alto
	}
	return m.enSuCentro(px/ancho, h, proporcion > 0, l)
}

func (m Marco) conAlto(px, proporcion, ancho, alto float64, l limites) Marco {
	w := m.W
	if proporcion > 0 && ancho > 0 {
		w = px * proporcion / ancho
	}
	return m.enSuCentro(w, px/alto, proporcion > 0, l)
}

// enSuCentro lo deja midiendo eso, o lo que quepa; `junto`, sin cambiarle la forma.
func (m Marco) enSuCentro(w, h float64, junto bool, l limites) Marco {
	if math.IsInf(w, 0) || math.IsInf(h, 0) || math.IsNaN(w) || math.IsNaN(h) { // aún no hay foto
		return m
	}
	cabe := l[1] - l[0]
	if junto {
		k := min(1, cabe/w, cabe/h)
		w, h = w*k, h*k
	}
	w, h = min(cabe, w), min(cabe, h)
	return Marco{
		X: acotado(m.X+(m.W-w)/2, l[0], l[1]-w),
		Y: acotado(m.Y+(m.H-h)/2, l[0], l[1]-h),
		W: w, H: h,
	}
}

// encogida es a cuánto se ve la foto para que quepa alrededor un marco que se sale de ella: el sitio
// que pide el lado por el que más asoma, y un cuarto más para poder tirar.
func (m Marco) encogida() float64 {
	return 1 / (1 + 2*(max(0, -m.X, -m.Y, m.X+m.W-1, m.Y+m.H-1)+0.25))
}

// deLaFoto es lo que queda del marco dentro de ella, o entera si no queda nada.
func (m Marco) deLaFoto() Marco {
	x, y := max(0, m.X), max(0, m.Y)
	w, h := min(1, m.X+m.W)-x, min(1, m.Y+m.H)-y
	if w <= 0 || h <= 0 {
		return marcoEntero
	}
	return Marco{X: x, Y: y, W: w, H: h}
}
