// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

package merge

import (
	"strings"
	"testing"
	"testing/fstest"

	"git.sytue.eu/sytue/one/platform/pkg/pgtest"
)

// Segunda revisión de D2, hallazgo 4: un índice único con `tenant` dentro de una
// expresión choca al mover (aquí, la misma dirección en las dos organizaciones) y la
// consulta de claves no lo sabe mirar. El ensayo lo devuelve como no comprobado en
// vez de saltárselo, y lo que se teme es cierto: MoveService choca.
//
// VISTO EN ROJO (2026-12-07): sin claveSinComprobar el ensayo no devolvía ni choque
// ni índice sin comprobar, y el informe habría dicho que nada impedía la fusión.
func TestUnIndiceConTenantEnUnaExpresionSeDiceNoComprobado(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, fstest.MapFS{"migrations/0001_vacia.up.sql": &fstest.MapFile{Data: []byte(`SELECT 1;`)}}, "migrations")
	ctx := t.Context()
	admin := h.PoolSinRLS(t)
	tablaMovible(t, admin, `CREATE TABLE fusion_buzones(tenant text NOT NULL, local text NOT NULL, dominio text NOT NULL);
	    CREATE UNIQUE INDEX fusion_buzones_direccion ON fusion_buzones (lower(tenant || '/' || local || '@' || dominio))`, "fusion_buzones")
	if _, err := admin.Exec(ctx, `INSERT INTO fusion_buzones VALUES($1,'ana','ejemplo.eu'),($2,'ana','ejemplo.eu')`, origen, destino); err != nil {
		t.Fatal(err)
	}
	choques, sinComprobar := ensayoDeClaves(t, h.Pool)
	if len(choques) != 0 || len(sinComprobar) != 1 || !strings.HasPrefix(sinComprobar[0], "fusion_buzones.fusion_buzones_direccion: ") {
		t.Fatalf("choques %+v, sin comprobar %v: quiero el índice como no comprobado", choques, sinComprobar)
	}
	if _, err := MoveService(ctx, h.Pool, origen, destino); err == nil {
		t.Fatal("este índice choca al mover: si no, la prueba no prueba nada")
	}
}
