// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

package store_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/platform/pkg/pgtest"
	"git.sytue.eu/sytue/one/services/calendar/db"
	"git.sytue.eu/sytue/one/services/calendar/internal/domain"
	"git.sytue.eu/sytue/one/services/calendar/internal/store"
)

// serieConAlarma es eventWithAlarm repitiéndose cada día.
func serieConAlarma(calendarID uuid.UUID, uid string, start time.Time) domain.EventInput {
	in := eventWithAlarm(calendarID, uid, start)
	in.RRule = "FREQ=DAILY"
	in.Location = "Sala 2"
	in.ICalData = strings.Replace(in.ICalData, "SUMMARY:", "RRULE:FREQ=DAILY\r\nLOCATION:Sala 2\r\nSUMMARY:", 1)
	return in
}

func calendarioDe(ctx context.Context, t *testing.T, st *store.Store, owner string) domain.Calendar {
	t.Helper()
	cal, err := st.CreateCalendar(ctx, store.NewCalendar{OwnerSub: owner, Name: "trabajo", DisplayName: "Trabajo"})
	if err != nil {
		t.Fatalf("CreateCalendar: %v", err)
	}
	return cal
}

// reclamar devuelve lo que se entrega en `ahora`.
func reclamar(ctx context.Context, t *testing.T, st *store.Store, ahora time.Time) []store.DueReminder {
	t.Helper()
	var out []store.DueReminder
	if _, err := st.ClaimDueReminders(ctx, ahora, 50, func(_ context.Context, _ pg.Querier, r store.DueReminder) error {
		out = append(out, r)
		return nil
	}); err != nil {
		t.Fatalf("ClaimDueReminders: %v", err)
	}
	return out
}

// Al sonar el aviso de una repetición queda armado el de la siguiente, una sola vez, con
// el inicio de SU día; y editar el evento lo recalcula.
func TestUnaSerieAvisaCadaDia(t *testing.T) {
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	st := store.New(h.Pool)
	ctx := tenantCtx("acme")
	cal := calendarioDe(ctx, t, st, "user-1")
	inicio := time.Now().Add(2 * time.Hour).UTC().Truncate(time.Second)
	if _, _, err := st.CreateEvent(ctx, serieConAlarma(cal.ID, "diaria", inicio)); err != nil {
		t.Fatalf("CreateEvent: %v", err)
	}
	for dia := range 3 {
		este := inicio.AddDate(0, 0, dia)
		l := reclamar(ctx, t, st, este)
		if len(l) != 1 || !l[0].DTStart.Equal(este) || !l[0].TriggerAt.Equal(este.Add(-15*time.Minute)) || l[0].Location != "Sala 2" {
			t.Fatalf("día %d: %+v, quiero uno con inicio %s", dia, l, este)
		}
		if l := reclamar(ctx, t, st, este); len(l) != 0 {
			t.Fatalf("día %d: avisa dos veces: %+v", dia, l)
		}
	}
	// Tras una semana caído, un aviso atrasado y no siete.
	tarde := inicio.AddDate(0, 0, 10)
	if l := reclamar(ctx, t, st, tarde); len(l) != 1 {
		t.Fatalf("tras la caída: %+v, quiero 1", l)
	}
	if l := reclamar(ctx, t, st, tarde); len(l) != 1 || !l[0].DTStart.Equal(tarde) {
		t.Fatalf("el de hoy tras la caída: %+v, quiero el de %s", l, tarde)
	}
}

// Una serie de antes de que se rearmaran solas —con su único aviso ya disparado— vuelve a
// avisar tras el repaso, y repasar otra vez no la duplica.
func TestElRepasoRecogeLasSeriesSinAviso(t *testing.T) {
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	st := store.New(h.Pool)
	ctx := tenantCtx("acme")
	cal := calendarioDe(ctx, t, st, "user-1")
	inicio := time.Now().Add(2 * time.Hour).UTC().Truncate(time.Second)
	if _, _, err := st.CreateEvent(ctx, serieConAlarma(cal.ID, "vieja", inicio)); err != nil {
		t.Fatalf("CreateEvent: %v", err)
	}
	if err := h.Pool.InTenantTx(ctx, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `DELETE FROM calendar_reminders WHERE tenant='acme'`)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	ahora := inicio.AddDate(0, 0, 3).Add(-time.Hour)
	for range 2 {
		if _, err := st.RepasarSeries(ctx, ahora); err != nil {
			t.Fatalf("RepasarSeries: %v", err)
		}
	}
	este := inicio.AddDate(0, 0, 3)
	if l := reclamar(ctx, t, st, este); len(l) != 1 || !l[0].DTStart.Equal(este) {
		t.Fatalf("tras el repaso: %+v, quiero uno con inicio %s", l, este)
	}
}

