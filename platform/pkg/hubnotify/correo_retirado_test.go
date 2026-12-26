// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package hubnotify_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/platform/pkg/hubnotify"
)

// La retirada viaja con la organización, la persona y la fecha del EVENTO, y un fallo del
// Hub vuelve como error: Mail lo reintenta. Sin eso, una caída del Hub dejaría los avisos
// con el remitente y el asunto para siempre.
func TestCorreoRetirado(t *testing.T) {
	estado := http.StatusNoContent
	var ruta string
	var cuerpo map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ruta, cuerpo = r.Method+" "+r.URL.Path+" "+r.Header.Get("Authorization"), nil
		_ = json.NewDecoder(r.Body).Decode(&cuerpo)
		w.WriteHeader(estado)
	}))
	defer srv.Close()
	c := hubnotify.New(srv.URL, "s")
	cuando := time.Date(2026, 12, 22, 9, 30, 0, 0, time.UTC)

	if err := c.CorreoRetirado(t.Context(), "acme", "ana", cuando); err != nil {
		t.Fatal(err)
	}
	if ruta != "POST /internal/notifications/mail-retired Bearer s" {
		t.Errorf("petición = %q", ruta)
	}
	if len(cuerpo) != 3 || cuerpo["tenant"] != "acme" || cuerpo["subject"] != "ana" || cuerpo["at"] != "2026-12-22T09:30:00Z" {
		t.Errorf("cuerpo = %v", cuerpo)
	}

	estado = http.StatusServiceUnavailable
	if err := c.CorreoRetirado(t.Context(), "acme", "ana", cuando); err == nil {
		t.Error("el Hub contestó 503 y se dio por hecho")
	}

	ruta = ""
	for nombre, err := range map[string]error{
		"sin organización": c.CorreoRetirado(t.Context(), " ", "ana", cuando),
		"sin persona":      c.CorreoRetirado(t.Context(), "acme", "", cuando),
		"sin fecha":        c.CorreoRetirado(t.Context(), "acme", "ana", time.Time{}),
	} {
		if err == nil || ruta != "" {
			t.Errorf("%s: error %v, petición %q", nombre, err, ruta)
		}
	}
}
