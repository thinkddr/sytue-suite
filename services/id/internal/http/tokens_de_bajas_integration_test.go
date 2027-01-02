// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

package http

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"

	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/platform/pkg/pgtest"
	clouddb "git.sytue.eu/sytue/one/services/cloud/db"
	"git.sytue.eu/sytue/one/services/id/internal/domain"
)

// Los tokens de DevX de quien ya no está en la organización dejan de existir, y solo
// esos: ni los de quien sigue, ni los de otra organización de la misma persona, ni los
// de quien todavía no ha pasado a la que absorbe a la suya.
func TestBarrerTokensDeBajas(t *testing.T) {
	t.Parallel()
	l := newLiveServer(t)
	ctx := l.ctx
	cloud := pgtest.New(t, clouddb.Migrations, clouddb.MigrationsDir)
	hayDevX := false
	l.srv.basesDeServicio = func(_ context.Context, svc string) (pg.Database, func(), error) {
		if svc == "cloud" && hayDevX {
			return cloud.Pool, func() {}, nil
		}
		return nil, nil, &pgconn.PgError{Code: "3D000", Message: "database does not exist"}
	}
	// PostgreSQL suelta el cerrojo de la pasada anterior cuando su sesión acaba de cerrarse,
	// un poco después: sin esperar, la siguiente puede verlo cogido y no hacer nada.
	barrer := func() {
		t.Helper()
		for limite, cogidos := time.Now().Add(10*time.Second), 1; ; time.Sleep(5 * time.Millisecond) {
			if err := l.st.DB().QueryRow(ctx, `SELECT count(*) FROM pg_locks l JOIN pg_database d ON d.oid = l.database
				WHERE l.locktype = 'advisory' AND d.datname = current_database()`).Scan(&cogidos); err != nil {
				t.Fatal(err)
			}
			if cogidos == 0 {
				break
			}
			if time.Now().After(limite) {
				t.Fatal("el cerrojo de la pasada anterior no se suelta")
			}
		}
		if err := l.srv.BarrerTokensDeBajas(ctx); err != nil {
			t.Fatal(err)
		}
	}
	barrer() // sin DevX en el despliegue no es un fallo
	hayDevX = true

	org := func(slug string) domain.Organization {
		t.Helper()
		o, err := l.st.CreateOrg(ctx, nil, domain.Organization{Slug: slug, Name: slug})
		if err != nil {
			t.Fatal(err)
		}
		return o
	}
	acme, otra, absorbida := org("acme"), org("otra"), org("absorbida")
	persona := func(email string, orgs ...domain.Organization) string {
		t.Helper()
		u := l.mkUser(t, email, "")
		for _, o := range orgs {
			if err := l.st.UpsertMembership(ctx, nil, domain.Membership{OrgID: o.ID, UserID: u.ID, Role: domain.RoleAdmin}); err != nil {
				t.Fatal(err)
			}
		}
		return u.ID
	}
	sigue := persona("sigue@acme.test", acme)
	seFue := persona("sefue@acme.test", acme, otra)
	suspendida := persona("suspendida@acme.test", acme)
	cerrada := persona("cerrada@acme.test", acme)
	llega := persona("llega@acme.test", absorbida)

	db := cloud.PoolSinRLS(t)
	token := func(tenant, nombre, autor string) {
		t.Helper()
		if _, err := db.Exec(ctx, `INSERT INTO api_tokens (tenant, name, token_hash, scope, created_by)
			VALUES ($1, $2, $2, 'deploy', $3)`, tenant, nombre, autor); err != nil {
			t.Fatal(err)
		}
	}
	quedan := func() []string {
		t.Helper()
		var out []string
		if err := db.QueryRow(ctx, `SELECT coalesce(array_agg(name ORDER BY name), '{}') FROM api_tokens`).Scan(&out); err != nil {
			t.Fatal(err)
		}
		return out
	}
	token("acme", "a-sigue", sigue)
	token("acme", "b-se-fue", seFue)
	token("acme", "c-se-fue", seFue)
	token("otra", "d-se-fue-en-otra", seFue)
	token("acme", "e-suspendida", suspendida)
	token("acme", "f-cerrada", cerrada)
	token("acme", "g-llega", llega)
	token("acme", "h-sin-cuenta", "de-antes")
	token("no-existe", "i-sin-organizacion", seFue)
	todos := quedan()

	// Con todo el mundo dentro, y una fusión que ya ha movido los datos y aún no la
	// identidad, no se toca nada.
	m, err := l.st.CreateOrgMerge(ctx, nil, absorbida.ID, acme.ID, sigue)
	if err != nil {
		t.Fatal(err)
	}
	barrer()
	if got := quedan(); !slices.Equal(got, todos) {
		t.Fatalf("nadie se ha ido y quedan %v", got)
	}

	for _, sql := range []string{
		`DELETE FROM memberships WHERE org_id='` + acme.ID + `' AND user_id='` + seFue + `'`,
		`UPDATE memberships SET suspended_at=now() WHERE user_id='` + suspendida + `'`,
		`UPDATE users SET status='suspended' WHERE id='` + cerrada + `'`,
	} {
		if _, err := l.st.DB().Exec(ctx, sql); err != nil {
			t.Fatal(err)
		}
	}
	for range 2 {
		barrer()
	}
	want := []string{"a-sigue", "d-se-fue-en-otra", "g-llega", "h-sin-cuenta", "i-sin-organizacion"}
	if got := quedan(); !slices.Equal(got, want) {
		t.Fatalf("quedan %v, quiero %v", got, want)
	}

	// Sin la fusión, quien es de la otra ya no pinta nada aquí.
	if _, err := l.st.DB().Exec(ctx, `UPDATE org_merges SET status='completed' WHERE id=$1`, m.ID); err != nil {
		t.Fatal(err)
	}
	barrer()
	if got := quedan(); slices.Contains(got, "g-llega") {
		t.Errorf("la fusión terminó y sigue el de quien no es de la organización: %v", got)
	}

	// Una vez cada uno, en la auditoría de las dos.
	var enDevX, enID int
	if err := db.QueryRow(ctx, `SELECT count(*) FROM audit_events WHERE tenant='acme' AND action='token.revoke'
		AND detail_json->>'reason'='member_left' AND detail_json->>'name' = ANY('{b-se-fue,c-se-fue,e-suspendida,f-cerrada,g-llega}')`).Scan(&enDevX); err != nil {
		t.Fatal(err)
	}
	if err := l.st.DB().QueryRow(ctx, `SELECT count(*) FROM audit_log WHERE org_id=$1 AND action='org.api_tokens.revoked'`, acme.ID).Scan(&enID); err != nil {
		t.Fatal(err)
	}
	if enDevX != 5 || enID != 4 {
		t.Errorf("auditoría: %d en DevX (quiero 5) y %d en Sytue ID (quiero 4)", enDevX, enID)
	}
}
