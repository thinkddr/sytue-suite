// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

//go:build integration

package service

import (
	"context"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/platform/pkg/pgtest"
	clouddb "git.sytue.eu/sytue/one/services/cloud/db"
)

// Contra un Postgres de verdad: el plan llega y la tabla sigue como estaba, también con lo
// que el analizador ya habría rechazado antes de llegar aquí.
func TestExplicarNoEjecuta(t *testing.T) {
	h := pgtest.New(t, clouddb.Migrations, clouddb.MigrationsDir)
	ctx := context.Background()
	pc, err := h.Pool.Acquire(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer pc.Release()
	conn := pc.Conn()
	for _, sql := range []string{
		"CREATE TEMP TABLE pedidos (id int)",
		"INSERT INTO pedidos SELECT generate_series(1, 5)",
	} {
		if _, err := conn.Exec(ctx, sql); err != nil {
			t.Fatal(err)
		}
	}

	res, err := explicar(ctx, conn, "DELETE FROM pedidos")
	if err != nil || res.Error != "" || len(res.Rows) == 0 {
		t.Fatalf("sin plan: %+v, %v", res, err)
	}
	if linea, _ := res.Rows[0][res.Columns[0]].(string); !strings.Contains(linea, "Delete on pedidos") {
		t.Fatalf("plan = %q", linea)
	}
	for _, sql := range []string{
		"ANALYZE DELETE FROM pedidos",
		"(ANALYZE) DELETE FROM pedidos",
		"SELECT 1; DELETE FROM pedidos",
		"SELECT 1; COMMIT; DELETE FROM pedidos",
	} {
		if res, err := explicar(ctx, conn, sql); err != nil || res.Error == "" {
			t.Fatalf("%q tenía que ser un error de SQL: %+v, %v", sql, res, err)
		}
	}

	var quedan int
	if err := conn.QueryRow(ctx, "SELECT count(*) FROM pedidos").Scan(&quedan); err != nil {
		t.Fatal(err)
	}
	if quedan != 5 {
		t.Fatalf("quedan %d filas: explicar ha ejecutado algo", quedan)
	}
}