func TestLoDescartadoNoSeEntregaYLoNoEntregadoVuelve(t *testing.T) {
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	st := store.New(h.Pool)
	ctx := tenantCtx("acme")
	cal := calendarioDe(ctx, t, st, "user-1")
	inicio := time.Now().Add(2 * time.Hour).UTC().Truncate(time.Second)
	for _, uid := range []string{"uno", "dos"} {
		if _, _, err := st.CreateEvent(ctx, eventWithAlarm(cal.ID, uid, inicio)); err != nil {
			t.Fatalf("CreateEvent: %v", err)
		}
	}
	due, err := st.ListDueReminders(ctx, store.Persona{Sub: "user-1"}, inicio, nil, 50)
	if err != nil || len(due) != 2 {
		t.Fatalf("vencidos = %+v, %v", due, err)
	}
	if err := st.DismissReminder(ctx, store.Persona{Sub: "user-1"}, due[0].ID); err != nil {
		t.Fatal(err)
	}
	l := reclamar(ctx, t, st, inicio)
	if len(l) != 1 || l[0].ID != due[1].ID {
		t.Fatalf("entregados = %+v, quiero solo el no descartado", l)
	}
	for i := range due {
		due[i].Para = []string{"user-1"} // a quien no le llegó, que es lo que dice el worker
	}
	if err := st.DevolverRecordatorios(ctx, due); err != nil {
		t.Fatal(err)
	}
	if l := reclamar(ctx, t, st, inicio); len(l) != 1 || l[0].ID != due[1].ID {
		t.Fatalf("tras devolverlos = %+v, quiero solo el no descartado", l)
	}
}

func TestLosProximosTraenCadaRepeticionYLoSuelto(t *testing.T) {
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	st := store.New(h.Pool)
	ctx := tenantCtx("acme")
	cal, ajeno := calendarioDe(ctx, t, st, "user-1"), calendarioDe(ctx, t, st, "user-2")
	inicio := time.Now().Add(2 * time.Hour).UTC().Truncate(time.Second)
	for _, in := range []domain.EventInput{
		serieConAlarma(cal.ID, "diaria", inicio),
		eventWithAlarm(cal.ID, "suelto", inicio.Add(30*time.Minute)),
		serieConAlarma(ajeno.ID, "ajena", inicio),
	} {
		if _, _, err := st.CreateEvent(ctx, in); err != nil {
			t.Fatalf("CreateEvent: %v", err)
		}
	}
	l, err := st.ListUpcomingReminders(ctx, store.Persona{Sub: "user-1"}, time.Now(), inicio.AddDate(0, 0, 2), 50)
	if err != nil {
		t.Fatal(err)
	}
	uids := make([]string, 0, len(l))
	for _, r := range l {
		uids = append(uids, r.UID)
	}
	if got := strings.Join(uids, " "); got != "diaria suelto diaria diaria" {
		t.Fatalf("próximos = %q", got)
	}
	// La que ya está en la cola se puede posponer; las de después aún no existen.
	if l[0].ID == uuid.Nil || l[2].ID != uuid.Nil || l[2].EventID != l[0].EventID || l[2].Location != "Sala 2" {
		t.Errorf("ids o lugar de la serie: %+v", l)
	}
	if l, err := st.ListUpcomingReminders(ctx, store.Persona{Sub: "user-1"}, time.Now(), inicio.AddDate(0, 0, 2), 2); err != nil || len(l) != 2 {
		t.Errorf("con límite 2 = %d, %v", len(l), err)
	}
}

// El siguiente aviso de una serie está siempre en la cola: si contara como pendiente, su
// dueño no podría pasar nunca al almacén privado.
func TestLaSerieRearmadaNoImpidePasarAlAlmacenPrivado(t *testing.T) {
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	st := store.New(h.Pool)
	ctx := privateCalendarContext("acme", "alice")
	cal := calendarioDe(ctx, t, st, "alice")
	inicio := time.Now().Add(2 * time.Hour).UTC().Truncate(time.Second)
	if _, _, err := st.CreateEvent(ctx, serieConAlarma(cal.ID, "diaria", inicio)); err != nil {
		t.Fatalf("CreateEvent: %v", err)
	}
	if c, err := st.PrivateStorageCompatibility(ctx, "alice"); err != nil || !c.Reminders {
		t.Fatalf("el de la primera repetición sigue contando: %+v, %v", c, err)
	}
	if l := reclamar(ctx, t, st, inicio); len(l) != 1 {
		t.Fatalf("reclamados = %+v", l)
	}
	if c, err := st.PrivateStorageCompatibility(ctx, "alice"); err != nil || c.Reminders {
		t.Fatalf("el de la siguiente no debe contar: %+v, %v", c, err)
	}
}
