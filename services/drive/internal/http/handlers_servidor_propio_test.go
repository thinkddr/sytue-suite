// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package drivehttp

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/services/drive/internal/domain"
	"git.sytue.eu/sytue/one/services/drive/internal/store"
)

type servidorPropioFixture struct {
	*privateSourceFixture
	items []store.ServerItem
}

func (f *servidorPropioFixture) ServerItems(context.Context) ([]store.ServerItem, error) {
	f.calls++
	return f.items, f.err
}

// «Lo que sigue en el servidor» no se inventa una lista vacía cuando no sabe: sin
// fuente privada es 503, un error del store no es un 200, y lo que llega no se
// cachea (la lista cambia en cuanto alguien deja de compartir).
// VISTO EN ROJO (2026-12-07): con el handler devolviendo {"items":[]} sin fuente,
// daba 200 donde se espera 503.
func TestServerItemsNoInventaUnaListaVacia(t *testing.T) {
	h := newHandlers(&fakeSvc{})
	get := func() *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		h.ServerItems(w, httptest.NewRequest(http.MethodGet, "/api/v1/private-storage/server-items", http.NoBody))
		return w
	}
	if w := get(); w.Code != http.StatusServiceUnavailable {
		t.Fatal("sin fuente privada no es una lista vacía", w.Code, w.Body.String())
	}
	id := uuid.New()
	share := uuid.New()
	f := &servidorPropioFixture{privateSourceFixture: &privateSourceFixture{}, items: []store.ServerItem{{
		ID: id, Kind: "folder", Name: "Proyecto", Path: "/Proyecto", Shared: true,
		Shares:   []store.ServerShare{{ID: share, Kind: domain.ShareUser, Permission: domain.PermWrite, Subject: "bob"}},
		EnBoveda: true, Cambiado: true,
	}}}
	h.migration = f
	w := get()
	if w.Code != http.StatusOK || w.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("lista no servida", w.Code, w.Header().Get("Cache-Control"))
	}
	var body struct {
		Items []struct {
			ID       uuid.UUID `json:"id"`
			Path     string    `json:"path"`
			Shared   bool      `json:"shared"`
			EnBoveda bool      `json:"en_boveda"`
			Cambiado bool      `json:"cambiado"`
			Shares   []struct {
				ID         uuid.UUID `json:"id"`
				Permission string    `json:"permission"`
			} `json:"shares"`
		} `json:"items"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if len(body.Items) != 1 || body.Items[0].ID != id || body.Items[0].Path != "/Proyecto" || !body.Items[0].Shared ||
		!body.Items[0].EnBoveda || !body.Items[0].Cambiado || len(body.Items[0].Shares) != 1 || body.Items[0].Shares[0].ID != share {
		t.Fatal("contrato cambiado", w.Body.String())
	}
	f.err = domain.ErrPermission
	if w := get(); w.Code < 400 {
		t.Fatal("un error del store salió como lista", w.Code)
	}
}
