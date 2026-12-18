// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos
package drivehttp

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
	"git.sytue.eu/sytue/one/services/drive/internal/domain"
	"git.sytue.eu/sytue/one/services/drive/internal/store"
)

type privateSourceFixture struct {
	calls  int
	state  store.PrivateStorageState
	cursor store.PrivateSourceCursor
	err    error
	// fuera es lo que contesta FueraDeLaCaptura; preguntado, lo que se le preguntó.
	fuera      bool
	fueraErr   error
	preguntado []string
}

func (f *privateSourceFixture) FueraDeLaCaptura(_ context.Context, kind string, id uuid.UUID) (bool, error) {
	f.preguntado = append(f.preguntado, kind+" "+id.String())
	return f.fuera, f.fueraErr
}

func (f *privateSourceFixture) PrivateStorageState(context.Context) (store.PrivateStorageState, error) {
	f.calls++
	return f.state, f.err
}

func (f *privateSourceFixture) BeginPrivateStorageMigration(_ context.Context, epoch uuid.UUID) (store.PrivateStorageState, error) {
	f.calls++
	f.state.Epoch = epoch.String()
	return f.state, f.err
}

func (f *privateSourceFixture) PrivateStorageSourcePage(_ context.Context, _ uuid.UUID, after store.PrivateSourceCursor, _ int) (store.PrivateSourcePage, error) {
	f.calls++
	f.cursor = after
	return store.PrivateSourcePage{Scope: f.state.Scope, Epoch: f.state.Epoch, Rows: []store.PrivateSourceRow{{Kind: "file", ID: "source", Payload: []byte(`{"integer":900719925474099512345}`)}}}, f.err
}

func (f *privateSourceFixture) OpenPrivateStorageSource(context.Context, uuid.UUID, string, string) (store.PrivateSourceBlob, io.ReadCloser, error) {
	f.calls++
	return store.PrivateSourceBlob{StorageKey: "must-never-reach-client", SizeBytes: 8}, io.NopCloser(strings.NewReader("original")), f.err
}

func TestPrivateSourceHTTPRejectsScopeBeforeReadingBodyOrOpeningOriginal(t *testing.T) {
	scope := storage.Scope{Tenant: "acme", Subject: "alice", Product: "drive"}
	header, err := storage.EncodeScopeHeader(scope)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	epoch := uuid.New()
	f := &privateSourceFixture{state: store.PrivateStorageState{Scope: scope, Mode: "frozen", Epoch: epoch.String(), StartedAt: &now, Rows: 1, Blobs: 1}}
	h := newHandlers(&fakeSvc{})
	h.migration = f
	router := chi.NewRouter()
	router.Get("/source", h.PrivateStorageState)
	router.Post("/source", h.BeginPrivateStorageMigration)
	router.Get("/source/{epoch}/rows", h.PrivateStorageSourcePage)
	router.Get("/source/{epoch}/blobs/{kind}/{source}", h.PrivateStorageSourceBlob)
	request := func(method, path, body, pin string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.Header.Set(storage.ScopeHeader, pin)
		ctx := store.WithOwner(tenancy.Into(r.Context(), tenancy.Tenant{Slug: "acme"}), "alice")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, r.WithContext(ctx))
		return w
	}
	for _, operation := range []struct{ method, path, body string }{{"GET", "/source", ""}, {"POST", "/source", `{"epoch":"` + epoch.String() + `"}`}, {"GET", "/source/" + epoch.String() + "/rows", ""}, {"GET", "/source/" + epoch.String() + "/blobs/file/source", ""}} {
		for _, bad := range []string{"", "v1.invalid", header + "," + header} {
			if w := request(operation.method, operation.path, operation.body, bad); w.Code < 400 {
				t.Fatal("invalid scope accepted", w.Code)
			}
		}
		if f.calls != 0 {
			t.Fatal("rejected scope touched source")
		}
	}
	for _, other := range []storage.Scope{{Tenant: "acme", Subject: "bob", Product: "drive"}, {Tenant: "other", Subject: "alice", Product: "drive"}, {Tenant: "acme", Subject: "alice", Product: "mail"}} {
		pin, err := storage.EncodeScopeHeader(other)
		if err != nil {
			t.Fatal(err)
		}
		if w := request("GET", "/source", "", pin); w.Code != 409 {
			t.Fatal("foreign scope accepted", w.Code)
		}
	}
	for _, path := range []string{"/source/bad/rows", "/source/" + epoch.String() + "/rows?after=invalid"} {
		if w := request("GET", path, "", header); w.Code != 400 {
			t.Fatal("bad source cursor accepted", w.Code)
		}
	}
	if f.calls != 0 {
		t.Fatal("invalid request reached source")
	}
	w := request("POST", "/source", `{"epoch":"`+epoch.String()+`"}`, header)
	if w.Code != 200 || w.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("begin rejected", w.Code, w.Body.String())
	}
	w = request("GET", "/source/"+epoch.String()+"/rows", "", header)
	if w.Code != 200 || !strings.Contains(w.Body.String(), "payload") || strings.Contains(w.Body.String(), "9007199254740995") {
		t.Fatal("raw domain bytes not framed", w.Code, w.Body.String())
	}
	w = request("GET", "/source/"+epoch.String()+"/blobs/file/source", "", header)
	if w.Code != 200 || w.Body.String() != "original" || w.Header().Get("Content-Length") != "8" || w.Header().Get("Cache-Control") != "no-store" || strings.Contains(w.Body.String(), "must-never") {
		t.Fatal("source stream changed", w.Code, w.Body.String())
	}
}

