// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

package main

import (
	"testing"

	"git.sytue.eu/sytue/one/platform/pkg/events"
	"git.sytue.eu/sytue/one/platform/pkg/pgtest"
	iddb "git.sytue.eu/sytue/one/services/id/db"
	"git.sytue.eu/sytue/one/services/id/internal/store"
)

// `id matrix-delete-purged` sin Rooms configurado nunca (no hay events_outbox)
// termina bien y no toca nada; con el outbox, encola el borrado de la cuenta
// purgada antes de D1 y una segunda pasada no encola otro. El store va sin
// guardián: con él, encolar en una base sin outbox fallaría en vez de decir que
// no hay nada que hacer.
func TestMatrixDeletePurged(t *testing.T) {
	h := pgtest.New(t, iddb.Migrations, iddb.MigrationsDir)
	ctx := t.Context()
	var id string
	if err := h.Pool.QueryRow(ctx, `INSERT INTO users (email, status, closed_at, personal_data_erased_at, purged_at)
		VALUES ('purgada@acme.example', 'deleted', now(), now(), now()) RETURNING id::text`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	st := store.New(h.Pool)
	if c := borrarEnRoomsLasPurgadas(ctx, st, false); c != 0 {
		t.Fatalf("sin outbox salió con %d; quiero 0: no hay nada que borrar en Rooms", c)
	}

	if err := events.Migrate(h.DSN); err != nil {
		t.Fatal(err)
	}
	contar := func() int {
		var n int
		if err := h.Pool.QueryRow(ctx, `SELECT count(*) FROM events_outbox
			WHERE type = $1 AND payload->>'status' = 'deleted' AND payload->>'subject' = $2`,
			store.MatrixAccessRevoked, id).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	for pasada := 1; pasada <= 2; pasada++ {
		if c := borrarEnRoomsLasPurgadas(ctx, st, true); c != 0 {
			t.Fatalf("pasada %d salió con %d", pasada, c)
		}
		if n := contar(); n != 1 {
			t.Fatalf("tras la pasada %d hay %d borrados encolados; quiero 1", pasada, n)
		}
	}
}
