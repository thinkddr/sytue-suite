// SPDX-License-Identifier: Apache-2.0
//go:build integration

package store_test

import (
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/services/syphotos/internal/store"
)

// «Soltar la fuente» de Photos sobre su esquema real (migración 0019). Congelada tras
// aceptar un plan de importación a Matrix, la persona vuelve a las fotos del servidor
// de antes de congelar y escribe otra vez. El plan y el inventario de esa época se van
// con la suelta: una app vieja no puede reanudar la importación abandonada y un plan
// nuevo vuelve a ser posible. Lo demás —otras épocas, la fuente retenida— se queda, y
// fuera de la suelta el plan y su inventario siguen siendo inmutables.
func TestSoltarLaFuenteDePhotosSeLlevaElPlanDeEsaEpoca(t *testing.T) {
	source, st, _, asset, scope := sourceFixture(t)
	ctx := ctxDe("t1")
	release := func(epoch uuid.UUID) pg.PrivateStorageRelease {
		return pg.PrivateStorageRelease{Epoch: epoch, AuthTime: time.Now(), AMR: []string{"pwd"}}
	}
	owner := func(fn func(pgx.Tx) error) error {
		return st.DB().InTenantTx(ctx, func(tx pgx.Tx) error {
			if _, err := tx.Exec(ctx, `SELECT set_config('app.owner_sub',$1,true)`, scope.Subject); err != nil {
				return err
			}
			return fn(tx)
		})
	}
	count := func(table, epoch string) int64 {
		t.Helper()
		var n int64
		if err := owner(func(tx pgx.Tx) error {
			return tx.QueryRow(ctx, `SELECT count(*) FROM `+table+` WHERE tenant=$1 AND owner_sub=$2 AND epoch=$3`, scope.Tenant, scope.Subject, epoch).Scan(&n)
		}); err != nil {
			t.Fatal(err)
		}
		return n
	}
	const (
		preflights = "photos_private_storage_preflights"
		inventory  = "photos_private_storage_preflight_inventory"
		snapshot   = "photos_private_storage_snapshot"
	)

	// Un preflight abandonado antes de aceptarse, de otra época: no es de esta suelta.
	abandoned := uuid.NewString()
	if _, err := source.StartPreflight(ctx, scope, abandoned); err != nil {
		t.Fatal(err)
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
	if err := st.GuardarDescripcion(ctx, asset.ID, scope.Subject, "durante", nil); !privatePhotoBlocked(err) {
		t.Fatal("la fuente congelada admite escrituras", err)
	}
	if count(preflights, epoch.String()) != 1 || count(inventory, epoch.String()) == 0 || count(inventory, abandoned) == 0 {
		t.Fatal("el planificador no dejó plan ni inventario que soltar")
	}

	// Otra época, otra persona, otra organización u otro producto: nada cambia.
	if err := source.Release(ctx, scope, release(uuid.New())); !errors.Is(err, pg.ErrPrivateStorageReleaseStale) {
		t.Fatal("soltó otra época", err)
	}
	if err := source.Release(ctx, storage.Scope{Tenant: "t1", Subject: "other", Product: "photos"}, release(epoch)); !errors.Is(err, pg.ErrPrivateStorageReleaseStale) {
		t.Fatal("soltó la fuente de otra persona", err)
	}
	for _, other := range []storage.Scope{
		{Tenant: "other", Subject: scope.Subject, Product: "photos"},
		{Tenant: "t1", Subject: scope.Subject, Product: "calendar"},
	} {
		if err := source.Release(ctx, other, release(epoch)); !errors.Is(err, pg.ErrPrivateStorageScope) {
			t.Fatalf("soltó con el ámbito %v: %v", other, err)
		}
	}
	if state, err := source.State(ctx, scope); err != nil || state.Mode != "frozen" || state.Epoch != epoch.String() || count(preflights, epoch.String()) != 1 {
		t.Fatal("un intento rechazado cambió algo", state, err)
	}

	if err := source.Release(ctx, scope, release(epoch)); err != nil {
		t.Fatal(err)
	}
	if state, err := source.State(ctx, scope); err != nil || state.Mode != "legacy" || state.Epoch != "" {
		t.Fatal("no volvió a legacy", state, err)
	}
	if routing, err := source.PlanRouting(ctx, scope); err != nil || routing.Plan != nil {
		t.Fatal("el plan de Matrix sobrevivió a la suelta", routing.Plan, err)
	}
	if count(preflights, epoch.String()) != 0 || count(inventory, epoch.String()) != 0 {
		t.Fatal("el inventario del plan sobrevivió a la suelta")
	}
	if count(preflights, abandoned) != 1 || count(inventory, abandoned) == 0 || count(snapshot, epoch.String()) == 0 {
		t.Fatal("la suelta se llevó lo que no era de su época")
	}
	if err := st.GuardarDescripcion(ctx, asset.ID, scope.Subject, "después", nil); err != nil {
		t.Fatal("la fuente soltada no admite escrituras", err)
	}
	// Una app vieja que reanuda la importación de esa época no vuelve a congelar.
	if _, err := source.Begin(ctx, scope, epoch); !errors.Is(err, store.ErrPrivateSource) {
		t.Fatal("se volvió a congelar con el plan soltado", err)
	}
	if err := source.Release(ctx, scope, release(epoch)); !errors.Is(err, pg.ErrPrivateStorageReleaseStale) {
		t.Fatal("se soltó dos veces", err)
	}

	// Fuera de la suelta, el plan y su inventario no se borran, ni con la llave de una
	// suelta falsificada para la época abandonada.
	for _, forged := range []bool{false, true} {
		for _, table := range []string{inventory, preflights} {
			err := owner(func(tx pgx.Tx) error {
				if forged {
					if _, err := tx.Exec(ctx, `SELECT set_config('app.private_storage_release',sytue_private_storage_release_key('photos_private_storage_states',$1,$2,$3::uuid),true)`, scope.Tenant, scope.Subject, abandoned); err != nil {
						return err
					}
				}
				_, err := tx.Exec(ctx, `DELETE FROM `+table+` WHERE tenant=$1 AND owner_sub=$2 AND epoch=$3`, scope.Tenant, scope.Subject, abandoned)
				return err
			})
			if !privatePhotoBlocked(err) {
				t.Fatalf("%s se borró fuera de la suelta (llave falsificada: %v): %v", table, forged, err)
			}
		}
	}

	// Y un plan nuevo vuelve a ser posible: el viejo ya no lo bloquea.
	second := uuid.New()
	again, err := source.Preflight(ctx, scope, second.String())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := source.AcceptPlan(ctx, scope, second.String(), again.CAS, storage.Reference{RoomID: "!photos:test", EventID: "$second-plan"}); err != nil {
		t.Fatal("el plan soltado bloquea uno nuevo", err)
	}
	if state, err := source.Begin(ctx, scope, second); err != nil || state.Mode != "frozen" || state.Epoch != second.String() {
		t.Fatal("no se volvió a congelar con el plan nuevo", state, err)
	}
}
