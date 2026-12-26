// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package carrete

import "testing"

// TestQueRedesDeLinuxSonDePago: lo que NetworkManager supone cuenta como lo que sabe; lo que
// no sabe, no, o la copia no saldría nunca en una red normal. VISTO EN ROJO contando solo el
// sí, que deja fuera el móvil que comparte su conexión.
func TestQueRedesDeLinuxSonDePago(t *testing.T) {
	for n, quiere := range []bool{false, true, false, true, false} {
		if got := esMedida(uint32(n)); got != quiere { //nolint:gosec // G115: del 0 al 4
			t.Errorf("Metered = %d: %v", n, got)
		}
	}
}
