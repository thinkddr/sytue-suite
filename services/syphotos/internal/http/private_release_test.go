// SPDX-License-Identifier: Apache-2.0
package http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/platform/pkg/authn"
	"git.sytue.eu/sytue/one/platform/pkg/hubnotify"
	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/platform/pkg/soltarfuente"
)

type photoReleaseFixture struct {
	scopes []storage.Scope
	epochs []uuid.UUID
}

func (f *photoReleaseFixture) Release(_ context.Context, scope storage.Scope, release pg.PrivateStorageRelease) error {
	f.scopes = append(f.scopes, scope)
	f.epochs = append(f.epochs, release.Epoch)
	return nil
}

// Photos suelta su fuente por la ruta común, con el ámbito de Photos, y la campana
// lo dice con su marca. Sin fuente retenida no hay ruta (ni pánico al montarla). Las
// comprobaciones de la suelta son las de platform/pkg/soltarfuente y se prueban allí.
//
// VISTO EN ROJO (2026-12-06), montando con Product "calendar": «suelta 409
// {"error":{"code":"storage_identity_changed","message":"Conflict with the current
// state of the resource."}} []»; y quitando la guarda de fuente nil de
// montarSoltarFuente: «panic: runtime error: invalid memory address or nil pointer
// dereference».
func TestPhotosSueltaLaFuenteConSuAmbitoYAvisa(t *testing.T) {
	scope := storage.Scope{Tenant: "acme", Subject: "alice", Product: "photos"}
	epoch := uuid.New()
	no := false
	soltar := func(router http.Handler) *httptest.ResponseRecorder {
		r := photoControlRequest(t, scope, http.MethodPost, soltarfuente.Ruta, `{"epoch":"`+epoch.String()+`","discard_private_writes":true}`)
		r = r.WithContext(authn.Into(r.Context(), authn.Claims{Tenant: scope.Tenant, Subject: scope.Subject, AuthTime: time.Now(), AMR: []string{"pwd"}, MFAEnabled: &no}))
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, r)
		return w
	}
	fixture := &photoReleaseFixture{}
	var avisos []hubnotify.Notification
	router := chi.NewRouter()
	montarSoltarFuente(router, fixture, func(_ context.Context, n hubnotify.Notification) error {
		avisos = append(avisos, n)
		return nil
	})
	if w := soltar(router); w.Code != http.StatusOK || len(fixture.scopes) != 1 || fixture.scopes[0] != scope || fixture.epochs[0] != epoch {
		t.Fatal("suelta", w.Code, w.Body.String(), fixture.scopes)
	}
	if len(avisos) != 1 || avisos[0].Source != "photos" || avisos[0].Subject != scope.Subject || avisos[0].Params["name"] != "Sytue Photos" {
		t.Fatal("aviso", avisos)
	}

	sinFuente := chi.NewRouter()
	montarSoltarFuente(sinFuente, nil, nil)
	if w := soltar(sinFuente); w.Code != http.StatusNotFound {
		t.Fatal("sin fuente retenida", w.Code)
	}
}
