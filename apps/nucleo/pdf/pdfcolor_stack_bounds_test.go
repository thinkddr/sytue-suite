// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos
package pdf

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
)

func TestPostScriptStackOperandsBounded(t *testing.T) {
	for _, tc := range []struct {
		source string
		want   []float64
	}{
		{"1 2 3 3 1 roll", []float64{3, 1, 2}},
		{"1 2 3 3 -9223372036854775808 roll", []float64{3, 1, 2}},
		{"1 9223372036854775807 copy", []float64{1}},
		{"1 9223372036854775807 index", []float64{1}},
		{"1 2 3 9223372036854775807 1 roll", []float64{1, 2, 3}},
		{"1 2 3 3 NaN roll", []float64{1, 2, 3}},
		{"1 2 3 3 Inf roll", []float64{1, 2, 3}},
		{"1 9223372036854775807 bitshift", []float64{0}},
		{"8 -1 bitshift", []float64{4}},
		{"-1 -63 bitshift", []float64{1}},
		{"1 NaN bitshift", []float64{0}},
		{"1 Inf bitshift", []float64{0}},
		{"1 2 2 copy", []float64{1, 2, 1, 2}},
		{"1 2 0 index", []float64{1, 2, 2}},
		// idiv y mod truncan los reales, como PDFium y pdf.js: el tablero de
		// function_based_shading.pdf es `4 mul floor … 2 mod`.
		{"0.5 4 mul floor 0.25 4 mul floor add 2 mod", []float64{1}},
		{"7.9 2 idiv", []float64{3}},
		{"-7.5 2 mod", []float64{-1}},
		{"1 0.5 mod", []float64{}}, // 0,5 se trunca a 0: división por cero
		{"1 NaN mod", []float64{}},
		{"Inf 2 idiv", []float64{}},
	} {
		t.Run(tc.source, func(t *testing.T) {
			steps := 0
			stack := ejecutarPS(tokenizarPS([]byte(tc.source)), nil, &steps)
			got := make([]float64, len(stack))
			for i, value := range stack {
				got[i] = value.num
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("stack = %v; want %v", got, tc.want)
			}
		})
	}
}

// evaluarPS empieza con la pila en un array de 32: un programa que apila más,
// también dentro de un ifelse, sigue dando lo mismo, y una evaluación no deja
// nada para la siguiente.
func TestEvaluarPSConMasDe32Valores(t *testing.T) {
	var cuarenta strings.Builder
	for i := 1; i <= 40; i++ {
		fmt.Fprintf(&cuarenta, "%d ", i)
	}
	src := "{ 0.5 gt { " + cuarenta.String() + strings.Repeat("add ", 39) + "} { " +
		cuarenta.String() + "39 index } ifelse 7 }"
	f := &funcionPDF{tipo: 4, psTokens: tokenizarPS([]byte(src)), nSalida: 2}
	for range 3 {
		for _, c := range []struct {
			x    float64
			want []float64
		}{{0.7, []float64{820, 7}}, {0.2, []float64{1, 7}}} {
			if got := f.evaluarPS([]float64{c.x}); !reflect.DeepEqual(got, c.want) {
				t.Fatalf("evaluarPS(%v) = %v; quiero %v", c.x, got, c.want)
			}
		}
	}
}

// rotarPS da lo mismo que girar copiando, que es como estaba: el elemento k
// pasa a k+j, módulo n, con j positivo, negativo o mayor que n.
func TestRotarPSComoCopiando(t *testing.T) {
	for n := 1; n <= 9; n++ {
		for j := -2 * n; j <= 2*n; j++ {
			got := make([]valorPS, n)
			for k := range got {
				got[k] = valorPS{num: float64(k + 1)}
			}
			viejo := append([]valorPS(nil), got...)
			quiero := make([]valorPS, n)
			for k := range n {
				quiero[k] = viejo[((k-j)%n+n)%n]
			}
			rotarPS(got, j)
			if !reflect.DeepEqual(got, quiero) {
				t.Fatalf("n=%d j=%d: %v; quiero %v", n, j, got, quiero)
			}
		}
	}
	rotarPS(nil, 3)
}
