// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

import "git.sytue.eu/sytue/one/apps/fyne/tema"

// anchoSelectorFranja es el `max-w-40`.
var anchoSelectorFranja = tema.Espacio(40)

// NuevoSelectorDeFranja es el `<select>` pequeño de una franja o de la cinta (`SelectorDeFranja` de
// `pdf/Franja.tsx`): `rounded-md border px-2 py-1 text-xs`.
func NuevoSelectorDeFranja(rotulo string, opciones []string, elegida int, f func(int)) *Selector {
	s := NuevoSelector(opciones, f)
	s.Elegida, s.Rotulo = max(elegida, 0), rotulo
	campo := CampoPropio{MargenX: tema.Espacio(2), MargenY: tema.Espacio(1), Texto: tema.TextoXS, Borde: "border", Radio: tema.RadioMD}
	s.Propio = &SelectorPropio{Campo: campo, Alto: SueloTactil(AltoSelectNativoXS)}
	if s.MinSize().Width > anchoSelectorFranja {
		s.Ancho = anchoSelectorFranja
	}
	return s
}
