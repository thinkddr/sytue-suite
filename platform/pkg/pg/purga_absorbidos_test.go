// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pg

import (
	"slices"
	"testing"
)

// LOS NOMBRES ABSORBIDOS QUE LLEGAN DE FUERA (tanda 11, O6). En una base sin
// admisión de ámbito (Cloud, Pages) los nombres que el tenant absorbió los da
// Sytue ID, y cada uno se convierte en el prefijo `tenants/<nombre>/` de la orden de
// objetos. Uno que no sea un slug —vacío, con «/» o «..»— haría de ese prefijo otro
// (`tenants//`, el de todas las organizaciones); el propio tenant ya va en la orden;
// y la orden tiene que salir igual en cada intento.
//
// VISTO EN ROJO (2026-12-14): sin el filtro de tenancy.ValidSlug, «», «../x», «a/b»
// y «Mayus» pasaban; sin el del propio tenant, «acme» salía entre los absorbidos.
func TestLimpiarAbsorbidosSoloDejaSlugsDeOtros(t *testing.T) {
	got := limpiarAbsorbidos("acme", []string{"vieja", "acme", "", "../x", "a/b", "Mayus", "vieja", "otra"})
	if want := []string{"otra", "vieja"}; !slices.Equal(got, want) {
		t.Fatalf("limpiarAbsorbidos = %q, quiero %q", got, want)
	}
	if got := limpiarAbsorbidos("acme", nil); len(got) != 0 {
		t.Fatalf("sin nombres no sale ninguno: %q", got)
	}
}
