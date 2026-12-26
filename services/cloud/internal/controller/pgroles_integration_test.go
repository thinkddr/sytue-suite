// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

package controller

import (
	"context"
	"strings"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/platform/pkg/pgtest"
	clouddb "git.sytue.eu/sytue/one/services/cloud/db"
)

// Los roles con los que PostgREST publica la base del cliente, en un Postgres de verdad:
// la aplicación (service_role) lee y escribe también lo que se cree después, el anónimo
// no ve nada, nadie llega a ser el dueño, y crear una tabla avisa a PostgREST.
func TestRolesDePostgRESTEnUnaBaseDeVerdad(t *testing.T) {
	h := pgtest.New(t, clouddb.Migrations, clouddb.MigrationsDir)
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	conn, err := h.PoolSinRLS(t).Acquire(ctx) // el dueño, como el POSTGRES_USER de la imagen
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Release()
	exec := func(sql string) error {
		_, err := conn.Conn().PgConn().Exec(ctx, sql).ReadAll()
		return err
	}
	debe := func(sql string) {
		t.Helper()
		if err := exec(sql); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
	}
	comoRol := func(rol, sql string) error {
		debe("SET SESSION AUTHORIZATION " + postgrestRole)
		defer debe("RESET SESSION AUTHORIZATION")
		if err := exec("SET ROLE " + rol); err != nil {
			return err
		}
		return exec(sql)
	}

	_, sql, _ := strings.Cut(postgrestRolesSQL, "<<'EOSQL'\n")
	sql, _, ok := strings.Cut(sql, "EOSQL\n")
	if !ok {
		t.Fatal("no se encuentra el SQL del script de roles")
	}
	sql = strings.ReplaceAll(sql, ":'pw'", "'inventada'")
	debe(`CREATE TABLE antes (id bigserial PRIMARY KEY, titulo text)`)
	debe(sql)
	debe(sql) // el Job lo repite sobre bases que ya lo tienen

	debe("LISTEN pgrst")
	debe(`CREATE TABLE despues (id bigserial PRIMARY KEY, titulo text);
		ALTER TABLE despues ENABLE ROW LEVEL SECURITY`)
	aviso, err := conn.Conn().WaitForNotification(ctx)
	if err != nil || aviso.Channel != "pgrst" || aviso.Payload != "reload schema" {
		t.Fatalf("PostgREST no se entera de la tabla nueva: %+v, %v", aviso, err)
	}

	for _, tabla := range []string{"antes", "despues"} {
		if err := comoRol(postgrestServiceRole, "INSERT INTO "+tabla+"(titulo) VALUES ('uno'); UPDATE "+
			tabla+" SET titulo = 'dos'; DELETE FROM "+tabla+" WHERE titulo = 'uno'"); err != nil {
			t.Errorf("la aplicación no puede escribir en %q: %v", tabla, err)
		}
		if err := comoRol(postgrestAnonRole, "SELECT * FROM "+tabla); err == nil {
			t.Errorf("sin firmar se lee %q", tabla)
		}
	}
	var n int
	debe("SET ROLE " + postgrestServiceRole)
	if err := conn.QueryRow(ctx, "SELECT count(*) FROM despues").Scan(&n); err != nil || n != 1 {
		t.Errorf("la aplicación ve %d filas de una tabla con políticas, y hay 1: %v", n, err)
	}
	debe("RESET ROLE")
	if err := comoRol(postgrestServiceRole, "DROP TABLE antes"); err == nil {
		t.Error("la aplicación puede borrar tablas por la API")
	}
	var duenio string
	if err := conn.QueryRow(ctx, "SELECT current_user").Scan(&duenio); err != nil {
		t.Fatal(err)
	}
	if err := comoRol(duenio, "SELECT 1"); err == nil {
		t.Error("PostgREST puede hacerse pasar por el dueño de la base")
	}
}
