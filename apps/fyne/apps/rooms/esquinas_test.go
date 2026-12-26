// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rooms

import (
	"testing"

	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
)

// TestLosSeparadoresDelHistorialSonEtiquetas: «Hoy» y «Nuevos mensajes»
// (`MessageView.tsx`) son etiquetas con la esquina de 4 (`rounded-sm`), no las píldoras
// de antes del 2026-12-20 (docs/design.md §4.3).
// VISTO EN ROJO (2026-12-20) con `tema.RadioPill`.
func TestLosSeparadoresDelHistorialSonEtiquetas(t *testing.T) {
	for _, acento := range []bool{false, true} {
		s := NuevoSeparador("Hoy", acento)
		test.WidgetRenderer(s)
		fondo := s.caja.Objetos()[0].(*canvas.Rectangle)
		if fondo.CornerRadius > tema.RadioSM {
			t.Errorf("acento %v: el separador tiene radio %v; quiero %v", acento, fondo.CornerRadius, tema.RadioSM)
		}
	}
}
