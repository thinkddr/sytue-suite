// SPDX-License-Identifier: Apache-2.0
package noteshttp

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/platform/pkg/authn"
	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
	"git.sytue.eu/sytue/one/services/notes/internal/store"
)

var privateNotesHTTPScope = storage.Scope{Tenant: "acme", Subject: "alice", Product: "notes"}

type notesSourceHTTPFixture struct {
	calls   int
	state   storage.AppMigrationState
	body    []byte
	failure error
}

func (f *notesSourceHTTPFixture) PrivateStorageState(_ context.Context, owner string) (storage.AppMigrationState, error) {
	f.calls++
	if owner != "alice" {
		panic("wrong owner")
	}
	return f.state, f.failure
}

func (f *notesSourceHTTPFixture) PrivateStorageSourcePage(_ context.Context, owner string, epoch uuid.UUID, _ storage.LegacySourceCursor, _ int) (storage.StreamSourcePage, error) {
	f.calls++
	if owner != "alice" {
		panic("wrong owner")
	}
	sum := sha256.Sum256(f.body)
	return storage.StreamSourcePage{Scope: privateNotesHTTPScope, Epoch: epoch.String(), Rows: []storage.StreamSourceRow{{Kind: "audit", ID: "42", Size: int64(len(f.body)), SHA256: hex.EncodeToString(sum[:])}}}, f.failure
}

func (f *notesSourceHTTPFixture) PrivateStorageSourceBody(_ context.Context, owner string, _ uuid.UUID, _, _ string) (store.PrivateSourceBody, error) {
	f.calls++
	if owner != "alice" {
		panic("wrong owner")
	}
	sum := sha256.Sum256(f.body)
	return store.PrivateSourceBody{Data: []byte(string(f.body)), Size: int64(len(f.body)), SHA256: hex.EncodeToString(sum[:])}, f.failure
}

func notesSourceRequest(t *testing.T, method, path, body string, scope *storage.Scope) *http.Request {
	t.Helper()
	request := httptest.NewRequest(method, path, strings.NewReader(body))
	ctx := tenancy.Into(request.Context(), tenancy.Tenant{Slug: "acme"})
	ctx = authn.Into(ctx, authn.Claims{Subject: "alice"})
	request = request.WithContext(ctx)
	if scope != nil {
		header, err := storage.EncodeScopeHeader(*scope)
		if err != nil {
			t.Fatal(err)
		}
		request.Header.Set(storage.ScopeHeader, header)
	}
	return request
}

func TestPrivateNotesSourceScopeChecksBeforeServiceIO(t *testing.T) {
	for _, name := range []string{"missing", "other-subject", "other-tenant", "other-product", "duplicate", "anonymous"} {
		t.Run(name, func(t *testing.T) {
			fixture := &notesSourceHTTPFixture{}
			handler := &Handlers{migration: fixture}
			scope := privateNotesHTTPScope
			switch name {
			case "other-subject":
				scope.Subject = "bob"
			case "other-tenant":
				scope.Tenant = "other"
			case "other-product":
				scope.Product = "drive"
			}
			request := notesSourceRequest(t, http.MethodGet, "/migration", "", &scope)
			if name == "missing" {
				request.Header.Del(storage.ScopeHeader)
			}
			if name == "duplicate" {
				request.Header.Add(storage.ScopeHeader, request.Header.Get(storage.ScopeHeader))
			}
			if name == "anonymous" {
				request = request.WithContext(tenancy.Into(context.Background(), tenancy.Tenant{Slug: "acme"}))
			}
			out := httptest.NewRecorder()
			handler.PrivateStorageState(out, request)
			if out.Code == http.StatusOK || fixture.calls != 0 {
				t.Fatal("scope reached source", out.Code, fixture.calls)
			}
		})
	}
}

func TestPrivateNotesSourceVersionedStatePreflightAndExactBody(t *testing.T) {
	fixture := &notesSourceHTTPFixture{state: storage.AppMigrationState{Version: 1, LegacyMigrationState: storage.LegacyMigrationState{Scope: privateNotesHTTPScope, Mode: "legacy"}}, body: []byte(`{"id":42,"future":{"n":900719925474099312345}}`)}
	handler := &Handlers{migration: fixture}
	out := httptest.NewRecorder()
	handler.PrivateStorageState(out, notesSourceRequest(t, http.MethodGet, "/migration", "", &privateNotesHTTPScope))
	var state storage.AppMigrationState
	if out.Code != http.StatusOK || json.Unmarshal(out.Body.Bytes(), &state) != nil || state.Validate(privateNotesHTTPScope) != nil || out.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("invalid source state", out.Code, out.Body.String())
	}
	epoch := uuid.NewString()
	router := chi.NewRouter()
	handler.montarFuentePrivada(router)
	out = httptest.NewRecorder()
	router.ServeHTTP(out, notesSourceRequest(t, http.MethodGet, "/private-storage/migration/"+epoch+"/source/audit/42", "", &privateNotesHTTPScope))
	sum := sha256.Sum256(fixture.body)
	if out.Code != http.StatusOK || out.Body.String() != string(fixture.body) || out.Header().Get("Content-Type") != "application/octet-stream" || out.Header().Get("X-Sytue-Source-SHA256") != hex.EncodeToString(sum[:]) || out.Header().Get("Cache-Control") != "no-store, no-transform" {
		t.Fatal("source body changed", out.Code, out.Body.String())
	}
}

