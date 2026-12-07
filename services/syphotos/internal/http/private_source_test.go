// SPDX-License-Identifier: Apache-2.0
package http

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/platform/pkg/authn"
	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
)

type photoControlFixture struct {
	photoPrivateSource
	scope storage.Scope
	calls int
	err   error
	wrong bool
}

func (f *photoControlFixture) PlanRouting(_ context.Context, scope storage.Scope) (model.SourcePlanRouting, error) {
	f.calls++
	if scope != f.scope {
		return model.SourcePlanRouting{}, errors.New("wrong identity")
	}
	if f.wrong {
		scope.Subject = "other"
	}
	return model.SourcePlanRouting{Scope: scope}, f.err
}

func photoControlRequest(t *testing.T, scope storage.Scope, method, path, body string) *http.Request {
	t.Helper()
	ctx := tenancy.Into(t.Context(), tenancy.Tenant{Slug: scope.Tenant})
	ctx = authn.Into(ctx, authn.Claims{Tenant: scope.Tenant, Subject: scope.Subject})
	r := httptest.NewRequest(method, path, strings.NewReader(body)).WithContext(ctx)
	header, err := storage.EncodeScopeHeader(scope)
	if err != nil {
		t.Fatal(err)
	}
	r.Header.Set(storage.ScopeHeader, header)
	return r
}

func TestPhotosControlPlaneUsesSharedVerifiedScopeAndSanitizesFailures(t *testing.T) {
	scope := storage.Scope{Tenant: "acme", Subject: "alice", Product: "photos"}
	for _, route := range []struct{ method, path, body string }{
		{http.MethodGet, "/private-storage/plan?subject=bob&tenant=other", ""},
	} {
		for _, change := range []string{"valid", "delegated", "foreign", "cancelled", "unavailable", "provider error", "wrong response"} {
			t.Run(route.method+route.path+change, func(t *testing.T) {
				fixture := &photoControlFixture{scope: scope}
				var port photoPrivateSource = fixture
				r := photoControlRequest(t, scope, route.method, route.path, route.body)
				want := http.StatusOK
				switch change {
				case "delegated":
					r = r.WithContext(authn.Into(r.Context(), authn.Claims{Tenant: scope.Tenant, Subject: scope.Subject, Delegado: true}))
					want = http.StatusForbidden
				case "foreign":
					foreign := scope
					foreign.Subject = "bob"
					header, _ := storage.EncodeScopeHeader(foreign)
					r.Header.Set(storage.ScopeHeader, header)
					want = http.StatusConflict
				case "cancelled":
					ctx, cancel := context.WithCancel(r.Context())
					cancel()
					r = r.WithContext(ctx)
					want = http.StatusServiceUnavailable
				case "unavailable":
					port = nil
					want = http.StatusServiceUnavailable
				case "provider error":
					fixture.err = errors.New("PRIVATE_PROVIDER_BODY_AND_KEY")
					want = http.StatusInternalServerError
				case "wrong response":
					fixture.wrong = true
					want = http.StatusInternalServerError
				}
				router := chi.NewRouter()
				mountPhotosPrivateSource(router, port)
				w := httptest.NewRecorder()
				router.ServeHTTP(w, r)
				if w.Code != want || w.Header().Get("Cache-Control") != "no-store" || strings.Contains(w.Body.String(), "PRIVATE_PROVIDER") {
					t.Fatal("unsafe control response", w.Code, w.Body.String())
				}
				if (change == "delegated" || change == "foreign" || change == "cancelled" || change == "unavailable") && fixture.calls != 0 {
					t.Fatal("unauthorized request reached source")
				}
			})
		}
	}
}

// photoRetiredFixture es la fuente retenida entera en legacy y cuenta cada llamada:
// el comienzo, el preflight y aceptar el plan no deben llegar a ella.
type photoRetiredFixture struct {
	photoPrivateSource
	scope storage.Scope
	calls int
}

func (f *photoRetiredFixture) State(_ context.Context, scope storage.Scope) (storage.AppMigrationState, error) {
	f.calls++
	return storage.AppMigrationState{Version: 1, LegacyMigrationState: storage.LegacyMigrationState{Scope: scope, Mode: "legacy"}}, nil
}

func (f *photoRetiredFixture) PlanRouting(_ context.Context, scope storage.Scope) (model.SourcePlanRouting, error) {
	f.calls++
	return model.SourcePlanRouting{Scope: scope}, nil
}

// El comienzo de la copia a Matrix y lo que lo preparaba (preflight y plan)
// contestan 410 sin llegar a la fuente (ADR 0091). La lectura del modo y la del
// plan aceptado se quedan: una app antigua con la fuente ya congelada las necesita
// para terminar su copia.
//
// VISTO EN ROJO (2026-12-06), con cada inversión por separado:
//   - montando guard.State en los cuatro POST: «Photos aceptó un paso de la copia a
//     Matrix /private-storage/migration 200 {…"mode":"legacy"…} 1»;
//   - montando h.routing en POST /private-storage/plan: «Photos aceptó un paso de
//     la copia a Matrix /private-storage/plan 200 {"scope":{…"product":"photos"}} 1».
func TestPhotosPrivateSourceRetiresMatrixCopy(t *testing.T) {
	scope := storage.Scope{Tenant: "acme", Subject: "alice", Product: "photos"}
	fixture := &photoRetiredFixture{scope: scope}
	router := chi.NewRouter()
	mountPhotosPrivateSource(router, fixture)
	epoch := "12345678-1234-1234-1234-123456789abc"
	for _, route := range []struct{ path, body string }{
		{"/private-storage/migration", `{"epoch":"` + epoch + `"}`},
		{"/private-storage/preflight", `{"epoch":"` + epoch + `"}`},
		{"/private-storage/preflight/paged", `{"epoch":"` + epoch + `"}`},
		{"/private-storage/plan", `{"epoch":"` + epoch + `","cas":"` + epoch + `","link":{"room_id":"!photos:test","event_id":"$plan"}}`},
	} {
		w := httptest.NewRecorder()
		router.ServeHTTP(w, photoControlRequest(t, scope, http.MethodPost, route.path, route.body))
		if w.Code != http.StatusGone || !strings.Contains(w.Body.String(), `"private_storage_matrix_retired"`) || fixture.calls != 0 {
			t.Fatal("Photos aceptó un paso de la copia a Matrix", route.path, w.Code, w.Body.String(), fixture.calls)
		}
	}
	for _, path := range []string{"/private-storage/migration", "/private-storage/plan"} {
		w := httptest.NewRecorder()
		router.ServeHTTP(w, photoControlRequest(t, scope, http.MethodGet, path, ""))
		if w.Code != http.StatusOK {
			t.Fatal("una lectura de la fuente retenida dejó de servirse", path, w.Code, w.Body.String())
		}
	}
}
