// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ical

import (
	"testing"

	"github.com/emersion/go-ical"
)

// VISTO EN ROJO sin mirar el tipo, en «DATE con hora» («vez 0: error <nil>; go-ical,
// parsing time "20261030T090000": extra text: "T090000"»), y con una zona desconocida
// pasada a UTC, en «un TZID que no existe» («vez 0: error <nil>; go-ical, unknown time
// zone Zona/Inventada»).
//
// FechaDe da lo mismo que p.DateTime(time.UTC) de go-ical —el mismo instante en la
// misma zona, o error las dos— en cada forma de escribir una fecha, también con un TZID
// que no existe y dos veces seguidas (la segunda, con la zona ya guardada).
func TestFechaDeEsLaDeGoICal(t *testing.T) {
	casos := []struct {
		nombre, valor, tzid, tipo string
	}{
		{"UTC", "20261030T090000Z", "", ""},
		{"UTC con TZID", "20261030T090000Z", "Europe/Madrid", ""},
		{"hora local con TZID", "20261030T090000", "Europe/Madrid", ""},
		{"la hora que se repite al cambiar la hora", "20261025T023000", "Europe/Madrid", ""},
		{"la hora que no existe al cambiar la hora", "20260329T023000", "Europe/Madrid", ""},
		{"otra zona", "20261030T090000", "America/New_York", ""},
		{"DATE-TIME explícito con TZID", "20261030T090000", "Asia/Tokyo", "DATE-TIME"},
		{"un TZID que no existe", "20261030T090000", "Zona/Inventada", ""},
		{"flotante", "20261030T090000", "", ""},
		{"de día completo", "20261030", "", "DATE"},
		{"de día completo con TZID", "20261030", "Europe/Madrid", "DATE"},
		{"DATE con hora", "20261030T090000", "Europe/Madrid", "DATE"},
		{"mal escrita", "2026-10-30 09:00", "Europe/Madrid", ""},
		{"hora imposible", "20261030T250000", "Europe/Madrid", ""},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			p := ical.NewProp(ical.PropDateTimeStart)
			p.Value = c.valor
			if c.tzid != "" {
				p.Params.Set(ical.ParamTimezoneID, c.tzid)
			}
			if c.tipo != "" {
				p.Params.Set(ical.ParamValue, c.tipo)
			}
			want, errWant := p.DateTime(nil)
			for vez := range 2 {
				got, err := FechaDe(p)
				if (err == nil) != (errWant == nil) {
					t.Fatalf("vez %d: error %v; go-ical, %v", vez, err, errWant)
				}
				if !got.Equal(want) || got.Location().String() != want.Location().String() {
					t.Fatalf("vez %d: %v; go-ical, %v", vez, got, want)
				}
			}
		})
	}
}
