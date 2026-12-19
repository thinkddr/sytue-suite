// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

// D2, tanda 1: lo que la fusión no sabe mover se dice ANTES de empezar.
//
// «Soltar la fuente» devuelve la fila de estado a `legacy` y deja las capturas de la
// época anterior, que son inmutables (PST01 a cualquier UPDATE) y apuntan a esa fila
// con una FK sin cascada. Nada las registraba como ligadas al ámbito, así que el
// inventario las daba por movibles y el preflight no las miraba: la fusión empezaba,
// confirmaba mail, drive, docs, calendar, contacts, rooms y hub, y fallaba en notes.
// Estas pruebas fijan que ahora el preflight las cuenta y que ninguna fusión llega a
// mover nada con ellas dentro.
package merge

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/platform/pkg/pgtest"
	iddb "git.sytue.eu/sytue/one/services/id/db"
	notesdb "git.sytue.eu/sytue/one/services/notes/db"
)

// sembrarCapturaSoltada deja la forma exacta que deja soltar una fuente de Notes: la
// fila de estado en `legacy`, sin época, y dos capturas de la época anterior.
func sembrarCapturaSoltada(t *testing.T, admin *pg.Pool, tenant, owner string) {
	t.Helper()
	ctx := t.Context()
	if _, err := admin.Exec(ctx, `INSERT INTO notes_private_storage_states(tenant,owner_sub) VALUES($1,$2)`, tenant, owner); err != nil {
		t.Fatal(err)
	}
	if _, err := admin.Exec(ctx, `WITH e AS (SELECT gen_random_uuid() AS epoch)
	    INSERT INTO notes_private_storage_snapshot(tenant,owner_sub,epoch,kind,id,payload)
	    SELECT $1,$2,e.epoch,v.kind,v.id,'\x7b7d'::bytea FROM e,(VALUES('notebook','b1'),('note','n1')) v(kind,id)`, tenant, owner); err != nil {
		t.Fatal(err)
	}
}

// sembrarFuenteCongelada deja una fuente de Notes viva: la fila de estado congelada
// con su época y dos capturas de esa misma época, que es lo que sirven los lectores.
func sembrarFuenteCongelada(t *testing.T, admin *pg.Pool, tenant, owner string) {
	t.Helper()
	ctx := t.Context()
	epoca := uuid.New()
	if _, err := admin.Exec(ctx, `INSERT INTO notes_private_storage_states(tenant,owner_sub,mode,epoch,started_at) VALUES($1,$2,'frozen',$3,now())`, tenant, owner, epoca); err != nil {
		t.Fatal(err)
	}
	if _, err := admin.Exec(ctx, `INSERT INTO notes_private_storage_snapshot(tenant,owner_sub,epoch,kind,id,payload)
	    SELECT $1,$2,$3,v.kind,v.id,'\x7b7d'::bytea FROM (VALUES('notebook','b1'),('note','n1')) v(kind,id)`, tenant, owner, epoca); err != nil {
		t.Fatal(err)
	}
}

// cuadernoSinCifrar crea un cuaderno corriente de Notes. Va dentro de una
// transacción marcada con el contrato de escritura de Notes (0017): sin la marca, el
// disparador ALWAYS lo rechaza con 55000 también al rol sin RLS, y la prueba moría
// en la preparación sin llegar a lo que dice probar.
func cuadernoSinCifrar(t *testing.T, admin *pg.Pool, tenant, owner string) {
	t.Helper()
	ctx := t.Context()
	if err := admin.InTx(ctx, func(tx pgx.Tx) error {
		if err := notesdb.MarkWriteTransaction(ctx, tx); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `INSERT INTO notebooks(tenant,owner_sub,title) VALUES($1,$2,'Sin cifrar')`, tenant, owner)
		return err
	}); err != nil {
		t.Fatal(err)
	}
}

