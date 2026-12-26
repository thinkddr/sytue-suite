// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"math/rand/v2"
	"testing"
)

// decodificarRegionGenericaPixelAPixel es decodificarRegionGenerica como era,
// armando el contexto de cada píxel de cero con contextoGenerico: la
// referencia.
func decodificarRegionGenericaPixelAPixel(mq *decodificadorMQ, cx []contextoMQ, ancho, alto, plantilla int, at [][2]int, tpgdon bool, skip *mapaBits) *mapaBits {
	m := nuevoMapaBits(ancho, alto)
	ltp := false
	for y := 0; y < alto; y++ {
		if tpgdon {
			if mq.decodificar(&cx[contextoTPGD(plantilla)]) == 1 {
				ltp = !ltp
			}
			if ltp {
				if y > 0 {
					copy(m.px[y*ancho:(y+1)*ancho], m.px[(y-1)*ancho:y*ancho])
				}
				continue
			}
		}
		for x := 0; x < ancho; x++ {
			if skip != nil && skip.px[y*ancho+x] == 1 {
				continue
			}
			m.px[y*ancho+x] = mq.decodificar(&cx[contextoGenerico(m, x, y, plantilla, at)])
		}
	}
	return m
}

// TestRegionGenericaComoPixelAPixel: con datos al azar —el decodificador MQ
// saca bits de cualquier cosa—, las cuatro plantillas, píxeles adaptativos en
// cualquier sitio (también en la fila actual, delante, y fuera de la imagen),
// menos de los que pide la plantilla, línea típica y píxeles saltados, la
// región sale igual armando cada contexto de cero. VISTO EN ROJO: metiendo
// por la derecha de la ventana de y−1 el píxel de x+r1 y no el de x+1+r1,
// con la ventana de y−2 de la plantilla 1 un píxel más corta, sin leer los
// adaptativos y sin meter en la fila actual el píxel recién decodificado.
func TestRegionGenericaComoPixelAPixel(t *testing.T) {
	rnd := rand.New(rand.NewPCG(17, 3))
	for caso := range 600 {
		ancho, alto := 1+rnd.IntN(40), 1+rnd.IntN(30)
		plantilla := rnd.IntN(4)
		at := make([][2]int, rnd.IntN(5))
		for i := range at {
			at[i] = [2]int{rnd.IntN(17) - 8, -rnd.IntN(4)}
		}
		if rnd.IntN(2) == 0 && len(at) > 0 {
			at[0] = [2]int{rnd.IntN(3) - 4, 0} // a la izquierda en la misma fila
		}
		tpgdon := rnd.IntN(3) == 0
		var skip *mapaBits
		if rnd.IntN(4) == 0 {
			skip = nuevoMapaBits(ancho, alto)
			for i := range skip.px {
				skip.px[i] = uint8(rnd.IntN(2)) //nolint:gosec // G115: 0 o 1
			}
		}
		datos := make([]byte, 1+rnd.IntN(200))
		for i := range datos {
			datos[i] = byte(rnd.IntN(256))
		}
		got := decodificarRegionGenerica(nuevoMQ(datos), make([]contextoMQ, 1<<16), ancho, alto, plantilla, at, tpgdon, skip)
		quiero := decodificarRegionGenericaPixelAPixel(nuevoMQ(datos), make([]contextoMQ, 1<<16), ancho, alto, plantilla, at, tpgdon, skip)
		if !bytes.Equal(got.px, quiero.px) {
			t.Fatalf("caso %d (plantilla %d, %d×%d, at %v): la región no sale igual", caso, plantilla, ancho, alto, at)
		}
	}
}
