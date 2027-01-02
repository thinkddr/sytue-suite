// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos
package sesion

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

func TestMatrixStorageReturnBelongsToTheNativeAppAndPendingFlow(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var input map[string]string
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			t.Error(err)
		}
		_ = json.NewEncoder(w).Encode(map[string]string{"native_consumer": input["native_consumer"], "product": input["product"], "state": "bound-state", "authorize_url": "https://rooms.sytue.eu/rooms/matrix/native/start?state=bound-state"})
	}))
	defer server.Close()
	client := api.NewRooms(server.URL, nil, server.Client())
	for _, tc := range []struct{ product, native, consumer string }{{"hub", "one", ""}, {"drive", "drive", ""}, {"mail", "mail", ""}, {"rooms", "rooms", ""}, {"drive", "pdf", "pdf"}} {
		start, err := client.MatrixNativeStartForConsumer(t.Context(), tc.product, tc.consumer, storage.LegacyIdentity)
		if err != nil {
			t.Fatal(err)
		}
		flow := &matrixAuthorization{start: start, arrived: make(chan api.MatrixNativeCallback, 1)}
		s := Suite{compartida: &compartida{apex: "sytue.eu", app: consentApp{metadata: fyne.AppMetadata{Custom: map[string]string{"esquema": api.Esquema(tc.native)}}}, principal: receptores{matrixConsent: flow}}}
		own, _ := url.Parse(api.Esquema(tc.native) + "://matrix/callback?state=bound-state&ticket=opaque-ticket")
		other, _ := url.Parse("sytue-unregistered://matrix/callback?state=bound-state&ticket=opaque-ticket")
		wrong, _ := url.Parse(api.Esquema(tc.native) + "://matrix/callback?state=other&ticket=opaque-ticket")
		credential, _ := url.Parse(own.String() + "&loginToken=credential")
		if s.recibirMatrix(other) || !s.recibirMatrix(wrong) || !s.recibirMatrix(credential) || len(flow.arrived) != 0 {
			t.Fatal("foreign or credential-bearing callback delivered", tc.product)
		}
		if !s.recibirMatrix(own) || len(flow.arrived) != 1 {
			t.Fatal("own app return was lost", tc.product)
		}
		callback := <-flow.arrived
		if !start.Accepts(callback) {
			t.Fatal("callback lost original product", tc.product)
		}
		s.principal.matrixConsent = nil
		if !s.recibirMatrix(own) {
			t.Fatal("unsolicited callback was retained for navigation")
		}
	}
}

func TestRoomsNoAbreElNavegadorCanceladoYRecibeLaVueltaDelReintento(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]string{
			"state": "actual", "authorize_url": "https://rooms.sytue.eu/rooms/matrix/native/start?state=actual",
		})
	}))
	defer server.Close()
	start, err := api.NewRooms(server.URL, nil, server.Client()).MatrixNativeStart(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	s := &Suite{compartida: &compartida{apex: "sytue.eu"}}
	abiertas := make(chan string, 2)
	anterior := enlace(t, "sytue-rooms://matrix/callback?state=anterior&ticket=viejo")
	actual := enlace(t, "sytue-rooms://matrix/callback?state=actual&ticket=nuevo")
	s.app = appDispositivoFalso{App: a, movil: true, esquema: "sytue-rooms", abrir: func(u *url.URL) error {
		abiertas <- u.String()
		// El SO puede entregar un enlace antiguo al reanudar la aplicación.
		s.recibirURL(anterior)
		s.recibirURL(actual)
		return nil
	}}
	cancelado, cancelar := context.WithCancel(t.Context())
	cancelar()
	if _, err := s.MatrixBrowserReturn(cancelado, start); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelación: %v", err)
	}
	fyne.DoAndWait(func() {})
	if len(abiertas) != 0 {
		t.Fatal("abrió el navegador de una autorización ya cancelada")
	}
	ctx, parar := context.WithTimeout(t.Context(), plazoCuelgue)
	defer parar()
	vuelta, err := s.MatrixBrowserReturn(ctx, start)
	if err != nil || !start.Accepts(vuelta) || vuelta.Ticket != "nuevo" {
		t.Fatalf("no llegó la vuelta del reintento: %v", err)
	}
	if len(abiertas) != 1 || <-abiertas != start.AuthorizeURL {
		t.Fatal("el reintento debe abrir su propia autorización una sola vez")
	}
}
