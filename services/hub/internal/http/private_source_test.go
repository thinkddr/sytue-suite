// SPDX-License-Identifier: Apache-2.0
package hubhttp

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

// hubSourceFixture cuenta cada llamada al almacén: la fuente siempre está en legacy.
type hubSourceFixture struct{ calls int }

func (f *hubSourceFixture) PrivateStorageState(context.Context, string) (storage.AppMigrationState, error) {
	f.calls++
	return storage.AppMigrationState{Version: 1, LegacyMigrationState: storage.LegacyMigrationState{Scope: hubSourceScope, Mode: "legacy"}}, nil
}

func (f *hubSourceFixture) PrivateStorageSourcePage(context.Context, string, uuid.UUID, storage.LegacySourceCursor, int) (storage.StreamSourcePage, error) {
	f.calls++
	return storage.StreamSourcePage{}, io.ErrUnexpectedEOF
}

func (f *hubSourceFixture) OpenPrivateStorageSource(context.Context, string, uuid.UUID, string, string) (storage.StreamSourceRow, io.ReadCloser, error) {
	f.calls++
	return storage.StreamSourceRow{}, nil, io.ErrUnexpectedEOF
}

var hubSourceScope = storage.Scope{Tenant: "acme", Subject: "alice", Product: "hub"}

func hubSourceRequest(t *testing.T, method, body string) *http.Request {
	t.Helper()
	ctx := authn.Into(tenancy.Into(context.Background(), tenancy.Tenant{Slug: "acme"}), authn.Claims{Tenant: "acme", Subject: "alice"})
	r := httptest.NewRequest(method, "/private-storage/migration", strings.NewReader(body)).WithContext(ctx)
	header, err := storage.EncodeScopeHeader(hubSourceScope)
	if err != nil {
		t.Fatal(err)
	}
	r.Header.Set(storage.ScopeHeader, header)
	return r
}

// El comienzo de la copia a Matrix contesta 410 sin llegar al almacén (ADR 0091):
// la fuente sigue en legacy y la web puede seguir escribiendo.
//
// VISTO EN ROJO (2026-12-06), montando handlers.State en el POST:
// «Hub aceptó el comienzo de la copia a Matrix 200 {"v":1,…,"product":"hub"},
// "mode":"legacy",…} 1».
func TestHubPrivateSourceRetiresMatrixBegin(t *testing.T) {
	fixture := &hubSourceFixture{}
	router := chi.NewRouter()
	mountHubPrivateSource(router, fixture)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, hubSourceRequest(t, http.MethodPost, `{"epoch":"12345678-1234-1234-1234-123456789abc"}`))
	if w.Code != http.StatusGone || !strings.Contains(w.Body.String(), `"private_storage_matrix_retired"`) || fixture.calls != 0 {
		t.Fatal("Hub aceptó el comienzo de la copia a Matrix", w.Code, w.Body.String(), fixture.calls)
	}
	w = httptest.NewRecorder()
	router.ServeHTTP(w, hubSourceRequest(t, http.MethodGet, ""))
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"mode":"legacy"`) {
		t.Fatal("la lectura del modo dejó de servirse", w.Code, w.Body.String())
	}
}
