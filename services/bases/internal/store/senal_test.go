// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package store

import (
	"testing"

	"git.sytue.eu/sytue/one/services/bases/internal/domain"
)

// Un permiso de grupo o de toda la organización lleva la señal a ese colectivo por el
// Hub; uno de una persona de fuera, a nadie.
//
// VISTO EN ROJO (2026-12-05) con la regla de antes (solo personas): el grupo y la
// organización salían vacíos.
func TestDestinoDeLaSenalPorPermiso(t *testing.T) {
	for _, c := range []struct{ kind, id, quiero string }{
		{domain.PrincipalUsuario, "bea", "bea"},
		{domain.PrincipalGrupo, "ventas", "grupo:ventas"},
		{domain.PrincipalOrganizacion, "acme", "organizacion:*"},
		{domain.PrincipalExterno, "eva", ""},
	} {
		if got := DestinoDeLaSenal(c.kind, c.id); got != c.quiero {
			t.Errorf("%s %s: %q, quiero %q", c.kind, c.id, got, c.quiero)
		}
	}
}
