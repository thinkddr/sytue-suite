// SPDX-License-Identifier: Apache-2.0

package store

import (
	"context"
	"testing"
)

// El aviso a quien ya no es miembro se resuelve en SUS organizaciones, no en la
// activa de quien administra: con el ámbito de la activa, la RLS de memberships
// (migración 0127) solo dejaba ver la membresía que ya no existe y el aviso no
// salía nunca.
//
// VISTO EN ROJO (2026-12-13): con ConAmbitoSoloDePersona igual que
// ConAmbitoDePersona, el ámbito seguía confinado a la organización activa.
func TestLaCampanaDeLaPersonaNoQuedaEnLaOrganizacion(t *testing.T) {
	const org, slug, ana = "6f1c9b8e-1d2a-4c3b-9e8f-7a6b5c4d3e2f", "acme", "0b3e1f2a-4c5d-4e6f-8a9b-1c2d3e4f5a6b"
	ctx := ConAmbitoDeOrganizacion(context.Background(), org, slug)
	a, ok := AmbitoDe(ConAmbitoSoloDePersona(ctx, ana))
	if !ok || a != (Ambito{UserID: ana}) {
		t.Fatalf("ámbito %+v; quiero solo la persona %s", a, ana)
	}
	if err := a.validar(); err != nil {
		t.Fatalf("el ámbito de la persona sola no es válido: %v", err)
	}
}

// El cerrojo que comparten la suelta y el alta de una membresía es de una persona
// en una organización: un cambio de rol en otra no espera a una suelta de aquí
// (que la misma organización sí espera lo prueba el de integración).
//
// VISTO EN ROJO (2026-12-13): con la clave solo por cuenta (la de antes), las dos
// organizaciones compartían cerrojo.
func TestElCerrojoDeLaSueltaEsPorOrganizacion(t *testing.T) {
	const ana = "0b3e1f2a-4c5d-4e6f-8a9b-1c2d3e4f5a6b"
	acme, beta := "6f1c9b8e-1d2a-4c3b-9e8f-7a6b5c4d3e2f", "1a2b3c4d-5e6f-4a7b-8c9d-0e1f2a3b4c5d"
	if claveDeSuelta(acme, ana) == claveDeSuelta(beta, ana) {
		t.Fatal("dos organizaciones comparten el cerrojo de la suelta de la misma persona")
	}
}
