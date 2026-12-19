// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

package pgtest

import (
	"context"
	"testing"
	"testing/fstest"

	"github.com/jackc/pgx/v5"

	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
)

func TestSchemaDigestDistinguishesSchemas(t *testing.T) {
	a := fstest.MapFS{
		"migrations/0001_init.up.sql": &fstest.MapFile{Data: []byte("CREATE TABLE a (id int);")},
	}
	aCopy := fstest.MapFS{
		"migrations/0001_init.up.sql": &fstest.MapFile{Data: []byte("CREATE TABLE a (id int);")},
	}
	b := fstest.MapFS{
		"migrations/0001_init.up.sql": &fstest.MapFile{Data: []byte("CREATE TABLE b (id int);")},
	}
	da, err := schemaDigest(a, "migrations")
	if err != nil {
		t.Fatal(err)
	}
	da2, err := schemaDigest(aCopy, "migrations")
	if err != nil {
		t.Fatal(err)
	}
	db, err := schemaDigest(b, "migrations")
	if err != nil {
		t.Fatal(err)
	}
	if da != da2 {
		t.Fatalf("mismo esquema dio huellas distintas: %s vs %s", da, da2)
	}
	if da == db {
		t.Fatalf("esquemas distintos dieron la misma huella: %s", da)
	}
}

func TestPlantillaAislaInstanciasYMantieneRLS(t *testing.T) {
	esquema := fstest.MapFS{
		"migrations/0001_init.up.sql": &fstest.MapFile{Data: []byte(`
CREATE TABLE notas_tpl (
    id          bigserial PRIMARY KEY,
    tenant_slug text NOT NULL,
    titulo      text NOT NULL
);
ALTER TABLE notas_tpl ENABLE ROW LEVEL SECURITY;
ALTER TABLE notas_tpl FORCE  ROW LEVEL SECURITY;
CREATE POLICY notas_tpl_tenant ON notas_tpl
    USING (tenant_slug = current_setting('app.tenant', true))
    WITH CHECK (tenant_slug = current_setting('app.tenant', true));
`)},
	}
	h1 := New(t, esquema, "migrations")
	h2 := New(t, esquema, "migrations")

	acme := tenancy.Into(context.Background(), tenancy.Tenant{Slug: "acme"})
	if err := h1.Pool.InTenantTx(acme, func(tx pgx.Tx) error {
		_, err := tx.Exec(acme, `INSERT INTO notas_tpl (tenant_slug, titulo) VALUES ('acme', 'solo en h1')`)
		return err
	}); err != nil {
		t.Fatal(err)
	}

	var n int
	if err := h2.Pool.InTenantTx(acme, func(tx pgx.Tx) error {
		return tx.QueryRow(acme, `SELECT count(*) FROM notas_tpl`).Scan(&n)
	}); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("h2 ve %d filas escritas en h1; quiero 0 (aislamiento roto)", n)
	}
}
