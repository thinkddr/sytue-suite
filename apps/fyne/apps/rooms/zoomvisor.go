// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rooms

// La ampliación del visor de imágenes, gemela de lib/visor.ts con los mismos casos
// (testdata/compartido.json).

// PasosZoom son las ampliaciones que ofrece el visor.
var PasosZoom = []float32{1, 1.5, 2, 3, 4, 6}

// ZoomSiguiente es el paso siguiente (1) o el anterior (-1) al de ahora, sin salirse.
func ZoomSiguiente(zoom float32, paso int) float32 {
	if paso > 0 {
		for _, z := range PasosZoom {
			if z > zoom {
				return z
			}
		}
		return PasosZoom[len(PasosZoom)-1]
	}
	out := PasosZoom[0]
	for _, z := range PasosZoom {
		if z < zoom {
			out = z
		}
	}
	return out
}

// AcotarArrastre es hasta dónde se puede arrastrar en un eje sin que se vea lo de fuera de
// la imagen.
func AcotarArrastre(d, ampliada, caja float32) float32 {
	tope := max(0, (ampliada-caja)/2)
	return min(tope, max(-tope, d))
}
