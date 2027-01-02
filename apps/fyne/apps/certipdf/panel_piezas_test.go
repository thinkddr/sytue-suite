// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"testing"

	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// Las pestañas del panel miden 44 con el dedo, con el rótulo en medio; con ratón, lo de la web.
func TestLasPestanasDelPanelConElDedo(t *testing.T) {
	alto := func() (caja, rotulo float32) {
		p := nuevaPestanaPanel("Páginas", 3, true, nil)
		p.Resize(p.MinSize())
		return p.Size().Height, test.WidgetRenderer(p).(*pestanaPanelRenderer).rotulo.Position().Y
	}
	conRaton, arriba := alto()
	if quiero := tema.Texto2XS.Linea + 2*pestanaPY + subrayadoPestana; conRaton != quiero {
		t.Errorf("con ratón mide %v; en la web, %v", conRaton, quiero)
	}
	defer ui.TactilDePrueba(true)()
	conDedo, baja := alto()
	if conDedo < 44 || baja-arriba != (conDedo-conRaton)/2 {
		t.Errorf("con el dedo mide %v y el rótulo baja %v", conDedo, baja-arriba)
	}
}
