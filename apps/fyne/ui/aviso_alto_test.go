// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

import (
	"testing"

	"fyne.io/fyne/v2/test"
)

// TestUnAvisoEnLineaCreceConSuTexto: Notes pone el aviso de «sin conexión» en la pila
// de la pantalla, que pregunta a cada franja su alto AL ANCHO de verdad (AltoA). El
// aviso no sabía contestar: daba su mínimo, medido con el ancho de la pila de avisos
// (cero fuera de ella), y en el teléfono la segunda línea salía cortada por el borde
// de abajo (auditoría del 2026-12-20, notes-movil-sin-conexion).
// VISTO EN ROJO (2026-12-20) sin `Aviso.AltoPara`.
func TestUnAvisoEnLineaCreceConSuTexto(t *testing.T) {
	a := NuevoAviso(AvisoAdvertencia, "Estás sin conexión. Los cambios no se guardarán hasta que vuelva.", "")
	test.WidgetRenderer(a)
	estrecho, ancho := AltoA(a, 358), AltoA(a, 1200)
	if want := MedidaAviso(a, 358).Height; estrecho != want {
		t.Errorf("a 358 el aviso mide %v; con su texto en dos líneas quiero %v", estrecho, want)
	}
	if estrecho <= ancho {
		t.Errorf("a 358 (%v) no crece respecto a 1200 (%v)", estrecho, ancho)
	}
}
