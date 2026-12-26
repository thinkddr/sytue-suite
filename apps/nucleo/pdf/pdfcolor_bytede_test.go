// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"math"
	"math/rand/v2"
	"testing"
)

// byteDeConRound es byteDe como era, con math.Round: la referencia.
func byteDeConRound(v float64) byte {
	x := int(math.Round(acotar01(v) * 255))
	return byte(x & 0xFF)
}

// TestByteDeComoMathRound: el redondeo sin math.Round da lo mismo en cada
// mitad exacta y a un ulp de ella, en los extremos, fuera de [0, 1] y al azar.
// VISTO EN ROJO: con > 0.5 en lugar de >= 0.5 y redondeando hacia el par.
func TestByteDeComoMathRound(t *testing.T) {
	var casos []float64
	for k := range 256 {
		for _, x := range []float64{float64(k), float64(k) + 0.5} {
			casos = append(casos, x/255, math.Nextafter(x, -1)/255, math.Nextafter(x, 300)/255)
			// Los que dan justo x al multiplicar por 255, desde arriba y abajo.
			v := x / 255
			for range 3 {
				casos = append(casos, v)
				v = math.Nextafter(v, 2)
			}
			v = x / 255
			for range 3 {
				v = math.Nextafter(v, -1)
				casos = append(casos, v)
			}
		}
	}
	casos = append(casos, 0, 1, math.Copysign(0, -1), -1e-300, 1+1e-12, -5, 7, math.Inf(1), math.Inf(-1), math.NaN(),
		0.5/255, math.Nextafter(0.5/255, 0), 0.49999999999999994/255)
	rnd := rand.New(rand.NewPCG(1, 2))
	for range 200000 {
		casos = append(casos, rnd.Float64()*1.2-0.1)
	}
	for _, v := range casos {
		if got, want := byteDe(v), byteDeConRound(v); got != want {
			t.Fatalf("byteDe(%v) = %d, con math.Round %d", v, got, want)
		}
	}
}
