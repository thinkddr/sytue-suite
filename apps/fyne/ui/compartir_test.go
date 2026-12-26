// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/nucleo/sistema/escritorio"
)

// TestCompartirCuelgaDeQuienLoPide: en tanto por uno, que con el texto agrandado un punto de
// Fyne no es uno del sistema; y si ya no está en la ventana, en el centro. VISTO EN ROJO dando
// los puntos de Fyne.
func TestCompartirCuelgaDeQuienLoPide(t *testing.T) {
	o := layout.NewSpacer()
	w := test.NewTempWindow(t, container.NewWithoutLayout(o))
	w.SetPadded(false)
	w.Resize(fyne.NewSize(400, 200))
	o.Resize(fyne.NewSize(100, 50))
	o.Move(fyne.NewPos(200, 100))
	if got, want := anclaDe(o), (escritorio.Ancla{X: 0.5, Y: 0.5, Ancho: 0.25, Alto: 0.25}); got != want {
		t.Errorf("cuelga de %v, y se esperaba %v", got, want)
	}
	w.SetContent(container.NewWithoutLayout())
	if got, want := anclaDe(o), (escritorio.Ancla{X: 0.5, Y: 0.5}); got != want {
		t.Errorf("sin él, cuelga de %v", got)
	}
}
