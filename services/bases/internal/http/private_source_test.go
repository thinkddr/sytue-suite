// SPDX-License-Identifier: Apache-2.0
package baseshttp

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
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
	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
)

// basesSourceFixture cuenta cada llamada al almacén. Sin época, la fuente está en
// legacy; con ella, congelada en esa época por una app antigua, y el almacén sirve su
// copia.
type basesSourceFixture struct {
	calls int
	epoch string
}

func (f *basesSourceFixture) PrivateStorageState(context.Context, string) (storage.AppMigrationState, error) {
	f.calls++
	state := storage.LegacyMigrationState{Scope: basesSourceScope, Mode: "legacy"}
	if f.epoch != "" {
		started := time.Date(2026, 11, 20, 9, 0, 0, 0, time.UTC)
		state.Mode, state.Epoch, state.Rows, state.StartedAt = "frozen", f.epoch, 1, &started
	}
	return storage.AppMigrationState{Version: 1, LegacyMigrationState: state}, nil
}

func (f *basesSourceFixture) PrivateStorageSourcePage(_ context.Context, _ string, epoch uuid.UUID, _ storage.LegacySourceCursor, _ int) (storage.StreamSourcePage, error) {
	f.calls++
	if f.epoch == "" {
		return storage.StreamSourcePage{}, io.ErrUnexpectedEOF
	}
	return storage.StreamSourcePage{Scope: basesSourceScope, Epoch: epoch.String()}, nil
}

func (f *basesSourceFixture) OpenPrivateStorageSource(_ context.Context, _ string, _ uuid.UUID, kind, id string) (storage.StreamSourceRow, io.ReadCloser, error) {
	f.calls++
	if f.epoch == "" {
		return storage.StreamSourceRow{}, nil, io.ErrUnexpectedEOF
	}
	body := []byte(`{"id":42}`)
	sum := sha256.Sum256(body)
	return storage.StreamSourceRow{Kind: kind, ID: id, Size: int64(len(body)), SHA256: hex.EncodeToString(sum[:])}, io.NopCloser(bytes.NewReader(body)), nil
}

var basesSourceScope = storage.Scope{Tenant: "acme", Subject: "alice", Product: "bases"}

// basesSourceRequest pide `/private-storage/migration` seguido de `path` ("" para el
// modo y el comienzo).
func basesSourceRequest(t *testing.T, method, path, body string) *http.Request {
	t.Helper()
	ctx := authn.Into(tenancy.Into(context.Background(), tenancy.Tenant{Slug: "acme"}), authn.Claims{Tenant: "acme", Subject: "alice"})
	r := httptest.NewRequest(method, "/private-storage/migration"+path, strings.NewReader(body)).WithContext(ctx)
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
	router.ServeHTTP(w, basesSourceRequest(t, http.MethodPost, "", `{"epoch":"12345678-1234-1234-1234-123456789abc"}`))
	if w.Code != http.StatusGone || !strings.Contains(w.Body.String(), `"private_storage_matrix_retired"`) || fixture.calls != 0 {
		t.Fatal("Bases aceptó el comienzo de la copia a Matrix", w.Code, w.Body.String(), fixture.calls)
	}
	w = httptest.NewRecorder()
	router.ServeHTTP(w, basesSourceRequest(t, http.MethodGet, "", ""))
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"mode":"legacy"`) {
		t.Fatal("la lectura del modo dejó de servirse", w.Code, w.Body.String())
	}
}

// Una fuente congelada sigue sirviendo su copia (las filas y el cuerpo de cada una).
// Una app nativa ya instalada sin la fase A del ADR 0091 (la v4.0.26, la última
// publicada el 2026-12-06) con la importación a Matrix a medias solo sale de su fallo,
// dentro de la app, terminándola: esa vista ofrece «Reintentar» y nada más. Este test
// se retira cuando haya publicada una release con la fase A, no antes.
//
// VISTO EN ROJO (2026-12-06), montando httpx.PrivateStorageMatrixRetired en lugar de
// handlers.Page y handlers.Body: «Bases dejó de servir la copia congelada
// /12345678-1234-1234-1234-123456789abc/rows 410
// {"error":{"code":"private_storage_matrix_retired","message":"This app version copies
// your data to an encryption the apps no longer use. Update the app: your data stays
// on the server, unchanged."}} 0», y lo mismo con /12345678-1234-1234-1234-123456789abc/source/record/42.
func TestBasesPrivateSourceKeepsFrozenSnapshotForInstalledApps(t *testing.T) {
	epoch := "12345678-1234-1234-1234-123456789abc"
	fixture := &basesSourceFixture{epoch: epoch}
	router := chi.NewRouter()
	mountBasesPrivateSource(router, fixture)
	for i, read := range []struct{ path, want string }{
		{"/" + epoch + "/rows", `"epoch":"` + epoch + `"`},
		{"/" + epoch + "/source/record/42", `{"id":42}`},
	} {
		w := httptest.NewRecorder()
		router.ServeHTTP(w, basesSourceRequest(t, http.MethodGet, read.path, ""))
		if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), read.want) || fixture.calls != i+1 {
			t.Error("Bases dejó de servir la copia congelada", read.path, w.Code, w.Body.String(), fixture.calls)
		}
	}
}
