// SPDX-License-Identifier: Apache-2.0
//go:build integration

package merge

import (
	"context"
	"encoding/json"
	"io/fs"
	"slices"
	"testing"

	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/platform/pkg/pgtest"
	analyticsdb "git.sytue.eu/sytue/one/services/analytics/db"
	basesdb "git.sytue.eu/sytue/one/services/bases/db"
	calendardb "git.sytue.eu/sytue/one/services/calendar/db"
	castdb "git.sytue.eu/sytue/one/services/cast/db"
	clouddb "git.sytue.eu/sytue/one/services/cloud/db"
	contactsdb "git.sytue.eu/sytue/one/services/contacts/db"
	docsdb "git.sytue.eu/sytue/one/services/docs/db"
	drivedb "git.sytue.eu/sytue/one/services/drive/db"
	hubdb "git.sytue.eu/sytue/one/services/hub/db"
	integrationsdb "git.sytue.eu/sytue/one/services/integrations/db"
	maildb "git.sytue.eu/sytue/one/services/mail/db"
	notesdb "git.sytue.eu/sytue/one/services/notes/db"
	pagesdb "git.sytue.eu/sytue/one/services/pages/db"
	roomsdb "git.sytue.eu/sytue/one/services/rooms/db"
	erpdb "git.sytue.eu/sytue/one/services/syerp/db"
	photosdb "git.sytue.eu/sytue/one/services/syphotos/db"
)

// esquemasDeServicios son las migraciones de cada base de merge.Services, para
// las pruebas que recorren la lista entera.
var esquemasDeServicios = map[string]struct {
	fs  fs.FS
	dir string
}{
	"mail": {maildb.Migrations, maildb.MigrationsDir}, "drive": {drivedb.Migrations, drivedb.MigrationsDir},
	"docs": {docsdb.Migrations, docsdb.MigrationsDir}, "calendar": {calendardb.Migrations, calendardb.MigrationsDir},
	"contacts": {contactsdb.Migrations, contactsdb.MigrationsDir}, "rooms": {roomsdb.Migrations, roomsdb.MigrationsDir},
	"hub": {hubdb.Migrations, hubdb.MigrationsDir}, "integrations": {integrationsdb.Migrations, integrationsdb.MigrationsDir},
	"cloud": {clouddb.Migrations, clouddb.MigrationsDir}, "analytics": {analyticsdb.Migrations, analyticsdb.MigrationsDir},
	"notes": {notesdb.Migrations, notesdb.MigrationsDir}, "syphotos": {photosdb.Migrations, photosdb.MigrationsDir},
	"syerp": {erpdb.Migrations, erpdb.MigrationsDir}, "cast": {castdb.Migrations, castdb.MigrationsDir},
	"pages": {pagesdb.Migrations, pagesdb.MigrationsDir}, "bases": {basesdb.Migrations, basesdb.MigrationsDir},
}

// El guardián de cobertura de FuentesRetenidas contra las bases reales: cada
// tabla de estado con «soltar» (la columna `releases`) de cada base de
// merge.Services está en la lista y su base tiene la función de quien se va;
// cada entrada de la lista existe donde dice; y Mail no tiene ninguna de las
// dos cosas. Un producto nuevo con «soltar» que no se añada aquí dejaría sus
// fuentes de quien se va retenidas para siempre sin que nada lo dijera.
func TestFuentesRetenidasCubrenCadaTablaSoltable(t *testing.T) {
	t.Parallel()
	for _, service := range Services {
		schema, ok := esquemasDeServicios[service]
		if !ok {
			t.Errorf("%s está en merge.Services y esta prueba no conoce su esquema", service)
			continue
		}
		t.Run(service, func(t *testing.T) {
			h := pgtest.New(t, schema.fs, schema.dir)
			var tablas []string
			var funcion bool
			if err := h.Pool.QueryRow(t.Context(), `SELECT coalesce(array_agg(c.relname::text ORDER BY c.relname),'{}'),
				to_regprocedure($1) IS NOT NULL
				FROM pg_class c JOIN pg_namespace n ON n.oid=c.relnamespace
				JOIN pg_attribute a ON a.attrelid=c.oid AND a.attname='releases' AND NOT a.attisdropped
				WHERE n.nspname='public' AND c.relkind IN ('r','p') AND c.relname LIKE '%\_private\_storage\_states'`,
				"sytue_private_storage_release_departed(regclass,text,text,uuid,text,text,timestamptz,text[])").Scan(&tablas, &funcion); err != nil {
				t.Fatal(err)
			}
			if service == "mail" {
				if funcion {
					t.Fatal("la base de Mail tiene la suelta de quien se va: su salida es «Vaciar»")
				}
				return
			}
			var lista []string
			for _, f := range FuentesRetenidas {
				if f.Base == service {
					lista = append(lista, f.Tabla)
				}
			}
			slices.Sort(lista)
			if !slices.Equal(tablas, lista) {
				t.Fatalf("tablas soltables %v; FuentesRetenidas dice %v", tablas, lista)
			}
			if len(tablas) > 0 && !funcion {
				t.Fatal("la base tiene fuentes soltables y no la función de quien se va")
			}
		})
	}
}

