// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

package store_test

import (
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/services/drive/internal/domain"
	"git.sytue.eu/sytue/one/services/drive/internal/store"
)

// «Soltar la fuente» en Drive (ADR 0086): quien vació la bóveda de su Drive vuelve a
// los datos del servidor tal como se congelaron, y una congelación nueva los exporta
// otra vez para la bóveda nueva. Solo con la época vista y en el ámbito de la sesión.
func TestPrivateStorageReleaseReturnsDriveToTheFrozenServerData(t *testing.T) {
	t.Parallel()
	_, st, ctx, _, file := privateDriveFixture(t)
	scope := storage.Scope{Tenant: "acme", Subject: "alice", Product: "drive"}
	release := func(epoch uuid.UUID) pg.PrivateStorageRelease {
		return pg.PrivateStorageRelease{Epoch: epoch, AuthTime: time.Now(), AMR: []string{"pwd"}}
	}
	first := uuid.New()
	frozen, err := st.BeginPrivateStorageMigration(ctx, first)
	if err != nil {
		t.Fatal(err)
	}
	rows := privateRows(ctx, t, st, first, storage.MaxLegacySourceRows)

	// Otra época, otro ámbito u otra persona: nada cambia.
	if err := st.ReleasePrivateStorage(ctx, scope, release(uuid.New())); !errors.Is(err, pg.ErrPrivateStorageReleaseStale) {
		t.Fatalf("stale epoch released: %v", err)
	}
	for _, other := range []storage.Scope{
		{Tenant: "acme", Subject: "bob", Product: "drive"},
		{Tenant: "other", Subject: "alice", Product: "drive"},
		{Tenant: "acme", Subject: "alice", Product: "calendar"},
	} {
		if err := st.ReleasePrivateStorage(ctx, other, release(first)); !errors.Is(err, pg.ErrPrivateStorageScope) {
			t.Fatalf("foreign scope %v released: %v", other, err)
		}
	}
	if state, err := st.PrivateStorageState(ctx); err != nil || state.Mode != "frozen" || state.Epoch != first.String() {
		t.Fatalf("refused release changed the state: %+v %v", state, err)
	}

	if err := st.ReleasePrivateStorage(ctx, scope, release(first)); err != nil {
		t.Fatal(err)
	}
	state, err := st.PrivateStorageState(ctx)
	if err != nil || state.Mode != "legacy" || state.Epoch != "" {
		t.Fatalf("released source is not legacy: %+v %v", state, err)
	}
	// Repetirlo con la época de antes ya no hace nada.
	if err := st.ReleasePrivateStorage(ctx, scope, release(first)); !errors.Is(err, pg.ErrPrivateStorageReleaseStale) {
		t.Fatalf("release repeated: %v", err)
	}
	// Legacy otra vez: el servidor vuelve a aceptar escrituras de esta persona.
	if _, err := st.RenameFile(ctx, file.ID, file.Name); err != nil {
		t.Fatal("legacy writes still fenced after release", err)
	}

	// Una época soltada no se vuelve a usar (D2, tanda 2): antes chocaba con la
	// clave primaria de sus capturas y salía un 23505 crudo; la fusión ya puede
	// haberlas borrado, y entonces congelaba con ella como si nada.
	if _, err := st.BeginPrivateStorageMigration(ctx, first); !errors.Is(err, domain.ErrPrivateStorageEpoch) {
		t.Fatalf("Begin with a released epoch: %v", err)
	}

	// La bóveda nueva congela otra vez y recibe los mismos datos.
	second := uuid.New()
	again, err := st.BeginPrivateStorageMigration(ctx, second)
	if err != nil {
		t.Fatal(err)
	}
	if again.Mode != "frozen" || again.Rows != frozen.Rows || again.Blobs != frozen.Blobs {
		t.Fatalf("refrozen source differs: before %+v after %+v", frozen, again)
	}
	if got := privateRows(ctx, t, st, second, storage.MaxLegacySourceRows); len(got) != len(rows) {
		t.Fatalf("refrozen rows: got %d want %d", len(got), len(rows))
	}
	if _, err := st.PrivateStorageSourcePage(ctx, first, store.PrivateSourceCursor{}, 10); !errors.Is(err, domain.ErrPrivateStorageEpoch) {
		t.Fatalf("released epoch still exported: %v", err)
	}
}

