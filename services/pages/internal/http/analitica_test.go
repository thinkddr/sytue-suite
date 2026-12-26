// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pageshttp

import (
	"testing"
	"time"
)

func TestPeriodoDeAnalitica(t *testing.T) {
	ahora := time.Date(2026, 10, 1, 0, 30, 0, 0, time.FixedZone("UTC+2", 2*3600))
	for dias, desde := range map[string]string{
		"": "2026-09-01", "1": "2026-09-30", "7": "2026-09-24", "365": "2025-10-01",
	} {
		d, h, err := periodoAnalitica(dias, ahora)
		// En UTC todavía es 30 de septiembre, que es el día de los agregados.
		if err != nil || h.Format(time.DateOnly) != "2026-09-30" || d.Format(time.DateOnly) != desde {
			t.Errorf("days=%q: %s a %s, %v", dias, d, h, err)
		}
	}
	for _, malo := range []string{"0", "-7", "366", "99999999999999999999", "siete", "7;drop"} {
		if _, _, err := periodoAnalitica(malo, ahora); err == nil {
			t.Errorf("days=%q tendría que rechazarse", malo)
		}
	}
}
