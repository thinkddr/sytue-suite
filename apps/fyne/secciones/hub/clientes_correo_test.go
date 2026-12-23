// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package hub

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

type tokenFijo struct{}

func (tokenFijo) AccessToken(context.Context) (string, error) { return "artificial", nil }
func (tokenFijo) Invalidate(string)                           {}

// Los clientes de correo se dan por cortados con la condición con la que los rechaza el
// servidor (cualquier modo que no sea `legacy`); si no contesta, la pantalla no cambia.
func TestCorreoEnBovedaLoDiceElServidor(t *testing.T) {
	const antes = `{"v":1,"shared":false,"rows":0,"blobs":0,"scope":{"tenant":"acme","subject":"alice","product":"mail"},"mode":`
	for nombre, caso := range map[string]struct {
		status int
		cuerpo string
		quiere bool
	}{
		"en el servidor":       {200, antes + `"legacy"}`, false},
		"en la bóveda":         {200, antes + `"frozen","epoch":"22222222-2222-4222-8222-222222222222","started_at":"2026-12-01T00:00:00Z"}`, true},
		"el servidor no puede": {503, `{"code":"unavailable"}`, false},
	} {
		t.Run(nombre, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(caso.status)
				_, _ = io.WriteString(w, caso.cuerpo)
			}))
			t.Cleanup(server.Close)
			if got := correoEnBoveda(t.Context(), api.NewMail(server.URL, tokenFijo{}, server.Client()), "acme", "alice"); got != caso.quiere {
				t.Errorf("en la bóveda: %v", got)
			}
		})
	}
}
