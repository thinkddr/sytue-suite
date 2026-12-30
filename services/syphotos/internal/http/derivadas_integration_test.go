// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

package http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"git.sytue.eu/sytue/one/platform/pkg/authn"
	"git.sytue.eu/sytue/one/platform/pkg/objectstore"
	"git.sytue.eu/sytue/one/platform/pkg/pgtest"
	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
	"git.sytue.eu/sytue/one/services/syphotos/db"
	"git.sytue.eu/sytue/one/services/syphotos/internal/domain"
	"git.sytue.eu/sytue/one/services/syphotos/internal/store"
)

// Una foto tirada que otra lleva puesta se sigue exportando con ella, y el editor pide su
// original: se sirve desde la papelera, a su dueña y nada más que él.
//
// VISTO EN ROJO (2026-12-28) buscando siempre fuera de la papelera, y siempre en ella.
func TestElOriginalDeUnaTiradaSeSirve(t *testing.T) {
	harness := pgtest.New(t, db.Migrations, db.MigrationsDir)
	st := store.New(harness.Pool)
	ctx := tenancy.Into(context.Background(), tenancy.Tenant{Slug: "acme"})
	a, err := st.Ingerir(ctx, domain.Activo{
		Duenyo: "ada", DriveID: "d1", Nombre: "mar.jpg", Tipo: "image/jpeg", Bytes: 2048, Ancho: 40, Alto: 30, Orientacion: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	s3 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Last-Modified", "Mon, 28 Dec 2026 10:00:00 GMT")
		w.Header().Set("ETag", `"e"`)
		_, _ = w.Write([]byte("foto"))
	}))
	defer s3.Close()
	objetos, err := objectstore.New(objectstore.Config{
		Endpoint: strings.TrimPrefix(s3.URL, "http://"), Region: "eu", AccessKey: "a", SecretKey: "b", Bucket: "fotos",
	})
	if err != nil {
		t.Fatal(err)
	}
	h := &Handlers{store: st, objetos: objetos}
	pedir := func(quien, que string) int {
		req := httptest.NewRequest(http.MethodGet, "/?f="+que, http.NoBody)
		rctx := chi.NewRouteContext()
		rctx.URLParams.Add("id", a.ID.String())
		rctx.URLParams.Add("variante", "previa")
		c := authn.Into(ctx, authn.Claims{Subject: quien})
		w := httptest.NewRecorder()
		h.Derivada(w, req.WithContext(context.WithValue(c, chi.RouteCtxKey, rctx)))
		return w.Code
	}
	if n := pedir("ada", ""); n != http.StatusOK {
		t.Fatalf("antes de tirarla: %d", n)
	}
	if err := st.ALaPapelera(ctx, a.ID, "ada"); err != nil {
		t.Fatal(err)
	}
	if n := pedir("ada", huellaVacia); n != http.StatusOK {
		t.Errorf("su original, ya tirada: %d", n)
	}
	if n := pedir("ada", ""); n != http.StatusNotFound {
		t.Errorf("la foto como tal, ya tirada: %d", n)
	}
	if n := pedir("bob", huellaVacia); n != http.StatusNotFound {
		t.Errorf("a quien no es su dueña: %d", n)
	}
}
