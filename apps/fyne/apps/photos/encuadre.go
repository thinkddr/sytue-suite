// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

// Encuadre es el trozo que se ve al comparar dos fotos: cuánto se amplía y hacia dónde.
// Va en FRACCIONES del hueco y no en píxeles, que es lo que lo hace el mismo en las dos
// aunque midan distinto. La web lo calcula igual (`lib/encuadre.ts`), con los mismos casos
// (`testdata/galeria.json`).
type Encuadre struct {
	// Z es la ampliación: 1 es la foto encajada en su hueco.
	Z, X, Y float64
}

// zoomMax es el tope de la ampliación.
const zoomMax = 8

var encajada = Encuadre{Z: 1}

// acotar no deja que el borde de la foto entre en el hueco: como mucho, lo que sobresale.
func (e Encuadre) acotar() Encuadre {
	m := (e.Z - 1) / 2
	return Encuadre{Z: e.Z, X: min(m, max(-m, e.X)), Y: min(m, max(-m, e.Y))}
}

func (e Encuadre) mover(dx, dy float64) Encuadre {
	return Encuadre{Z: e.Z, X: e.X + dx, Y: e.Y + dy}.acotar()
}

// ampliar por `k` deja quieto el punto (px, py), contado desde el centro del hueco.
func (e Encuadre) ampliar(k, px, py float64) Encuadre {
	z := min(zoomMax, max(1, e.Z*k))
	r := z / e.Z
	return Encuadre{Z: z, X: px - (px-e.X)*r, Y: py - (py-e.Y)*r}.acotar()
}
