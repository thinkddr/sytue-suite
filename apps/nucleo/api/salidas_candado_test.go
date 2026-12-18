// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package api

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/webref"
)

// D4: el candado de una app nativa sin la clave de desbloqueo pregunta a Sytue ID qué
// salida tiene (GET /me/unlock-exits): si una passkey nueva crearía la clave (sin
// contraseña de Sytue y sin clave todavía) y si la cuenta ya tiene passkeys, con las
// que «Iniciar sesión» sigue sirviendo. Un Sytue ID de antes no tiene la ruta: error,
// y el candado sigue como estaba.
//
// VISTO EN ROJO (2026-12-14): leyendo GET /me como antes, «petición inesperada: GET
// /api/v1/me» en los tres casos; y con la etiqueta cambiada en me_salidas_candado.go,
// «services/id ya no dice `json:"has_passkeys"`…».
func TestSalidasDelCandado(t *testing.T) {
	for cuerpo, quiero := range map[string]SalidasDelCandado{
		`{"passkey_creates_unlock_key":true,"has_passkeys":false}`: {PasskeyCreaLaClave: true},
		`{"passkey_creates_unlock_key":true,"has_passkeys":true}`:  {PasskeyCreaLaClave: true, ConPasskeys: true},
		`{"passkey_creates_unlock_key":false,"has_passkeys":true}`: {ConPasskeys: true},
	} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method+" "+r.URL.Path != "GET /api/v1/me/unlock-exits" {
				t.Errorf("petición inesperada: %s %s", r.Method, r.URL.Path)
			}
			_, _ = io.WriteString(w, cuerpo)
		}))
		got, err := NewAccount(srv.URL, nil, nil).SalidasDelCandado(t.Context())
		srv.Close()
		if err != nil || got != quiero {
			t.Errorf("%s: %+v, %v; quiero %+v", cuerpo, got, err, quiero)
		}
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()
	if got, err := NewAccount(srv.URL, nil, nil).SalidasDelCandado(t.Context()); err == nil || got != (SalidasDelCandado{}) {
		t.Errorf("con un Sytue ID sin la ruta: %+v, %v; quiero el error y nada", got, err)
	}
	// Atado al servicio: los nombres son los de salidasDelCandado.
	fuente := webref.Read(t, "services/id/internal/http/me_salidas_candado.go")
	for _, etiqueta := range []string{"`json:\"passkey_creates_unlock_key\"`", "`json:\"has_passkeys\"`"} {
		if !strings.Contains(fuente, etiqueta) {
			t.Errorf("services/id ya no dice %s: revisar SalidasDelCandado en account.go", etiqueta)
		}
	}
	if !strings.Contains(webref.Read(t, "services/id/internal/http/server.go"), `persona.Get("/me/unlock-exits", s.handleMeUnlockExits)`) {
		t.Error("services/id ya no sirve GET /me/unlock-exits: revisar SalidasDelCandado en account.go")
	}
}
