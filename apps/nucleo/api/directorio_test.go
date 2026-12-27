// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package api

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

// AgendaEntera sigue `nextCursor` hasta que no hay más, y con un cursor que no se acaba se
// planta en el tope: es la plantilla de la organización, no un barrido.
func TestLaAgendaEnteraSigueLasPaginas(t *testing.T) {
	var pedidas []string
	sinFin := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if r.URL.Path != "/api/v1/directory" || q.Get("limit") != "500" {
			t.Errorf("petición inesperada: %s", r.URL)
		}
		pedidas = append(pedidas, q.Get("cursor"))
		if sinFin || q.Get("cursor") == "" {
			_, _ = io.WriteString(w, `{"items":[{"user_id":"ana","email":"ana@acme.eu","title":"Dirección"}],"nextCursor":"p2"}`)
			return
		}
		_, _ = io.WriteString(w, `{"items":[{"user_id":"beto","email":"beto@acme.eu"}],"nextCursor":""}`)
	}))
	defer srv.Close()
	d := NewDirectorio(srv.URL, nil, nil)
	ms, err := d.AgendaEntera(context.Background())
	if err != nil || len(ms) != 2 || ms[0].Puesto != "Dirección" || ms[1].ID != "beto" {
		t.Fatalf("la agenda: %+v, %v", ms, err)
	}
	if len(pedidas) != 2 || pedidas[1] != "p2" {
		t.Errorf("pide los cursores %q", pedidas)
	}
	pedidas, sinFin = nil, true
	if _, err := d.AgendaEntera(context.Background()); err != nil || len(pedidas) != paginasAgenda {
		t.Errorf("sin fin pide %d páginas, %v", len(pedidas), err)
	}
}
