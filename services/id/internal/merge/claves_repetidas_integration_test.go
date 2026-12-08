// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

// D2: las claves únicas que el origen y el destino ya tienen las dos se dicen antes
// de mover. Con la entrada privada del Hub ligada al ámbito (hub 0017), las fusiones
// ya no se paran todas en el preflight, y lo siguiente que las rompía era esto: el
// UPDATE de `tenant` choca con 23505 en la primera fila repetida, con los servicios
// anteriores ya confirmados.
package merge

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/platform/pkg/pgtest"
	notesdb "git.sytue.eu/sytue/one/services/notes/db"
)

// tablaMovible crea una tabla con la política de fusión, como las de dominio de
// cualquier servicio, para que el inventario la dé por movible.
func tablaMovible(t *testing.T, admin *pg.Pool, ddl, tabla string) {
	t.Helper()
	if _, err := admin.Exec(t.Context(), ddl+`;
ALTER TABLE `+tabla+` ENABLE ROW LEVEL SECURITY;
ALTER TABLE `+tabla+` FORCE ROW LEVEL SECURITY;
CREATE POLICY `+tabla+`_merge ON `+tabla+` USING(current_setting('app.merge',true)='on') WITH CHECK(current_setting('app.merge',true)='on')`); err != nil {
		t.Fatal(err)
	}
}

// choquesDe ensaya el preflight de claves sobre la base, como hace el informe.
func choquesDe(t *testing.T, pool *pg.Pool) []pg.ScopeBoundBlocker {
	t.Helper()
	ctx := t.Context()
	var out []pg.ScopeBoundBlocker
	if err := pool.InTx(ctx, func(tx pgx.Tx) error {
		inventory, err := pg.ConsultaInventarioDeFusion(ctx, tx)
		if err != nil {
			return err
		}
		out, err = clavesQueChocarian(ctx, tx, inventory, origen, destino)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	return out
}

// Una fila por organización (los ajustes de Photos) y una por persona y
// organización (la raíz del Drive): con las dos ya en el destino, el ensayo las
// cuenta con su índice y con quién hay detrás, sin mover nada. Y lo que predice es
// cierto: MoveService falla con 23505.
func TestClaveRepetidaSeDiceAntesDeMover(t *testing.T) {
	h := pgtest.New(t, notesdb.Migrations, notesdb.MigrationsDir)
	ctx := t.Context()
	admin := h.PoolSinRLS(t)
	tablaMovible(t, admin, `CREATE TABLE fusion_ajustes(tenant text PRIMARY KEY, valor text NOT NULL)`, "fusion_ajustes")
	tablaMovible(t, admin, `CREATE TABLE fusion_raices(tenant text NOT NULL, owner_sub text, nombre text NOT NULL,
	    CONSTRAINT fusion_raices_una_por_persona UNIQUE(tenant, owner_sub))`, "fusion_raices")
	if _, err := admin.Exec(ctx, `INSERT INTO fusion_ajustes VALUES($1,'del origen'),($2,'del destino')`, origen, destino); err != nil {
		t.Fatal(err)
	}
	if _, err := admin.Exec(ctx, `INSERT INTO fusion_raices VALUES($1,'alice','raíz'),($2,'alice','raíz'),($1,'bob','raíz'),($1,NULL,'sin dueño'),($2,NULL,'sin dueño')`, origen, destino); err != nil {
		t.Fatal(err)
	}

	choques := choquesDe(t, h.Pool)
	if len(choques) != 2 {
		t.Fatalf("choques: %+v, quiero los dos índices", choques)
	}
	slices.SortFunc(choques, func(a, b pg.ScopeBoundBlocker) int { return strings.Compare(a.Table, b.Table) })
	if a := choques[0]; a.Table != "fusion_ajustes" || a.Constraint != "fusion_ajustes_pkey" || a.Reason != pg.BlockKeyCollision || a.Rows != 1 || len(a.Subjects) != 0 {
		t.Fatalf("ajustes: %+v", a)
	}
	// El NULL no cuenta: sin NULLS NOT DISTINCT, dos NULL no chocan.
	if r := choques[1]; r.Constraint != "fusion_raices_una_por_persona" || r.Rows != 1 || !slices.Equal(r.Subjects, []string{"alice"}) {
		t.Fatalf("raíces: %+v", r)
	}
	if n := cuenta(ctx, t, admin, "fusion_ajustes", destino); n != 1 {
		t.Fatalf("el ensayo tocó el destino: %d filas", n)
	}

	_, err := MoveService(ctx, h.Pool, origen, destino)
	var dbErr *pgconn.PgError
	if !errors.As(err, &dbErr) || dbErr.Code != "23505" {
		t.Fatalf("MoveService debía chocar con 23505, que es lo que el ensayo predice: %v", err)
	}
}

// Lo que el gancho platform_merge_prepare de la base resuelve no bloquea: el ensayo
// lo ejecuta antes de contar. Y lo que el gancho borra se deshace con el ensayo.
func TestElGanchoQueResuelveElChoqueNoBloqueaNiSeQueda(t *testing.T) {
	h := pgtest.New(t, notesdb.Migrations, notesdb.MigrationsDir)
	ctx := t.Context()
	admin := h.PoolSinRLS(t)
	tablaMovible(t, admin, `CREATE TABLE fusion_ajustes(tenant text PRIMARY KEY, valor text NOT NULL)`, "fusion_ajustes")
	if _, err := admin.Exec(ctx, `INSERT INTO fusion_ajustes VALUES($1,'del origen'),($2,'del destino')`, origen, destino); err != nil {
		t.Fatal(err)
	}
	if _, err := admin.Exec(ctx, `CREATE FUNCTION `+PrepareFunc+`(source text, target text) RETURNS text LANGUAGE plpgsql AS $f$
	    BEGIN DELETE FROM fusion_ajustes WHERE tenant = target; RETURN 'ajustes del destino retirados'; END $f$`); err != nil {
		t.Fatal(err)
	}
	if choques := choquesDe(t, h.Pool); len(choques) != 0 {
		t.Fatalf("lo que resuelve el gancho bloqueó: %+v", choques)
	}
	if n := cuenta(ctx, t, admin, "fusion_ajustes", destino); n != 1 {
		t.Fatalf("lo que borró el gancho en el ensayo se quedó borrado: %d filas en el destino", n)
	}
}

// La tabla de estado de Notes trae «soltar» (el guardián v2) y sus capturas no
// están ligadas al ámbito: soltada en el destino, la fuente deja de bloquear. El
// informe se lo dice así al operador.
func TestLaFuenteDeNotesEnElDestinoSeDesbloqueaAlSoltar(t *testing.T) {
	h := pgtest.New(t, notesdb.Migrations, notesdb.MigrationsDir)
	inventory, err := pg.ConsultaInventarioDeFusion(t.Context(), h.Pool)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(inventory.Releasable, "notes_private_storage_states") {
		t.Fatalf("la tabla de estado de Notes no sale como soltable: %+v", inventory.Releasable)
	}
	if !soltarDesbloqueaEnDestino(inventory)["notes_private_storage_states"] {
		t.Fatalf("soltar en el destino de Notes no desbloquea según el inventario: %+v", inventory.ScopeBound)
	}
}
