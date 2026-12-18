// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package drivehttp

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/platform/pkg/authn"
	"git.sytue.eu/sytue/one/platform/pkg/hubnotify"
	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
	"git.sytue.eu/sytue/one/services/drive/internal/store"
)

// Vaciar la bóveda de Drive suelta la fuente en la MISMA petición (ADR 0091, D17):
// el servidor compara la época y lo visto de la bóveda en una sola transacción, y
// antes de tocar nada pide lo mismo que la ruta de soltar —la persona sin
// delegación, la confirmación en el cuerpo y una identificación reciente—.
//
// VISTO EN ROJO (2026-12-13): sin `release` en el manejador, el cuerpo con él daba
// 400 bad_request en vez de 200, 401, 403, 400 private_storage_release_unconfirmed
// y 409 private_storage_release_stale; sin traducir los fallos de soltar, la época
// que ya no está daba 500; y sin Soltada, no llegaba el aviso a la campana.
func TestPQVaultResetReleasesTheSourceInTheSameStep(t *testing.T) {
	epoch := uuid.New()
	authTime := time.Now().Add(-time.Minute)
	sinMFA := false
	reciente := authn.Claims{Tenant: "acme", Subject: "alice", AuthTime: authTime, AMR: []string{"pwd"}, MFAEnabled: &sinMFA}
	antigua := reciente
	antigua.AuthTime = time.Now().Add(-time.Hour)
	delegada := reciente
	delegada.Delegado = true
	vaciar := func(release string) string {
		return `{"wrapper":{"v":1},"set_active":true,"reset":true,"expect":{"vault_id":"!pqv_a","version":7},"release":` + release + `}`
	}
	conEpoca := `{"epoch":"` + epoch.String() + `","discard_private_writes":true}`
	for _, tc := range []struct {
		name    string
		claims  authn.Claims
		product string
		body    string
		err     error
		status  int
		code    string
		vacia   bool
	}{
		{name: "suelta y vacía", claims: reciente, body: vaciar(conEpoca), status: http.StatusOK, vacia: true},
		{name: "sin identificación reciente", claims: antigua, body: vaciar(conEpoca), status: http.StatusUnauthorized, code: "insufficient_user_authentication"},
		{name: "delegada", claims: delegada, body: vaciar(conEpoca), status: http.StatusForbidden},
		{name: "sin confirmar", claims: reciente, body: vaciar(`{"epoch":"` + epoch.String() + `"}`), status: http.StatusBadRequest, code: "private_storage_release_unconfirmed"},
		{name: "sin época", claims: reciente, body: vaciar(`{"discard_private_writes":true}`), status: http.StatusBadRequest},
		{name: "sin lo visto de la bóveda", claims: reciente, body: `{"wrapper":{"v":1},"set_active":true,"reset":true,"release":` + conEpoca + `}`, status: http.StatusBadRequest},
		{name: "sin vaciar", claims: reciente, body: `{"wrapper":{"v":1},"set_active":true,"release":` + conEpoca + `}`, status: http.StatusBadRequest},
		{name: "otro producto", claims: reciente, product: "notes", body: vaciar(conEpoca), status: http.StatusBadRequest},
		{name: "época que ya no está", claims: reciente, body: vaciar(conEpoca), err: pg.ErrPrivateStorageReleaseStale, status: http.StatusConflict, code: "private_storage_release_stale", vacia: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := &bovedaConMarca{err: tc.err}
			var avisos []hubnotify.Notification
			h := &Handlers{pqVault: b, migration: fuenteDisponible{}, avisar: func(_ context.Context, n hubnotify.Notification) error {
				avisos = append(avisos, n)
				return nil
			}}
			product := tc.product
			if product == "" {
				product = "drive"
			}
			w := pedirBovedaComo(t, h.PutPQVaultKey, product, tc.claims, tc.body)
			if w.Code != tc.status || (tc.code != "" && codigo(t, w) != tc.code) {
				t.Fatalf("%d %s", w.Code, w.Body.String())
			}
			if !tc.vacia {
				if b.reset != nil {
					t.Fatalf("se pidió vaciar sin poder soltar: %+v", b.reset)
				}
				return
			}
			want := storage.Scope{Tenant: "acme", Subject: "alice", Product: "drive"}
			if b.reset == nil || b.reset.VaultID != "!pqv_a" || b.reset.Version != 7 || b.reset.Release == nil ||
				b.reset.Release.Scope != want || b.reset.Release.Release.Epoch != epoch || !b.reset.Release.Release.AuthTime.Equal(authTime) {
				t.Fatalf("vaciado sin la fuente que soltar: %+v", b.reset)
			}
			if tc.err == nil && (len(avisos) != 1 || avisos[0].Subject != "alice") {
				t.Fatalf("avisos tras soltar: %+v", avisos)
			}
			if tc.err != nil && len(avisos) != 0 {
				t.Fatalf("aviso sin haber soltado: %+v", avisos)
			}
		})
	}
}

// fuenteDisponible: el Drive de este despliegue tiene fuente privada que soltar.
type fuenteDisponible struct{ privateStorageService }

func pedirBovedaComo(t *testing.T, handler http.HandlerFunc, product string, claims authn.Claims, body string) *httptest.ResponseRecorder {
	t.Helper()
	tn, err := tenancy.New("acme")
	if err != nil {
		t.Fatal(err)
	}
	header, err := storage.EncodeScopeHeader(storage.Scope{Tenant: "acme", Subject: "alice", Product: product})
	if err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequest(http.MethodPut, "/api/v1/pq-vault/"+product+"/keys", strings.NewReader(body))
	r.Header.Set(storage.ScopeHeader, header)
	r.Header.Set("Content-Type", "application/json")
	rc := chi.NewRouteContext()
	rc.URLParams.Add("product", product)
	ctx := authn.Into(store.WithOwner(tenancy.Into(r.Context(), tn), "alice"), claims)
	w := httptest.NewRecorder()
	handler(w, r.WithContext(context.WithValue(ctx, chi.RouteCtxKey, rc)))
	return w
}
