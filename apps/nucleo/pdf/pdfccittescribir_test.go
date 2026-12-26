// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"math/rand"
	"testing"
)

// Lo que se escribe en G4 se lee igual, sea cual sea el ancho y lo largas que sean las rachas.
func TestComprimirCCITT(t *testing.T) {
	azar := rand.New(rand.NewSource(3)) //nolint:gosec // G404: datos de prueba.
	for _, w := range []int{1, 7, 8, 9, 63, 64, 65, 200, 1728, 2561, 2624, 5300} {
		for _, media := range []int{1, 3, 20, 400, 6000} { // lo que duran las rachas
			const h = 24
			fila := (w + 7) / 8
			pix := make([]byte, fila*h)
			for y := range h {
				if y%3 == 1 { // parecida a la de arriba, corrida
					copy(pix[y*fila:(y+1)*fila], pix[(y-1)*fila:])
					pix[y*fila] ^= 0x18 & (0xff << max(0, 8-w))
					continue
				}
				tinta := azar.Intn(2) == 0
				for x := 0; x < w; tinta = !tinta {
					for n := 1 + azar.Intn(2*media); n > 0 && x < w; n, x = n-1, x+1 {
						if !tinta {
							pix[y*fila+x/8] |= 0x80 >> (x % 8)
						}
					}
				}
			}
			g4 := comprimirCCITT(pix, w, h)
			leido, usados, err := descomprimirCCITTHasta(g4, parametrosCCITT{K: -1, Columnas: w, Filas: h, MaxFilas: h})
			if err != nil {
				t.Fatalf("%d de ancho y rachas de %d: %v", w, media, err)
			}
			for y := range h { // lo que sobra del último byte no es de la imagen
				resto := byte(0xff) << (8*fila - w)
				leido[(y+1)*fila-1] &= resto
				pix[(y+1)*fila-1] &= resto
			}
			if !bytes.Equal(leido, pix) || usados != len(g4) {
				t.Errorf("%d de ancho y rachas de %d: sale otra cosa, o sobran bytes (%d de %d)", w, media, usados, len(g4))
			}
		}
	}
}