// bloqueosDe saca los bloqueos de un error de CheckScopeBoundMerge, y falla si el
// error es un fallo de base de datos: ese es justo el síntoma que no debe volver.
func bloqueosDe(t *testing.T, err error) []pg.ScopeBoundBlocker {
	t.Helper()
	if dbErr, ok := errors.AsType[*pgconn.PgError](err); ok {
		t.Fatalf("la fusión llegó a escribir y falló en la base (%s %s): %v", dbErr.Code, dbErr.ConstraintName, err)
	}
	var bound *pg.ScopeBoundError
	if !errors.Is(err, pg.ErrScopeBoundMerge) || !errors.As(err, &bound) {
		t.Fatalf("se esperaba un bloqueo con su detalle: %v", err)
	}
	return bound.Blockers
}

// Sin la admisión del origen cerrada (MoveService sin el runner que la cierra), la
// base no autoriza la purga y la captura muerta bloquea como antes de la tanda 2:
// en la duda no se borra. Con la admisión cerrada, lo_muerto_integration_test.go.
func TestCapturaSoltadaDelOrigenBloqueaNotesAntesDeMover(t *testing.T) {
	h := pgtest.New(t, notesdb.Migrations, notesdb.MigrationsDir)
	ctx := t.Context()
	admin := h.PoolSinRLS(t)
	sembrarCapturaSoltada(t, admin, origen, "alice")
	cuadernoSinCifrar(t, admin, origen, "bob")
	_, err := MoveService(ctx, h.Pool, origen, destino)
	blockers := bloqueosDe(t, err)
	want := pg.ScopeBoundBlocker{Table: "notes_private_storage_snapshot", Org: "source", Reason: pg.BlockCapture, Rows: 2, Subjects: []string{"alice"}}
	if len(blockers) != 1 || blockers[0].Table != want.Table || blockers[0].Org != want.Org ||
		blockers[0].Reason != want.Reason || blockers[0].Rows != want.Rows || !slices.Equal(blockers[0].Subjects, want.Subjects) {
		t.Fatalf("bloqueo inesperado: %+v, se esperaba %+v", blockers, want)
	}
	for _, tabla := range []string{"notebooks", "notes_private_storage_states", "notes_private_storage_snapshot"} {
		if n := cuenta(ctx, t, admin, tabla, destino); n != 0 {
			t.Fatalf("%s: %d filas movidas al destino con la fusión bloqueada", tabla, n)
		}
	}
}

// La captura del DESTINO no se mueve (el UPDATE es `WHERE tenant = origen`) y no
// estorba: contarla bloquearía fusiones que salen bien.
func TestCapturaDelDestinoNoBloqueaLaFusion(t *testing.T) {
	h := pgtest.New(t, notesdb.Migrations, notesdb.MigrationsDir)
	ctx := t.Context()
	admin := h.PoolSinRLS(t)
	sembrarCapturaSoltada(t, admin, destino, "alice")
	cuadernoSinCifrar(t, admin, origen, "bob")
	if _, err := MoveService(ctx, h.Pool, origen, destino); err != nil {
		t.Fatalf("la captura del destino bloqueó una fusión que no la toca: %v", err)
	}
	if n := cuenta(ctx, t, admin, "notebooks", destino); n != 1 {
		t.Fatalf("notebooks en el destino: %d, se esperaba 1", n)
	}
}

// estadoDeNotes deja la fila de estado de una persona en `legacy`, con la historia
// de soltar que se le pase (vacía: nunca ha salido de `legacy`).
func estadoDeNotes(t *testing.T, admin *pg.Pool, tenant, owner string, releases ...string) {
	t.Helper()
	historia := "[]"
	if len(releases) > 0 {
		historia = `[{"epoch":"` + strings.Join(releases, `"},{"epoch":"`) + `"}]`
	}
	if _, err := admin.Exec(t.Context(), `INSERT INTO notes_private_storage_states(tenant,owner_sub,releases) VALUES($1,$2,$3::jsonb)`, tenant, owner, historia); err != nil {
		t.Fatal(err)
	}
}

func historiaDe(t *testing.T, admin *pg.Pool, tenant, owner string) string {
	t.Helper()
	var h string
	if err := admin.QueryRow(t.Context(), `SELECT releases::text FROM notes_private_storage_states WHERE tenant=$1 AND owner_sub=$2`, tenant, owner).Scan(&h); err != nil {
		t.Fatal(err)
	}
	return h
}

