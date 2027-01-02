// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rico

import (
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
)

// comoUnNavegador es la regla escrita sin atajos: junta los blancos de varios trozos
// seguidos de una misma línea, runa a runa.
func comoUnNavegador(trozos []string) (salen []string, espacio bool) {
	texto, tras := false, false
	for _, t := range trozos {
		var b strings.Builder
		for _, r := range t {
			if strings.ContainsRune(" \t\n\r\f", r) {
				if texto && !tras {
					b.WriteByte(' ')
					tras = true
				}
				continue
			}
			texto, tras = true, false
			b.WriteRune(r)
		}
		if b.Len() > 0 {
			salen = append(salen, b.String())
		}
	}
	return salen, tras
}

// TestAplanarSinCopiar: el texto que ya está como debe se queda con el del nodo, sin
// rehacerlo; el atajo tiene que dar lo mismo que la regla en cualquier combinación.
//
// VISTO EN ROJO con el atajo mirando solo los blancos de dentro del trozo (sin conTexto ni
// trasEspacio).
func TestAplanarSinCopiar(t *testing.T) {
	azar := rand.New(rand.NewPCG(1, 2))
	piezas := []string{" ", " ", "a", "b", "é", "\u00a0", "\n", "\t", "漢", "\xff"}
	for range 20000 {
		trozos := make([]string, 1+azar.IntN(4))
		for i := range trozos {
			for range azar.IntN(5) {
				trozos[i] += piezas[azar.IntN(len(piezas))]
			}
		}
		a := aplanador{}
		for _, s := range trozos {
			a.texto(s, Estilo{}, nil)
		}
		salen := make([]string, 0, len(a.tramos))
		for _, tr := range a.tramos {
			salen = append(salen, tr.Texto)
		}
		if quiero, tras := comoUnNavegador(trozos); !slices.Equal(salen, quiero) || a.trasEspacio != tras {
			t.Fatalf("%q: sale %q (acaba en espacio: %v) y no %q (%v)", trozos, salen, a.trasEspacio, quiero, tras)
		}
	}
}
