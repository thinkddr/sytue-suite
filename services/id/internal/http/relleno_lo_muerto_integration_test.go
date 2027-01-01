// SPDX-License-Identifier: Apache-2.0

//go:build integration

// El relleno de lo muerto de quien no vuelve (relleno_lo_muerto.go, el subcomando
// `id purge-departed-dead`).
//
// Sin VISTO EN ROJO: necesita PostgreSQL, que no había donde se escribió; corre en
// ci-integration.
package http

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"

	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/platform/pkg/pgtest"
	"git.sytue.eu/sytue/one/services/id/internal/domain"
	notesdb "git.sytue.eu/sytue/one/services/notes/db"
)

// En seco no borra nada y cuenta lo que haría; de verdad borra lo muerto de la
// baja propia (ya anonimizada) y de la supresión, no lo de la cuenta viva ni lo de
// la baja por administración, y deja lo que conserva una retención legal. Repetirlo
// no borra nada más ni falla.
func TestElRellenoBorraLoMuertoDeQuienNoVuelve(t *testing.T) {
	t.Parallel()
	l := newLiveServer(t)
	ctx := l.ctx
	notes := pgtest.New(t, notesdb.Migrations, notesdb.MigrationsDir)
	l.srv.basesDeServicio = func(_ context.Context, svc string) (pg.Database, func(), error) {
		if svc == "notes" {
			return notes.Pool, func() {}, nil
		}
		return nil, nil, &pgconn.PgError{Code: "3D000", Message: "database does not exist"}
	}
	org, err := l.st.CreateOrg(ctx, nil, domain.Organization{Slug: "acme", Name: "Acme"})
	if err != nil {
		t.Fatal(err)
	}
	miembro := func(email string) domain.User {
		u := l.mkUser(t, email, "")
		if err := l.st.UpsertMembership(ctx, nil, domain.Membership{OrgID: org.ID, UserID: u.ID, Role: domain.RoleMember}); err != nil {
			t.Fatal(err)
		}
		return u
	}
	propia := miembro("propia@acme.test")
	suprimida := miembro("suprimida@acme.test")
	retenida := miembro("retenida@acme.test")
	porAdmin := miembro("por-admin@acme.test")
	viva := miembro("viva@acme.test")
	for _, u := range []domain.User{propia, retenida} {
		if _, err := l.st.BorrarCuentaPropia(ctx, l.st.DB(), u.ID); err != nil {
			t.Fatal(err)
		}
	}
	// La baja propia ya anonimizada: la que ningún barrido vuelve a mirar.
	if _, err := l.st.DB().Exec(ctx, `UPDATE users SET personal_data_erased_at=now(), purged_at=now() WHERE id=$1`, propia.ID); err != nil {
		t.Fatal(err)
	}
	l.suprimir(t, org, suprimida)
	if _, err := l.st.DB().Exec(ctx, `UPDATE users SET status='deleted', closed_at=now(), closed_by=$2 WHERE id=$1`, porAdmin.ID, viva.ID); err != nil {
		t.Fatal(err)
	}

	notasAdmin := notes.PoolSinRLS(t)
	todas := []domain.User{propia, suprimida, retenida, porAdmin, viva}
	for _, u := range todas {
		if _, err := notasAdmin.Exec(ctx, `INSERT INTO notes_private_storage_states(tenant,owner_sub) VALUES('acme',$1)`, u.ID); err != nil {
			t.Fatal(err)
		}
		if _, err := notasAdmin.Exec(ctx, `INSERT INTO notes_private_storage_snapshot(tenant,owner_sub,epoch,kind,id,payload)
		    SELECT 'acme',$1,gen_random_uuid(),v.kind,v.id,'\x7b7d'::bytea FROM (VALUES('notebook','b1'),('note','n1')) v(kind,id)`, u.ID); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := notasAdmin.Exec(ctx, `INSERT INTO legal_holds(tenant,subject,created_by) VALUES('acme',$1,'quien-retiene')`, retenida.ID); err != nil {
		t.Fatal(err)
	}
	capturas := func(u domain.User) int {
		t.Helper()
		var n int
		if err := notasAdmin.QueryRow(ctx, `SELECT count(*) FROM notes_private_storage_snapshot WHERE tenant='acme' AND owner_sub=$1`, u.ID).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}

	seco, err := l.srv.rellenarLoMuerto(ctx, l.st.CuentasQueNoVuelven, true)
	if err != nil || len(seco.Fallos) > 0 {
		t.Fatalf("en seco: %v %v", err, seco.Fallos)
	}
	if seco.Personas != 3 || seco.Fuentes["notes"] != 2 || seco.Retenidas["notes"] != 1 || seco.Filas["notes"] != 0 {
		t.Fatalf("en seco: %+v", seco)
	}
	for _, u := range todas {
		if n := capturas(u); n != 2 {
			t.Fatalf("en seco se borró lo de %s: quedan %d", u.Email, n)
		}
	}

	res, err := l.srv.rellenarLoMuerto(ctx, l.st.CuentasQueNoVuelven, false)
	if err != nil || len(res.Fallos) > 0 {
		t.Fatalf("relleno: %v %v", err, res.Fallos)
	}
	if res.Personas != 3 || res.Fuentes["notes"] != 2 || res.Filas["notes"] != 4 || res.Retenidas["notes"] != 1 {
		t.Fatalf("relleno: %+v", res)
	}
	quedan := map[string]int{propia.Email: 0, suprimida.Email: 0, retenida.Email: 2, porAdmin.Email: 2, viva.Email: 2}
	for _, u := range todas {
		if n := capturas(u); n != quedan[u.Email] {
			t.Errorf("a %s le quedan %d capturas; quiero %d", u.Email, n, quedan[u.Email])
		}
	}
	const retenidas = `SELECT count(*) FROM audit_log WHERE action='org.retained_source.dead_purge_held' AND target=$1`
	if n := l.cuenta(t, retenidas, retenida.ID); n != 1 {
		t.Fatalf("auditoría de lo retenido: %d", n)
	}

	otra, err := l.srv.rellenarLoMuerto(ctx, l.st.CuentasQueNoVuelven, false)
	if err != nil || len(otra.Fallos) > 0 || otra.Filas["notes"] != 0 || otra.Retenidas["notes"] != 1 {
		t.Fatalf("repetido: %v %+v", err, otra)
	}
}
