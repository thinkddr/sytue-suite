// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package diapos

import (
	"image/color"
	"testing"
)

// TestSobreUnFondoPropioClaroLaTintaSeInvierte: Carbón (blanco sobre negro) con una
// diapositiva en azul claro dejaba el texto a 1,4:1. Ahora la tinta toma el fondo del tema
// (como la web y la exportación); sobre un fondo propio en el que se lee, no cambia, y con
// imagen de fondo tampoco, porque la imagen tapa el color.
func TestSobreUnFondoPropioClaroLaTintaSeInvierte(t *testing.T) {
	m := &Modelo{Tema: "carbon", Diapos: []Diapo{
		{ID: "a", Fondo: "#BFDBFE"},
		{ID: "b", Fondo: "#0A0A0A"},
		{ID: "c", Fondo: "#BFDBFE", ImagenFondo: "data:image/png;base64,iVBORw0KGgo="},
	}}
	if v := m.Visuales(0); v.Tinta != tinta {
		t.Errorf("Carbón sobre azul claro pinta el texto en %v; tenía que ser el negro del tema", v.Tinta)
	}
	if v := m.Visuales(1); v.Tinta != papel {
		t.Errorf("Carbón sobre su propio negro no tiene por qué cambiar la tinta: %v", v.Tinta)
	}
	if v := m.Visuales(2); v.Tinta != papel {
		t.Errorf("con imagen de fondo la tinta es la del tema: %v", v.Tinta)
	}
	m.Tema = "pizarra"
	if v := m.Visuales(0); v.Tinta != (color.NRGBA{R: 0x47, G: 0x55, B: 0x69, A: 255}) {
		t.Errorf("Pizarra sobre azul claro tenía que escribir en su gris pizarra: %v", v.Tinta)
	}
	m.Tema = ""
	m.Diapos[0].Fondo = "#0A0A0A"
	if v := m.Visuales(0); v.Tinta != papel {
		t.Errorf("Papel sobre un fondo propio negro tenía que escribir en blanco: %v", v.Tinta)
	}
}
