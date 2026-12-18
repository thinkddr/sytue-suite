// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package service

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"git.sytue.eu/sytue/one/platform/pkg/purgatenant"
	"git.sytue.eu/sytue/one/services/rooms/internal/config"
)

// TestElAlmacenDePurgaBorraLasSalasEnSynapse: las salas anotadas por el gancho de la
// base (mig 0086) llegan al Synapse configurado, y el resto al almacén de objetos.
// VISTO EN ROJO devolviendo `objetos` tal cual: la sala se daba por borrada sin que
// Synapse oyera nada.
func TestElAlmacenDePurgaBorraLasSalasEnSynapse(t *testing.T) {
	const sala = "!AbCdEfGhIjKlMnOpQrStUvWxYz0123456789-_abcde"
	preguntada := false
	synapse := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet && r.URL.Path == "/_synapse/admin/v1/rooms/"+sala {
			preguntada = true
		}
		w.WriteHeader(http.StatusNotFound) // ya borrada
	}))
	t.Cleanup(synapse.Close)
	s := New(config.Config{
		MatrixInternalURL: synapse.URL, MatrixHomeserverURL: "https://matrix.sytue.eu",
		MatrixServerName: "matrix.sytue.eu", MatrixSSOProviderID: "oidc-sytue", MatrixAdminToken: "server-secret",
	}, nil, nil, nil)
	if err := s.AlmacenDePurga(purgatenant.SinAlmacen{}).BorrarClave(context.Background(), "matrix-room:"+sala); err != nil {
		t.Fatal(err)
	}
	if !preguntada {
		t.Fatal("la sala del tenant purgado no llegó a Synapse")
	}
}
