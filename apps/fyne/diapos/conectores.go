// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package diapos

import "git.sytue.eu/sytue/one/apps/nucleo/office/figuras"

// Los conectores de una diapositiva: el trazado y su SVG están en `office/figuras`. Se
// recalculan al pintar desde la posición actual de las cajas ancladas.

// rutasConectores resuelve los extremos contra las cajas (en px del escenario) y traza
// cada conector.
func rutasConectores(con []Conector, cajas []Caja, sh float64) []figuras.ConectorTrazado {
	rects := make(map[string]figuras.Rect, len(cajas))
	for _, c := range cajas {
		rects[c.ID] = figuras.RectDe(c.X, c.Y, c.W, c.H, sh)
	}
	return figuras.Trazar(con, rects, sh)
}

func svgConectores(con []Conector, cajas []Caja, sh float64, tinta, elegido, acento string) []byte {
	return figuras.SVGConectores(rutasConectores(con, cajas, sh), sh, tinta, elegido, acento)
}