func TestPrivateMigrationHTTPBlocksLegacyWritesBeforeHandlerAndFailsClosed(t *testing.T) {
	f := &privateSourceFixture{state: store.PrivateStorageState{Mode: "frozen"}}
	h := newHandlers(&fakeSvc{})
	h.migration = f
	reached := 0
	handler := h.guardLegacyStorageWrites(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { reached++; w.WriteHeader(http.StatusNoContent) }))
	for _, path := range []string{"/api/v1/files", "/api/v1/shares", "/api/v1/files/x/content", "/api/v1/folders/x"} {
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest(http.MethodPost, path, strings.NewReader("private body")))
		if w.Code != 409 {
			t.Fatal("legacy write accepted", path, w.Code)
		}
	}
	if reached != 0 {
		t.Fatal("legacy handler read body")
	}
	for _, path := range []string{"/api/v1/cipher/blobs/drive/opaque", "/api/v1/private-storage/migration", "/api/v1/storage/external", "/api/v1/quota"} {
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest(http.MethodPost, path, http.NoBody))
		if w.Code != 204 {
			t.Fatal("migration transport blocked", path, w.Code)
		}
	}
	// Colaborar en lo que te comparten y dejar de compartir lo tuyo no se cortan en la
	// puerta (ADR 0091, D7): decide la valla de la BD, que deja pasar lo compartido y
	// siempre la revocación. Solo esas cinco formas exactas, sin ruta codificada.
	// VISTO EN ROJO (2026-12-07): sin las exenciones, las cinco daban 409.
	for _, colaborar := range []struct{ method, path string }{
		{http.MethodPost, "/api/v1/shared/abc/files"},
		{http.MethodPost, "/api/v1/shared/abc/edit-requests"},
		{http.MethodPost, "/api/v1/shared/abc/edit-requests/bob/grant"},
		{http.MethodDelete, "/api/v1/shared/abc/edit-requests/bob"},
		{http.MethodDelete, "/api/v1/shares/abc"},
	} {
		before := reached
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest(colaborar.method, colaborar.path, http.NoBody))
		if w.Code != 204 || reached != before+1 {
			t.Error("collaboration blocked before the fence", colaborar.method, colaborar.path, w.Code)
		}
	}
	// VISTO EN ROJO (2026-12-07): con la exención por prefijo (/api/v1/shared/ y
	// DELETE /api/v1/shares/) pasaban DELETE /api/v1/shares/x/y, POST
	// /api/v1/shared/x/y/z, DELETE /api/v1/shared/abc/files y DELETE
	// /api/v1/shares/%61bc; con las formas exactas pero sin exigir RawPath vacía,
	// pasaba DELETE /api/v1/shares/%61bc.
	for _, cerrado := range []struct{ method, path string }{
		{http.MethodPost, "/api/v1/shares"},
		{http.MethodPatch, "/api/v1/files/x"},
		{http.MethodDelete, "/api/v1/files/x/purge"},
		{http.MethodDelete, "/api/v1/shares/x/y"},
		{http.MethodPost, "/api/v1/shared/x/y/z"},
		{http.MethodDelete, "/api/v1/shared/abc/files"},
		{http.MethodDelete, "/api/v1/shares/%61bc"},
	} {
		before := reached
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest(cerrado.method, cerrado.path, strings.NewReader("private body")))
		if w.Code != 409 || reached != before {
			t.Error("legacy write accepted", cerrado.method, cerrado.path, w.Code)
		}
	}
	f.state.Mode = "legacy"
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/api/v1/files", http.NoBody))
	if w.Code != 204 {
		t.Fatal("unmigrated owner blocked")
	}
	f.err = domain.ErrPermission
	w = httptest.NewRecorder()
	handler.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/api/v1/files", http.NoBody))
	if w.Code < 400 {
		t.Fatal("source state failure fell back to legacy")
	}
}

