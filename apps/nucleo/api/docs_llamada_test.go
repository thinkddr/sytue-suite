// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package api

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestLlamadaDeDocumento: como `/api/llamada`: sin sala no hay llamada, sin la lista la hay, y con
// Rooms caído es un error.
func TestLlamadaDeDocumento(t *testing.T) {
	for _, c := range []struct {
		nombre          string
		sala, presentes int
		activa, falla   bool
		dentro          int
	}{
		{"en curso", 200, 200, true, false, 2},
		{"sin la lista", 200, 500, true, false, 0},
		{"sin sala", 404, 200, false, false, 0},
		{"caído", 503, 200, false, true, 0},
		{"sin permiso", 401, 200, false, true, 0},
	} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch {
			case r.Method != http.MethodGet:
				t.Errorf("%s: mirar no puede crear nada: %s", c.nombre, r.Method)
			case r.URL.RequestURI() == "/api/v1/rooms/by-source?kind=document&ref_id=d1":
				w.WriteHeader(c.sala)
				_, _ = io.WriteString(w, `{"id":"s1"}`)
			case r.URL.RequestURI() == "/api/v1/rooms/s1/participants?present=1":
				w.WriteHeader(c.presentes)
				_, _ = io.WriteString(w, `{"participants":[{"identity":"ana","name":"Ana"},{"identity":"luis"}]}`)
			default:
				t.Errorf("%s: pide %s", c.nombre, r.URL)
			}
		}))
		ll, err := NewRooms(srv.URL, nil, srv.Client()).LlamadaDeDocumento(t.Context(), "d1")
		srv.Close()
		if ll.Activa != c.activa || len(ll.Dentro) != c.dentro || (err != nil) != c.falla {
			t.Errorf("%s: %+v, %v", c.nombre, ll, err)
		}
	}
}
