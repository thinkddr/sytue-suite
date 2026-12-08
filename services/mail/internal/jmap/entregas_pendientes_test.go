// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package jmap

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/services/mail/internal/config"
	"git.sytue.eu/sytue/one/services/mail/internal/store"
)

// colaFixture hace de la cola de salida: apunta para quién se le pidió cerrar lo
// pendiente y cuántas copias habían empezado ya en ese momento.
type colaFixture struct {
	source        *privateSourceFixture
	owners        []string
	copiasAntes   int
	err           error
	llamadasTotal int
}

func (c *colaFixture) CerrarAntesDeLaBoveda(_ context.Context, owner string) error {
	c.llamadasTotal++
	c.owners = append(c.owners, owner)
	c.copiasAntes = c.source.begins
	return c.err
}

func pedirCopia(t *testing.T, api *API) *httptest.ResponseRecorder {
	t.Helper()
	response := httptest.NewRecorder()
	api.beginPrivateStorage(response, sourceRequest(t, http.MethodPost, "/api/v1/private-storage/migration", `{"epoch":"`+mailHTTPSourceEpoch+`"}`))
	return response
}

// Lo que la cola aún no ha entregado se cierra, con aviso, ANTES de congelar la
// cuenta para pasarla a la bóveda: congelada, la cola ya no puede ni entregarlo ni
// avisar, y la bóveda no lo reintenta. Si cerrarlo falla, no se congela; y si la
// copia no puede empezar (buzón compartido), no se cierra nada.
//
// VISTO EN ROJO (2026-12-07), sin la llamada a CerrarAntesDeLaBoveda en
// beginPrivateStorage: la copia empieza sin cerrar lo que la cola tenía pendiente
// (0 llamadas); y con un fallo de la cola, la cuenta se congela igual (200).
func TestLaCopiaALaBovedaCierraAntesLoPendienteDeLaCola(t *testing.T) {
	nueva := func() (*API, *privateSourceFixture, *colaFixture) {
		source := &privateSourceFixture{state: storage.LegacyMigrationState{Scope: mailHTTPSourceScope, Mode: "legacy", Rows: 1}}
		cola := &colaFixture{source: source}
		api := &API{
			privateSource:  source,
			privateIngress: &privateIngressFixture{ready: true},
			blobs:          &privateBlobsFixture{},
			cfg:            config.Config{MaxMessageBytes: 50 << 20},
		}
		return api.WithEntregasPendientes(cola), source, cola
	}

	api, source, cola := nueva()
	if response := pedirCopia(t, api); response.Code != http.StatusOK || source.begins != 1 {
		t.Fatalf("la copia no empezó: %d %s", response.Code, response.Body.String())
	}
	if cola.llamadasTotal != 1 || cola.owners[0] != mailHTTPSourceScope.Subject || cola.copiasAntes != 0 {
		t.Fatalf("la copia empieza sin cerrar antes lo que la cola tenía pendiente (%d llamadas, para %v, con %d copias ya empezadas)",
			cola.llamadasTotal, cola.owners, cola.copiasAntes)
	}

	// Si la cola no puede cerrarlo (una entrega en vuelo, la base), no se congela.
	api, source, cola = nueva()
	cola.err = store.ErrPrivateStorageBusy
	if response := pedirCopia(t, api); response.Code != http.StatusConflict || source.begins != 0 {
		t.Fatalf("con un fallo de la cola, la cuenta se congela igual (%d, %d copias)", response.Code, source.begins)
	}

	// Una copia que no puede empezar no rebota nada.
	api, source, cola = nueva()
	source.shared = true
	if response := pedirCopia(t, api); response.Code < 400 || cola.llamadasTotal != 0 {
		t.Fatalf("una copia que no puede empezar cierra lo pendiente de la cola (%d, %d llamadas)", response.Code, cola.llamadasTotal)
	}
}