// La misma persona con fila `legacy` sin historia en las dos: es lo normal (el Hub
// la crea con cada aviso) y no lleva nada. Antes el UPDATE chocaba con la clave
// (tenant, owner_sub) y daba 23505 a mitad de la fusión; luego se bloqueaba siempre.
// Ahora se queda una sola fila y la fusión sigue.
func TestPersonaEnLasDosSinHistoriaSeJuntaAlMover(t *testing.T) {
	h := pgtest.New(t, notesdb.Migrations, notesdb.MigrationsDir)
	ctx := t.Context()
	admin := h.PoolSinRLS(t)
	estadoDeNotes(t, admin, origen, "alice")
	estadoDeNotes(t, admin, destino, "alice")
	res, err := MoveService(ctx, h.Pool, origen, destino)
	if err != nil {
		t.Fatalf("la persona en las dos sin historia bloqueó la fusión: %v", err)
	}
	if res.Joined["notes_private_storage_states"] != 1 {
		t.Fatalf("filas juntadas: %v, quiero 1 en notes_private_storage_states", res.Joined)
	}
	if n := cuenta(ctx, t, admin, "notes_private_storage_states", destino); n != 1 {
		t.Fatalf("estados en el destino: %d, quiero 1", n)
	}
	if n := cuenta(ctx, t, admin, "notes_private_storage_states", origen); n != 0 {
		t.Fatalf("estados en el origen: %d, quiero 0", n)
	}
}

// Si la del origen tiene historia de soltar y la del destino no, se queda la del
// origen: la historia viaja con su fila y la vacía es la que se retira.
func TestLaHistoriaDelOrigenViajaConSuFila(t *testing.T) {
	h := pgtest.New(t, notesdb.Migrations, notesdb.MigrationsDir)
	ctx := t.Context()
	admin := h.PoolSinRLS(t)
	epoca := uuid.NewString()
	estadoDeNotes(t, admin, origen, "alice", epoca)
	estadoDeNotes(t, admin, destino, "alice")
	if _, err := MoveService(ctx, h.Pool, origen, destino); err != nil {
		t.Fatalf("la historia en el origen bloqueó la fusión: %v", err)
	}
	if got := historiaDe(t, admin, destino, "alice"); !strings.Contains(got, epoca) {
		t.Fatalf("la historia de soltar se perdió al juntar: %s", got)
	}
}

// Con historia en las dos no hay cuál quedarse sin tirar una: se declara antes de
// mover y no se toca nada.
func TestPersonaConHistoriaEnLasDosBloqueaAntesDeMover(t *testing.T) {
	h := pgtest.New(t, notesdb.Migrations, notesdb.MigrationsDir)
	ctx := t.Context()
	admin := h.PoolSinRLS(t)
	estadoDeNotes(t, admin, origen, "alice", uuid.NewString())
	estadoDeNotes(t, admin, destino, "alice", uuid.NewString())
	_, err := MoveService(ctx, h.Pool, origen, destino)
	blockers := bloqueosDe(t, err)
	if len(blockers) != 1 || blockers[0].Reason != pg.BlockSharedState || blockers[0].Org != "source" ||
		blockers[0].Rows != 1 || !slices.Equal(blockers[0].Subjects, []string{"alice"}) {
		t.Fatalf("bloqueo inesperado: %+v", blockers)
	}
	if n := cuenta(ctx, t, admin, "notes_private_storage_states", origen); n != 1 {
		t.Fatalf("estados en el origen: %d, quiero el suyo intacto", n)
	}
}

