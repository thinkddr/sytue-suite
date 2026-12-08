// SPDX-License-Identifier: Apache-2.0
package calendarhttp

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/platform/pkg/authn"
	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
	"git.sytue.eu/sytue/one/services/calendar/internal/store"
)

type calendarSourceFixture struct {
	calls int
	owner string
	scope storage.Scope
}

func (s *calendarSourceFixture) PrivateStorageState(_ context.Context, owner string) (storage.AppMigrationState, error) {
	s.calls++
	s.owner = owner
	return storage.AppMigrationState{Version: 1, LegacyMigrationState: storage.LegacyMigrationState{Scope: s.scope, Mode: "legacy"}}, nil
}

func (s *calendarSourceFixture) PrivateStorageSourcePage(context.Context, string, uuid.UUID, storage.LegacySourceCursor, int) (storage.StreamSourcePage, error) {
	s.calls++
	return storage.StreamSourcePage{}, store.ErrPrivateStorageEpoch
}

func (s *calendarSourceFixture) OpenPrivateStorageSource(context.Context, string, uuid.UUID, string, string) (storage.StreamSourceRow, io.ReadCloser, error) {
	s.calls++
	return storage.StreamSourceRow{}, nil, store.ErrPrivateStorageEpoch
}

func calendarSourceRequest(t *testing.T, scope storage.Scope, method, path, body string) *http.Request {
	t.Helper()
	ctx := authn.Into(tenancy.Into(context.Background(), tenancy.Tenant{Slug: scope.Tenant}), authn.Claims{Tenant: scope.Tenant, Subject: scope.Subject, Email: "alice@example.invalid"})
	r := httptest.NewRequest(method, path, strings.NewReader(body)).WithContext(ctx)
	value, err := storage.EncodeScopeHeader(scope)
	if err != nil {
		t.Fatal(err)
	}
	r.Header.Set(storage.ScopeHeader, value)
	return r
}

// El comienzo de la copia a Matrix contesta 410 sin llegar al almacén (ADR 0091):
// la fuente sigue en legacy y la web puede seguir escribiendo.
//
// VISTO EN ROJO (2026-12-06), montando de nuevo un Begin que llega al almacén
// (handlers.State en el POST): «Calendar aceptó el comienzo de la copia a Matrix 200
// {"v":1,…,"mode":"legacy",…} 2».
func TestCalendarPrivateSourceMountKeepsBeginClosedAndUsesVerifiedOwner(t *testing.T) {
	scope := storage.Scope{Tenant: "acme", Subject: "alice", Product: "calendar"}
	fixture := &calendarSourceFixture{scope: scope}
	router := chi.NewRouter()
	mountCalendarPrivateSource(router, fixture)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, calendarSourceRequest(t, scope, http.MethodGet, "/private-storage/migration?subject=bob&tenant=foreign", ""))
	if w.Code != http.StatusOK || fixture.owner != "alice" {
		t.Fatal("source route used URL identity", w.Code, fixture.owner)
	}
	before := fixture.calls
	w = httptest.NewRecorder()
	router.ServeHTTP(w, calendarSourceRequest(t, scope, http.MethodPost, "/private-storage/migration", `{"epoch":"12345678-1234-1234-1234-123456789abc"}`))
	if w.Code != http.StatusGone || !strings.Contains(w.Body.String(), `"private_storage_matrix_retired"`) || fixture.calls != before {
		t.Fatal("Calendar aceptó el comienzo de la copia a Matrix", w.Code, w.Body.String(), fixture.calls)
	}
	r := calendarSourceRequest(t, scope, http.MethodGet, "/private-storage/migration", "")
	r = r.WithContext(authn.Into(r.Context(), authn.Claims{Tenant: "acme", Subject: "alice", Delegado: true}))
	w = httptest.NewRecorder()
	router.ServeHTTP(w, r)
	if w.Code != http.StatusForbidden || fixture.calls != before {
		t.Fatal("delegated source read reached Calendar store", w.Code, fixture.calls)
	}
	foreign := scope
	foreign.Subject = "bob"
	value, _ := storage.EncodeScopeHeader(foreign)
	r = calendarSourceRequest(t, scope, http.MethodGet, "/private-storage/migration", "")
	r.Header.Set(storage.ScopeHeader, value)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, r)
	if w.Code != http.StatusConflict || fixture.calls != before {
		t.Fatal("forged source header reached Calendar store", w.Code, fixture.calls)
	}
}

func TestCalendarPrivateSourceMissingStoreNeverMeansEmptyReadyAccount(t *testing.T) {
	router := chi.NewRouter()
	mountCalendarPrivateSource(router, nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, calendarSourceRequest(t, storage.Scope{Tenant: "acme", Subject: "alice", Product: "calendar"}, http.MethodGet, "/private-storage/migration", ""))
	if w.Code != http.StatusServiceUnavailable {
		t.Fatal("missing source became a ready empty calendar", w.Code)
	}
}

