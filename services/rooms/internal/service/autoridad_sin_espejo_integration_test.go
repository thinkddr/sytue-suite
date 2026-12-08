// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos
//go:build integration

package service

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"git.sytue.eu/sytue/one/apps/nucleo/recoverywrap"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/ingress/matrixproof"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/ingress/vaultproof"
	"git.sytue.eu/sytue/one/platform/pkg/pgtest"
	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
	"git.sytue.eu/sytue/one/services/rooms/db"
	"git.sytue.eu/sytue/one/services/rooms/internal/config"
	"git.sytue.eu/sytue/one/services/rooms/internal/domain"
	"git.sytue.eu/sytue/one/services/rooms/internal/matrix"
	"git.sytue.eu/sytue/one/services/rooms/internal/store"
)

type claveFija struct{ clave store.ClaveBoveda }

func (c claveFija) Activa(context.Context, storage.Scope) (store.ClaveBoveda, error) {
	return c.clave, nil
}

// El espejo de Matrix denegado con la cuenta activa en Sytue ID no deja el correo
// de la bóveda sin autoridad; Sytue ID en vivo sí: una cuenta de baja o fuera de
// la organización sigue sin respuesta, y lo que no recibe por la bóveda sigue
// cortado por el espejo.
func TestLaAutoridadDelCorreoMiraSytueIDYNoElEspejo(t *testing.T) {
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	st := store.New(h.Pool, nil)
	firmante, err := recoverywrap.ParsePQVaultSigningKey(base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{3}, 64)))
	if err != nil {
		t.Fatal(err)
	}
	keyID, err := firmante.Public().ID()
	if err != nil {
		t.Fatal(err)
	}
	reg := vaultproof.Registered{Generation: 1, KeyID: keyID, Public: firmante.Public()}
	st.SetClavesBoveda(claveFija{clave: store.ClaveBoveda{Registered: reg, Motivo: "alta", Creada: time.Now()}})
	const actor = "6b0c2f43-3f7e-4a8e-9d55-1d7f0a2b9c11"
	var miembro atomic.Bool
	miembro.Store(true)
	id := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var input struct {
			UserID string `json:"user_id"`
		}
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil || input.UserID != actor || r.URL.Path != "/internal/people/orgs" || r.Header.Get("Authorization") != "Bearer artificial-identity-proof" {
			http.Error(w, "denied", http.StatusForbidden)
			return
		}
		orgs := []string{}
		if miembro.Load() {
			orgs = append(orgs, "acme")
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"orgs": orgs, "personal": false})
	}))
	defer id.Close()
	mc := matrix.New(matrix.Config{InternalURL: "http://matrix.storage.test", HomeserverURL: "https://matrix.storage.test", ServerName: "matrix.storage.test", SSOProviderID: "oidc-sytue", AdminToken: "artificial-controller"})
	s := &Service{pstore: st, matrix: mc, cfg: config.Config{IDURL: id.URL, MatrixIdentitySecret: "artificial-identity-proof"}}
	acme := tenancy.Into(t.Context(), tenancy.Tenant{Slug: "acme"})

	if err := h.Pool.InMaintenanceTx(t.Context(), func(tx pgx.Tx) error {
		_, err := tx.Exec(t.Context(), `INSERT INTO matrix_identity_access(subject,status,version,applied) VALUES($1,'suspended',1,true)`, actor)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if err := st.MatrixActorAllowed(acme, actor); !errors.Is(err, domain.ErrMatrixIdentityDenied) {
		t.Fatal("el espejo no quedó denegado", err)
	}

	got, err := s.MatrixStorageAuthority(acme, actor, "mail")
	if err != nil || !vaultproof.IsAuthority(got) || got.Generation != 1 {
		t.Fatal("la bóveda del correo con el espejo denegado", got, err)
	}
	// Un producto que sigue en Matrix y no recibe por la bóveda. Era Calendar, que
	// dejó Matrix (ADR 0091) y ya ni llega aquí.
	if _, err := s.MatrixStorageAuthority(acme, actor, "rooms"); !errors.Is(err, domain.ErrForbidden) {
		t.Fatal("Rooms se leyó sin el espejo", err)
	}
	// Lo de Matrix, cortado en el servicio.
	if _, err := s.MatrixRootChallenge(acme, actor, "mail", "11111111-1111-4111-8111-111111111111", storage.PublicationTarget{RoomID: "!x:matrix.storage.test", DeviceID: "D"}); !errors.Is(err, domain.ErrForbidden) {
		t.Fatal("Matrix pidió una raíz con el espejo denegado", err)
	}
	// Fuera de la organización en Sytue ID: no hay autoridad que leer.
	miembro.Store(false)
	if _, err := s.MatrixStorageAuthority(acme, actor, "mail"); !errors.Is(err, domain.ErrForbidden) || errors.Is(err, domain.ErrMatrixIdentityDenied) {
		t.Fatal("una cuenta fuera de la organización leyó la autoridad del correo", err)
	}
	if _, err := s.VerifyMatrixStorageAction(acme, actor, "mail", matrixproof.Action{}, matrixproof.SignedAction{}); !errors.Is(err, domain.ErrForbidden) {
		t.Fatal("una cuenta fuera de la organización verificó una prueba", err)
	}
}