// El hueco de la revisión: el preflight pasa con la persona solo en el origen, y
// durante la fusión le llega un aviso en el destino que crea su fila `legacy` (la
// admisión cerrada lo deja pasar). Antes, MoveService fallaba ahí con los servicios
// anteriores ya confirmados y reanudar volvía a fallar siempre.
func TestFilaDeEstadoQueNaceTrasElPreflightNoDejaLaFusionAMedias(t *testing.T) {
	h := pgtest.New(t, notesdb.Migrations, notesdb.MigrationsDir)
	ctx := t.Context()
	admin := h.PoolSinRLS(t)
	epoca := uuid.NewString()
	estadoDeNotes(t, admin, origen, "alice", epoca)
	if err := h.Pool.InTx(ctx, func(tx pgx.Tx) error {
		inventory, err := pg.ConsultaInventarioDeFusion(ctx, tx)
		if err != nil {
			return err
		}
		return pg.CheckScopeBoundMerge(ctx, tx, inventory, origen, destino)
	}); err != nil {
		t.Fatalf("el preflight debía pasar con la persona solo en el origen: %v", err)
	}
	estadoDeNotes(t, admin, destino, "alice")
	if _, err := MoveService(ctx, h.Pool, origen, destino); err != nil {
		t.Fatalf("una fila nacida tras el preflight dejó la fusión a medias: %v", err)
	}
	if got := historiaDe(t, admin, destino, "alice"); !strings.Contains(got, epoca) {
		t.Fatalf("se quedó la fila nueva y no la de la historia: %s", got)
	}
}

// Tras soltar una fuente, la tabla de estado de Notes lleva el guardián v2 (mismo
// nombre de disparador, otra función) y el de admisión. Quitado el de admisión, el
// inventario la tiene que seguir reconociendo por el v2: si no, su fuente congelada
// pasaría por dato movible.
func TestInventarioReconoceElGuardianDeEstadoV2(t *testing.T) {
	h := pgtest.New(t, notesdb.Migrations, notesdb.MigrationsDir)
	ctx := t.Context()
	admin := h.PoolSinRLS(t)
	var v2 bool
	if err := admin.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM pg_trigger t JOIN pg_proc f ON f.oid=t.tgfoid
	    WHERE t.tgrelid='notes_private_storage_states'::regclass AND f.proname='sytue_private_storage_state_scope_guard_v2')`).Scan(&v2); err != nil || !v2 {
		t.Fatalf("el esquema de Notes ya no instala el guardián v2: %v %v", v2, err)
	}
	if _, err := admin.Exec(ctx, `DROP TRIGGER scope_bound_admission ON notes_private_storage_states;
	    DROP TRIGGER scope_bound_admission_commit ON notes_private_storage_states`); err != nil {
		t.Fatal(err)
	}
	inventory, err := pg.ConsultaInventarioDeFusion(ctx, h.Pool)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(inventory.PrivateStates, "notes_private_storage_states") {
		t.Fatalf("la tabla de estado con solo el guardián v2 salió del inventario de estados: %+v", inventory.PrivateStates)
	}
	if !slices.Contains(inventory.Captures, "notes_private_storage_snapshot") {
		t.Fatalf("las capturas de Notes no están en el inventario: %+v", inventory.Captures)
	}
}

// fusionSuite levanta Sytue ID y los dieciséis servicios como bases hermanas: Notes
// con su esquema real y el resto con una tabla de dominio movible con una fila del
// origen, que es lo que delata a un servicio movido antes de tiempo.
func fusionSuite(t *testing.T) (*pgtest.Harness, map[string]*pgtest.Harness) {
	t.Helper()
	minimal := fstest.MapFS{"migrations/0001_empty.up.sql": &fstest.MapFile{Data: []byte(`SELECT 1;`)}}
	parent := pgtest.New(t, minimal, "migrations")
	identity := parent.Sibling(t, "id", iddb.Migrations, iddb.MigrationsDir)
	services := make(map[string]*pgtest.Harness, len(Services))
	for _, service := range Services {
		if service == "notes" {
			services[service] = parent.Sibling(t, service, notesdb.Migrations, notesdb.MigrationsDir)
			continue
		}
		h := parent.Sibling(t, service, minimal, "migrations")
		if _, err := h.PoolSinRLS(t).Exec(t.Context(), `CREATE TABLE fusion_domain_rows(tenant text NOT NULL,payload text NOT NULL);
