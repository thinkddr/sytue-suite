// SPDX-License-Identifier: Apache-2.0
package http

import (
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

	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/platform/pkg/authn"
	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
)

// photoControlFixture es la fuente retenida para las lecturas de control (el modo
// y el plan aceptado): comprueba el ámbito que le llega y puede fallar o contestar
// con el de otra persona.
type photoControlFixture struct {
	photoPrivateSource
	scope storage.Scope
	calls int
	err   error
	wrong bool
}

func (f *photoControlFixture) State(_ context.Context, scope storage.Scope) (storage.AppMigrationState, error) {
	f.calls++
	if scope != f.scope {
		return storage.AppMigrationState{}, errors.New("wrong identity")
	}
	if f.wrong {
		scope.Subject = "other"
	}
	return storage.AppMigrationState{Version: 1, LegacyMigrationState: storage.LegacyMigrationState{Scope: scope, Mode: "legacy"}}, f.err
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

// El modo y el plan aceptado toman el ámbito de la sesión y no de la URL, no
// atienden a una sesión delegada y no dejan salir el texto de un fallo de la
// fuente.
//
// VISTO EN ROJO (2026-12-06), con GET /private-storage/plan contestando
// PrivateStorageMatrixRetired: «--- FAIL:
// …/GET/private-storage/plan?subject=bob&tenant=othervalid … unsafe control
// response 410 {"error":{"code":"private_storage_matrix_retired",…}}», y lo mismo
// en los otros seis casos del plan.
func TestPhotosControlPlaneUsesSharedVerifiedScopeAndSanitizesFailures(t *testing.T) {
	scope := storage.Scope{Tenant: "acme", Subject: "alice", Product: "photos"}
	for _, path := range []string{"/private-storage/migration?subject=bob&tenant=other", "/private-storage/plan?subject=bob&tenant=other"} {
		for _, change := range []string{"valid", "delegated", "foreign", "cancelled", "unavailable", "provider error", "wrong response"} {
			t.Run(http.MethodGet+path+change, func(t *testing.T) {
				fixture := &photoControlFixture{scope: scope}
				var port photoPrivateSource = fixture
				r := photoControlRequest(t, scope, http.MethodGet, path, "")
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

// photoFrozenFixture es una fuente de Photos congelada por una app nativa antigua,
// con su plan aceptado, una fila en la instantánea y su cuerpo. Cuenta cada
// llamada.
type photoFrozenFixture struct {
	epoch uuid.UUID
	body  string
	calls int
}

func (f *photoFrozenFixture) row() storage.StreamSourceRow {
	sum := sha256.Sum256([]byte(f.body))
	return storage.StreamSourceRow{Kind: "asset", ID: "87654321-4321-4321-4321-cba987654321", Size: int64(len(f.body)), SHA256: hex.EncodeToString(sum[:])}
}

func (f *photoFrozenFixture) State(_ context.Context, scope storage.Scope) (storage.AppMigrationState, error) {
	f.calls++
	started := time.Date(2026, 11, 2, 9, 0, 0, 0, time.UTC)
	return storage.AppMigrationState{Version: 1, LegacyMigrationState: storage.LegacyMigrationState{Scope: scope, Mode: "frozen", Epoch: f.epoch.String(), StartedAt: &started, Rows: 1}}, nil
}

func (f *photoFrozenFixture) PlanRouting(_ context.Context, scope storage.Scope) (model.SourcePlanRouting, error) {
	f.calls++
	return model.SourcePlanRouting{Scope: scope, Plan: &model.SourcePlanReference{Epoch: f.epoch.String(), Link: storage.Reference{RoomID: "!photos:test", EventID: "$plan"}}}, nil
}

func (f *photoFrozenFixture) Page(_ context.Context, scope storage.Scope, epoch uuid.UUID, _ storage.LegacySourceCursor, _ int) (storage.StreamSourcePage, error) {
	f.calls++
	return storage.StreamSourcePage{Scope: scope, Epoch: epoch.String(), Rows: []storage.StreamSourceRow{f.row()}}, nil
}

func (f *photoFrozenFixture) Open(context.Context, storage.Scope, uuid.UUID, string, string) (storage.StreamSourceRow, io.ReadCloser, error) {
	f.calls++
	return f.row(), io.NopCloser(strings.NewReader(f.body)), nil
}

// La copia a Matrix contesta 410 sin llegar a la fuente (ADR 0091): el comienzo y
// lo que lo preparaba (el preflight, sus lecturas y aceptar el plan).
//
// Las lecturas del inventario del preflight solo sirven con un ticket del POST del
// preflight y solo llevan a aceptar el plan, y los dos contestan 410: no hay app,
// antigua o nueva, a la que le quede un paso después de ellas.
//
// VISTO EN ROJO (2026-12-06), con las dos GET del preflight montadas como estaban
// (el segundo guardián con el ticket): «Photos sirvió un paso de la copia a Matrix
// GET /private-storage/preflight/12345678-…/87654321-…/rows 500
// {"error":{"code":"internal","message":"Internal Server Error"}} 1», y lo mismo en
// …/source/asset/87654321-….
func TestPhotosPrivateSourceRetiresMatrixCopy(t *testing.T) {
	scope := storage.Scope{Tenant: "acme", Subject: "alice", Product: "photos"}
	epoch := "12345678-1234-1234-1234-123456789abc"
	ticket := "87654321-4321-4321-4321-cba987654321"
	fixture := &photoFrozenFixture{epoch: uuid.MustParse(epoch), body: `{"id":"x"}`}
	router := chi.NewRouter()
	mountPhotosPrivateSource(router, fixture)
	for _, route := range []struct{ method, path, body string }{
		{http.MethodPost, "/private-storage/migration", `{"epoch":"` + epoch + `"}`},
		{http.MethodPost, "/private-storage/preflight", `{"epoch":"` + epoch + `"}`},
		{http.MethodPost, "/private-storage/preflight/paged", `{"epoch":"` + epoch + `"}`},
		{http.MethodPost, "/private-storage/plan", `{"epoch":"` + epoch + `","cas":"` + epoch + `","link":{"room_id":"!photos:test","event_id":"$plan"}}`},
		{http.MethodGet, "/private-storage/preflight/" + epoch + "/" + ticket + "/rows", ""},
		{http.MethodGet, "/private-storage/preflight/" + epoch + "/" + ticket + "/source/asset/" + ticket, ""},
	} {
		before := fixture.calls
		w := httptest.NewRecorder()
		router.ServeHTTP(w, photoControlRequest(t, scope, route.method, route.path, route.body))
		if w.Code != http.StatusGone || !strings.Contains(w.Body.String(), `"private_storage_matrix_retired"`) || fixture.calls != before {
			t.Error("Photos sirvió un paso de la copia a Matrix", route.method, route.path, w.Code, w.Body.String(), fixture.calls-before)
		}
	}
}

// Una app nativa antigua de Photos (de la v3.28 a la v4.0.26) que ya congeló su
// fuente abre su copia en Matrix con el modo y el plan aceptado:
// PlannedSource.State pide el plan en cuanto el modo no es legacy, al abrir y en
// cada refresco. Y si la copia se quedó a medias, la termina con las filas y la
// fuente de la instantánea. Esa app no tiene «Soltar», así que con estas lecturas
// en 410 su Photos dejaría de abrir en el momento del despliegue y solo podría
// salir por la web o actualizando. Ninguna escribe: la fuente sigue congelada y
// se suelta igual que antes.
//
// VISTO EN ROJO (2026-12-06), con las tres lecturas contestando
// PrivateStorageMatrixRetired: «Photos dejó sin su copia a una app antigua GET
// /private-storage/plan 410 {"error":{"code":"private_storage_matrix_retired",…}}
// 0», y lo mismo en /private-storage/migration/12345678-…/rows y en
// …/source/asset/87654321-….
func TestPhotosAppAntiguaAbreYTerminaSuCopiaCongelada(t *testing.T) {
	scope := storage.Scope{Tenant: "acme", Subject: "alice", Product: "photos"}
	epoch := "12345678-1234-1234-1234-123456789abc"
	fixture := &photoFrozenFixture{epoch: uuid.MustParse(epoch), body: `{"id":"x"}`}
	router := chi.NewRouter()
	mountPhotosPrivateSource(router, fixture)
	for _, route := range []struct{ path, want string }{
		{"/private-storage/migration", `"mode":"frozen"`},
		{"/private-storage/plan", `"plan":{"epoch":"` + epoch + `","link":{"room_id":"!photos:test","event_id":"$plan"}}`},
		{"/private-storage/migration/" + epoch + "/rows", `"id":"87654321-4321-4321-4321-cba987654321"`},
		{"/private-storage/migration/" + epoch + "/source/asset/87654321-4321-4321-4321-cba987654321", `{"id":"x"}`},
	} {
		before := fixture.calls
		w := httptest.NewRecorder()
		router.ServeHTTP(w, photoControlRequest(t, scope, http.MethodGet, route.path, ""))
		if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), route.want) || fixture.calls != before+1 {
			t.Error("Photos dejó sin su copia a una app antigua GET", route.path, w.Code, w.Body.String(), fixture.calls-before)
		}
	}
}