// SoltarFuente en una base real (Calendar) y el contrato de la purga: suelta las
// fuentes del tenant que se purga y no toca las de otro; con una base sin la
// función, la purga sigue como hoy y la fuente se anota.
func TestSoltarFuenteYElContratoDeLaPurga(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	calendar, _ := FuentePorProducto("calendar")
	congelar := func(t *testing.T, admin *pg.Pool, tenant, owner string) uuid.UUID {
		t.Helper()
		epoca := uuid.New()
		if _, err := admin.Exec(ctx, `INSERT INTO calendar_private_storage_states(tenant,owner_sub,mode,epoch,started_at)
			VALUES($1,$2,'frozen',$3,now())`, tenant, owner, epoca); err != nil {
			t.Fatal(err)
		}
		return epoca
	}
	modo := func(t *testing.T, admin *pg.Pool, tenant, owner string) (string, []map[string]any) {
		t.Helper()
		var m string
		var raw []byte
		if err := admin.QueryRow(ctx, `SELECT mode,releases FROM calendar_private_storage_states WHERE tenant=$1 AND owner_sub=$2`,
			tenant, owner).Scan(&m, &raw); err != nil {
			t.Fatal(err)
		}
		var entradas []map[string]any
		if err := json.Unmarshal(raw, &entradas); err != nil {
			t.Fatal(err)
		}
		return m, entradas
	}

	t.Run("soltar", func(t *testing.T) {
		h := pgtest.New(t, calendardb.Migrations, calendardb.MigrationsDir)
		admin := h.PoolSinRLS(t)
		epoca := congelar(t, admin, "acme", "ada")
		got, err := SoltarFuente(ctx, h.Pool, calendar, pg.DepartedRelease{Tenant: "acme", Owner: "ada", Reason: pg.DepartedMembershipRemoved})
		if err != nil || got != epoca {
			t.Fatalf("SoltarFuente: %v %v; quiero %v", got, err, epoca)
		}
		m, entradas := modo(t, admin, "acme", "ada")
		if m != "legacy" || len(entradas) != 1 || entradas[0]["reason"] != pg.DepartedMembershipRemoved || entradas[0]["by"] != "sytue-id" {
			t.Fatalf("estado %s, releases %v", m, entradas)
		}
	})

	t.Run("purga", func(t *testing.T) {
		h := pgtest.New(t, calendardb.Migrations, calendardb.MigrationsDir)
		admin := h.PoolSinRLS(t)
		congelar(t, admin, "acme", "ada")
		congelar(t, admin, "acme", "bea")
		otra := congelar(t, admin, "otra", "ada")
		var anotadas []SueltaEnPurga
		res, err := pg.PurgarTenant(ctx, h.Pool, "acme", notesdb.MarkWriteTransaction,
			ContratoSoltarDelTenant("calendar", "acme", func(s SueltaEnPurga) { anotadas = append(anotadas, s) }))
		if err != nil {
			t.Fatal(err)
		}
		if len(anotadas) != 2 || anotadas[0].Err != nil || anotadas[1].Err != nil {
			t.Fatalf("anotadas: %+v", anotadas)
		}
		if !res.Completa() {
			t.Fatalf("sin instantáneas, la purga tendría que terminar: %+v", res.Retenidas)
		}
		if m, _ := modo(t, admin, "otra", "ada"); m != "frozen" {
			t.Fatalf("la purga de acme soltó la fuente de otra organización: %s (época %v)", m, otra)
		}
	})

	t.Run("base sin la función", func(t *testing.T) {
		h := pgtest.New(t, calendardb.Migrations, calendardb.MigrationsDir)
		admin := h.PoolSinRLS(t)
		congelar(t, admin, "acme", "ada")
		if _, err := admin.Exec(ctx, `DROP FUNCTION sytue_private_storage_release_departed(regclass,text,text,uuid,text,text,timestamptz,text[])`); err != nil {
			t.Fatal(err)
		}
		var anotadas []SueltaEnPurga
		_, errSin := pg.PurgarTenant(ctx, h.Pool, "acme", notesdb.MarkWriteTransaction,
			ContratoSoltarDelTenant("calendar", "acme", func(s SueltaEnPurga) { anotadas = append(anotadas, s) }))
		// Lo mismo que sin el contrato: la fila retenida sigue ahí, sin error nuevo.
		h2 := pgtest.New(t, calendardb.Migrations, calendardb.MigrationsDir)
		congelar(t, h2.PoolSinRLS(t), "acme", "ada")
		_, errHoy := pg.PurgarTenant(ctx, h2.Pool, "acme", notesdb.MarkWriteTransaction)
		if (errSin == nil) != (errHoy == nil) {
			t.Fatalf("con el contrato %v; sin él %v", errSin, errHoy)
		}
		if len(anotadas) != 1 || anotadas[0].Err == nil {
			t.Fatalf("la base sin función no se anotó: %+v", anotadas)
		}
		if m, _ := modo(t, admin, "acme", "ada"); m != "frozen" {
			t.Fatalf("sin la función, la fuente cambió: %s", m)
		}
	})
}
