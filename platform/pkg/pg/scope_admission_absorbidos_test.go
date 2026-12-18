// SPDX-License-Identifier: Apache-2.0
package pg

import (
	"slices"
	"testing"
)

// Los nombres que una organización absorbió por fusiones terminadas, para barrer
// sus prefijos al purgarla: solo los orígenes retirados, también los de antes en la
// cadena, y nada si la organización no está abierta.
//
// VISTO EN ROJO (2026-12-14): siguiendo también los orígenes no retirados, «una en
// curso» daba [en-curso], «una abortada» [abortada] y «lo de antes de una en curso»
// [en-curso viejo]: se habría barrido el prefijo de organizaciones vivas.
// VISTO EN ROJO (2026-12-14): sin mirar el estado propio, «la purgada está en una
// fusión» y «la purgada la absorbió otra» daban [viejo].
// VISTO EN ROJO (2026-12-14): sin seguir la cadena, «dos veces» daba solo [viejo].
// VISTO EN ROJO (2026-12-14): sin acotar la profundidad, la cadena sin fin daba 37
// nombres; acotando el número y no la profundidad, «muchas cuentas absorbidas» se
// quedaba en 32 de 96.
func TestLosNombresQueAbsorbioUnaOrganizacion(t *testing.T) {
	abierta := eslabonDeAdmision{estado: "open"}
	for _, c := range []struct {
		nombre    string
		propio    eslabonDeAdmision
		hayPropio bool
		fuentes   []fuenteDeFusion
		quiere    []string
	}{
		{"sin admisión", eslabonDeAdmision{}, false, nil, nil},
		{"sin fusiones", abierta, true, nil, nil},
		{"una terminada", abierta, true, []fuenteDeFusion{{"viejo", "retired", "acme"}}, []string{"viejo"}},
		{"sin fila propia", eslabonDeAdmision{}, false, []fuenteDeFusion{{"viejo", "retired", "acme"}}, []string{"viejo"}},
		{"dos veces", abierta, true, []fuenteDeFusion{
			{"viejo", "retired", "acme"},
			{"mas-viejo", "retired", "viejo"},
		}, []string{"mas-viejo", "viejo"}},
		{"varias en la misma", abierta, true, []fuenteDeFusion{
			{"ana", "retired", "acme"},
			{"bea", "retired", "acme"},
			{"otra", "retired", "beta"},
		}, []string{"ana", "bea"}},
		{"una en curso", abierta, true, []fuenteDeFusion{{"en-curso", "closed", "acme"}}, nil},
		{"una abortada", abierta, true, []fuenteDeFusion{{"abortada", "open", "acme"}}, nil},
		{"lo de antes de una en curso", abierta, true, []fuenteDeFusion{
			{"en-curso", "closed", "acme"},
			{"viejo", "retired", "en-curso"},
		}, nil},
		{"la purgada está en una fusión", eslabonDeAdmision{"closed", "target", "beta"}, true, []fuenteDeFusion{{"viejo", "retired", "acme"}}, nil},
		{"la purgada la absorbió otra", eslabonDeAdmision{"retired", "source", "beta"}, true, []fuenteDeFusion{{"viejo", "retired", "acme"}}, nil},
		{"una vuelta", abierta, true, []fuenteDeFusion{
			{"viejo", "retired", "acme"},
			{"acme", "retired", "viejo"},
		}, []string{"viejo"}},
	} {
		if got := seguirAbsorbidos("acme", c.propio, c.hayPropio, c.fuentes); !slices.Equal(got, c.quiere) {
			t.Errorf("%s: %v; quiere %v", c.nombre, got, c.quiere)
		}
	}
	larga := make([]fuenteDeFusion, 0, maxSucesores+5)
	for i := range maxSucesores + 5 {
		destino := "acme"
		if i > 0 {
			destino = nombreN(i - 1)
		}
		larga = append(larga, fuenteDeFusion{nombreN(i), "retired", destino})
	}
	if got := seguirAbsorbidos("acme", eslabonDeAdmision{estado: "open"}, true, larga); got != nil {
		t.Errorf("una cadena sin fin: %d nombres; quiere ninguno", len(got))
	}
	ancha := make([]fuenteDeFusion, 0, 3*maxSucesores)
	for i := range 3 * maxSucesores {
		ancha = append(ancha, fuenteDeFusion{nombreN(i), "retired", "acme"})
	}
	if got := seguirAbsorbidos("acme", eslabonDeAdmision{estado: "open"}, true, ancha); len(got) != 3*maxSucesores {
		t.Errorf("muchas cuentas absorbidas: %d nombres; quiere %d", len(got), 3*maxSucesores)
	}
}
