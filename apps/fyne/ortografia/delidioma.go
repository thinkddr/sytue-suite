// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build windows || (darwin && !ios)

package ortografia

import "strings"

// elQueTiene es cómo llama el sistema al idioma: el de su región, el que no dice ninguna, o el que
// haya de ese idioma, primero el del país que se llama como él.
func elQueTiene(hay []string, idioma string) string {
	base, _, _ := strings.Cut(idioma, "-")
	propia := base
	if suyas := deOtraRegion[base]; len(suyas) > 0 {
		propia = suyas[0]
	}
	mejor, nota := "", 0
	for _, x := range hay {
		n := normal(x)
		b, region, _ := strings.Cut(n, "-")
		var suya int
		switch {
		case b != base && (base != "nb" || b != "no"):
			continue
		case n == idioma:
			suya = 4
		case region == "":
			suya = 3
		case strings.EqualFold(region, propia):
			suya = 2
		default:
			suya = 1
		}
		if suya > nota {
			mejor, nota = x, suya
		}
	}
	return mejor
}
