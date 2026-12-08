// SPDX-License-Identifier: Apache-2.0
//go:build integration

package merge

import (
	"errors"
	"io/fs"
	"slices"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"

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

// LOS DIECISÉIS, NO SIETE. Esta prueba miraba siete esquemas elegidos a mano y el
// Hub no estaba entre ellos: sus cuatro tablas de entrada (private_ingress_{key_plans,
// devices,tasks,actions}) no tenían contrato de fusión desde la 0014 y TODA fusión o
// renombrado fallaba en su preflight, sin que ninguna prueba lo dijera. Ahora se
// recorre merge.Services entero: un servicio nuevo en la fusión sin esquema aquí
// falla, y uno con una tabla sin contrato también.
//
// Sin la 0017 del Hub sale en rojo con «Missing [private_ingress_actions
// private_ingress_devices private_ingress_key_plans private_ingress_tasks]».
func TestScopeAdmissionCoversEveryRetainedScopeInEveryMergeService(t *testing.T) {
	schemas := map[string]struct {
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
	// Los que guardan una fuente privada o datos ligados al ámbito. Que uno deje de
	// tenerlos es una pérdida de marcadores, no una limpieza.
	retained := map[string]bool{
		"mail": true, "drive": true, "docs": true, "calendar": true, "contacts": true, "rooms": true,
		"hub": true, "notes": true, "syphotos": true, "syerp": true, "cast": true, "bases": true,
	}
	for _, service := range Services {
		schema, ok := schemas[service]
		if !ok {
			t.Errorf("%s está en merge.Services y esta prueba no conoce su esquema", service)
			continue
		}
		t.Run(service, func(t *testing.T) {
			h := pgtest.New(t, schema.fs, schema.dir)
			inventory, err := pg.ConsultaInventarioDeFusion(t.Context(), h.Pool)
			if err != nil {
				t.Fatal(err)
			}
			if len(inventory.Missing) != 0 {
				t.Fatal("tabla con tenant sin contrato de fusión: el preflight fallaría siempre", inventory.Missing)
			}
			bound := len(inventory.ScopeBound)+len(inventory.PrivateStates) > 0
			if retained[service] && !bound {
				t.Fatal("service lost all Scope-bound contract markers")
			}
			// Cualquiera que tenga algo ligado, esté o no en la lista, lo tiene que
			// tener cubierto por la admisión.
			if bound {
				if err := pg.RequireScopeAdmissionCoverage(t.Context(), h.Pool, inventory); err != nil {
					t.Fatal(err)
				}
			}
		})
	}
}

func TestScopeAdmissionPhotosLegacyMovesButCapturedScopesRemainUnchanged(t *testing.T) {
	for _, capture := range []bool{false, true} {
		name := "legacy"
		if capture {
			name = "captured"
		}
		t.Run(name, func(t *testing.T) {
			h := pgtest.New(t, photosdb.Migrations, photosdb.MigrationsDir)
			ctx := t.Context()
			admin := h.PoolSinRLS(t)
			if _, err := admin.Exec(ctx, `INSERT INTO assets(tenant,owner_sub,drive_file_id,name,media_type,bytes,width,height) VALUES('source','alice','retained-original','Synthetic photo','image/jpeg',17,1,1)`); err != nil {
				t.Fatal(err)
			}
			if capture {
				if _, err := admin.Exec(ctx, `INSERT INTO photos_private_storage_preflights(tenant,owner_sub,epoch,ticket,inventory_sha256,backend_rows,backend_blobs,original_blobs) VALUES('source','alice',gen_random_uuid(),gen_random_uuid(),repeat('a',64),0,0,1)`); err != nil {
					t.Fatal(err)
				}
			}
			_, err := MoveService(ctx, h.Pool, "source", "target")
			expected := "target"
			if capture {
				expected = "source"
				if !errors.Is(err, pg.ErrScopeBoundMerge) {
					t.Fatal("captured Photos scope was accepted for retagging", err)
				}
			} else if err != nil {
				t.Fatal("legacy Photos merge failed", err)
			}
			var tenant string
			if err := admin.QueryRow(ctx, `SELECT tenant FROM assets WHERE drive_file_id='retained-original'`).Scan(&tenant); err != nil || tenant != expected {
				t.Fatal("Photos domain moved despite retained capture", tenant, expected, err)
			}
			if capture {
				if err := admin.QueryRow(ctx, `SELECT tenant FROM photos_private_storage_preflights`).Scan(&tenant); err != nil || tenant != "source" {
					t.Fatal("Photos capture scope was rewritten", tenant, err)
				}
			}
		})
	}
}

func TestScopeAdmissionDisabledStateGuardRemainsInventoriedAndBlocksMerge(t *testing.T) {
	for _, action := range []string{"DISABLE TRIGGER", "DROP TRIGGER"} {
		t.Run(action, func(t *testing.T) {
			h := pgtest.New(t, drivedb.Migrations, drivedb.MigrationsDir)
			ctx := t.Context()
			admin := h.PoolSinRLS(t)
			statement := `ALTER TABLE drive_private_storage_states DISABLE TRIGGER drive_private_storage_state_scope_guard`
			if action == "DROP TRIGGER" {
				statement = `DROP TRIGGER drive_private_storage_state_scope_guard ON drive_private_storage_states`
			}
			if _, err := admin.Exec(ctx, statement); err != nil {
				t.Fatal(err)
			}
			inventory, err := pg.ConsultaInventarioDeFusion(ctx, h.Pool)
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Contains(inventory.PrivateStates, "drive_private_storage_states") {
				t.Fatal("missing immutable state guard converted frozen Scope to movable data", inventory)
			}
			if err := pg.RequireScopeAdmissionCoverage(ctx, h.Pool, inventory); err == nil {
				t.Fatal("missing immutable state guard accepted for suite merge")
			}
		})
	}
}

func TestScopeAdmissionPhotosCaptureIdentityAndAcceptedRoutingAreImmutable(t *testing.T) {
	h := pgtest.New(t, photosdb.Migrations, photosdb.MigrationsDir)
	ctx := t.Context()
	admin := h.PoolSinRLS(t)
	if _, err := admin.Exec(ctx, `INSERT INTO photos_private_storage_preflights(tenant,owner_sub,epoch,ticket,inventory_sha256,backend_rows,backend_blobs,original_blobs) VALUES('source','alice',gen_random_uuid(),gen_random_uuid(),repeat('a',64),0,0,1)`); err != nil {
		t.Fatal(err)
	}
	for _, statement := range []string{
		`UPDATE photos_private_storage_preflights SET tenant='target'`,
		`UPDATE photos_private_storage_preflights SET owner_sub='different-owner'`,
		`UPDATE photos_private_storage_preflights SET epoch=gen_random_uuid()`,
		`UPDATE photos_private_storage_preflights SET inventory_sha256=repeat('b',64)`,
		`DELETE FROM photos_private_storage_preflights`,
	} {
		_, err := admin.Exec(ctx, statement)
		var denied *pgconn.PgError
		if !errors.As(err, &denied) || denied.Code != "PST01" {
			t.Fatal("maintenance changed retained capture identity", statement, err)
		}
	}
	if _, err := admin.Exec(ctx, `UPDATE photos_private_storage_preflights SET plan_room_id='!first:fixture.invalid',plan_event_id='$first'`); err != nil {
		t.Fatal("initial plan CAS rejected", err)
	}
	if _, err := admin.Exec(ctx, `UPDATE photos_private_storage_preflights SET plan_room_id='!first:fixture.invalid',plan_event_id='$first'`); err != nil {
		t.Fatal("same plan CAS was not idempotent", err)
	}
	_, err := admin.Exec(ctx, `UPDATE photos_private_storage_preflights SET plan_room_id='!different:fixture.invalid',plan_event_id='$different'`)
	var denied *pgconn.PgError
	if !errors.As(err, &denied) || denied.Code != "PST01" {
		t.Fatal("maintenance replaced accepted plan routing", err)
	}
	var n int
	if err := admin.QueryRow(ctx, `SELECT count(*) FROM photos_private_storage_states WHERE tenant='target' OR owner_sub='different-owner'`).Scan(&n); err != nil || n != 0 {
		t.Fatal("rejected retagging left a new scope behind", n, err)
	}
}
