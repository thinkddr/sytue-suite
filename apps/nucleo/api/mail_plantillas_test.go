// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package api

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/mail/model"
)

// TestLasPlantillasSonLasDelServicio: rutas, métodos y cuerpos de
// services/mail/internal/jmap/templates.go, y sus rechazos como los de la bóveda.
func TestLasPlantillasSonLasDelServicio(t *testing.T) {
	var pedido, cuerpo string
	estado, contesta := http.StatusOK, ""
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		datos, _ := io.ReadAll(r.Body)
		pedido, cuerpo = r.Method+" "+r.URL.Path, string(datos)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(estado)
		_, _ = io.WriteString(w, contesta)
	}))
	defer srv.Close()
	m := NewMail(srv.URL, &sesionFalsa{tokens: []string{"t"}}, srv.Client())
	ctx := t.Context()

	contesta = `{"templates":[{"id":"p1","name":"Horario","body":"De 9 a 14.","created_at":"2026-12-01T00:00:00Z","updated_at":"2026-12-02T00:00:00Z"}]}`
	xs, err := m.Templates(ctx)
	if err != nil || pedido != "GET /api/v1/templates" || len(xs) != 1 || xs[0].Name != "Horario" || xs[0].Body != "De 9 a 14." || xs[0].UpdatedAt.IsZero() {
		t.Fatalf("%s: %+v, %v", pedido, xs, err)
	}

	contesta = `{"id":"p2","name":"Gracias","body":"Hola"}`
	for id, quiero := range map[string]string{"": "POST /api/v1/templates", "p2": "PUT /api/v1/templates/p2"} {
		x, err := m.SaveTemplate(ctx, id, "Gracias", "Hola")
		var enviado map[string]string
		if json.Unmarshal([]byte(cuerpo), &enviado) != nil || len(enviado) != 2 || enviado["name"] != "Gracias" || enviado["body"] != "Hola" {
			t.Errorf("%s manda %s", pedido, cuerpo)
		}
		if err != nil || pedido != quiero || x.ID != "p2" {
			t.Errorf("guardar %q: %s, %+v, %v", id, pedido, x, err)
		}
	}

	for _, c := range []struct {
		estado int
		codigo string
		quiero error
	}{
		{http.StatusConflict, "template_exists", model.ErrTemplateExists},
		{http.StatusConflict, "template_limit", model.ErrTemplateLimit},
		{http.StatusBadRequest, "bad_request", model.ErrInvalidTemplate},
		{http.StatusNotFound, "not_found", model.ErrTemplateGone},
	} {
		estado, contesta = c.estado, `{"code":"`+c.codigo+`"}`
		var original *Error
		if _, err := m.SaveTemplate(ctx, "p2", "Gracias", "Hola"); !errors.Is(err, c.quiero) || !errors.As(err, &original) {
			t.Errorf("%d %s: %v", c.estado, c.codigo, err)
		}
	}
	estado, contesta = http.StatusNoContent, ""
	if err := m.DeleteTemplate(ctx, "p2"); err != nil || pedido != "DELETE /api/v1/templates/p2" {
		t.Errorf("borrar: %s, %v", pedido, err)
	}
}
