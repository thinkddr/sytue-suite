// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package event

import (
	"testing"
	"time"
)

// VISTO EN ROJO guardando la zona sin su error: «"Zona/Inventada", vez 1: error <nil>;
// time.LoadLocation, unknown time zone Zona/Inventada».
//
// La zona guardada da lo que time.LoadLocation, también su error y también la segunda
// vez: con un TZID que no existe, leer un evento sigue fallando como antes, y no solo la
// primera.
func TestCargarZonaGuardaTambienElError(t *testing.T) {
	for _, tz := range []string{"Europe/Madrid", "Zona/Inventada", "", "UTC", "Local"} {
		want, errWant := time.LoadLocation(tz)
		for vez := range 2 {
			got, err := CargarZona(tz)
			if (err == nil) != (errWant == nil) {
				t.Fatalf("%q, vez %d: error %v; time.LoadLocation, %v", tz, vez, err, errWant)
			}
			if err == nil && got.String() != want.String() {
				t.Fatalf("%q, vez %d: %v; time.LoadLocation, %v", tz, vez, got, want)
			}
		}
	}
	if got := LoadLocationCached("Zona/Inventada"); got != time.UTC {
		t.Fatal("un TZID que no existe ya no degrada a UTC:", got)
	}
}
