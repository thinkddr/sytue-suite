// SPDX-License-Identifier: Apache-2.0
package http

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/platform/pkg/authn"
	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
)

// officeSourceFixture es el almacén de las ofimáticas con la fuente retenida
// siempre en legacy, que cuenta cada llamada.
type officeSourceFixture struct {
	*fakeStore
	calls int
}

func (f *officeSourceFixture) State(_ context.Context, scope storage.Scope) (storage.AppMigrationState, error) {
	f.calls++
	return storage.AppMigrationState{Version: 1, LegacyMigrationState: storage.LegacyMigrationState{Scope: scope, Mode: "legacy"}}, nil
}

func (f *officeSourceFixture) Page(context.Context, storage.Scope, uuid.UUID, storage.LegacySourceCursor, int) (storage.StreamSourcePage, error) {
	f.calls++
	return storage.StreamSourcePage{}, io.ErrUnexpectedEOF
}

func (f *officeSourceFixture) Open(context.Context, storage.Scope, uuid.UUID, string, string) (storage.StreamSourceRow, io.ReadCloser, error) {
	f.calls++
	return storage.StreamSourceRow{}, nil, io.ErrUnexpectedEOF
}

// El comienzo de la copia a Matrix contesta 410 en las tres ofimáticas y por las
// dos rutas que lo aceptaban, sin llegar al almacén (ADR 0091): la fuente sigue en
// legacy y la web puede seguir escribiendo.
//
// VISTO EN ROJO (2026-12-06), con cada inversión por separado:
//   - montando state en POST /migration: «las ofimáticas aceptaron el comienzo de
//     la copia a Matrix docs /api/v1/private-storage/migration 200 {…"mode":"legacy"…} 1»;
//   - montándolo solo en POST /migration/freeze: «… docs
//     /api/v1/private-storage/migration/freeze 200 {…"mode":"legacy"…} 1».
func TestOfficePrivateSourceRetiresMatrixBegin(t *testing.T) {
	fixture := &officeSourceFixture{fakeStore: &fakeStore{}}
	h := newHandler(fixture.fakeStore)
	h.store = fixture
	router := chi.NewRouter()
	h.mountPrivateSource(router)
	for _, product := range []string{"docs", "sheets", "slides"} {
		scope := storage.Scope{Tenant: "acme", Subject: "alice", Product: product}
		header, err := storage.EncodeScopeHeader(scope)
		if err != nil {
			t.Fatal(err)
		}
		request := func(method, path, body string) *http.Request {
			ctx := authn.Into(tenancy.Into(context.Background(), tenancy.Tenant{Slug: "acme"}), authn.Claims{Tenant: "acme", Subject: "alice"})
			r := httptest.NewRequest(method, path, strings.NewReader(body)).WithContext(ctx)
			r.Header.Set(storage.ScopeHeader, header)
			return r
		}
		for _, path := range []string{"/api/v1/private-storage/migration", "/api/v1/private-storage/migration/freeze"} {
			w := httptest.NewRecorder()
			router.ServeHTTP(w, request(http.MethodPost, path, `{"epoch":"12345678-1234-1234-1234-123456789abc"}`))
			if w.Code != http.StatusGone || !strings.Contains(w.Body.String(), `"private_storage_matrix_retired"`) || fixture.calls != 0 {
				t.Fatal("las ofimáticas aceptaron el comienzo de la copia a Matrix", product, path, w.Code, w.Body.String(), fixture.calls)
			}
		}
		w := httptest.NewRecorder()
		router.ServeHTTP(w, request(http.MethodGet, "/api/v1/private-storage/migration", ""))
		if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"product":"`+product+`"`) || !strings.Contains(w.Body.String(), `"mode":"legacy"`) {
			t.Fatal("la lectura del modo dejó de servirse", product, w.Code, w.Body.String())
		}
		fixture.calls = 0
	}
}