ALTER TABLE fusion_domain_rows ENABLE ROW LEVEL SECURITY;
ALTER TABLE fusion_domain_rows FORCE ROW LEVEL SECURITY;
CREATE POLICY fusion_domain_merge ON fusion_domain_rows USING(current_setting('app.merge',true)='on') WITH CHECK(current_setting('app.merge',true)='on');
INSERT INTO fusion_domain_rows VALUES('`+origen+`','dato del origen');`); err != nil {
			t.Fatal(err)
		}
		services[service] = h
	}
	return identity, services
}

func TestPreflightNoDejaEmpezarUnaFusionQueNotesDejariaAMedias(t *testing.T) {
	identity, services := fusionSuite(t)
	ctx := t.Context()
	viva, ida, restaurable := uuid.NewString(), uuid.NewString(), uuid.NewString()
	// La ida está como la deja «Borrar mi cuenta» vencida la ventana: dada de baja por
	// ella misma y purgada, sin nombre de usuario. La restaurable, como la deja un
	// administrador hoy: un administrador puede devolverle la cuenta.
	if _, err := identity.Pool.Exec(ctx, `INSERT INTO users(id,email,username,status,purged_at,closed_at,closed_by)
	    VALUES($1,'viva@example.test','viva','active',NULL,NULL,NULL),
	          ($2,'ida@example.test',NULL,'deleted',now(),now()-interval '40 days',$2),
	          ($3,'restaurable@example.test','restaurable','deleted',NULL,now(),NULL)`, viva, ida, restaurable); err != nil {
		t.Fatal(err)
	}
	// Fuentes vivas: desde la tanda 2 las de una época soltada ya no bloquean
	// (lo_muerto_integration_test.go), así que lo que deja la fusión a medias es lo
	// que alguien todavía usa.
	notes := services["notes"].PoolSinRLS(t)
	sembrarFuenteCongelada(t, notes, origen, viva)
	sembrarFuenteCongelada(t, notes, origen, ida)
	sembrarFuenteCongelada(t, notes, origen, restaurable)
	// Un `sub` que no es un id de cuenta: no es una cuenta que se haya ido.
	sembrarFuenteCongelada(t, notes, origen, "email:externa@example.test")

	err := Preflight(ctx, identity.AppDSN, origen, destino)
	if err == nil {
		// Así era antes: el preflight pasaba y el bucle del runner movía servicio a
		// servicio hasta tropezar con notes. Se reproduce para que el fallo diga cuánto
		// habría quedado a medias.
		movidos := make([]string, 0, len(Services))
		for _, service := range Services {
			pool := services[service].Pool
			if _, err := MoveService(ctx, pool, origen, destino); err != nil {
				t.Fatalf("Preflight dejó empezar; se movieron %v y falló en %s: %v", movidos, service, err)
			}
			movidos = append(movidos, service)
		}
		t.Fatal("Preflight dejó empezar una fusión con fuentes vivas del origen")
	}
	var bloqueada *PreflightError
	if !errors.Is(err, pg.ErrScopeBoundMerge) || !errors.As(err, &bloqueada) {
		t.Fatalf("se esperaba un PreflightError de bloqueo: %v", err)
	}

	informe, err := ComprobarFusion(ctx, identity.AppDSN, origen, destino, time.Now().Add(-30*24*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if informe.OK || len(informe.Problems) != 0 || len(informe.Blockers) != 2 || len(informe.Dead) != 0 {
		t.Fatalf("informe inesperado: %+v", informe)
	}
	i := slices.IndexFunc(informe.Blockers, func(b Bloqueo) bool { return b.Kind == TipoCopia })
	if i < 0 {
		t.Fatalf("sin la línea de las copias: %+v", informe.Blockers)
	}
	b := informe.Blockers[i]
	if b.Service != "notes" || b.Org != "source" || b.People != 4 || b.Rows != 8 ||
		b.Gone != 1 || b.Restorable != 1 || b.External != 1 {
		t.Fatalf("bloqueo inesperado: %+v", b)
	}
	f := informe.Blockers[1-i]
	if f.Kind != TipoFuente || f.Org != "source" || f.People != 4 || f.Rows != 4 || !f.Releasable {
		t.Fatalf("la fuente congelada: %+v", f)
	}
	for service, h := range services {
		if service == "notes" {
			continue
		}
		var n int
		if err := h.PoolSinRLS(t).QueryRow(ctx, `SELECT count(*) FROM fusion_domain_rows WHERE tenant=$1`, origen).Scan(&n); err != nil || n != 1 {
			t.Fatalf("%s se movió con la fusión bloqueada: %d %v", service, n, err)
		}
	}
}
