// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package api

import (
	"strings"
	"testing"
	"time"
)

// Lo que se deja puesto en el dispositivo: todas las repeticiones de los próximos días, y no
// solo la que toca.
func TestLosVencimientosDeUnaNotaQueRepite(t *testing.T) {
	madrid, err := time.LoadLocation("Europe/Madrid")
	if err != nil {
		t.Fatal(err)
	}
	en := func(s string) time.Time {
		v, err := time.ParseInLocation("2006-01-02 15:04", s, madrid)
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	primero := en("2026-10-01 09:00")
	semanal := NoteReminder{DueAt: primero, DTStart: primero, RRule: "FREQ=WEEKLY", TZID: "Europe/Madrid"}
	con := func(r NoteReminder, f func(*NoteReminder)) NoteReminder { f(&r); return r }
	for nombre, c := range map[string]struct {
		r            NoteReminder
		desde, hasta string
		quiero       string
	}{
		// El 25 de octubre Madrid cambia la hora: sigue siendo a las nueve de allí.
		"cada semana":                       {semanal, "2026-09-30 00:00", "2026-10-30 00:00", "01 09:00, 08 09:00, 15 09:00, 22 09:00, 29 09:00"},
		"nadie lo ha pasado a la siguiente": {semanal, "2026-10-10 00:00", "2026-10-30 00:00", "15 09:00, 22 09:00, 29 09:00"},
		"la que suena ahora ya no cuenta":   {semanal, "2026-10-08 09:00", "2026-10-15 09:00", "15 09:00"},
		"se agota":                          {con(semanal, func(r *NoteReminder) { r.RRule = "FREQ=DAILY;COUNT=3" }), "2026-09-30 00:00", "2026-10-30 00:00", "01 09:00, 02 09:00, 03 09:00"},
		// «Cada mes» el 31, ya en noviembre: se cuenta desde el primero, no desde el 30.
		"cada mes el 31": {con(semanal, func(r *NoteReminder) {
			r.RRule, r.DTStart, r.DueAt = "FREQ=MONTHLY", en("2026-10-31 09:00"), en("2026-11-30 09:00")
		}), "2026-11-01 00:00", "2027-01-01 00:00", "30 09:00, 31 09:00"},
		"no repite":                            {con(semanal, func(r *NoteReminder) { r.RRule = "" }), "2026-09-30 00:00", "2026-10-30 00:00", "01 09:00"},
		"ya sonó y no repite":                  {con(semanal, func(r *NoteReminder) { r.RRule = "" }), "2026-10-02 00:00", "2026-10-30 00:00", ""},
		"una tarea sin hacer":                  {con(semanal, func(r *NoteReminder) { r.WaitsDone = true }), "2026-09-30 00:00", "2026-10-30 00:00", "01 09:00"},
		"días después de completarla":          {con(semanal, func(r *NoteReminder) { r.RRule, r.AfterDays = "", 3 }), "2026-09-30 00:00", "2026-10-30 00:00", "01 09:00"},
		"un servicio que no dice desde cuándo": {con(semanal, func(r *NoteReminder) { r.DTStart = time.Time{} }), "2026-09-30 00:00", "2026-10-30 00:00", "01 09:00"},
		"fuera de la ventana":                  {semanal, "2026-09-01 00:00", "2026-09-30 00:00", ""},
	} {
		var got []string
		for _, v := range c.r.Vencimientos(en(c.desde), en(c.hasta)) {
			got = append(got, v.In(madrid).Format("02 15:04"))
		}
		if s := strings.Join(got, ", "); s != c.quiero {
			t.Errorf("%s: %q, quiero %q", nombre, s, c.quiero)
		}
	}
}
