// SPDX-License-Identifier: Apache-2.0
package baseshttp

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

// basesSourceFixture cuenta cada llamada al almacén: la fuente siempre está en legacy.
type basesSourceFixture struct{ calls int }

func (f *basesSourceFixture) PrivateStorageState(context.Context, string) (storage.AppMigrationState, error) {
	f.calls++
	return storage.AppMigrationState{Version: 1, LegacyMigrationState: storage.LegacyMigrationState{Scope: basesSourceScope, Mode: "legacy"}}, nil
}

func (f *basesSourceFixture) PrivateStorageSourcePage(context.Context, string, uuid.UUID, storage.LegacySourceCursor, int) (storage.StreamSourcePage, error) {
	f.calls++
	return storage.StreamSourcePage{}, io.ErrUnexpectedEOF
}

func (f *basesSourceFixture) OpenPrivateStorageSource(context.Context, string, uuid.UUID, string, string) (storage.StreamSourceRow, io.ReadCloser, error) {
	f.calls++
	return storage.StreamSourceRow{}, nil, io.ErrUnexpectedEOF
}

var basesSourceScope = storage.Scope{Tenant: "acme", Subject: "alice", Product: "bases"}

func basesSourceRequest(t *testing.T, method, body string) *http.Request {
	t.Helper()
	ctx := authn.Into(tenancy.Into(context.Background(), tenancy.Tenant{Slug: "acme"}), authn.Claims{Tenant: "acme", Subject: "alice"})
	r := httptest.NewRequest(method, "/private-storage/migration", strings.NewReader(body)).WithContext(ctx)
	header, err := storage.EncodeScopeHeader(basesSourceScope)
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
// «Bases aceptó el comienzo de la copia a Matrix 200 {"v":1,…,"product":"bases"},
// "mode":"legacy",…} 1».
func TestBasesPrivateSourceRetiresMatrixBegin(t *testing.T) {
	fixture := &basesSourceFixture{}
	router := chi.NewRouter()
	mountBasesPrivateSource(router, fixture)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, basesSourceRequest(t, http.MethodPost, `{"epoch":"12345678-1234-1234-1234-123456789abc"}`))
	if w.Code != http.StatusGone || !strings.Contains(w.Body.String(), `"private_storage_matrix_retired"`) || fixture.calls != 0 {
		t.Fatal("Bases aceptó el comienzo de la copia a Matrix", w.Code, w.Body.String(), fixture.calls)
	}
	w = httptest.NewRecorder()
	router.ServeHTTP(w, basesSourceRequest(t, http.MethodGet, ""))
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"mode":"legacy"`) {
		t.Fatal("la lectura del modo dejó de servirse", w.Code, w.Body.String())
	}
}