// Con la captura sin lo compartido (D7, fase 2), lo que no se capturó solo vive en
// el servidor: la puerta deja a su dueña renombrarlo, tirarlo, restaurarlo y
// purgarlo si el almacén dice que se quedó fuera (store.FueraDeLaCaptura), y la base
// vuelve a decidir. Solo esas formas exactas, con un UUID canónico y sin ruta
// codificada; lo demás sigue en 409 sin preguntar, y una duda también es 409.
// VISTO EN ROJO (2026-12-14): sin la exención, las ocho daban 409; sin exigir la
// ruta sin codificar, pasaba PATCH /api/v1/files/%61…; sin exigir el UUID
// canónico, pasaba el UUID en mayúsculas.
func TestLaPuertaDejaALaDuenaLoQueNoSeCapturo(t *testing.T) {
	f := &privateSourceFixture{state: store.PrivateStorageState{Mode: "frozen"}, fuera: true}
	h := newHandlers(&fakeSvc{})
	h.migration = f
	reached := 0
	handler := h.guardLegacyStorageWrites(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { reached++; w.WriteHeader(http.StatusNoContent) }))
	pedir := func(method, path string) int {
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest(method, path, strings.NewReader("private body")))
		return w.Code
	}
	id := uuid.New()
	duena := []struct{ method, path, pregunta string }{
		{http.MethodPatch, "/api/v1/files/" + id.String(), "file"},
		{http.MethodDelete, "/api/v1/files/" + id.String(), "file"},
		{http.MethodPost, "/api/v1/files/" + id.String() + "/restore", "file"},
		{http.MethodDelete, "/api/v1/files/" + id.String() + "/purge", "file"},
		{http.MethodPatch, "/api/v1/folders/" + id.String(), "folder"},
		{http.MethodDelete, "/api/v1/folders/" + id.String(), "folder"},
		{http.MethodPost, "/api/v1/folders/" + id.String() + "/restore", "folder"},
		{http.MethodDelete, "/api/v1/folders/" + id.String() + "/purge", "folder"},
	}
	for _, c := range duena {
		f.preguntado = nil
		before := reached
		if code := pedir(c.method, c.path); code != 204 || reached != before+1 {
			t.Error("lo no capturado no llega a la base", c.method, c.path, code)
		}
		if want := []string{c.pregunta + " " + id.String()}; strings.Join(f.preguntado, "|") != strings.Join(want, "|") {
			t.Error("pregunta por otro elemento", c.method, c.path, f.preguntado)
		}
	}
	// Lo capturado, o la duda, sigue cerrado.
	for _, caso := range []struct {
		nombre string
		fuera  bool
		err    error
	}{{"capturado", false, nil}, {"error del almacén", true, domain.ErrPermission}} {
		f.fuera, f.fueraErr = caso.fuera, caso.err
		for _, c := range duena {
			before := reached
			if code := pedir(c.method, c.path); code != 409 || reached != before {
				t.Error("pasa sin estar fuera de la captura", caso.nombre, c.method, c.path, code)
			}
		}
	}
	// Ninguna otra forma pregunta ni pasa, aunque el almacén dijera que sí.
	f.fuera, f.fueraErr = true, nil
	codificado := "/api/v1/files/%61" + id.String()[1:]
	for _, c := range []struct{ method, path string }{
		{http.MethodPost, "/api/v1/files/" + id.String()},
		{http.MethodPut, "/api/v1/files/" + id.String()},
		{http.MethodPost, "/api/v1/files/" + id.String() + "/content"},
		{http.MethodPost, "/api/v1/files/" + id.String() + "/copy"},
		{http.MethodPost, "/api/v1/files/" + id.String() + "/versions/" + id.String() + "/restore"},
		{http.MethodPost, "/api/v1/folders/" + id.String() + "/files"},
		{http.MethodPatch, "/api/v1/files/" + id.String() + "/x"},
		{http.MethodPatch, "/api/v1/files/x"},
		{http.MethodPatch, "/api/v1/files/" + strings.ToUpper(id.String())},
		{http.MethodPatch, "/api/v1/files/" + uuid.Nil.String()},
		{http.MethodPatch, "/api/v1/files/{" + id.String() + "}"},
		{http.MethodPatch, codificado},
		{http.MethodPatch, "/api/v1/shares/" + id.String()},
		{http.MethodPatch, "/api/v1/teamdrives/" + id.String()},
	} {
		f.preguntado = nil
		before := reached
		if code := pedir(c.method, c.path); code != 409 || reached != before || len(f.preguntado) != 0 {
			t.Error("otra escritura pasa por la exención de la dueña", c.method, c.path, code, f.preguntado)
		}
	}
	// En legacy no hace falta preguntar.
	f.state.Mode = "legacy"
	f.preguntado = nil
	if code := pedir(http.MethodPatch, "/api/v1/files/"+id.String()); code != 204 || len(f.preguntado) != 0 {
		t.Error("legacy pregunta o se bloquea", code, f.preguntado)
	}
}
