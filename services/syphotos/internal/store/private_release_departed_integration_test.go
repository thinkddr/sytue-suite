// SPDX-License-Identifier: Apache-2.0
//go:build integration

package store_test

import (
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/platform/pkg/pg"
)

// La suelta de quien se va (D6, migración 0020) se lleva el plan y el inventario
// de la época igual que la de la dueña, también dentro de la transacción real de
// la purga del tenant: InMergeTx, con la fusión encendida. Ahí la política
// restrictiva de las tablas de ámbito oculta sus filas y el disparador de 0019
// borraría cero filas sin error si la función no apagara la fusión antes.
func TestLaSueltaDeQuienSeVaSeLlevaElPlanDePhotosBajoLaFusion(t *testing.T) {
	source, st, _, _, scope := sourceFixture(t)
	ctx := ctxDe("t1")
	const (
		preflights = "photos_private_storage_preflights"
		inventory  = "photos_private_storage_preflight_inventory"
	)
	count := func(table, epoch string) int64 {
		t.Helper()
		var n int64
		if err := st.DB().InTenantTx(ctx, func(tx pgx.Tx) error {
			if _, err := tx.Exec(ctx, `SELECT set_config('app.owner_sub',$1,true)`, scope.Subject); err != nil {
				return err
			}
			return tx.QueryRow(ctx, `SELECT count(*) FROM `+table+` WHERE tenant=$1 AND owner_sub=$2 AND epoch=$3`,
				scope.Tenant, scope.Subject, epoch).Scan(&n)
		}); err != nil {
			t.Fatal(err)
		}
		return n
	}
	epoch := uuid.New()
	preflight, err := source.Preflight(ctx, scope, epoch.String())
	if err != nil {
		t.Fatal(err)
	}
	link := storage.Reference{RoomID: "!photos:test", EventID: "$accepted-plan"}
	if _, err := source.AcceptPlan(ctx, scope, epoch.String(), preflight.CAS, link); err != nil {
		t.Fatal(err)
	}
	if state, err := source.Begin(ctx, scope, epoch); err != nil || state.Mode != "frozen" {
		t.Fatal("no se congeló", state, err)
	}
	if count(preflights, epoch.String()) != 1 || count(inventory, epoch.String()) == 0 {
		t.Fatal("el planificador no dejó plan ni inventario que soltar")
	}

	var released uuid.UUID
	err = st.DB().InMergeTx(ctx, func(tx pgx.Tx) error {
		var err error
		released, err = pg.ReleaseDepartedPrivateStorage(ctx, tx, pg.DepartedRelease{
			Table: "photos_private_storage_states", Tenant: scope.Tenant, Owner: scope.Subject, Reason: pg.DepartedTenantPurge,
		})
		if err != nil {
			return err
		}
		var merge string
		if err := tx.QueryRow(ctx, `SELECT current_setting('app.merge',true)`).Scan(&merge); err != nil || merge != "on" {
			t.Errorf("la suelta no devolvió la fusión: %q %v", merge, err)
		}
		return nil
	})
	if err != nil || released != epoch {
		t.Fatalf("soltar bajo la fusión: %v %v; quiero %v", released, err, epoch)
	}
	if state, err := source.State(ctx, scope); err != nil || state.Mode != "legacy" {
		t.Fatal("no volvió a legacy", state, err)
	}
	if count(preflights, epoch.String()) != 0 || count(inventory, epoch.String()) != 0 {
		t.Fatal("el plan y el inventario de la época sobrevivieron a la suelta bajo la fusión")
	}
}
