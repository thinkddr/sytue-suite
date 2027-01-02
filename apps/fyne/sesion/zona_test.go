// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package sesion

import (
	"testing"
	"time"
)

// Un «UTC» de «no lo sé» no se publica: los demás verían en la ficha una hora que no es.
// El de quien de verdad va en UTC, sí.
func TestLaZonaQueNoSeSabeNoSeDice(t *testing.T) {
	en := func(desfase int) time.Time {
		return time.Date(2026, 12, 27, 12, 0, 0, 0, time.FixedZone("aquí", desfase))
	}
	for _, c := range []struct {
		nombre  string
		desfase int
		quiero  string
	}{
		{"Europe/Madrid", 3600, "Europe/Madrid"},
		{"UTC", 0, "UTC"},
		{"UTC", 5*3600 + 1800, ""},
	} {
		if z := zonaQueSeDice(c.nombre, en(c.desfase)); z != c.quiero {
			t.Errorf("%s a %d s de UTC se dice %q y era %q", c.nombre, c.desfase, z, c.quiero)
		}
	}
}
