// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package event

import (
	"encoding/json"
	"maps"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/webref"
)

// La web importa los mismos .ics con su propia copia de la tabla: tiene que ser la misma,
// entrada por entrada.
func TestLasZonasDeWindowsSonLasDeLaWeb(t *testing.T) {
	var web map[string]string
	if err := json.Unmarshal([]byte(webref.Read(t, "apps/frontend/packages/api-clients/src/calendar/zonasWindows.json")), &web); err != nil {
		t.Fatal(err)
	}
	if maps.Equal(web, zonasWindows) {
		return
	}
	for n, z := range zonasWindows {
		if web[n] != z {
			t.Errorf("%q: %q aquí y %q en la web", n, z, web[n])
		}
	}
	for n, z := range web {
		if _, ok := zonasWindows[n]; !ok {
			t.Errorf("%q: %q, solo en la web", n, z)
		}
	}
}

// Todas cargan, y con su nombre de Windows: una errata dejaría ese evento en UTC.
func TestCargarZonaConoceLasDeWindows(t *testing.T) {
	for n, iana := range zonasWindows {
		loc, err := CargarZona(n)
		if err != nil || loc.String() != iana {
			t.Errorf("%q: %v (%v), quiero %s", n, loc, err, iana)
		}
	}
	julio := time.Date(2026, 7, 15, 10, 0, 0, 0, LoadLocationCached("Romance Standard Time"))
	if got := julio.UTC().Hour(); got != 8 {
		t.Errorf("las 10 de julio en Romance Standard Time son las %d en UTC, quiero las 8", got)
	}
	if _, err := CargarZona("Customized Time Zone"); err == nil {
		t.Error("una zona que no es IANA ni de Windows ya no da error")
	}
}
