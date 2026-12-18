// SPDX-License-Identifier: Apache-2.0
//go:build integration

package pg_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"testing/fstest"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/platform/pkg/pgtest"
	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
)

// La misma forma que un dominio con «soltar», más la política de fusión de la
// tabla de estado (la que deja a la purga y al listado ver todos los tenants) y la
// migración de quien se va detrás de la de soltar.
var departedFixture = pg.WithPrivateStorageDDL(fstest.MapFS{
	"migrations/0001_state.up.sql": {Data: []byte(`
CREATE TABLE fixture_private_storage_states (
 tenant text NOT NULL, owner_sub text NOT NULL CHECK(owner_sub<>''),
 mode text NOT NULL DEFAULT 'legacy' CHECK(mode IN('legacy','building','frozen','private')),
 epoch uuid, started_at timestamptz,
 source_rows bigint NOT NULL DEFAULT 0, source_blobs bigint NOT NULL DEFAULT 0,
 PRIMARY KEY(tenant,owner_sub),
 CHECK((mode='legacy' AND epoch IS NULL AND started_at IS NULL) OR (mode<>'legacy' AND epoch IS NOT NULL AND started_at IS NOT NULL)));
ALTER TABLE fixture_private_storage_states ENABLE ROW LEVEL SECURITY;
ALTER TABLE fixture_private_storage_states FORCE ROW LEVEL SECURITY;
CREATE POLICY fixture_owner ON fixture_private_storage_states
 USING(tenant=current_setting('app.tenant',true) AND owner_sub=current_setting('app.owner_sub',true))
 WITH CHECK(tenant=current_setting('app.tenant',true) AND owner_sub=current_setting('app.owner_sub',true));
CREATE POLICY fixture_maintenance ON fixture_private_storage_states
 USING(current_setting('app.maintenance',true)='on') WITH CHECK(current_setting('app.maintenance',true)='on');
CREATE POLICY fixture_merge ON fixture_private_storage_states
 USING(current_setting('app.merge',true)='on') WITH CHECK(current_setting('app.merge',true)='on');
-- sytue:private-storage-fence-v1
CREATE TRIGGER fixture_state_guard BEFORE UPDATE OR DELETE ON fixture_private_storage_states
 FOR EACH ROW EXECUTE FUNCTION sytue_private_storage_state_scope_guard();
`)},
	"migrations/0001_state.down.sql": {Data: []byte(`DROP TABLE fixture_private_storage_states;`)},
	"migrations/0002_release.up.sql": {Data: []byte(`
-- sytue:private-storage-release-v1
SELECT sytue_private_storage_release_install('public.fixture_private_storage_states'::regclass);
`)},
	"migrations/0002_release.down.sql": {Data: []byte(`SELECT sytue_private_storage_release_uninstall('public.fixture_private_storage_states'::regclass);`)},
	"migrations/0003_departed.up.sql": {Data: []byte(`
-- sytue:private-storage-release-departed-v1
`)},
	"migrations/0003_departed.down.sql": {Data: []byte(`DROP FUNCTION IF EXISTS sytue_private_storage_release_departed(regclass,text,text,uuid,text,text,timestamptz,text[]);`)},
})

const departedTable = "fixture_private_storage_states"

// freezeDeparted congela la fuente de `owner` en `tenant`, como superusuario.
func freezeDeparted(ctx context.Context, t *testing.T, admin *pg.Pool, tenant, owner string) uuid.UUID {
	t.Helper()
	epoch := uuid.New()
	if _, err := admin.Exec(ctx, `INSERT INTO fixture_private_storage_states(tenant,owner_sub,mode,epoch,started_at,source_rows)
		VALUES($1,$2,'frozen',$3,now(),1)`, tenant, owner, epoch); err != nil {
		t.Fatal(err)
	}
	return epoch
}

type departedGUCs struct{ merge, tenant, owner, key string }

func readDepartedGUCs(ctx context.Context, tx pgx.Tx) (departedGUCs, error) {
	var g departedGUCs
	err := tx.QueryRow(ctx, `SELECT coalesce(current_setting('app.merge',true),''),coalesce(current_setting('app.tenant',true),''),
		coalesce(current_setting('app.owner_sub',true),''),coalesce(current_setting('app.private_storage_release',true),'')`).Scan(&g.merge, &g.tenant, &g.owner, &g.key)
	return g, err
}

