// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rooms

import (
	"cmp"
	"slices"
	"strings"
)

// `#canal` en el texto de un mensaje, gemelo de lib/canalesCitados.ts con los mismos casos
// (testdata/compartido.json).
//
// El mensaje lleva solo lo que se escribió («#ventas»), sin identificador ni marca nueva.
// Es quien LEE quien lo vuelve enlace, y solo si ese canal está entre los suyos: a los
// demás se les queda en texto y no aprenden nada que no estuviera ya escrito.

// TrozoDeCanal es un trozo del texto; con Canal, el nombre del canal al que lleva.
type TrozoDeCanal struct{ Texto, Canal string }

// PartirCanales parte el texto en lo corriente y los canales de `nombres`, enteros y sin
// distinguir mayúsculas.
func PartirCanales(texto string, nombres []string) []TrozoDeCanal {
	if texto == "" {
		return nil
	}
	if len(nombres) == 0 || !strings.Contains(texto, "#") {
		return []TrozoDeCanal{{Texto: texto}}
	}
	// Los más largos primero: «#ventas-norte» no es «#ventas» y una cola.
	orden := make([][]rune, 0, len(nombres))
	for _, n := range nombres {
		if strings.TrimSpace(n) != "" {
			orden = append(orden, []rune(n))
		}
	}
	slices.SortStableFunc(orden, func(a, b []rune) int { return cmp.Compare(len(b), len(a)) })
	r := []rune(texto)
	var out []TrozoDeCanal
	ultimo := 0
	for i := 0; i < len(r); i++ {
		if r[i] != '#' || (i > 0 && (deNombre(r[i-1]) || strings.ContainsRune("#/&", r[i-1]))) {
			continue
		}
		for _, n := range orden {
			fin := i + 1 + len(n)
			if fin > len(r) || !strings.EqualFold(string(r[i+1:fin]), string(n)) ||
				(fin < len(r) && (deNombre(r[fin]) || r[fin] == '-')) {
				continue
			}
			if i > ultimo {
				out = append(out, TrozoDeCanal{Texto: string(r[ultimo:i])})
			}
			out = append(out, TrozoDeCanal{Texto: string(r[i:fin]), Canal: string(r[i+1 : fin])})
			ultimo, i = fin, fin-1
			break
		}
	}
	if ultimo < len(r) {
		out = append(out, TrozoDeCanal{Texto: string(r[ultimo:])})
	}
	return out
}
