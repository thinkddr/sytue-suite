// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package docus

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// TestLasFilasDeLosPanelesDeDocusLleganA44ConElDedo: la mención de quien no tiene nombre y la
// fuente de una sola línea, las dos más bajas de su lista. Con el ratón, como estaban.
//
// EN ROJO (deducido leyendo, sin ejecutar) con el alto de su texto: 24 y 26 px.
func TestLasFilasDeLosPanelesDeDocusLleganA44ConElDedo(t *testing.T) {
	test.NewTempApp(t)
	filas := []fyne.CanvasObject{
		&opcionMencion{p: api.Miembro{Email: "ana@x.es"}},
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
