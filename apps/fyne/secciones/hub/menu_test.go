// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package hub

import (
	"testing"

	"fyne.io/fyne/v2"

	enlocal "git.sytue.eu/sytue/one/apps/fyne/local/apps/hub"
)

// TestElMenuNoRepiteLaMarca: los títulos de pantalla llevan « — Sytue One»; en el menú de
// la bandeja de Sytue One, no.
func TestElMenuNoRepiteLaMarca(t *testing.T) {
	for titulo, quiero := range map[string]string{
		"Notifications — Sytue One": "Notifications",
		"Sytue One — Home":          "Home",
		"Search in Sytue One":       "Search in Sytue One",
		"Welcome to Sytue":          "Welcome to Sytue",
		"Sytue One":                 "Sytue One",
	} {
		if got := etiquetaMenu(titulo); got != quiero {
			t.Errorf("etiquetaMenu(%q) = %q, quiero %q", titulo, got, quiero)
		}
	}
}

func TestBandejaConservaSalirYDetectaCambios(t *testing.T) {
	salir := fyne.NewMenuItem("Quit", nil)
	salir.IsQuit = true
	anteriores := []*fyne.MenuItem{
		fyne.NewMenuItem("Inicio", nil),
		fyne.NewMenuItemSeparator(),
		salir,
	}
	nuevos := enlocal.ConservarSalirBandeja([]*fyne.MenuItem{fyne.NewMenuItem("Inicio", nil)}, anteriores)
	if len(nuevos) != 3 || !nuevos[1].IsSeparator || !nuevos[2].IsQuit {
		t.Fatalf("ConservarSalirBandeja perdió el ítem Quit: %+v", nuevos)
	}
	if firmaMenuBandeja(nuevos) != firmaMenuBandeja(anteriores) {
		t.Fatalf("dos menús iguales dieron distinta firma: %q vs %q", firmaMenuBandeja(nuevos), firmaMenuBandeja(anteriores))
	}
	distintos := []*fyne.MenuItem{fyne.NewMenuItem("Notificaciones (2)", nil), fyne.NewMenuItemSeparator(), salir}
	if firmaMenuBandeja(distintos) == firmaMenuBandeja(anteriores) {
		t.Fatal("un cambio en los avisos sin leer no cambió la firma del menú")
	}
}
