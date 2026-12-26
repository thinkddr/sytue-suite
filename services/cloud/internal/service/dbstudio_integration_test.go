// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

package service

import (
	"context"
	"encoding/json"
	"maps"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"git.sytue.eu/sytue/one/platform/pkg/pgtest"
	clouddb "git.sytue.eu/sytue/one/services/cloud/db"
)

// Qué se puede hacer con cada tabla sin firmar: lo que se avisa antes de abrir la API
// a Internet. Cuenta lo dado a PUBLIC y lo dado a una columna, y sin el rol no hay nada.
func TestElAccesoSinFirmarDeCadaTabla(t *testing.T) {
	h := pgtest.New(t, clouddb.Migrations, clouddb.MigrationsDir)
	conn, err := pgx.Connect(t.Context(), h.DSN)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close(context.Background())
	// Los roles son de todo el servidor, que comparten otras pruebas: aquí dentro no se
	// confirma nada.
	tx, err := conn.Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(context.Background()) }()
	leer := func() map[string]string {
		t.Helper()
		rows, err := tx.Query(t.Context(), tablesQuery, dbStudioMaxTables)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		out := map[string]string{}
		for rows.Next() {
			var tb DbTable
			if err := rows.Scan(&tb.Schema, &tb.Name, &tb.RowCount, &tb.PublicAccess); err != nil {
				t.Fatal(err)
			}
			if strings.HasPrefix(tb.Name, "zz_") {
				out[tb.Name] = tb.PublicAccess
			}
		}
		if err := rows.Err(); err != nil {
			t.Fatal(err)
		}
		return out
	}
	exec := func(sql string) {
		t.Helper()
		if _, err := tx.Exec(t.Context(), sql); err != nil {
			t.Fatal(err)
		}
	}
	// Otra prueba ha podido dejarlo creado en el servidor.
	exec(`DO $$ BEGIN
		IF EXISTS (SELECT FROM pg_roles WHERE rolname = 'web_anon') THEN
			ALTER ROLE web_anon RENAME TO zz_web_anon_de_otra_prueba;
		END IF;
	END $$`)
	exec(`CREATE TABLE zz_abierta (id int, clave text); GRANT SELECT ON zz_abierta TO PUBLIC`)
	if got := leer(); got["zz_abierta"] != "" {
		t.Fatalf("sin el rol web_anon no hay quien entre: %v", got)
	}
	exec(`CREATE ROLE web_anon NOLOGIN;
		CREATE TABLE zz_cerrada (id int);
		CREATE TABLE zz_columna (id int, clave text); GRANT SELECT (id) ON zz_columna TO web_anon;
		CREATE TABLE zz_buzon (id int); GRANT INSERT ON zz_buzon TO web_anon;
		CREATE TABLE zz_borrar (id int); GRANT SELECT, DELETE ON zz_borrar TO web_anon;
		CREATE SCHEMA otro; CREATE TABLE otro.zz_fuera (id int); GRANT ALL ON otro.zz_fuera TO web_anon`)
	want := map[string]string{
		"zz_abierta": "read", "zz_cerrada": "", "zz_columna": "read",
		"zz_buzon": "write", "zz_borrar": "write", "zz_fuera": "",
	}
	if got := leer(); !maps.Equal(got, want) {
		t.Errorf("acceso sin firmar = %v, quiero %v", got, want)
	}
}

