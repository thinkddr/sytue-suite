// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"image"
	"math/rand/v2"
	"slices"
	"testing"
)

// acumularTramosParImparUnoAUno es acumularTramosParImpar de antes, que sumaba
// los píxeles enteros de cada tramo uno a uno: la referencia.
func acumularTramosParImparUnoAUno(fila []uint16, xs []float32, ox float32, w int) {
	wf := float32(w)
	for k := 0; k+1 < len(xs); k += 2 {
		xL := max(xs[k]-ox, 0)
		xR := min(xs[k+1]-ox, wf)
		if xR <= xL {
			continue
		}
		i0, i1 := int(xL), int(xR)
		if i0 == i1 {
			if i0 >= 0 && i0 < w {
				fila[i0] += uint16((xR-xL)*255 + 0.5)
			}
			continue
		}
		if i0 >= 0 && i0 < w {
			fila[i0] += uint16((float32(i0+1)-xL)*255 + 0.5)
		}
		for ix := max(i0+1, 0); ix < min(i1, w); ix++ {
			fila[ix] += 255
		}
		if i1 >= 0 && i1 < w && xR > float32(i1) {
			fila[i1] += uint16((xR-float32(i1))*255 + 0.5)
		}
	}
}

// TestTramosParImparComoUnoAUno: con los píxeles enteros apuntados en dif y
// sumados al final, las ocho sublíneas de una fila dan la misma cobertura que
// sumándolos uno a uno, con tramos que se salen por los dos lados, de menos de
// un píxel, en el mismo píxel y con un corte suelto al final.
func TestTramosParImparComoUnoAUno(t *testing.T) {
	rnd := rand.New(rand.NewPCG(13, 7))
	for caso := range 3000 {
		w := 1 + rnd.IntN(120)
		ox := float32(rnd.IntN(80) - 40)
		quiero := make([]uint16, w)
		fila := make([]uint16, w)
		dif := make([]int32, w+1)
		lo, hi := w, 0
		for range 8 {
			xs := make([]float32, rnd.IntN(12))
			for i := range xs {
				switch rnd.IntN(4) {
				case 0:
					xs[i] = ox + float32(rnd.IntN(w+1)) // en el borde de un píxel
				default:
					xs[i] = ox - 20 + rnd.Float32()*float32(w+40)
				}
			}
			if len(xs) > 1 && rnd.IntN(4) == 0 {
				xs[1] = xs[0] + rnd.Float32()*0.9 // dentro de un píxel
			}
			slices.Sort(xs)
			acumularTramosParImparUnoAUno(quiero, xs, ox, w)
			l, h := acumularTramosParImpar(fila, dif, xs, ox, w)
			lo, hi = min(lo, l), max(hi, h)
		}
		var lleno int32
		for ix := range fila {
			lleno += dif[ix]
			if got := fila[ix] + uint16(lleno); got != quiero[ix] {
				t.Fatalf("caso %d, píxel %d de %d: %d, uno a uno %d", caso, ix, w, got, quiero[ix])
			}
			// Lo que queda fuera del tramo que dice haber tocado, intacto.
			if (ix < lo || ix >= hi) && (fila[ix] != 0 || dif[ix] != 0) {
				t.Fatalf("caso %d: tocó el píxel %d fuera de [%d, %d)", caso, ix, lo, hi)
			}
		}
	}
}

// TestMascaraParImparComoUnoAUno: la máscara entera de polígonos al azar, que
// se cruzan y se salen de la caja, sale igual que sumando uno a uno, fila a
// fila.
func TestMascaraParImparComoUnoAUno(t *testing.T) {
	rnd := rand.New(rand.NewPCG(21, 4))
	r := &rasterizador{}
	for caso := range 300 {
		caja := image.Rect(rnd.IntN(20)-10, rnd.IntN(20)-10, 0, 0)
		caja.Max = caja.Min.Add(image.Pt(1+rnd.IntN(90), 1+rnd.IntN(90)))
		// La mitad de las veces, polígonos pequeños dentro de una caja grande:
		// filas en blanco y filas con lo pintado en un trozo.
		margen, escala := float32(15), float32(1)
		if caso%2 == 1 {
			margen, escala = -float32(caja.Dx()+caja.Dy())/8, 0.25
		}
		subs := make([][]punto, 1+rnd.IntN(3))
		for i := range subs {
			subs[i] = make([]punto, 2+rnd.IntN(7))
			ox := float32(caja.Min.X) - margen + rnd.Float32()*float32(caja.Dx())*(1-escala)
			oy := float32(caja.Min.Y) - margen + rnd.Float32()*float32(caja.Dy())*(1-escala)
			for j := range subs[i] {
				subs[i][j] = punto{
					x: ox + rnd.Float32()*(float32(caja.Dx())+2*margen)*escala,
					y: oy + rnd.Float32()*(float32(caja.Dy())+2*margen)*escala,
				}
			}
		}
		got := r.mascaraParImpar(subs, caja)
		w := caja.Dx()
		aristas := recogerAristasParImpar(subs, float32(caja.Min.Y), float32(caja.Max.Y))
		fila := make([]uint16, w)
		for y := caja.Min.Y; y < caja.Max.Y; y++ {
			clear(fila)
			for sub := range 8 {
				ys := float32(y) + (float32(sub)+0.5)*0.125
				acumularTramosParImparUnoAUno(fila, interseccionesParImpar(aristas, ys, nil), float32(caja.Min.X), w)
			}
			for ix, acc := range fila {
				if q, g := uint8(min((acc+4)>>3, 255)), got.Pix[(y-caja.Min.Y)*w+ix]; g != q {
					t.Fatalf("caso %d, píxel (%d, %d): %d, uno a uno %d", caso, caja.Min.X+ix, y, g, q)
				}
			}
		}
	}
}