func TestSoltarLaFuenteDeQuienSeVa(t *testing.T) {
	h := pgtest.New(t, departedFixture, "migrations")
	admin := h.PoolSinRLS(t)
	ctx := context.Background()
	epoch := freezeDeparted(ctx, t, admin, "acme", "ada")
	release := pg.DepartedRelease{Table: departedTable, Tenant: "acme", Owner: "ada", Reason: pg.DepartedMembershipRemoved}

	t.Run("sin el GUC propio, 22023", func(t *testing.T) {
		err := h.Pool.InTx(ctx, func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx, `SELECT sytue_private_storage_release_departed('public.fixture_private_storage_states'::regclass,'acme','ada',NULL,'membership_removed','',NULL,'{}')`)
			return err
		})
		var pge *pgconn.PgError
		if !errors.As(err, &pge) || pge.Code != "22023" {
			t.Fatalf("sin app.private_storage_departed: %v", err)
		}
	})

	t.Run("con mantenimiento, 22023", func(t *testing.T) {
		err := h.Pool.InMaintenanceTx(ctx, func(tx pgx.Tx) error {
			_, err := pg.ReleaseDepartedPrivateStorage(ctx, tx, release)
			return err
		})
		var pge *pgconn.PgError
		if !errors.As(err, &pge) || pge.Code != "22023" {
			t.Fatalf("bajo mantenimiento: %v", err)
		}
	})

	t.Run("admin sin actor, 22023 también en SQL", func(t *testing.T) {
		err := h.Pool.InTx(ctx, func(tx pgx.Tx) error {
			if _, err := tx.Exec(ctx, `SELECT set_config('app.private_storage_departed','on',true)`); err != nil {
				return err
			}
			_, err := tx.Exec(ctx, `SELECT sytue_private_storage_release_departed('public.fixture_private_storage_states'::regclass,'acme','ada',NULL,'admin','',now(),'{}')`)
			return err
		})
		var pge *pgconn.PgError
		if !errors.As(err, &pge) || pge.Code != "22023" {
			t.Fatalf("admin sin actor: %v", err)
		}
	})

	t.Run("época equivocada, PST03 stale y nada cambia", func(t *testing.T) {
		wrong := release
		wrong.Expected = uuid.New()
		err := h.Pool.InTx(ctx, func(tx pgx.Tx) error {
			_, err := pg.ReleaseDepartedPrivateStorage(ctx, tx, wrong)
			return err
		})
		if !errors.Is(err, pg.ErrPrivateStorageReleaseStale) {
			t.Fatalf("época equivocada: %v", err)
		}
		var mode string
		_ = admin.QueryRow(ctx, `SELECT mode FROM fixture_private_storage_states WHERE owner_sub='ada'`).Scan(&mode)
		if mode != "frozen" {
			t.Fatalf("una época vieja soltó la fuente: %s", mode)
		}
	})

	t.Run("dentro de la fusión suelta, apunta y devuelve los GUC", func(t *testing.T) {
		var got uuid.UUID
		var before, after departedGUCs
		err := h.Pool.InMergeTx(ctx, func(tx pgx.Tx) error {
			if err := pg.SetTenant(ctx, tx, "otra"); err != nil {
				return err
			}
			var err error
			if before, err = readDepartedGUCs(ctx, tx); err != nil {
				return err
			}
			if got, err = pg.ReleaseDepartedPrivateStorage(ctx, tx, release); err != nil {
				return err
			}
			after, err = readDepartedGUCs(ctx, tx)
			return err
		})
		if err != nil || got != epoch {
			t.Fatalf("suelta: %v, %v; quiero %v", got, err, epoch)
		}
		if before != after || after.merge != "on" || after.tenant != "otra" || after.key != "" {
			t.Fatalf("los GUC no volvieron: antes %+v, después %+v", before, after)
		}
		var mode string
		var audit []byte
		if err := admin.QueryRow(ctx, `SELECT mode,releases FROM fixture_private_storage_states WHERE owner_sub='ada'`).Scan(&mode, &audit); err != nil || mode != "legacy" {
			t.Fatalf("no volvió a legacy: %s %v", mode, err)
		}
		var entries []map[string]any
		if err := json.Unmarshal(audit, &entries); err != nil || len(entries) != 1 {
			t.Fatalf("auditoría: %s %v", audit, err)
		}
		e := entries[0]
		if e["epoch"] != epoch.String() || e["by"] != "sytue-id" || e["reason"] != pg.DepartedMembershipRemoved || e["released_at"] == nil || e["actor"] != nil || e["auth_time"] != nil {
			t.Fatalf("entrada de releases: %v", e)
		}
	})

	t.Run("en legacy devuelve Nil, no anota y también devuelve los GUC", func(t *testing.T) {
		var got uuid.UUID
		var before, after departedGUCs
		err := h.Pool.InTx(ctx, func(tx pgx.Tx) error {
			if _, err := tx.Exec(ctx, `SELECT set_config('app.owner_sub','alguien',true)`); err != nil {
				return err
			}
			var err error
			if before, err = readDepartedGUCs(ctx, tx); err != nil {
				return err
			}
			if got, err = pg.ReleaseDepartedPrivateStorage(ctx, tx, release); err != nil {
				return err
			}
			after, err = readDepartedGUCs(ctx, tx)
			return err
		})
		if err != nil || got != uuid.Nil {
			t.Fatalf("en legacy: %v, %v", got, err)
		}
		if before != after {
			t.Fatalf("la rama NULL no devolvió los GUC: antes %+v, después %+v", before, after)
		}
		var n int
		_ = admin.QueryRow(ctx, `SELECT jsonb_array_length(releases) FROM fixture_private_storage_states WHERE owner_sub='ada'`).Scan(&n)
		if n != 1 {
			t.Fatalf("una suelta sin nada retenido anotó: %d entradas", n)
		}
	})

	t.Run("un UPDATE suelto a legacy sigue dando PST01", func(t *testing.T) {
		freezeDeparted(ctx, t, admin, "acme", "bob")
		err := h.Pool.InMergeTx(ctx, func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx, `UPDATE fixture_private_storage_states SET mode='legacy',epoch=NULL,started_at=NULL,source_rows=0 WHERE owner_sub='bob'`)
			return err
		})
		var pge *pgconn.PgError
		if !errors.As(err, &pge) || pge.Code != "PST01" {
			t.Fatalf("un UPDATE a legacy bajo fusión: %v", err)
		}
	})

	t.Run("admin deja actor e identificación", func(t *testing.T) {
		at := time.Now().Add(-time.Minute).Truncate(time.Second)
		r := pg.DepartedRelease{
			Table: departedTable, Tenant: "acme", Owner: "bob", Reason: pg.DepartedAdmin,
			Actor: "admin-1", AuthTime: at, AMR: []string{"pwd", "otp"},
		}
		if err := h.Pool.InTx(ctx, func(tx pgx.Tx) error {
			_, err := pg.ReleaseDepartedPrivateStorage(ctx, tx, r)
			return err
		}); err != nil {
			t.Fatal(err)
		}
		var audit []byte
		_ = admin.QueryRow(ctx, `SELECT releases->-1 FROM fixture_private_storage_states WHERE owner_sub='bob'`).Scan(&audit)
		var e map[string]any
		if err := json.Unmarshal(audit, &e); err != nil || e["actor"] != "admin-1" || e["reason"] != "admin" || e["auth_time"] == nil || len(e["amr"].([]any)) != 2 {
			t.Fatalf("la suelta de administración no dejó quién: %s %v", audit, err)
		}
	})
}