// Vaciar la bóveda del Drive suelta la fuente en la misma transacción (ADR 0091,
// D17): o pasan los dos o ninguno. Una época que ya no está no vacía la bóveda, una
// bóveda que cambió no suelta la fuente, y con las dos como se vieron la fuente
// vuelve a legacy y la bóveda se estrena.
//
// Sin VISTO EN ROJO: necesita PostgreSQL, que no hay donde se escribió; corre en
// ci-integration.
func TestPQVaultResetReleasesTheSourceAtomically(t *testing.T) {
	t.Parallel()
	_, st, ctx, _, _ := privateDriveFixture(t)
	scope := storage.Scope{Tenant: "acme", Subject: "alice", Product: "drive"}
	soltar := func(epoch uuid.UUID) *store.PQVaultRelease {
		return &store.PQVaultRelease{Scope: scope, Release: pg.PrivateStorageRelease{Epoch: epoch, AuthTime: time.Now(), AMR: []string{"pwd"}}}
	}
	epoch := uuid.New()
	if _, err := st.BeginPrivateStorageMigration(ctx, epoch); err != nil {
		t.Fatal(err)
	}
	bovedaVieja, err := st.PutPQVaultKey(ctx, "drive", testPQWrapper(t, "acme", "drive", "alice"), true, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.AppendPQVaultRecord(ctx, "drive", bovedaVieja.VaultID, "r-1", json.RawMessage(`{"org.sytue.storage_pq":{"n":1}}`)); err != nil {
		t.Fatal(err)
	}
	visto, err := st.GetPQVault(ctx, "drive")
	if err != nil {
		t.Fatal(err)
	}
	vaciar := func(release *store.PQVaultRelease, expect store.PQVaultExpect) (store.PQVaultState, error) {
		expect.Release = release
		return st.PutPQVaultKey(ctx, "drive", testPQWrapper(t, "acme", "drive", "alice"), true, &expect)
	}
	sigueIgual := func(motivo string) {
		t.Helper()
		if state, err := st.PrivateStorageState(ctx); err != nil || state.Mode != "frozen" || state.Epoch != epoch.String() {
			t.Fatalf("%s: la fuente cambió: %+v %v", motivo, state, err)
		}
		if ahora, err := st.GetPQVault(ctx, "drive"); err != nil || ahora.VaultID != visto.VaultID || ahora.Version != visto.Version {
			t.Fatalf("%s: la bóveda cambió: %+v %v", motivo, ahora, err)
		}
	}

	// Otra época: ni se suelta ni se vacía.
	if _, err := vaciar(soltar(uuid.New()), store.PQVaultExpect{VaultID: visto.VaultID, Version: visto.Version}); !errors.Is(err, pg.ErrPrivateStorageReleaseStale) {
		t.Fatalf("vaciar con otra época: %v", err)
	}
	sigueIgual("otra época")
	// La bóveda no es la que se vio: tampoco se suelta la fuente.
	if _, err := vaciar(soltar(epoch), store.PQVaultExpect{VaultID: visto.VaultID, Version: visto.Version - 1}); !errors.Is(err, domain.ErrPQVaultChanged) {
		t.Fatalf("vaciar otra bóveda: %v", err)
	}
	sigueIgual("bóveda cambiada")
	// Sin expectativa (un cliente anterior) o con el ámbito de otro, no hay soltar.
	if _, err := vaciar(soltar(epoch), store.PQVaultExpect{Unchecked: true}); !errors.Is(err, pg.ErrPrivateStorageScope) {
		t.Fatalf("soltar sin lo visto: %v", err)
	}
	ajeno := soltar(epoch)
	ajeno.Scope.Subject = "bob"
	if _, err := vaciar(ajeno, store.PQVaultExpect{VaultID: visto.VaultID, Version: visto.Version}); !errors.Is(err, pg.ErrPrivateStorageScope) {
		t.Fatalf("soltar con el ámbito de otro: %v", err)
	}
	sigueIgual("ámbito ajeno")

	nueva, err := vaciar(soltar(epoch), store.PQVaultExpect{VaultID: visto.VaultID, Version: visto.Version})
	if err != nil || nueva.VaultID == visto.VaultID || nueva.Version != visto.Version+1 {
		t.Fatalf("vaciar y soltar: %+v %v", nueva, err)
	}
	if state, err := st.PrivateStorageState(ctx); err != nil || state.Mode != "legacy" || state.Epoch != "" {
		t.Fatalf("la fuente no volvió a legacy: %+v %v", state, err)
	}
	if page, err := st.ListPQVaultRecords(ctx, "drive", nueva.VaultID, 0, 10); err != nil || len(page.Entries) != 0 {
		t.Fatalf("la bóveda nueva no está vacía: %+v %v", page, err)
	}
	// Repetirlo con la misma época ya no suelta nada (ni vacía la bóveda nueva).
	if _, err := vaciar(soltar(epoch), store.PQVaultExpect{VaultID: nueva.VaultID, Version: nueva.Version}); !errors.Is(err, pg.ErrPrivateStorageReleaseStale) {
		t.Fatalf("repetir el vaciado con la época ya soltada: %v", err)
	}
}
