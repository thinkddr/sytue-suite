// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

package store_test

import (
	"testing"

	"github.com/jackc/pgx/v5"

	"git.sytue.eu/sytue/one/platform/pkg/pgtest"
	"git.sytue.eu/sytue/one/services/mail/db"
	"git.sytue.eu/sytue/one/services/mail/internal/store"
)

// El idioma de la cuenta (migración 0049) viaja con la dirección: el worker de la
// cola lo lee al resolver a quien escribió, sin otra consulta, y lo mismo por la
// principal que por un alias. Una cuenta sin idioma apuntado lo dice vacío (el
// aviso sale en castellano). Y solo escribe si cambia: un envío normal no toca la
// fila de la cuenta.
func TestElIdiomaDeLaCuentaViajaConLaDireccion(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	st := store.New(h.Pool)
	ctx := tenantCtx("mail-idioma")
	acc := seedAccount(ctx, t, st, "idioma@sytue.eu")
	if _, err := st.CreateAlias(ctx, acc.ID, "alias-idioma@sytue.eu"); err != nil {
		t.Fatal(err)
	}

	r, err := st.LookupAddress(ctx, acc.Address)
	if err != nil || r.Locale != "" {
		t.Fatalf("una cuenta recién creada dice idioma %q (%v); quiero vacío", r.Locale, err)
	}
	if err := st.GuardarIdioma(ctx, acc.ID, "de"); err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{acc.Address, "alias-idioma@sytue.eu"} {
		if r, err := st.LookupAddress(ctx, dir); err != nil || r.Locale != "de" {
			t.Fatalf("%s: idioma %q (%v); quiero «de»", dir, r.Locale, err)
		}
	}

	// El mismo idioma no escribe: xmin, la transacción que escribió la fila por
	// última vez, no cambia.
	xmin := func() (v string) {
		t.Helper()
		if err := h.Pool.InTenantTx(ctx, func(tx pgx.Tx) error {
			return tx.QueryRow(ctx, `SELECT xmin::text FROM accounts WHERE tenant = 'mail-idioma' AND id = $1`, acc.ID).Scan(&v)
		}); err != nil {
			t.Fatal(err)
		}
		return v
	}
	antes := xmin()
	if err := st.GuardarIdioma(ctx, acc.ID, "de"); err != nil {
		t.Fatal(err)
	}
	if despues := xmin(); despues != antes {
		t.Fatalf("guardar el mismo idioma reescribe la cuenta (xmin %s → %s)", antes, despues)
	}

	// Otra organización no cambia el idioma de esta cuenta.
	if err := st.GuardarIdioma(tenantCtx("otra-organizacion"), acc.ID, "fr"); err != nil {
		t.Fatal(err)
	}
	if r, _ := st.LookupAddress(ctx, acc.Address); r.Locale != "de" {
		t.Fatalf("otra organización cambió el idioma de la cuenta a %q", r.Locale)
	}
}