func TestCalendarPrivateSourcePortRejectsForeignProductOrTenantBeforeStore(t *testing.T) {
	scope := storage.Scope{Tenant: "acme", Subject: "alice", Product: "calendar"}
	fixture := &calendarSourceFixture{scope: scope}
	port := calendarPrivateSource{store: fixture}
	ctx := tenancy.Into(context.Background(), tenancy.Tenant{Slug: "acme"})
	for _, foreign := range []storage.Scope{{Tenant: "foreign", Subject: "alice", Product: "calendar"}, {Tenant: "acme", Subject: "alice", Product: "contacts"}} {
		if _, err := port.State(ctx, foreign); !errors.Is(err, pg.ErrPrivateStorageScope) || fixture.calls != 0 {
			t.Fatal("foreign port scope reached Calendar store", err, fixture.calls)
		}
	}
}

// calendarSnapshotReadFixture es una fuente de Calendar ya congelada en `epoch` por una
// app antigua, con un almacén que sirve su copia. Cuenta cada llamada.
type calendarSnapshotReadFixture struct {
	calls int
	epoch string
}

var calendarSnapshotReadScope = storage.Scope{Tenant: "acme", Subject: "alice", Product: "calendar"}

func (f *calendarSnapshotReadFixture) PrivateStorageState(context.Context, string) (storage.AppMigrationState, error) {
	f.calls++
	started := time.Date(2026, 11, 20, 9, 0, 0, 0, time.UTC)
	return storage.AppMigrationState{Version: 1, LegacyMigrationState: storage.LegacyMigrationState{Scope: calendarSnapshotReadScope, Mode: "frozen", Epoch: f.epoch, Rows: 1, StartedAt: &started}}, nil
}

func (f *calendarSnapshotReadFixture) PrivateStorageSourcePage(_ context.Context, _ string, epoch uuid.UUID, _ storage.LegacySourceCursor, _ int) (storage.StreamSourcePage, error) {
	f.calls++
	return storage.StreamSourcePage{Scope: calendarSnapshotReadScope, Epoch: epoch.String()}, nil
}

func (f *calendarSnapshotReadFixture) OpenPrivateStorageSource(_ context.Context, _ string, _ uuid.UUID, kind, id string) (storage.StreamSourceRow, io.ReadCloser, error) {
	f.calls++
	body := []byte(`{"uid":"retenido"}`)
	sum := sha256.Sum256(body)
	return storage.StreamSourceRow{Kind: kind, ID: id, Size: int64(len(body)), SHA256: hex.EncodeToString(sum[:])}, io.NopCloser(bytes.NewReader(body)), nil
}

// Una fuente congelada sigue sirviendo su copia (las filas y el cuerpo de cada una).
// Una app nativa ya instalada sin la fase A del ADR 0091 (la v4.0.26, la última
// publicada el 2026-12-06) con la importación a Matrix a medias solo sale de su fallo,
// dentro de la app, terminándola: esa vista ofrece «Reintentar» y nada más. En la
// historia visible el comienzo de Calendar no congelaba; la anterior no se ha visto,
// así que Calendar no es la excepción. Este test se retira cuando haya publicada una
// release con la fase A, no antes.
//
// VISTO EN ROJO (2026-12-06), montando httpx.PrivateStorageMatrixRetired en lugar de
// handlers.Page y handlers.Body: «Calendar dejó de servir la copia congelada
// /12345678-1234-1234-1234-123456789abc/rows 410
// {"error":{"code":"private_storage_matrix_retired","message":"This app version copies
// your data to an encryption the apps no longer use. Update the app: your data stays
// on the server, unchanged."}} 0», y lo mismo con /12345678-1234-1234-1234-123456789abc/source/object/42.
func TestCalendarPrivateSourceKeepsFrozenSnapshotForInstalledApps(t *testing.T) {
	epoch := "12345678-1234-1234-1234-123456789abc"
	fixture := &calendarSnapshotReadFixture{epoch: epoch}
	router := chi.NewRouter()
	mountCalendarPrivateSource(router, fixture)
	for i, read := range []struct{ path, want string }{
		{"/" + epoch + "/rows", `"epoch":"` + epoch + `"`},
		{"/" + epoch + "/source/object/42", `{"uid":"retenido"}`},
	} {
		w := httptest.NewRecorder()
		router.ServeHTTP(w, calendarSourceRequest(t, calendarSnapshotReadScope, http.MethodGet, "/private-storage/migration"+read.path, ""))
		if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), read.want) || fixture.calls != i+1 {
			t.Error("Calendar dejó de servir la copia congelada", read.path, w.Code, w.Body.String(), fixture.calls)
		}
	}
}
