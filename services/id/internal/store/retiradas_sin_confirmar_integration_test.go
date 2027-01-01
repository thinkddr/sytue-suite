// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

package store_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/platform/pkg/events"
	"git.sytue.eu/sytue/one/platform/pkg/pgtest"
	"git.sytue.eu/sytue/one/services/id/db"
	"git.sytue.eu/sytue/one/services/id/internal/domain"
	"git.sytue.eu/sytue/one/services/id/internal/store"
)

// Las retiradas de Rooms que ninguna purga espera —la de una organización
// eliminada y el «deleted» de las cuentas purgadas— las vigila
// RetiradasSinConfirmar (y el aviso de http.AvisarRetiradasSinConfirmar).
// Contra PostgreSQL:
//
//   - una fila por organización con su estado de hoy, cuántas personas distintas
//     (eliminarla dos veces encola dos retiradas por persona), desde cuándo, el
//     mayor número de intentos y lo que contestó Rooms;
//   - una reactivada después sale con su estado («active»), no como eliminada, y
//     la activación que encoló reactivarla no cuenta: no es una retirada;
//   - el «deleted» de las cuentas purgadas, todas en una fila sin organización,
//     con la más antigua;
//   - solo lo sin entregar y encolado antes del corte, y nunca la revocación de
//     una cuenta entera, que la vigila la purga.
func TestLasRetiradasSinConfirmarSeAgrupanPorOrganizacion(t *testing.T) {
	t.Parallel()
	st, ctx, rooms, _ := conRoomsConmutable(t)
	vieja, ana := orgConMiembro(ctx, t, st, "retirada-vieja")
	bea := seedUser(ctx, t, st, "bea@retirada-vieja.example")
	if err := st.UpsertMembership(ctx, nil, domain.Membership{OrgID: vieja.ID, UserID: bea.ID, Role: domain.RoleMember}); err != nil {
		t.Fatal(err)
	}
	reciente, _ := orgConMiembro(ctx, t, st, "retirada-reciente")
	reactivada, _ := orgConMiembro(ctx, t, st, "retirada-reactivada")
	orgs := []domain.Organization{vieja, reciente, reactivada}

	// Suspendidas con Rooms en pie y eliminadas con Rooms caído: la retirada de
	// cada persona queda en el outbox (encolarRetiradaDeOrganizacion). La vieja se
	// elimina dos veces (un reintento, un doble clic): dos retiradas por persona.
	// La reactivada vuelve a estar activa, y eso encola su activación.
	rooms(nil)
	for _, org := range orgs {
		if _, err := st.SetOrgStatus(ctx, nil, org.ID, domain.StatusSuspended); err != nil {
			t.Fatalf("suspender %s: %v", org.Slug, err)
		}
	}
	rooms(errors.New("rooms caído"))
	for _, org := range append(orgs, vieja) {
		if _, err := st.SetOrgStatus(ctx, nil, org.ID, domain.StatusDeleted); err != nil {
			t.Fatalf("eliminar %s: %v", org.Slug, err)
		}
	}
	if _, err := st.SetOrgStatus(ctx, nil, reactivada.ID, domain.StatusActive); err != nil {
		t.Fatalf("reactivar %s: %v", reactivada.Slug, err)
	}
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := st.DB().Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	// Las de la vieja, encoladas hace nueve días; las de Ana, con lo que contestó
	// Rooms. Las de la reactivada, hace ocho, y su activación con más intentos que
	// su retirada: si contara, se vería en Intentos.
	exec(`UPDATE events_outbox SET created_at = now() - interval '9 days', attempts = 5
		WHERE type = $1 AND payload->>'tenant' = $2`, store.MatrixAccessRevoked, vieja.Slug)
	exec(`UPDATE events_outbox SET attempts = 7, last_error = 'rooms no confirmó la revocación de Matrix: respondió 409'
		WHERE type = $1 AND payload->>'tenant' = $2 AND payload->>'subject' = $3`, store.MatrixAccessRevoked, vieja.Slug, ana.ID)
	exec(`UPDATE events_outbox SET created_at = now() - interval '8 days', attempts = 5
		WHERE payload->>'tenant' = $1`, reactivada.Slug)
	exec(`UPDATE events_outbox SET attempts = 99 WHERE type = $1 AND payload->>'tenant' = $2`, store.MatrixAccessActive, reactivada.Slug)
	if n := contarFilas(ctx, t, st, `SELECT count(*) FROM events_outbox WHERE type = $1 AND payload->>'tenant' = $2`, store.MatrixAccessRevoked, vieja.Slug); n != 4 {
		t.Fatalf("retiradas de %s en el outbox = %d; quiero 4, dos por persona", vieja.Slug, n)
	}
	if n := contarFilas(ctx, t, st, `SELECT count(*) FROM events_outbox WHERE type = $1 AND payload->>'tenant' = $2`, store.MatrixAccessActive, reactivada.Slug); n != 1 {
		t.Fatalf("activaciones de %s en el outbox = %d; quiero la de reactivarla", reactivada.Slug, n)
	}

	publicar := func(tipo string, c store.MatrixAccessChange, hace time.Duration, entregada bool) {
		t.Helper()
		ev, err := events.NewEvent(store.MatrixAccessChannel, tipo, c.Tenant, c)
		if err != nil {
			t.Fatal(err)
		}
		if err := events.Publish(ctx, st.DB(), ev); err != nil {
			t.Fatal(err)
		}
		exec(`UPDATE events_outbox SET created_at = now() - make_interval(secs => $2), attempts = 3,
			processed_at = CASE WHEN $3 THEN now() END WHERE id = $1`, ev.ID, hace.Seconds(), entregada)
	}
	// El «deleted» de tres cuentas purgadas: la más antigua de hace diez días, otra
	// de hace ocho y una de ahora. Y una cuarta ya entregada, que no cuenta.
	const (
		purgadaAntigua = "0b7a1e9c-0000-4000-8000-000000000001"
		purgadaOcho    = "0b7a1e9c-0000-4000-8000-000000000002"
		purgadaAhora   = "0b7a1e9c-0000-4000-8000-000000000003"
		purgadaHecha   = "0b7a1e9c-0000-4000-8000-000000000004"
	)
	dia := 24 * time.Hour
	publicar(store.MatrixAccessRevoked, store.MatrixAccessChange{Subject: purgadaOcho, Status: "deleted", Version: 1}, 8*dia, false)
	publicar(store.MatrixAccessRevoked, store.MatrixAccessChange{Subject: purgadaAntigua, Status: "deleted", Version: 2}, 10*dia, false)
	publicar(store.MatrixAccessRevoked, store.MatrixAccessChange{Subject: purgadaAhora, Status: "deleted", Version: 3}, 0, false)
	publicar(store.MatrixAccessRevoked, store.MatrixAccessChange{Subject: purgadaHecha, Status: "deleted", Version: 4}, 11*dia, true)
	// Igual de viejas, y no cuentan: la revocación de una cuenta entera, la
	// retirada de otra organización que ya se entregó y la activación sin entregar
	// de una organización que no tiene ninguna retirada.
	publicar(store.MatrixAccessRevoked, store.MatrixAccessChange{Subject: ana.ID, Status: "suspended", Version: 5}, 9*dia, false)
	publicar(store.MatrixAccessRevoked, store.MatrixAccessChange{Subject: ana.ID, Tenant: "entregada", Status: "removed", Version: 6}, 9*dia, true)
	publicar(store.MatrixAccessActive, store.MatrixAccessChange{Subject: ana.ID, Tenant: "solo-activacion", Status: "active", Version: 7}, 9*dia, false)

	got, err := st.RetiradasSinConfirmar(ctx, time.Now().Add(-7*dia))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 || got[0].Organizacion != "" || got[1].Organizacion != vieja.Slug || got[2].Organizacion != reactivada.Slug {
		t.Fatalf("retiradas sin confirmar = %+v; quiero, por antigüedad, las cuentas purgadas, %s y %s", got, vieja.Slug, reactivada.Slug)
	}
	cerca := func(desde time.Time, hace time.Duration) bool {
		d := time.Since(desde)
		return d > hace-time.Minute && d < hace+time.Minute
	}
	if p := got[0]; p.EstadoOrganizacion != "" || p.Personas != 2 || p.LaMasAntigua != purgadaAntigua || p.Intentos != 3 || !cerca(p.Desde, 10*dia) {
		t.Fatalf("borrado de las cuentas purgadas = %+v; quiero 2 cuentas, la más antigua %s, hace diez días", p, purgadaAntigua)
	}
	if r := got[1]; r.EstadoOrganizacion != "deleted" || r.Personas != 2 || r.Intentos != 7 || !strings.Contains(r.UltimoError, "409") || !cerca(r.Desde, 9*dia) {
		t.Fatalf("retirada de %s = %+v; quiero eliminada, 2 personas (no 4 filas), 7 intentos, el 409 de Rooms y hace nueve días", vieja.Slug, r)
	}
	if r := got[2]; r.EstadoOrganizacion != "active" || r.Personas != 1 || r.Intentos != 5 {
		t.Fatalf("retirada de %s = %+v; quiero activa, 1 persona y los 5 intentos de la retirada (no los 99 de la activación)", reactivada.Slug, r)
	}

	// Con un corte que no deja ninguna fuera, también la reciente y la cuenta
	// purgada de ahora.
	todas, err := st.RetiradasSinConfirmar(ctx, time.Now().Add(time.Minute))
	if err != nil || len(todas) != 4 || todas[0].Personas != 3 || todas[3].Organizacion != reciente.Slug || todas[3].EstadoOrganizacion != "deleted" {
		t.Fatalf("sin corte = %+v, %v; quiero las tres cuentas purgadas, %s, %s y después %s", todas, err, vieja.Slug, reactivada.Slug, reciente.Slug)
	}
}

// contarFilas devuelve el count(*) de la consulta.
func contarFilas(ctx context.Context, t *testing.T, st *store.Store, sql string, args ...any) int {
	t.Helper()
	var n int
	if err := st.DB().QueryRow(ctx, sql, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// Una instalación que nunca entregó a Rooms no tiene events_outbox: no hay nada
// que vigilar, y la consulta ni se intenta (no se llegaría a planificar).
func TestSinOutboxNoHayRetiradasSinConfirmarQueVigilar(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	st := store.New(h.Pool)
	got, err := st.RetiradasSinConfirmar(context.Background(), time.Now())
	if err != nil || got != nil {
		t.Fatalf("sin outbox = %+v, %v; quiero nada y sin error", got, err)
	}
}
