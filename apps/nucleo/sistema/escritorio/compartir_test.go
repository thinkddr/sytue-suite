// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package escritorio

import (
	"errors"
	"testing"
)

// TestElMenuCompartirCuelgaDeSuBoton: Fyne cuenta desde arriba y AppKit desde abajo. VISTO EN
// ROJO sin restar el alto (el menú salía a la altura del borde de arriba del botón, tapándolo).
func TestElMenuCompartirCuelgaDeSuBoton(t *testing.T) {
	for _, c := range []struct{ de, a Ancla }{
		{Ancla{0, 0, 1, 1}, Ancla{0, 0, 1, 1}},
		{Ancla{0.5, 0, 0.25, 0.25}, Ancla{0.5, 0.75, 0.25, 0.25}},         // arriba en Fyne, arriba en AppKit
		{Ancla{0.25, 0.75, 0.25, 0.125}, Ancla{0.25, 0.125, 0.25, 0.125}}, // abajo
	} {
		if got := c.de.desdeAbajo(); got != c.a {
			t.Errorf("%v pasa a ser %v, y se esperaba %v", c.de, got, c.a)
		}
	}
}

// TestCompartirNadaNoAbreNada: sin ventana, o sin nada que compartir, saldría un menú vacío.
func TestCompartirNadaNoAbreNada(t *testing.T) {
	for _, err := range []error{Compartir(0, nil, "https://sytue.eu", Ancla{}), Compartir(1, nil, "", Ancla{})} {
		if !errors.Is(err, ErrNoDisponible) {
			t.Errorf("se intenta: %v", err)
		}
	}
}
