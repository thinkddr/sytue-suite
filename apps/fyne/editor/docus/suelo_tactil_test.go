// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package docus

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// TestLasFilasDeLosPanelesDeDocusLleganA44ConElDedo: la fuente de una sola línea, la más baja de su
// lista. Con el ratón, como estaba.
//
// EN ROJO (deducido leyendo, sin ejecutar) con el alto de su texto: 26 px.
func TestLasFilasDeLosPanelesDeDocusLleganA44ConElDedo(t *testing.T) {
	test.NewTempApp(t)
	filas := []fyne.CanvasObject{
		nuevaFilaDoble("Sin título", "", 240, "Editar", nil),
	}
	for _, f := range filas {
		if h := f.MinSize().Height; h >= ui.SueloTactilBarra {
			t.Errorf("con el ratón, %T mide %v", f, h)
		}
	}
	defer ui.TactilDePrueba(true)()
	for _, f := range filas {
		if h := f.MinSize().Height; h < ui.SueloTactilBarra {
			t.Errorf("con el dedo, %T mide %v", f, h)
		}
	}
}
