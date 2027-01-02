// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package azar

import (
	"math"
	"testing"
)

// TestElAzarSeReparte: es el mismo siempre, llena de 0 a 1 por igual y no se parece al de al
// lado ni al de otra semilla.
//
// VISTO EN ROJO (2026-12-28): sin las dos vueltas de mezclar, el de al lado sigue al primero.
func TestElAzarSeReparte(t *testing.T) {
	const n = 200
	if En(3, -7, 5) != En(3, -7, 5) { //nolint:staticcheck // justo eso
		t.Error("cambia de una vez a otra")
	}
	var cajas [10]int
	var media, conElDeAlLado, conOtraSemilla float64
	for i := range n {
		for j := range n {
			v := En(i-n/2, j-n/2, 1)
			if v < 0 || v > 1 {
				t.Fatalf("da %v", v)
			}
			cajas[min(9, int(10*v))]++
			media += v / (n * n)
			conElDeAlLado += 12 * (v - 0.5) * (En(i-n/2+1, j-n/2, 1) - 0.5) / (n * n)
			conOtraSemilla += 12 * (v - 0.5) * (En(i-n/2, j-n/2, 2) - 0.5) / (n * n)
		}
	}
	for i, k := range cajas {
		if k < n*n/10*9/10 || k > n*n/10*11/10 {
			t.Errorf("entre %d y %d décimas hay %d de %d", i, i+1, k, n*n)
		}
	}
	if math.Abs(media-0.5) > 0.01 || math.Abs(conElDeAlLado) > 0.03 || math.Abs(conOtraSemilla) > 0.03 {
		t.Errorf("la media es %.3f y se parecen %.3f y %.3f", media, conElDeAlLado, conOtraSemilla)
	}
}

// VISTO EN ROJO (2026-12-28): con `suave` siendo una recta, la cuesta salta en los enteros.
func TestPerlinNoSalta(t *testing.T) {
	const paso = 1.0 / 64
	minimo, maximo := 1.0, -1.0
	cuesta := func(x, y float64) float64 { return (Perlin(x+paso/8, y, 3) - Perlin(x-paso/8, y, 3)) / (paso / 4) }
	for i := range 64 * 20 {
		x, y := float64(i)*paso-10, float64(i)*paso*0.37
		v := Perlin(x, y, 3)
		minimo, maximo = min(minimo, v), max(maximo, v)
		if d := math.Abs(cuesta(x+paso, y) - cuesta(x, y)); d > 0.35 {
			t.Fatalf("en %v la cuesta cambia %v", x, d)
		}
	}
	if minimo > -0.4 || maximo < 0.4 || minimo < -1 || maximo > 1 {
		t.Errorf("va de %v a %v", minimo, maximo)
	}
	for i := range 30 {
		if v := Perlin(float64(i-15), float64(2*i-9), 1); v != 0 {
			t.Errorf("en un entero da %v", v)
		}
		if v := Nubes(float64(i)*0.31, float64(i)*0.17, 6, 0.5, 9); v < 0 || v > 1 || v != Nubes(float64(i)*0.31, float64(i)*0.17, 6, 0.5, 9) {
			t.Errorf("las nubes dan %v", v)
		}
	}
	if Nubes(0.3, 0.4, 1, 0.5, 1) == Nubes(0.3, 0.4, 4, 0.5, 1) {
		t.Error("más octavas no cambian nada")
	}
}
