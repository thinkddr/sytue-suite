// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package diapos

import (
	"testing"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

func TestDiaposTiraInferiorEnTelefonoVerticalYProveedorMovil(t *testing.T) {
	defer ui.TactilDePrueba(true)()
	e, ctx, w := montar(t, conFormas)
	w.Resize(fyne.NewSize(390, 740))

	if !e.carril.tira {
		t.Fatal("en 390×740 vertical el carril debe estar en modo tira horizontal")
	}
	if e.carril.Position().Y <= 0 {
		t.Fatalf("la tira de diapositivas móvil debe ir ABAJO del escenario, Y=%g", e.carril.Position().Y)
	}
	if e.deslizZona.Position().Y != 0 {
		t.Fatalf("el escenario debe ir arriba en Y=0, obtuve %g", e.deslizZona.Position().Y)
	}

	if len(e.BotonesDockMovil(ctx)) == 0 {
		t.Fatal("Diapos debe aportar botones rápidos al dock móvil")
	}
	if e.PanelContextoMovil(ctx, func() {}) == nil || e.PanelInsertarMovil(ctx, func() {}) == nil {
		t.Fatal("Diapos debe aportar paneles móviles de diapositiva e inserción")
	}
}
