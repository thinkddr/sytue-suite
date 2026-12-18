// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package jmap

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"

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

// fuenteOcupada es la fuente de la copia cuya captura contesta, por orden, los
// errores de `fallos` antes de congelar: ErrPrivateStorageBusy es lo que contesta
// cuando la cola tiene en la cuenta una fila que rebotó y espera para avisar.
type fuenteOcupada struct {
	*privateSourceFixture
	fallos   []error
	intentos int
}

func (f *fuenteOcupada) BeginPrivateStorageMigration(ctx context.Context, owner string, epoch uuid.UUID, open func(context.Context, string) (io.ReadCloser, error)) (storage.LegacyMigrationState, error) {
	f.intentos++
	if len(f.fallos) > 0 {
		err := f.fallos[0]
		f.fallos = f.fallos[1:]
		return storage.LegacyMigrationState{}, err
	}
	return f.privateSourceFixture.BeginPrivateStorageMigration(ctx, owner, epoch, open)
}

// Si la captura no congela porque la cola aún puede avisar de algo de la cuenta (una
// fila que rebotó mientras se cerraba lo pendiente y espera para avisar), la API
// vuelve a cerrar lo pendiente, que esta vez la reclama y avisa con su causa, y
// prueba a congelar otra vez, una sola: si sigue ocupada, contesta que hay una
// entrega en curso y la persona lo vuelve a intentar, como siempre.
//
// VISTO EN ROJO (2026-12-14): sin el segundo intento en congelarParaLaBoveda, «con
// un aviso pendiente al congelar, la copia no empieza: 409, 1 cierres, 1
// capturas»; y reintentando también cuando el que contesta ocupado es el cierre,
// «con una entrega en vuelo al cerrar, la API contesta 409, cierra 2 veces y
// captura 0».
func TestLaCopiaVuelveACerrarLaColaSiLaCapturaVeUnAvisoPendiente(t *testing.T) {
	nueva := func(fallos ...error) (*API, *fuenteOcupada, *colaFixture) {
		base := &privateSourceFixture{state: storage.LegacyMigrationState{Scope: mailHTTPSourceScope, Mode: "legacy", Rows: 1}}
		source := &fuenteOcupada{privateSourceFixture: base, fallos: fallos}
		cola := &colaFixture{source: base}
		api := &API{
			privateSource:  source,
			privateIngress: &privateIngressFixture{ready: true},
			blobs:          &privateBlobsFixture{},
			cfg:            config.Config{MaxMessageBytes: 50 << 20},
		}
		return api.WithEntregasPendientes(cola), source, cola
	}

	api, source, cola := nueva(store.ErrPrivateStorageBusy)
	if response := pedirCopia(t, api); response.Code != http.StatusOK || cola.llamadasTotal != 2 || source.intentos != 2 {
		t.Fatalf("con un aviso pendiente al congelar, la copia no empieza: %d, %d cierres, %d capturas", response.Code, cola.llamadasTotal, source.intentos)
	}

	api, source, cola = nueva(store.ErrPrivateStorageBusy, store.ErrPrivateStorageBusy)
	response := pedirCopia(t, api)
	if response.Code != http.StatusConflict || !strings.Contains(response.Body.String(), "private_mail_delivery_in_flight") {
		t.Fatalf("ocupada dos veces, la API contesta %d %s; quiero 409 private_mail_delivery_in_flight", response.Code, response.Body.String())
	}
	if cola.llamadasTotal != 2 || source.intentos != 2 {
		t.Fatalf("ocupada dos veces, la API cierra %d veces y captura %d; quiero 2 y 2, no más", cola.llamadasTotal, source.intentos)
	}

	// Lo que no es estar ocupada no se reintenta, ni lo que dice el cierre de la
	// cola: si una entrega está en vuelo, volver a cerrar no cambia nada.
	api, source, cola = nueva(store.ErrPrivateStorageEpoch)
	if response := pedirCopia(t, api); response.Code != http.StatusConflict || cola.llamadasTotal != 1 || source.intentos != 1 {
		t.Fatalf("con otra época, la API contesta %d, cierra %d veces y captura %d; quiero 409, 1 y 1", response.Code, cola.llamadasTotal, source.intentos)
	}
	api, source, cola = nueva()
	cola.err = store.ErrPrivateStorageBusy
	if response := pedirCopia(t, api); response.Code != http.StatusConflict || cola.llamadasTotal != 1 || source.intentos != 0 {
		t.Fatalf("con una entrega en vuelo al cerrar, la API contesta %d, cierra %d veces y captura %d; quiero 409, 1 y 0", response.Code, cola.llamadasTotal, source.intentos)
	}
}
