// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package store

import (
	"testing"

	"git.sytue.eu/sytue/one/services/id/internal/domain"
)

// Los ajustes de la organización mandan siempre nombre y estado. Si se decide
// por el estado que queda, renombrar una organización ya suspendida vuelve a
// revocar a todos sus miembros en Rooms y, con Rooms caído, da 503 por un
// cambio de nombre. Solo revoca dejar de estar activa; esa transición hace lo
// mismo que antes (suspendExternalOrg).
//
// VISTO EN ROJO (2026-12-13): con la regla de antes (revoca si el estado que
// queda no es `active`), «suspended → suspended: revoca = true; quiero false».
func TestSoloRevocaAlDejarDeEstarActiva(t *testing.T) {
	const (
		activa     = domain.StatusActive
		suspendida = domain.StatusSuspended
		borrada    = domain.StatusDeleted
	)
	for _, caso := range []struct {
		antes, despues domain.Status
		revoca         bool
	}{
		{activa, suspendida, true},
		{activa, borrada, true},
		{suspendida, suspendida, false},
		{suspendida, activa, false},
		{activa, activa, false},
	} {
		if got := revocaAlCambiarDeEstado(caso.antes, caso.despues); got != caso.revoca {
			t.Errorf("%s → %s: revoca = %v; quiero %v", caso.antes, caso.despues, got, caso.revoca)
		}
	}
}
