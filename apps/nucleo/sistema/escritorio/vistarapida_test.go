// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package escritorio

import (
	"slices"
	"testing"
)

// TestLaVistaRapidaAvisaUnaVezDeCadaUna: es donde se borra la copia temporal de un fichero de
// Drive; sin aviso se queda en el disco descifrada, y con dos se borraría la de otro. VISTO EN
// ROJO sin quedarse con lo de los nuevos.
func TestLaVistaRapidaAvisaUnaVezDeCadaUna(t *testing.T) {
	var borradas []string
	ver := func(n string) { vistaCambia(func() { borradas = append(borradas, n) }) }
	ver("acta")
	if borradas != nil {
		t.Fatalf("se borra lo que se está viendo: %v", borradas)
	}
	ver("foto")
	if !slices.Equal(borradas, []string{"acta"}) {
		t.Errorf("al enseñar otra se borra %v", borradas)
	}
	vistaCambia(nil) // el panel se cierra
	vistaCambia(nil)
	if !slices.Equal(borradas, []string{"acta", "foto"}) {
		t.Errorf("al cerrar se ha borrado %v", borradas)
	}
}
