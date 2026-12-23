// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"math/rand/v2"
	"testing"
)

// TestPremultiplicarFilaNRGBAComoDraw: la fila premultiplicada sale con los
// mismos bytes que draw.Draw con draw.Src, con alfas de 0, de 255 y de en
// medio, y la reducción por bloques de una NRGBA con transparencia, igual que
// cuando cada fila pasaba por draw.Draw. VISTO EN ROJO: copiando sin más el
// píxel de alfa 0 y redondeando la cuenta en vez de quedarse con el byte alto.
func TestPremultiplicarFilaNRGBAComoDraw(t *testing.T) {
	rnd := rand.New(rand.NewPCG(5, 8))
	for caso := range 400 {
		ancho := 1 + rnd.IntN(70)
		src := image.NewNRGBA(image.Rect(-3, 2, ancho-3, 3))
		for i := range src.Pix {
			src.Pix[i] = byte(rnd.IntN(256))
		}
		for i := 3; i < len(src.Pix); i += 4 {
			switch rnd.IntN(3) {
			case 0:
				src.Pix[i] = 0
			case 1:
				src.Pix[i] = 0xff
			}
		}
		quiero := image.NewRGBA(image.Rect(0, 0, ancho, 1))
		draw.Draw(quiero, quiero.Rect, src, src.Rect.Min, draw.Src)
		got := make([]byte, 4*ancho)
		premultiplicarFilaNRGBA(got, src.Pix)
		if !bytes.Equal(got, quiero.Pix) {
			t.Fatalf("caso %d: %v, draw.Draw %v", caso, got, quiero.Pix)
		}
	}
	for caso := range 60 {
		w, h := 1+rnd.IntN(40), 1+rnd.IntN(40)
		src := image.NewNRGBA(image.Rect(2, -5, 2+w, -5+h))
		for i := range src.Pix {
			src.Pix[i] = byte(rnd.IntN(256))
		}
		src.Pix[3] = 0x80 // con transparencia: no va por el camino de la opaca
		fx, fy := 1+rnd.IntN(5), 1+rnd.IntN(5)
		got := reducirPorBloques(src, fx, fy)
		// La referencia: la misma imagen ya premultiplicada por draw.Draw, que
		// reducirPorBloques suma sin convertir.
		rgba := image.NewRGBA(src.Rect)
		draw.Draw(rgba, rgba.Rect, src, src.Rect.Min, draw.Src)
		quiero := reducirPorBloques(rgba, fx, fy)
		if !bytes.Equal(got.Pix, quiero.Pix) || got.Rect != quiero.Rect {
			t.Fatalf("caso %d (%d×%d, bloques %d×%d): no sale como con draw.Draw", caso, w, h, fx, fy)
		}
	}
}

// imagenDeEstarcidoMuestraAMuestra es imagenDeEstarcido como era, sin
// degradado: muestra a muestra y con SetNRGBA. La referencia.
func imagenDeEstarcidoMuestraAMuestra(datos []byte, ancho, alto int, invertir bool, c color.NRGBA) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, ancho, alto))
	porFila := (ancho + 7) / 8
	for y := 0; y < alto; y++ {
		for x := 0; x < ancho; x++ {
			idx := y*porFila + x/8
			if idx >= len(datos) {
				break
			}
			pinta := (datos[idx]>>uint(7-x%8))&1 == 0
			if invertir {
				pinta = !pinta
			}
			if pinta {
				img.SetNRGBA(x, y, c)
			}
		}
	}
	return img
}

// TestImagenDeEstarcidoComoMuestraAMuestra: con bytes enteros en blanco que se
// saltan, el último incompleto de cada fila, /Decode invertido y datos que se
// acaban antes de la última fila, la máscara sale igual que muestra a muestra.
// VISTO EN ROJO: saltando el byte antes de invertirlo y saltando uno de más.
func TestImagenDeEstarcidoComoMuestraAMuestra(t *testing.T) {
	rnd := rand.New(rand.NewPCG(9, 4))
	for caso := range 500 {
		ancho, alto := 1+rnd.IntN(40), 1+rnd.IntN(12)
		datos := make([]byte, max(0, (ancho+7)/8*alto-rnd.IntN(3)))
		for i := range datos {
			switch rnd.IntN(4) {
			case 0:
				datos[i] = 0xff
			case 1:
				datos[i] = 0
			default:
				datos[i] = byte(rnd.IntN(256))
			}
		}
		invertir := rnd.IntN(2) == 0
		c := color.NRGBA{R: byte(rnd.IntN(256)), G: byte(rnd.IntN(256)), B: byte(rnd.IntN(256)), A: 255}
		got := imagenDeEstarcido(datos, ancho, alto, invertir, c, nil, matriz{})
		quiero := imagenDeEstarcidoMuestraAMuestra(datos, ancho, alto, invertir, c)
		if !bytes.Equal(got.Pix, quiero.Pix) {
			t.Fatalf("caso %d (%d×%d, invertir %v): no sale igual", caso, ancho, alto, invertir)
		}
	}
}
