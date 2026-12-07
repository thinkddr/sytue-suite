// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package paralelo

import (
	"sync/atomic"
	"testing"
)

// Cada i de 0 a n-1 se llama exactamente una vez, también con más trabajo que núcleos y
// con uno o ninguno, y Repartir no vuelve antes de que acaben todas.
//
// VISTO EN ROJO: repartiendo desde 1 en vez de 0 («n=2: i=0 llamado 0 veces»), y
// volviendo sin esperar a los que trabajan («n=2: i=1 llamado 0 veces»).
func TestRepartirLlamaACadaUnoUnaVez(t *testing.T) {
	for _, n := range []int{0, 1, 2, 7, 1000} {
		veces := make([]atomic.Int32, n)
		Repartir(n, func(i int) { veces[i].Add(1) })
		for i := range veces {
			if v := veces[i].Load(); v != 1 {
				t.Fatalf("n=%d: i=%d llamado %d veces", n, i, v)
			}
		}
	}
}