// El editor de SQL contra un Postgres de verdad: lo que se lee es lo que hay.
func TestElEditorDeSQL(t *testing.T) {
	h := pgtest.New(t, clouddb.Migrations, clouddb.MigrationsDir)
	cfg, err := dbStudioConnConfig(h.DSN)
	if err != nil {
		t.Fatal(err)
	}
	conn, err := pgconn.ConnectConfig(t.Context(), &cfg.Config)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close(context.Background())
	run := func(sql string) (SQLResult, string) {
		t.Helper()
		ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
		defer cancel()
		res := runSQL(ctx, conn, sql)
		blob, err := json.Marshal(res.Rows)
		if err != nil {
			t.Fatalf("%s: la respuesta no cabe en JSON: %v", sql, err)
		}
		return res, string(blob)
	}

	for sql, want := range map[string]string{
		`SELECT 1 AS id, 2 AS id, 3 AS "id (2)"`:                                                             `[{"id":1,"id (2)":2,"id (2) (2)":3}]`,
		`SELECT 9007199254740993::int8 a, 9007199254740991::int8 b`:                                          `[{"a":"9007199254740993","b":9007199254740991}]`,
		`SELECT 10.50::numeric a, 0.1::numeric b, 12345678901234567890.12::numeric c`:                        `[{"a":"10.50","b":0.1,"c":"12345678901234567890.12"}]`,
		`SELECT 'NaN'::float8 a, '-Infinity'::float8 b, 1.5::float8 c, 1e300::float8 d`:                      `[{"a":"NaN","b":"-Infinity","c":1.5,"d":"1e+300"}]`,
		`SELECT 'infinity'::timestamptz a, '2026-02-28'::date b, '1 day 02:00'::interval c, '10:30'::time d`: `[{"a":"infinity","b":"2026-02-28","c":"1 day 02:00:00","d":"10:30:00"}]`,
		`SELECT true a, NULL b, ''::text c, '\xff00'::bytea d, '{1,2}'::int[] e`:                             `[{"a":true,"b":null,"c":"","d":"\\xff00","e":"{1,2}"}]`,
		`SELECT '{"n": 1, "l": [null, "ñ"]}'::jsonb a, 'null'::json b`:                                       `[{"a":{"l":[null,"ñ"],"n":1},"b":null}]`,
		`SELECT '6f6f2b3a-0e6e-4f2a-9f0e-2a7b1c3d4e5f'::uuid a, '10.0.0.0/8'::cidr b`:                        `[{"a":"6f6f2b3a-0e6e-4f2a-9f0e-2a7b1c3d4e5f","b":"10.0.0.0/8"}]`,
	} {
		if res, got := run(sql); res.Error != "" || got != want {
			t.Errorf("%s\n  = %s (%s)\n quiero %s", sql, got, res.Error, want)
		}
	}

	// Una migración pegada entera: todas las sentencias, y las filas de la última.
	res, got := run(`CREATE TABLE pedidos (id int PRIMARY KEY); INSERT INTO pedidos SELECT generate_series(1, 3); SELECT count(*) AS n FROM pedidos;`)
	if res.Error != "" || got != `[{"n":3}]` || res.RowCount != 1 || res.Notice != "CREATE TABLE; INSERT 0 3" {
		t.Errorf("varias sentencias: %+v", res)
	}
	if res, _ := run(`UPDATE pedidos SET id = id + 10`); res.RowCount != 3 || res.Notice != "UPDATE 3" || len(res.Columns) != 0 {
		t.Errorf("una sin filas: %+v", res)
	}
	// Todas o ninguna.
	if res, _ := run(`DELETE FROM pedidos; SELECT no_existe`); !strings.Contains(res.Error, "no_existe") || res.TimedOut {
		t.Errorf("la segunda falla: %+v", res)
	}
	if _, got := run(`SELECT count(*) AS n FROM pedidos`); got != `[{"n":3}]` {
		t.Errorf("la primera se ha quedado a medias: %s", got)
	}

	// Los topes, y que se diga.
	if res, _ := run(`SELECT generate_series(1, 500)`); len(res.Rows) != 500 || res.Truncated {
		t.Errorf("500 justas: %d, %v", len(res.Rows), res.Truncated)
	}
	if res, _ := run(`SELECT generate_series(1, 501)`); len(res.Rows) != 500 || !res.Truncated {
		t.Errorf("501: %d, %v", len(res.Rows), res.Truncated)
	}
	if res, blob := run(`SELECT repeat('a', 60000) FROM generate_series(1, 400)`); !res.Truncated || len(blob) > dbStudioMaxBytes+70000 {
		t.Errorf("por peso: %d filas, %d bytes, %v", len(res.Rows), len(blob), res.Truncated)
	}
	if _, got := run(`SELECT 7 AS id, repeat('a', 5000000) AS b`); got != `[{"b":"[5000000 bytes]","id":7}]` {
		t.Errorf("una celda enorme: %.200s", got)
	}

	if _, err := conn.Exec(t.Context(), `SET statement_timeout = 100`).ReadAll(); err != nil {
		t.Fatal(err)
	}
	if res, _ := run(`SELECT pg_sleep(5)`); !res.TimedOut || res.Error == "" {
		t.Errorf("la que tarda demasiado: %+v", res)
	}
	// Espera unos datos que el editor no puede mandar: se corta igual.
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	if res := runSQL(ctx, conn, `COPY pedidos FROM STDIN`); !res.TimedOut || res.ElapsedMs > 5000 {
		t.Errorf("COPY FROM STDIN: %+v", res)
	}
}