// El listado ve todos los tenants y no escribe.
func TestListarFuentesRetenidas(t *testing.T) {
	h := pgtest.New(t, departedFixture, "migrations")
	admin := h.PoolSinRLS(t)
	ctx := tenancy.Into(context.Background(), tenancy.Tenant{Slug: "acme"})
	freezeDeparted(ctx, t, admin, "acme", "ada")
	freezeDeparted(ctx, t, admin, "otra", "ada")
	if _, err := admin.Exec(ctx, `INSERT INTO fixture_private_storage_states(tenant,owner_sub) VALUES('acme','eva')`); err != nil {
		t.Fatal(err)
	}
	report, err := pg.ListRetainedPrivateStorage(ctx, h.Pool, departedTable, pg.RetainedFilter{Limit: 10})
	if err != nil || report.Missing || !report.Releasable || len(report.Rows) != 2 {
		t.Fatalf("listado de todos: %+v %v", report, err)
	}
	report, err = pg.ListRetainedPrivateStorage(ctx, h.Pool, departedTable, pg.RetainedFilter{Tenant: "otra", Owner: "ada", Limit: 10})
	if err != nil || len(report.Rows) != 1 || report.Rows[0].Tenant != "otra" || report.Rows[0].Mode != "frozen" {
		t.Fatalf("listado de un tenant: %+v %v", report, err)
	}
	// Las personas excluidas no salen, y el orden es por bytes.
	freezeDeparted(ctx, t, admin, "acme", "Bea")
	report, err = pg.ListRetainedPrivateStorage(ctx, h.Pool, departedTable, pg.RetainedFilter{Tenant: "acme", Limit: 10})
	if err != nil || len(report.Rows) != 2 || report.Rows[0].Owner != "Bea" || report.Rows[1].Owner != "ada" {
		t.Fatalf("orden por bytes: %+v %v", report, err)
	}
	report, err = pg.ListRetainedPrivateStorage(ctx, h.Pool, departedTable, pg.RetainedFilter{Tenant: "acme", Limit: 10, ExcludeOwners: []string{"ada"}})
	if err != nil || len(report.Rows) != 1 || report.Rows[0].Owner != "Bea" {
		t.Fatalf("listado sin los excluidos: %+v %v", report, err)
	}
	report, err = pg.ListRetainedPrivateStorage(ctx, h.Pool, "calendar_private_storage_states", pg.RetainedFilter{Limit: 10})
	if err != nil || !report.Missing {
		t.Fatalf("una tabla que no existe: %+v %v", report, err)
	}
	if _, err := pg.ListRetainedPrivateStorage(ctx, h.Pool, "mail_private_storage_states", pg.RetainedFilter{Limit: 10}); !errors.Is(err, pg.ErrPrivateStorageScope) {
		t.Fatalf("Mail se listó: %v", err)
	}
}
