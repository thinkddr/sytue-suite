// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

// AnchoHoja es el ancho útil del armazón, sin el menú.
// menu y carril son sus anchos naturales; cero indica que esa navegación no existe.
// En ventana estrecha (< 768) el menú pasa a cajón superpuesto y la hoja ocupa todo el
// ancho disponible. Las apps que deben medir sus párrafos antes de Layout usan la misma
// cuenta que el propio armazón.
func AnchoHoja(ventana, menu, carril float32) float32 {
	ocupado := float32(0)
	switch {
	case ventana < Estrecho:
	case carril > 0:
		ocupado = carril
	case menu > 0:
		ocupado = menu
	}
	return max(ventana-ocupado, 0)
}

// AcotarAnchoPanel reserva el mínimo del detalle sin perder la preferencia de ancho
// de la lista. El armazón y las mediciones previas de sus apps comparten el límite.
func AcotarAnchoPanel(ancho, hoja float32) float32 {
	return max(AnchoPanelMinimo, min(ancho, hoja-AnchoContenidoMinimo))
}
