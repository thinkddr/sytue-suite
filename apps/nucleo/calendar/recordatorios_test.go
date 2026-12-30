// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calendar_test

import (
	"testing"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// En el almacén privado, una serie avisa también en la cuarta repetición: hasta aquí solo
// tenía recordatorio la primera. Posponerlo y descartarlo valen para esa repetición y no
// para las que siguen, y otro repositorio sobre el mismo almacén ve lo mismo.
func TestUnaSerieAvisaEnCadaRepeticionSinServidor(t *testing.T) {
	ctx := t.Context()
	rec := almacenDeCalendario(t)
	repo := abrirCalendarioCon(t, rec.Config)
	cal, err := repo.CreateCalendar(ctx, api.CalendarInput{Name: "trabajo", DisplayName: "Trabajo", Timezone: "UTC"})
	if err != nil {
		t.Fatal(err)
	}
	hoy := time.Now().UTC().Add(2 * time.Second).Truncate(time.Second)
	in := eventoDe("Pastilla", hoy.AddDate(0, 0, -3))
	in.RRule, in.TZID, in.Location, in.Reminders = "FREQ=DAILY", "UTC", "Cocina", &[]int{0}
	if _, err := repo.CreateEvent(ctx, cal.ID, in); err != nil {
		t.Fatal(err)
	}
	if l, err := repo.Reminders(ctx); err != nil || len(l) != 0 {
		t.Fatalf("avisa de lo que sonó antes de guardarlo: %+v %v", l, err)
	}
	l, err := repo.UpcomingReminders(ctx, 2)
	if err != nil || len(l) != 2 || !l[0].TriggerAt.Equal(hoy) || !l[1].TriggerAt.Equal(hoy.AddDate(0, 0, 1)) || l[0].Location != "Cocina" {
		t.Fatalf("próximos: %+v %v", l, err)
	}

	time.Sleep(time.Until(hoy) + 50*time.Millisecond)
	vencidos, err := repo.Reminders(ctx)
	if err != nil || len(vencidos) != 1 || !vencidos[0].DTStart.Equal(hoy) || vencidos[0].ID != l[0].ID {
		t.Fatalf("vencidos: %+v %v", vencidos, err)
	}
	vuelve, err := repo.SnoozeReminder(ctx, vencidos[0].ID, 5)
	if err != nil {
		t.Fatal(err)
	}
	otro := otroCalendario(t, rec)
	if l, _ := otro.Reminders(ctx); len(l) != 0 {
		t.Fatalf("pospuesto y sigue vencido: %+v", l)
	}
	l, err = otro.UpcomingReminders(ctx, 1)
	if err != nil || len(l) != 2 || !l[0].TriggerAt.Equal(vuelve) || !l[0].DTStart.Equal(hoy) || !l[1].DTStart.Equal(hoy.AddDate(0, 0, 1)) {
		t.Fatalf("próximos tras posponer: %+v %v", l, err)
	}
	if err := repo.DismissReminder(ctx, l[0].ID); err != nil {
		t.Fatal(err)
	}
	if l, _ := repo.UpcomingReminders(ctx, 1); len(l) != 1 || !l[0].DTStart.Equal(hoy.AddDate(0, 0, 1)) {
		t.Fatalf("próximos tras descartar: %+v", l)
	}
	if err := repo.DismissReminder(ctx, "0b6a4c8e-1f2d-4e3a-9b5c-7d8e9f0a1b2c"); err == nil {
		t.Error("descartar uno que no existe vale")
	}
}
