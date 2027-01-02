// SPDX-License-Identifier: Apache-2.0

//go:build integration

// D2, tanda 2, segunda parte: lo muerto de una cuenta que no vuelve, fuera de la
// purga del tenant (lo_muerto_de_bajas.go).
//
// Sin VISTO EN ROJO: necesitan PostgreSQL, que no había donde se escribieron;
// corren en ci-integration.
package http

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"

	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/platform/pkg/pgtest"
	"git.sytue.eu/sytue/one/services/id/internal/domain"
	notesdb "git.sytue.eu/sytue/one/services/notes/db"
	photosdb "git.sytue.eu/sytue/one/services/syphotos/db"
)

// Una baja propia pierde lo muerto suyo en las organizaciones que siguen, sin el
// interruptor de D6: al borrar sus datos, todo lo que no da por vivo `alive_if`;
// y, ya anonimizada, también el plan aceptado de Photos, que si no bloquearía para
// siempre la fusión de la organización. Con una retención legal sobre la persona
// no se borra nada, ni con la supresión, y no por eso se para la baja: queda en el
// log y en la auditoría de esa organización.
func TestLoMuertoDeUnaBajaPropia(t *testing.T) {
	t.Parallel()
	l := newLiveServer(t)
	ctx := l.ctx
	notes := pgtest.New(t, notesdb.Migrations, notesdb.MigrationsDir)
	photos := pgtest.New(t, photosdb.Migrations, photosdb.MigrationsDir)
	l.srv.basesDeServicio = func(_ context.Context, svc string) (pg.Database, func(), error) {
		switch svc {
		case "notes":
			return notes.Pool, func() {}, nil
		case "syphotos":
			return photos.Pool, func() {}, nil
		}
		return nil, nil, &pgconn.PgError{Code: "3D000", Message: "database does not exist"}
	}
	l.srv.cfg.ReleaseDepartedSources = false
	org, err := l.st.CreateOrg(ctx, nil, domain.Organization{Slug: "acme", Name: "Acme"})
	if err != nil {
		t.Fatal(err)
	}
	propia := l.mkUser(t, "propia@acme.test", "")
	retenida := l.mkUser(t, "retenida@acme.test", "")
	viva := l.mkUser(t, "viva@acme.test", "")
	for _, u := range []domain.User{propia, retenida} {
		if _, err := l.st.BorrarCuentaPropia(ctx, l.st.DB(), u.ID); err != nil {
			t.Fatal(err)
		}
	}

	notasAdmin := notes.PoolSinRLS(t)
	for _, owner := range []string{propia.ID, retenida.ID, viva.ID} {
		if _, err := notasAdmin.Exec(ctx, `INSERT INTO notes_private_storage_states(tenant,owner_sub) VALUES('acme',$1)`, owner); err != nil {
			t.Fatal(err)
		}
		if _, err := notasAdmin.Exec(ctx, `INSERT INTO notes_private_storage_snapshot(tenant,owner_sub,epoch,kind,id,payload)
		    SELECT 'acme',$1,gen_random_uuid(),v.kind,v.id,'\x7b7d'::bytea FROM (VALUES('notebook','b1'),('note','n1')) v(kind,id)`, owner); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := notasAdmin.Exec(ctx, `INSERT INTO legal_holds(tenant,subject,created_by) VALUES('acme',$1,'quien-retiene')`, retenida.ID); err != nil {
		t.Fatal(err)
	}
	fotosAdmin := photos.PoolSinRLS(t)
	if _, err := fotosAdmin.Exec(ctx, `INSERT INTO photos_private_storage_states(tenant,owner_sub) VALUES('acme',$1)`, propia.ID); err != nil {
		t.Fatal(err)
	}
	// Un preflight abandonado y uno con el plan aceptado, como en la prueba de la
	// regla (merge): el plan se acepta después de escribir el preflight.
	if _, err := fotosAdmin.Exec(ctx, `INSERT INTO photos_private_storage_preflights(tenant,owner_sub,epoch,ticket,inventory_sha256,backend_rows,backend_blobs,original_blobs)
	    VALUES('acme',$1,gen_random_uuid(),gen_random_uuid(),repeat('a',64),0,0,1),('acme',$1,gen_random_uuid(),gen_random_uuid(),repeat('b',64),0,0,1)`, propia.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := fotosAdmin.Exec(ctx, `UPDATE photos_private_storage_preflights SET plan_room_id='!plan:fixture.invalid',plan_event_id='$plan'
	    WHERE tenant='acme' AND owner_sub=$1 AND inventory_sha256=repeat('a',64)`, propia.ID); err != nil {
		t.Fatal(err)
	}
	contar := func(h *pgtest.Harness, tabla, owner string) int {
		t.Helper()
		var n int
		if err := h.PoolSinRLS(t).QueryRow(ctx, `SELECT count(*) FROM `+tabla+` WHERE tenant='acme' AND owner_sub=$1`, owner).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	auditadas := func(accion, target string) int {
		t.Helper()
		var n int
		if err := l.st.DB().QueryRow(ctx, `SELECT count(*) FROM audit_log WHERE action=$1 AND org_id=$2 AND target=$3`, accion, org.ID, target).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}

	// Al borrar sus datos.
	bases := l.srv.basesUnaVez()
	defer bases.cerrar()
	if err := l.srv.purgarLoMuertoDeLaCuenta(ctx, bases, propia.ID, false); err != nil {
		t.Fatal(err)
	}
	if n := contar(notes, "notes_private_storage_snapshot", propia.ID); n != 0 {
		t.Fatalf("lo muerto de la baja propia sigue en Notes: %d", n)
	}
	if n := contar(photos, "photos_private_storage_preflights", propia.ID); n != 1 {
		t.Fatalf("Photos: %d preflights; quiero solo el plan aceptado", n)
	}
	if n := auditadas("org.retained_source.dead_purged", propia.ID); n != 2 {
		t.Fatalf("auditoría de lo borrado: %d; quiero Notes y Photos", n)
	}
	// Lo de una cuenta viva no se toca aunque se pida.
	if err := l.srv.purgarLoMuertoDeLaCuenta(ctx, bases, viva.ID, true); err != nil {
		t.Fatal(err)
	}
	if n := contar(notes, "notes_private_storage_snapshot", viva.ID); n != 2 {
		t.Fatalf("la cuenta viva perdió capturas: quedan %d", n)
	}

	// Con la retención legal: nada borrado, la baja sigue y queda dicho.
	if err := l.srv.purgarLoMuertoDeLaCuenta(ctx, bases, retenida.ID, true); err != nil {
		t.Fatalf("la retención paró la baja: %v", err)
	}
	if n := contar(notes, "notes_private_storage_snapshot", retenida.ID); n != 2 {
		t.Fatalf("lo retenido perdió capturas: quedan %d", n)
	}
	if n := auditadas("org.retained_source.dead_purge_held", retenida.ID); n != 1 {
		t.Fatalf("auditoría de lo retenido: %d", n)
	}

	// Ya anonimizada: el plan aceptado también.
	if _, err := l.st.DB().Exec(ctx, `UPDATE users SET personal_data_erased_at=now(), purged_at=now() WHERE id=$1`, propia.ID); err != nil {
		t.Fatal(err)
	}
	if err := l.srv.purgarLoMuertoDeLaCuenta(ctx, bases, propia.ID, false); err != nil {
		t.Fatal(err)
	}
	if n := contar(photos, "photos_private_storage_preflights", propia.ID); n != 0 {
		t.Fatalf("con la baja anonimizada quedan %d preflights", n)
	}
}
