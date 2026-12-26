// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package service

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/apps/nucleo/recoverywrap"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/pqc"
	"git.sytue.eu/sytue/one/services/drive/internal/domain"
	"git.sytue.eu/sytue/one/services/drive/internal/store"
)

type fakePQVaultStore struct {
	state   store.PQVaultState
	records []store.PQVaultRecord
	claims  []store.PQVaultCopyClaim
	reset   *store.PQVaultExpect
	borrado *store.PQVaultErase // lo último que llegó a ErasePQVault
	erased  store.PQVaultErased // lo que contesta
	err     error
}

func (f *fakePQVaultStore) ErasePQVault(_ context.Context, _ string, req store.PQVaultErase) (store.PQVaultErased, error) {
	f.borrado = &req
	return f.erased, f.err
}

func (f *fakePQVaultStore) GetPQVault(context.Context, string) (store.PQVaultState, error) {
	return f.state, nil
}

func (f *fakePQVaultStore) PutPQVaultKey(_ context.Context, _ string, w recoverywrap.PQVaultWrapper, _ bool, reset *store.PQVaultExpect) (store.PQVaultState, error) {
	f.reset = reset
	f.state = store.PQVaultState{
		VaultID:     "!pqv_" + strings.Repeat("A", 26),
		ActiveKeyID: w.KeyID,
		Keys:        []recoverywrap.PQVaultWrapper{w},
	}
	return f.state, nil
}

func (f *fakePQVaultStore) ClaimPQVaultCopy(_ context.Context, _ string, claim store.PQVaultCopyClaim) (store.PQVaultState, error) {
	f.claims = append(f.claims, claim)
	return f.state, nil
}

func (f *fakePQVaultStore) ReleasePQVaultCopy(context.Context, string, string) (store.PQVaultState, error) {
	return f.state, nil
}

func (f *fakePQVaultStore) AppendPQVaultRecord(_ context.Context, _, vaultID, _ string, payload json.RawMessage) (store.PQVaultRecord, error) {
	rec := store.PQVaultRecord{
		EventID: "$pqe_" + strings.Repeat("B", 26),
		VaultID: vaultID,
		Seq:     int64(len(f.records) + 1),
		Payload: payload,
	}
	f.records = append(f.records, rec)
	return rec, nil
}

func (f *fakePQVaultStore) GetPQVaultRecord(_ context.Context, _, _, eventID string) (store.PQVaultRecord, error) {
	for _, r := range f.records {
		if r.EventID == eventID {
			return r, nil
		}
	}
	return store.PQVaultRecord{}, domain.ErrNotFound
}

func (f *fakePQVaultStore) ListPQVaultRecords(_ context.Context, _, _ string, _ int64, _ int) (store.PQVaultRecordPage, error) {
	return store.PQVaultRecordPage{Entries: f.records}, nil
}

func (f *fakePQVaultStore) FindPQVaultRecord(_ context.Context, _, _, _ string) (store.PQVaultRecord, error) {
	return store.PQVaultRecord{}, domain.ErrNotFound
}

func (f *fakePQVaultStore) PQVaultReceipt(_ context.Context, _, vaultID, eventID string) (string, error) {
	if vaultID != f.state.VaultID {
		return "", domain.ErrConflict
	}
	for _, r := range f.records {
		if r.EventID == eventID {
			return f.state.ActiveKeyID, nil
		}
	}
	return "", domain.ErrNotFound
}