// El comienzo de la copia a Matrix contesta 410 con cualquier cuerpo y sin llegar a
// la fuente (ADR 0091), también cuando la fuente tiene adjuntos que antes la
// paraban con private_notes_attachment_import_required: una fuente en legacy sigue
// en legacy y la web la sigue escribiendo.
//
// VISTO EN ROJO (2026-12-06), montando h.PrivateStorageState en el POST (la fuente
// contesta con el fallo de adjuntos del fixture): «Notes aceptó el comienzo de la
// copia a Matrix 409 {"error":{"code":"private_notes_attachment_import_required",…}} 1».
func TestPrivateNotesSourceRetiresMatrixBegin(t *testing.T) {
	fixture := &notesSourceHTTPFixture{
		state:   storage.AppMigrationState{Version: 1, LegacyMigrationState: storage.LegacyMigrationState{Scope: privateNotesHTTPScope, Mode: "legacy"}},
		failure: store.ErrPrivateStorageAttachment,
	}
	handler := &Handlers{migration: fixture}
	router := chi.NewRouter()
	handler.montarFuentePrivada(router)
	for _, body := range []string{`{"epoch":"` + uuid.NewString() + `"}`, `{}`, `{"epoch":"bad"}`} {
		out := httptest.NewRecorder()
		router.ServeHTTP(out, notesSourceRequest(t, http.MethodPost, "/private-storage/migration", body, &privateNotesHTTPScope))
		if out.Code != http.StatusGone || !strings.Contains(out.Body.String(), `"private_storage_matrix_retired"`) || out.Header().Get("Cache-Control") != "no-store" || fixture.calls != 0 {
			t.Fatal("Notes aceptó el comienzo de la copia a Matrix", out.Code, out.Body.String(), fixture.calls)
		}
	}
	fixture.failure = nil
	out := httptest.NewRecorder()
	router.ServeHTTP(out, notesSourceRequest(t, http.MethodGet, "/private-storage/migration", "", &privateNotesHTTPScope))
	if out.Code != http.StatusOK || !strings.Contains(out.Body.String(), `"mode":"legacy"`) {
		t.Fatal("la lectura del modo dejó de servirse", out.Code, out.Body.String())
	}
}

// Una fuente congelada sigue sirviendo su copia (las filas y el cuerpo de cada una).
// Una app nativa ya instalada sin la fase A del ADR 0091 (la v4.0.26, la última
// publicada el 2026-12-06) con la importación a Matrix a medias solo sale de su fallo,
// dentro de la app, terminándola: esa vista ofrece «Reintentar» y nada más. Este test
// se retira cuando haya publicada una release con la fase A, no antes.
//
// VISTO EN ROJO (2026-12-06), montando httpx.PrivateStorageMatrixRetired en lugar de
// h.PrivateStoragePage y h.PrivateStorageBody: «Notes dejó de servir la copia congelada
// /private-storage/migration/12345678-1234-1234-1234-123456789abc/rows 410
// {"error":{"code":"private_storage_matrix_retired","message":"This app version copies
// your data to an encryption the apps no longer use. Update the app: your data stays
// on the server, unchanged."}} 0», y lo mismo con …/source/note/42.
func TestPrivateNotesSourceKeepsFrozenSnapshotForInstalledApps(t *testing.T) {
	epoch := "12345678-1234-1234-1234-123456789abc"
	started := time.Date(2026, 11, 20, 9, 0, 0, 0, time.UTC)
	fixture := &notesSourceHTTPFixture{
		state: storage.AppMigrationState{Version: 1, LegacyMigrationState: storage.LegacyMigrationState{Scope: privateNotesHTTPScope, Mode: "frozen", Epoch: epoch, Rows: 1, StartedAt: &started}},
		body:  []byte(`{"id":42}`),
	}
	handler := &Handlers{migration: fixture}
	router := chi.NewRouter()
	handler.montarFuentePrivada(router)
	for i, read := range []struct{ path, want string }{
		{"/private-storage/migration/" + epoch + "/rows", `"epoch":"` + epoch + `"`},
		{"/private-storage/migration/" + epoch + "/source/note/42", `{"id":42}`},
	} {
		out := httptest.NewRecorder()
		router.ServeHTTP(out, notesSourceRequest(t, http.MethodGet, read.path, "", &privateNotesHTTPScope))
		if out.Code != http.StatusOK || !strings.Contains(out.Body.String(), read.want) || fixture.calls != i+1 {
			t.Error("Notes dejó de servir la copia congelada", read.path, out.Code, out.Body.String(), fixture.calls)
		}
	}
}
