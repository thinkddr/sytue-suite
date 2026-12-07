// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package api

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

// El historial va a las rutas de services/notes (`/notes/{id}/versions` y
// `/notes/{id}/versions/{versionID}`), la lista dentro de `versions`, y con el
// criptograma tal cual. VISTO EN ROJO con la ruta de una versión sin el id de la nota
// (`/versions/v1`): 404.
func TestElHistorialDeUnaNotaVaALasRutasDelServicio(t *testing.T) {
	var visto []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		visto = append(visto, r.Method+" "+r.URL.Path)
		switch r.URL.Path {
		case "/api/v1/notes/n 1/versions":
			_, _ = io.WriteString(w, `{"versions":[{"id":"v2","note_id":"n 1","replaced_by":"ana","created_at":"2026-12-05T10:00:00Z"},{"id":"v1","note_id":"n 1","replaced_by":"ana","created_at":"2026-12-04T10:00:00Z"}]}`)
		case "/api/v1/notes/n 1/versions/v1":
			_, _ = io.WriteString(w, `{"id":"v1","note_id":"n 1","replaced_by":"ana","content_cipher":"c1f","data":{"casillas":1},"created_at":"2026-12-04T10:00:00Z"}`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	n, ctx := NewNotes(srv.URL, nil, nil), context.Background()

	if !n.ConVersiones() {
		t.Fatal("contra el servicio hay historial")
	}
	vs, err := n.Versions(ctx, "n 1")
	if err != nil || len(vs) != 2 || vs[0].ID != "v2" || vs[1].CreatedAt.Day() != 4 {
		t.Fatalf("Versions = %+v, %v", vs, err)
	}
	v, err := n.Version(ctx, "n 1", "v1")
	if err != nil || v.ContentCipher != "c1f" || v.Title != "" || string(v.Data) != `{"casillas":1}` {
		t.Fatalf("Version = %+v, %v", v, err)
	}
	if strings.Join(visto, "|") != "GET /api/v1/notes/n 1/versions|GET /api/v1/notes/n 1/versions/v1" {
		t.Fatalf("peticiones %v", visto)
	}
}

// En la bóveda no hay historial: ni se ofrece ni sale una petición al servicio.
// VISTO EN ROJO con ConVersiones devolviendo true siempre.
func TestEnLaBovedaNoHayHistorialDeVersiones(t *testing.T) {
	var peticiones int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		peticiones++
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()
	privada, err := NewNotes(srv.URL, nil, srv.Client()).WithPrivateData(&privateNotesProbe{scope: storage.Scope{Subject: "alice", Tenant: "acme", Product: "notes"}})
	if err != nil {
		t.Fatal(err)
	}
	if privada.ConVersiones() {
		t.Fatal("la bóveda no guarda versiones: no se pueden ofrecer")
	}
	if _, err := privada.Versions(t.Context(), "n1"); !errors.Is(err, ErrPrivateNotesOperation) {
		t.Fatalf("Versions en la bóveda = %v", err)
	}
	if _, err := privada.Version(t.Context(), "n1", "v1"); !errors.Is(err, ErrPrivateNotesOperation) {
		t.Fatalf("Version en la bóveda = %v", err)
	}
	if peticiones != 0 {
		t.Fatalf("%d peticiones al servicio desde la bóveda", peticiones)
	}
}
