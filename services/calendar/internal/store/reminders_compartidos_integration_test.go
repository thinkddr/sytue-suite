// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

package store_test

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/platform/pkg/hubnotify"
	"git.sytue.eu/sytue/one/platform/pkg/pgtest"
	"git.sytue.eu/sytue/one/services/calendar/db"
	"git.sytue.eu/sytue/one/services/calendar/internal/domain"
	"git.sytue.eu/sytue/one/services/calendar/internal/store"
)

// Los recordatorios de un calendario compartido avisan a todos los que lo ven, y lo que
// cada persona hace con el suyo no toca el de las demás (migración 0035).
func TestLosRecordatoriosDeLoCompartido(t *testing.T) {
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	st := store.New(h.Pool)
	ctx := tenantCtx("acme")
	cal := calendarioDe(ctx, t, st, "dueno")
	dueno, ana, bea := store.Persona{Sub: "dueno"}, store.Persona{Sub: "ana", Email: "Ana@ex.com"}, store.Persona{Sub: "bea", Email: "bea@ex.com"}
	deAna, err := st.CreateCalendarShare(ctx, cal.ID, "dueno", "ana@ex.com", domain.PermReader)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.CreateCalendarShare(ctx, cal.ID, "dueno", "bea@ex.com", domain.PermWriter); err != nil {
		t.Fatal(err)
	}
	inicio := time.Now().Add(2 * time.Hour).UTC().Truncate(time.Second)
	privado := eventWithAlarm(cal.ID, "privado", inicio)
	privado.Classification = domain.ClassPrivate
	for _, in := range []domain.EventInput{eventWithAlarm(cal.ID, "suelto", inicio), serieConAlarma(cal.ID, "diaria", inicio), privado} {
		if _, _, err := st.CreateEvent(ctx, in); err != nil {
			t.Fatalf("CreateEvent: %v", err)
		}
	}
	uidsDe := func(l []store.DueReminder, err error) []string {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		uids := make([]string, 0, len(l))
		for _, r := range l {
			uids = append(uids, r.UID)
		}
		slices.Sort(uids)
		return uids
	}
	vencidos := func(q store.Persona, ahora time.Time) []string {
		t.Helper()
		return uidsDe(st.ListDueReminders(ctx, q, ahora, nil, 50))
	}
	igual := func(que string, got []string, quiero ...string) {
		t.Helper()
		if !slices.Equal(got, quiero) {
			t.Fatalf("%s = %v, quiero %v", que, got, quiero)
		}
	}

	// Lo próximo: con cada repetición, y sin el privado para quien no es su dueño.
	proximos := func(q store.Persona) []string {
		t.Helper()
		return uidsDe(st.ListUpcomingReminders(ctx, q, time.Now(), inicio.AddDate(0, 0, 1), 50))
	}
	igual("próximos del dueño", proximos(dueno), "diaria", "diaria", "privado", "suelto")
	igual("próximos de Ana", proximos(ana), "diaria", "diaria", "suelto")
	igual("próximos de quien no lo ve", proximos(store.Persona{Sub: "eva", Email: "eva@ex.com"}))

	// La campana, y la página siguiente.
	igual("vencidos del dueño", vencidos(dueno, inicio), "diaria", "privado", "suelto")
	igual("vencidos de Ana", vencidos(ana, inicio), "diaria", "suelto")
	pagina, err := st.ListDueReminders(ctx, ana, inicio, nil, 1)
	if err != nil || len(pagina) != 1 {
		t.Fatalf("primera página = %v, %v", pagina, err)
	}
	resto, err := st.ListDueReminders(ctx, ana, inicio, &store.ReminderCursor{TriggerAt: pagina[0].TriggerAt, ID: pagina[0].ID}, 50)
	if err != nil || len(resto) != 1 || resto[0].ID == pagina[0].ID {
		t.Fatalf("segunda página = %v, %v", resto, err)
	}

	// Se entrega a todos; el privado, solo a su dueño.
	ids := map[string]uuid.UUID{}
	for _, r := range reclamar(ctx, t, st, inicio) {
		ids[r.UID] = r.ID
		quiero := []string{"dueno", hubnotify.PorCorreo("ana@ex.com"), hubnotify.PorCorreo("bea@ex.com")}
		if r.UID == "privado" {
			quiero = quiero[:1]
		}
		slices.Sort(quiero[1:])
		slices.Sort(r.Para[1:])
		igual("destinatarios de "+r.UID, r.Para, quiero...)
	}
	if len(ids) != 3 {
		t.Fatalf("reclamados = %v", ids)
	}

	// Lo que no llegó a alguien vuelve solo para esa persona.
	if err := st.DevolverRecordatorios(ctx, []store.DueReminder{{ID: ids["suelto"], Tenant: "acme", Para: []string{hubnotify.PorCorreo("bea@ex.com")}}}); err != nil {
		t.Fatal(err)
	}
	if l := reclamar(ctx, t, st, inicio); len(l) != 1 || !slices.Equal(l[0].Para, []string{hubnotify.PorCorreo("bea@ex.com")}) {
		t.Fatalf("reintento = %+v", l)
	}

	// Descartar es de cada uno, y no se puede con el que no se ve.
	if err := st.DismissReminder(ctx, ana, ids["privado"]); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("Ana descarta el privado: %v", err)
	}
	for range 2 {
		if err := st.DismissReminder(ctx, ana, ids["suelto"]); err != nil {
			t.Fatal(err)
		}
	}
	igual("Ana, tras descartar el suelto", vencidos(ana, inicio), "diaria")
	igual("Bea, tras descartarlo Ana", vencidos(bea, inicio), "diaria", "suelto")
	igual("el dueño, tras descartarlo Ana", vencidos(dueno, inicio), "diaria", "privado", "suelto")

	// Posponer también, sea quien sea: los demás ni lo pierden ni lo reciben otra vez.
	hasta := inicio.Add(30 * time.Minute)
	for _, q := range []store.Persona{dueno, ana} {
		if err := st.SnoozeReminder(ctx, q, ids["diaria"], hasta); err != nil {
			t.Fatalf("%s pospone: %v", q.Sub, err)
		}
	}
	igual("el dueño, tras posponer", vencidos(dueno, inicio), "privado", "suelto")
	igual("Ana, tras posponer", vencidos(ana, inicio))
	igual("Bea, tras posponer los otros", vencidos(bea, inicio), "diaria", "suelto")
	var otraVez []string
	for _, r := range reclamar(ctx, t, st, hasta) {
		if r.UID != "diaria" || !r.Copia {
			t.Fatalf("reclamado de más: %+v", r)
		}
		otraVez = append(otraVez, r.Para...)
	}
	slices.Sort(otraVez)
	igual("a quién vuelve a sonar", otraVez, "ana", "dueno")

	// Y al dejar de compartir se va todo lo suyo, también lo pospuesto.
	if err := st.SnoozeReminder(ctx, ana, ids["diaria"], hasta.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err := st.RevokeCalendarShare(ctx, cal.ID, deAna.ID, "dueno"); err != nil {
		t.Fatal(err)
	}
	igual("Ana, sin permiso", vencidos(ana, hasta.Add(time.Hour)))
	if l := reclamar(ctx, t, st, hasta.Add(time.Hour)); len(l) != 0 {
		t.Fatalf("sigue sonando sin permiso: %+v", l)
	}
	// La serie sigue: las copias pospuestas no cuentan como su siguiente aviso.
	if l := reclamar(ctx, t, st, inicio.AddDate(0, 0, 1)); len(l) != 1 || l[0].UID != "diaria" || l[0].Copia {
		t.Fatalf("la siguiente repetición = %+v", l)
	}
}

// Borrar un calendario calla sus recordatorios, para su dueño y para los demás.
func TestBorrarElCalendarioQuitaSusRecordatorios(t *testing.T) {
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	st := store.New(h.Pool)
	ctx := tenantCtx("acme")
	calendarioDe(ctx, t, st, "dueno") // el primero puede ser el de por defecto, que no se borra
	cal, err := st.CreateCalendar(ctx, store.NewCalendar{OwnerSub: "dueno", Name: "otro", DisplayName: "Otro"})
	if err != nil {
		t.Fatal(err)
	}
	inicio := time.Now().Add(2 * time.Hour).UTC().Truncate(time.Second)
	if _, _, err := st.CreateEvent(ctx, eventWithAlarm(cal.ID, "uno", inicio)); err != nil {
		t.Fatal(err)
	}
	if err := st.DeleteCalendar(ctx, cal.ID); err != nil {
		t.Fatal(err)
	}
	if l := reclamar(ctx, t, st, inicio); len(l) != 0 {
		t.Fatalf("avisa un calendario borrado: %+v", l)
	}
}