func TestPQVaultServiceValidation(t *testing.T) {
	st := &fakePQVaultStore{}
	svc := &Service{pqVault: st}
	ctx := store.WithOwner(context.Background(), "alice")

	// Producto inválido.
	if _, err := svc.GetPQVault(ctx, "desconocido"); !errors.Is(err, domain.ErrInvalidName) {
		t.Fatalf("producto inválido: got %v want ErrInvalidName", err)
	}
	// Envoltorio válido.
	auk, err := recoverywrap.NewUnlockKey()
	if err != nil {
		t.Fatal(err)
	}
	id, err := pqc.GenerateIdentity()
	if err != nil {
		t.Fatal(err)
	}
	w, err := recoverywrap.WrapPQVault(auk, "acme", "drive", "alice", recoverywrap.PQVaultSecret{
		V:        recoverywrap.PQVaultVersion,
		Profile:  id.Profile(),
		Identity: id.String(),
		OwnerKey: base64.StdEncoding.EncodeToString(make([]byte, 32)),
	})
	if err != nil {
		t.Fatal(err)
	}
	state, err := svc.PutPQVaultKey(ctx, "drive", w, true, nil)
	if err != nil || state.ActiveKeyID != w.KeyID {
		t.Fatalf("PutPQVaultKey: state=%+v err=%v", state, err)
	}

	// Rechaza registros en claro sin `org.sytue.storage_pq`.
	if _, err := svc.AppendPQVaultRecord(ctx, "drive", state.VaultID, "tx-1", json.RawMessage(`{"plain":"no"}`)); !errors.Is(err, domain.ErrInvalidName) {
		t.Fatalf("registro en claro: got %v want ErrInvalidName", err)
	}
	// Acepta registro cifrado PQ.
	rec, err := svc.AppendPQVaultRecord(ctx, "drive", state.VaultID, "tx-1", json.RawMessage(`{"org.sytue.storage_pq":{"v":1}}`))
	if err != nil || rec.EventID == "" {
		t.Fatalf("AppendPQVaultRecord: rec=%+v err=%v", rec, err)
	}
	// Vaciar exige una expectativa bien formada.
	if _, err := svc.PutPQVaultKey(ctx, "drive", w, true, &PQVaultExpect{VaultID: "otra", Version: 1}); !errors.Is(err, domain.ErrInvalidName) {
		t.Fatalf("vaciar con una bóveda mal escrita: %v", err)
	}
	if _, err := svc.PutPQVaultKey(ctx, "drive", w, true, &PQVaultExpect{VaultID: state.VaultID, Version: -1}); !errors.Is(err, domain.ErrInvalidName) {
		t.Fatalf("vaciar con una versión negativa: %v", err)
	}
	// Soltar al vaciar (D17) solo llega al almacén con fuente privada en el despliegue,
	// en el Drive y con lo visto de la bóveda: si falta cualquiera de las tres, se para
	// antes, y con las tres llega con lo que suelta.
	//
	// VISTO EN ROJO (2026-12-13), quitando del servicio una comprobación cada vez: sin
	// `product != "drive"`, «fuera del Drive: <nil> (al almacén: &{… Release:…})»; sin
	// `reset.Unchecked`, «sin lo visto: <nil> (al almacén: &{… Unchecked:true …})»; sin
	// `PrivateStorageAvailable`, «sin fuente privada en el despliegue: <nil> (al
	// almacén: &{… Release:…})».
	soltar := &PQVaultRelease{Scope: storage.Scope{Tenant: "acme", Subject: "alice", Product: "drive"}}
	conFuente := &Service{pqVault: st, store: fuentePrivadaFake{&fakeStore{}}}
	visto := PQVaultExpect{VaultID: state.VaultID, Version: 1, Release: soltar}
	for _, tc := range []struct {
		nombre  string
		svc     *Service
		product string
		expect  PQVaultExpect
		llega   bool
	}{
		{"sin fuente privada en el despliegue", svc, "drive", visto, false},
		{"fuera del Drive", conFuente, "notes", visto, false},
		{"sin lo visto", conFuente, "drive", PQVaultExpect{Unchecked: true, Release: soltar}, false},
		{"con todo", conFuente, "drive", visto, true},
	} {
		st.reset = nil
		_, err := tc.svc.PutPQVaultKey(ctx, tc.product, w, true, &tc.expect)
		switch {
		case tc.llega && (err != nil || st.reset == nil || st.reset.Release != soltar):
			t.Fatalf("%s: %v (al almacén: %+v)", tc.nombre, err, st.reset)
		case !tc.llega && (!errors.Is(err, domain.ErrInvalidName) || st.reset != nil):
			t.Fatalf("%s: %v (al almacén: %+v)", tc.nombre, err, st.reset)
		}
	}
}

// fuentePrivadaFake es un almacén con la fuente privada del Drive
// (PrivateStorageAvailable): solo hace falta que la tenga, no que la sirva.
type fuentePrivadaFake struct{ *fakeStore }

func (fuentePrivadaFake) PrivateStorageState(context.Context) (store.PrivateStorageState, error) {
	return store.PrivateStorageState{}, nil
}

func (fuentePrivadaFake) BeginPrivateStorageMigration(context.Context, uuid.UUID) (store.PrivateStorageState, error) {
	return store.PrivateStorageState{}, nil
}

func (fuentePrivadaFake) PrivateStorageSourcePage(context.Context, uuid.UUID, store.PrivateSourceCursor, int) (store.PrivateSourcePage, error) {
	return store.PrivateSourcePage{}, nil
}

func (fuentePrivadaFake) PrivateStorageSourceBlob(context.Context, uuid.UUID, string, string) (store.PrivateSourceBlob, error) {
	return store.PrivateSourceBlob{}, nil
}

// La marca de copia solo admite su tipo, un identificador opaco y una caducidad
// corta.
func TestPQVaultCopyClaimValidation(t *testing.T) {
	st := &fakePQVaultStore{}
	svc := &Service{pqVault: st}
	ctx := store.WithOwner(context.Background(), "alice")
	good := PQVaultCopyClaim{ID: strings.Repeat("c", 26), Holder: "native-linux", Kind: PQVaultCopyKind, Epoch: "epoch-1", TTL: 5 * time.Minute}
	if _, err := svc.ClaimPQVaultCopy(ctx, "drive", good); err != nil || len(st.claims) != 1 {
		t.Fatal("una marca bien formada se rechazó", err)
	}
	for _, bad := range []func(*PQVaultCopyClaim){
		func(c *PQVaultCopyClaim) { c.ID = "corto" },
		func(c *PQVaultCopyClaim) { c.Holder = "" },
		func(c *PQVaultCopyClaim) { c.Kind = "otra" },
		func(c *PQVaultCopyClaim) { c.Epoch = "" },
		func(c *PQVaultCopyClaim) { c.TTL = time.Second },
		func(c *PQVaultCopyClaim) { c.TTL = time.Hour },
	} {
		claim := good
		bad(&claim)
		if _, err := svc.ClaimPQVaultCopy(ctx, "drive", claim); !errors.Is(err, domain.ErrInvalidName) {
			t.Fatalf("marca mal formada %+v: %v", claim, err)
		}
	}
	if _, err := svc.ReleasePQVaultCopy(ctx, "drive", "x"); !errors.Is(err, domain.ErrInvalidName) {
		t.Fatal("retirar una marca mal formada", err)
	}
	if _, err := svc.ClaimPQVaultCopy(context.Background(), "drive", good); !errors.Is(err, domain.ErrPermission) {
		t.Fatal("sin propietario no hay marca", err)
	}
}
