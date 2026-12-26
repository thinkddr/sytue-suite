// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package iconos

import "testing"

// TestElGrosorEncogeConElGrupo: una raya de `stroke-width="4"` dentro de un
// `<g transform="scale(0.5)">` mide 2 en el navegador, porque el grosor se pinta en el
// sistema del grupo. `oksvg` escala los puntos y no el grosor: sin la corrección salían
// 4 filas, y el estampador del glifo de PDF era una mancha.
func TestElGrosorEncogeConElGrupo(t *testing.T) {
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" width="24" height="24">` +
		`<g transform="scale(0.5)"><path d="M0 24H48" fill="none" stroke="#000" stroke-width="4"/></g></svg>`)
	img := rasteriza(svg, 24, 24)
	filas := 0
	for y := range 24 {
		if img.NRGBAAt(12, y).A > 127 {
			filas++
		}
	}
	if filas != 2 {
		t.Errorf("la raya ocupa %d filas; en el navegador, 2", filas)
	}
}

// TestLasRayasCrecenConElDibujo: un `stroke-dasharray="4 4"` en una rejilla de 24 pintada a
// 48 son rayas de 8 en el navegador, y en los dos caminos de un grupo que la heredan.
//
// VISTO EN ROJO (2026-12-22): sin escalarlas salían de 4, y en las miniaturas de Diapos el
// trazo discontinuo de una forma se veía casi continuo.
func TestLasRayasCrecenConElDibujo(t *testing.T) {
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" width="24" height="24">` +
		`<g fill="none" stroke="#000" stroke-width="2" stroke-linecap="butt" stroke-dasharray="4 4"><path d="M0 6H24"/><path d="M0 18H24"/></g></svg>`)
	img := rasteriza(svg, 48, 48)
	for _, y := range []int{12, 36} {
		cambios := 0
		for x := 1; x < 48; x++ {
			if (img.NRGBAAt(x, y).A > 127) != (img.NRGBAAt(x-1, y).A > 127) {
				cambios++
			}
		}
		if cambios != 5 { // tres rayas y tres huecos
			t.Errorf("la fila %d cambia %d veces y son 5", y, cambios)
		}
	}
}
