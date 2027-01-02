// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package i18n

import (
	"strings"
	"testing"
	"time"
)

// FormatDayMonth es la fecha media sin el año: el renglón de una fila de lista. Los tres
// idiomas de aquí abajo ponen el año en sitios distintos, que es lo que hay que quitar
// bien; y el test se pone en rojo si `sinAno` se lleva por delante el mes.
func TestFormatDayMonthQuitaElAnoYSuSeparador(t *testing.T) {
	cuando := time.Date(2026, 9, 11, 10, 0, 0, 0, time.UTC)
	for _, c := range []struct{ loc, quiero string }{
		{"es", "11 sept"},
		{"en", "11 Sept"},
		{"hu", "szept. 11."}, // el húngaro empieza por el año: se quita el literal de DETRÁS
	} {
		got := FormatDayMonth(Locale(c.loc), cuando)
		if got != c.quiero {
			t.Errorf("%s: %q, quiero %q", c.loc, got, c.quiero)
		}
		if strings.Contains(got, "2026") {
			t.Errorf("%s: el año sigue ahí (%q)", c.loc, got)
		}
	}
	// Y en los 26 idiomas: nunca el año, nunca vacío y nunca con espacios en los bordes.
	for _, l := range Locales {
		got := FormatDayMonth(l, cuando)
		if strings.Contains(got, "2026") || got == "" || strings.TrimSpace(got) != got {
			t.Errorf("%s: %q", l, got)
		}
	}
}

// TestStartOfDay: el día que empieza a la una es ese día, y los demás siguen a las doce.
//
// VISTO EN ROJO con time.Date a secas: en Santiago sale el 5 de septiembre a las 23:00.
func TestStartOfDay(t *testing.T) {
	for zona, dias := range map[string][2]string{
		"America/Santiago": {"2026-09-06T01:00:00-03:00", "2026-09-07T00:00:00-03:00"},
		"Europe/Madrid":    {"2026-09-06T00:00:00+02:00", "2026-09-07T00:00:00+02:00"},
	} {
		z, err := time.LoadLocation(zona)
		if err != nil {
			t.Skipf("sin zonas: %v", err)
		}
		for i, quiero := range dias {
			if got := StartOfDay(2026, 9, 6+i, z).Format(time.RFC3339); got != quiero {
				t.Errorf("%s: %s, quiero %s", zona, got, quiero)
			}
		}
	}
	if got := StartOfDay(2026, 13, 0, time.UTC).Format(time.DateOnly); got != "2026-12-31" {
		t.Errorf("con el mes y el día pasados de rosca: %s", got)
	}
}
