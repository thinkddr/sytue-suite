// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"testing"

	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
)

// TestLosFiltrosDelCorreoLlevanEsquina: los filtros de la lista (`MessageList.tsx`) son
// `rounded-control` en las dos formas, en el escritorio y en el teléfono. Fueron píldora
// —en Marco los de escritorio, en las dos formas los chips de categoría del teléfono—
// hasta el 2026-12-20 (docs/design.md §4.3; lo vigila `etiquetas-cuadradas.test.ts`).
// VISTO EN ROJO (2026-12-20) con los dos radios en píldora.
func TestLosFiltrosDelCorreoLlevanEsquina(t *testing.T) {
	t.Cleanup(tema.FormaDeLosGuardianes)
	for _, forma := range []string{"marco", "carril"} {
		tema.ElegirForma(forma)
		control := tema.Forma("radius-control")
		if r := radioBotonFiltro(); r != control {
			t.Errorf("%s: el filtro de escritorio tiene radio %v; quiero %v", forma, r, control)
		}
		chip := nuevoChipCategoriaIcono("Social", iconos.Usuarios, func() {})
		chip.Resize(chip.MinSize())
		r := test.WidgetRenderer(chip).(*chipCategoriaRenderer)
		r.Layout(chip.Size())
		if radio := r.fondo.Objetos()[0].(*canvas.Rectangle).CornerRadius; radio != control {
			t.Errorf("%s: el chip de categoría tiene radio %v; quiero %v", forma, radio, control)
		}
	}
}
