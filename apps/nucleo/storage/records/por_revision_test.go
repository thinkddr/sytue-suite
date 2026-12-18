// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package records

import "testing"

// VISTO EN ROJO con Poner guardando siempre: «quien leyó la revisión 3 y acabó después
// tapó la 5: ""».
//
// Dos lecturas a la vez: la que leyó antes y acaba después no tapa lo de la revisión más
// nueva, y lo guardado solo vale para su revisión.
func TestPorRevisionNoTapaLoMasNuevo(t *testing.T) {
	var p PorRevision[string]
	if v, ok := p.De(0); ok {
		t.Fatal("sin nada guardado da algo:", v)
	}
	p.Poner(5, "de la 5")
	p.Poner(3, "de la 3")
	if v, ok := p.De(5); !ok || v != "de la 5" {
		t.Fatalf("quien leyó la revisión 3 y acabó después tapó la 5: %q", v)
	}
	if v, ok := p.De(3); ok {
		t.Fatal("lo guardado vale para otra revisión:", v)
	}
	p.Poner(6, "de la 6")
	if v, ok := p.De(6); !ok || v != "de la 6" {
		t.Fatal("una revisión nueva no se guarda:", v)
	}
	p.Olvidar()
	if v, ok := p.De(6); ok {
		t.Fatal("olvidar no suelta lo guardado:", v)
	}
}
