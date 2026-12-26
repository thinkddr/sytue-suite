// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calendario

import (
	"testing"

	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
)

// TestLosFiltrosDeLaAgendaLlevanEsquina: los filtros de la agenda (`CalendarGrid.tsx`)
// son `rounded-control`, no las píldoras de antes del 2026-12-20 (docs/design.md §4.3;
// lo vigila `etiquetas-cuadradas.test.ts` en la web).
// VISTO EN ROJO (2026-12-20) con el radio de la mitad del alto.
func TestLosFiltrosDeLaAgendaLlevanEsquina(t *testing.T) {
	t.Cleanup(tema.FormaDeLosGuardianes)
	for _, forma := range []string{"marco", "carril"} {
		tema.ElegirForma(forma)
		for _, activa := range []bool{false, true} {
			f := nuevaPildoraFiltroAgenda("all", "Todo", iconos.Ninguno, activa, func() {})
			f.Resize(f.MinSize())
			r := test.WidgetRenderer(f).(*pildoraFiltroRenderer)
			r.Layout(f.Size())
			fondo := r.caja.Objetos()[0].(*canvas.Rectangle)
			if control := tema.Forma("radius-control"); fondo.CornerRadius > control {
				t.Errorf("%s (activa %v): el filtro tiene radio %v; quiero el de control, %v",
					forma, activa, fondo.CornerRadius, control)
			}
		}
	}
}
