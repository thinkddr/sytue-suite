// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"image"
	"math/rand/v2"
	"slices"
	"testing"
)

// Una imagen RGB de 8 bits sin /Decode copia sus bytes de tres en tres, y sale
// lo mismo que pedir el color de cada píxel: con filas que traen bytes de más y
// con el flujo cortado en cualquier sitio, también a mitad de un píxel, donde
// lo que falta cuenta como cero. Con /SMask, la opacidad de cada píxel es la
// de valor, fila a fila: con la máscara más pequeña, igual, sin anchura o
// corta, y opaca si es mayor que la imagen. Una en gris, que no va directa, da
// la misma opacidad.
func TestMuestrasRGBDirectasComoUnaAUna(t *testing.T) {
	rnd := rand.New(rand.NewPCG(24, 8))
	for caso := range 600 {
		ancho, alto := 1+rnd.IntN(40), 1+rnd.IntN(5)
		gris := caso%5 == 4
		nc, ec := 3, espacioRGB
		if gris {
			nc, ec = 1, espacioGris
		}
		porFila := nc * ancho
		if caso%3 == 1 {
			porFila += 1 + rnd.IntN(4)
		}
		datos := make([]byte, porFila*alto)
		for i := range datos {
			datos[i] = byte(rnd.IntN(256))
		}
		if caso%2 == 0 {
			// Sin capacidad de más, como un flujo leído del fichero: con ella,
			// leer más allá del final no se notaba.
			datos = slices.Clip(datos[:rnd.IntN(len(datos)+1)])
		}
		var alfa *mascaraAlfa
		if caso >= 300 {
			alfa = &mascaraAlfa{ancho: 1 + rnd.IntN(ancho), alto: 1 + rnd.IntN(alto)}
			switch caso % 7 {
			case 0:
				alfa.ancho = 0
			case 1:
				alfa.ancho, alfa.alto = ancho+rnd.IntN(3), alto+1
			case 2:
				alfa.ancho, alfa.alto = ancho, alto
			}
			alfa.datos = make([]byte, max(alfa.ancho, 0)*alfa.alto)
			for i := range alfa.datos {
				alfa.datos[i] = byte(rnd.IntN(256))
			}
			if caso%11 == 0 {
				alfa.datos = alfa.datos[:rnd.IntN(len(alfa.datos)+1)]
			}
		}
		px := nuevosPixelesDeMuestras(ec, nil, nc, 8, ancho*alto)
		if px.directo == gris {
			t.Fatalf("gris %v y directo %v", gris, px.directo)
		}
		got := image.NewNRGBA(image.Rect(0, 0, ancho, alto))
		pintarMuestras(got, datos, px, false, 8*nc, porFila, alfa)

		quiero := image.NewNRGBA(got.Rect)
		ref := nuevosPixelesDeMuestras(ec, nil, nc, 8, ancho*alto)
		for y := range alto {
			for x := range ancho {
				r, g, b := ref.color(datos, (y*porFila+nc*x)*8)
				a := byte(255)
				if alfa != nil && !alfa.mayorQue(ancho, alto) {
					a = alfa.valor(x, y, ancho, alto)
				}
				o := y*quiero.Stride + 4*x
				quiero.Pix[o], quiero.Pix[o+1], quiero.Pix[o+2], quiero.Pix[o+3] = r, g, b, a
			}
		}
		if !bytes.Equal(got.Pix, quiero.Pix) {
			t.Fatalf("caso %d: %d×%d, %d bytes por fila, %d bytes: distinto de píxel a píxel",
				caso, ancho, alto, porFila, len(datos))
		}
	}
}
