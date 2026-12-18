// SPDX-License-Identifier: Apache-2.0

//go:build integration

// El relleno de la entrada privada (relleno_entrada_privada.go, el subcomando
// `id purge-departed-ingress`).
//
// Sin VISTO EN ROJO: necesita PostgreSQL, que no había donde se escribió; corre en
// ci-integration.
package http

import (
	"context"
	"slices"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"

	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/platform/pkg/pgtest"
	calendardb "git.sytue.eu/sytue/one/services/calendar/db"
	hubdb "git.sytue.eu/sytue/one/services/hub/db"
	"git.sytue.eu/sytue/one/services/id/internal/domain"
	"git.sytue.eu/sytue/one/services/id/internal/store"
)

// Lo que dejaron las purgas de organización cerradas antes de Hub 0021 y Calendar
// 0034, y las supresiones terminadas antes de que la supresión borrara la entrada:
// en seco no se toca; de verdad se borra lo de la organización purgada en las dos
// bases y lo de la persona suprimida, y se audita solo con el recuento. No se toca la
// organización purgada que después se renombró (su slug podría ser hoy de otra), ni
// a quien sigue en una organización viva. Repetido, no borra nada más ni falla.
func TestElRellenoBorraLaEntradaQueLasPurgasNoVeian(t *testing.T) {
	l := newLiveServer(t)
	ctx := l.ctx
	hub := pgtest.New(t, hubdb.Migrations, hubdb.MigrationsDir)
	calendar := hub.Sibling(t, "calendar", calendardb.Migrations, calendardb.MigrationsDir)
	l.srv.basesDeServicio = func(_ context.Context, svc string) (pg.Database, func(), error) {
		switch svc {
		case "hub":
			return hub.Pool, func() {}, nil
		case "calendar":
			return calendar.Pool, func() {}, nil
		}
		return nil, nil, &pgconn.PgError{Code: "3D000", Message: "database does not exist"}
	}
	org := func(slug string) domain.Organization {
		t.Helper()
		o, err := l.st.CreateOrg(ctx, nil, domain.Organization{Slug: slug, Name: slug})
		if err != nil {
			t.Fatal(err)
		}
		return o
	}
	purgada, vieja, viva := org("purgada"), org("vieja"), org("viva")
	// Las dos purgas, cerradas como las dejó el barrido de antes: la base dada por
	// vacía sin haber visto la entrada.
	for _, o := range []domain.Organization{purgada, vieja} {
		if err := l.st.EncolarPurgaDeTenant(ctx, nil, o.ID, store.PurgaCuentaBorrada); err != nil {
			t.Fatal(err)
		}
		if _, err := l.st.DB().Exec(ctx, `UPDATE tenant_purges SET completed_at = now() WHERE org_id = $1`, o.ID); err != nil {
			t.Fatal(err)
		}
	}
	// Después alguien renombró «vieja»: el slug que se purgó ya no es suyo.
	if _, err := l.st.DB().Exec(ctx, `UPDATE organizations SET slug = 'renombrada' WHERE id = $1`, vieja.ID); err != nil {
		t.Fatal(err)
	}
	persona := l.mkUser(t, "suprimida@viva.test", "")
	sigue := l.mkUser(t, "sigue@viva.test", "")
	for _, u := range []domain.User{persona, sigue} {
		if err := l.st.UpsertMembership(ctx, nil, domain.Membership{OrgID: viva.ID, UserID: u.ID, Role: domain.RoleMember}); err != nil {
			t.Fatal(err)
		}
	}
	// Una supresión ya terminada: nada vuelve a pasar por ella.
	l.suprimir(t, viva, persona)

	adminHub, adminCalendar := hub.PoolSinRLS(t), calendar.PoolSinRLS(t)
	for _, c := range []struct {
		admin           *pg.Pool
		producto, tabla string
	}{{adminHub, "hub", "hub_private_storage_states"}, {adminCalendar, "calendar", "calendar_private_storage_states"}} {
		for _, tenant := range []string{"purgada", "vieja"} {
			entradaPrivadaDe(t, c.admin, c.producto, tenant, "ana", true)
		}
		for _, u := range []domain.User{persona, sigue} {
			filaDeEstado(t, c.admin, c.tabla, "viva", u.ID)
			entradaPrivadaDe(t, c.admin, c.producto, "viva", u.ID, true)
		}
	}
	// Plan de clave, ámbito, aparato y tarea: cuatro filas por persona y sitio.
	quedan := func(quiere map[string]int) {
		t.Helper()
		for _, c := range []struct {
			admin  *pg.Pool
			nombre string
		}{{adminHub, "hub"}, {adminCalendar, "calendar"}} {
			for _, d := range []struct{ tenant, owner, clave string }{
				{"purgada", "ana", "purgada"},
				{"vieja", "ana", "vieja"},
				{"viva", persona.ID, "persona"},
				{"viva", sigue.ID, "sigue"},
			} {
				if n := filasDeEntradaPrivadaDe(t, c.admin, d.tenant, d.owner); n != quiere[d.clave] {
					t.Errorf("%s, %s: %d filas de entrada; quiero %d", c.nombre, d.clave, n, quiere[d.clave])
				}
			}
		}
	}
	todo := map[string]int{"purgada": 4, "vieja": 4, "persona": 4, "sigue": 4}

	seco, err := l.srv.rellenoDeLaEntradaPrivada(ctx, true)
	if err != nil || len(seco.Fallos) > 0 {
		t.Fatalf("en seco: %v %v", err, seco.Fallos)
	}
	if seco.Organizaciones != 1 || seco.Personas != 1 || !slices.Equal(seco.Saltadas, []string{"vieja"}) {
		t.Fatalf("en seco: %+v", seco)
	}
	quedan(todo)

	res, err := l.srv.rellenoDeLaEntradaPrivada(ctx, false)
	if err != nil || len(res.Fallos) > 0 || len(res.Retenidas) > 0 {
		t.Fatalf("relleno: %v %v %v", err, res.Fallos, res.Retenidas)
	}
	if res.Filas["hub"] != 4 || res.Filas["calendar"] != 4 {
		t.Fatalf("relleno: filas %v; quiero 4 en cada base", res.Filas)
	}
	quedan(map[string]int{"purgada": 0, "vieja": 4, "persona": 0, "sigue": 4})
	for _, c := range []struct{ org, target string }{{purgada.ID, ""}, {viva.ID, persona.ID}} {
		for _, producto := range []string{"hub", "calendar"} {
			var n int
			if err := l.st.DB().QueryRow(ctx, `SELECT count(*) FROM audit_log WHERE action = 'org.private_ingress.purged'
				AND org_id = $1 AND target IS NOT DISTINCT FROM nullif($2,'') AND detail->>'product' = $3 AND (detail->>'rows')::int = 4`,
				c.org, c.target, producto).Scan(&n); err != nil {
				t.Fatal(err)
			}
			if n != 1 {
				t.Errorf("auditoría de %s en %s: %d; quiero 1 con 4 filas", producto, c.org, n)
			}
		}
	}

	otra, err := l.srv.rellenoDeLaEntradaPrivada(ctx, false)
	if err != nil || len(otra.Fallos) > 0 || otra.Filas["hub"]+otra.Filas["calendar"] != 0 {
		t.Fatalf("repetido: %v %+v", err, otra)
	}
}
