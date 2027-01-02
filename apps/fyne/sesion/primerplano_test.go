// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package sesion

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/nucleo/ajustes"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// TestLaVidaDeLaAppLlegaATodos: Fyne tiene UN receptor por app para volver y para irse
// al fondo. La barra de la suite y Cast se apuntan los dos: tienen que enterarse los
// dos, cada uno de lo suyo, en el orden en que llegaron.
//
// VISTO EN ROJO con `engancharVida` apuntando directamente al último que se apunta
// (lo que hacía la barra con `SetOnEnteredForeground`): el primero no se entera.
func TestLaVidaDeLaAppLlegaATodos(t *testing.T) {
	aparte(t)
	a := test.NewApp()
	s := Abrir(a, "sytue.eu")
	var orden []string
	s.AlVolver(func() { orden = append(orden, "barra") })
	s.AlVolver(func() { orden = append(orden, "cast") })
	s.AlFondo(func() { orden = append(orden, "pausa") })
	s.AlVolver(nil) // no rompe nada

	lc, ok := a.Lifecycle().(interface {
		OnEnteredForeground() func()
		OnExitedForeground() func()
	})
	if !ok {
		t.Fatal("el ciclo de vida de Fyne ya no enseña sus receptores")
	}
	lc.OnExitedForeground()()
	lc.OnEnteredForeground()()
	if got := len(orden); got != 3 || orden[0] != "pausa" || orden[1] != "barra" || orden[2] != "cast" {
		t.Errorf("al irse y volver se avisó a %v; se esperaba [pausa barra cast]", orden)
	}
}

// TestVigilarAjustesPausaEnFondoYVuelveAlRegresar fija que en iOS (pausaEnFondo) el
// vigilante de ajustes deja de sondear el App Group mientras la app está en segundo
// plano (evitando cerrojos 0xdead10cc y tormentas de SetTheme) y se pone al día nada
// más volver al primer plano.
func TestVigilarAjustesPausaEnFondoYVuelveAlRegresar(t *testing.T) {
	aparte(t)
	a := test.NewApp()
	s := Abrir(a, "sytue.eu")
	s.mu.Lock()
	s.pausaEnFondo = true
	desde := s.visto
	s.mu.Unlock()

	ctx, parar := context.WithCancel(context.Background())
	defer parar()

	s.repartir(false) // la app pasa al fondo
	hecho := make(chan struct{})
	go func() {
		defer close(hecho)
		s.vigilarAjustes(ctx, 5*time.Millisecond, desde)
	}()

	if err := ajustes.Cambiar(func(aj *ajustes.Ajustes) { aj.Tema = "oscuro" }); err != nil {
		t.Fatal(err)
	}
	time.Sleep(35 * time.Millisecond)
	if got := s.Estado().Tema; got == "oscuro" {
		t.Fatalf("el vigilante aplicó un cambio estando en segundo plano: Tema = %q", got)
	}

	s.repartir(true) // vuelve al primer plano: despierta y aplica enseguida
	plazo := time.Now().Add(2 * time.Second)
	for s.Estado().Tema != "oscuro" && time.Now().Before(plazo) {
		time.Sleep(5 * time.Millisecond)
	}
	if got := s.Estado().Tema; got != "oscuro" {
		t.Fatalf("al volver al primer plano Tema = %q, quiero oscuro", got)
	}

	parar()
	select {
	case <-hecho:
	case <-time.After(plazoCuelgue):
		t.Fatal("vigilarAjustes no paró al cancelar ctx")
	}
}

// En iOS, UIKit entrega `scene:openURLContexts:` ANTES de `sceneDidBecomeActive:`.
// Si la vuelta de Safari despierta MatrixBrowserReturn antes de cerrar conexiones
// ociosas y de llamar a AlVolver (que saca Matrix de segundo plano), el canje POST
// inmediato reutiliza un socket muerto tras la suspensión.
func TestVueltaPorEnlaceEnIOSReanudaAntesDeEntregarLaVuelta(t *testing.T) {
	aparte(t)
	a := test.NewApp()
	s := Abrir(a, "sytue.eu")
	s.mu.Lock()
	s.pausaEnFondo = true
	s.mu.Unlock()

	// Simula un flujo pendiente de Matrix listo para recibir su callback.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]string{
			"product":       "rooms",
			"state":         "estado-ios",
			"authorize_url": "https://rooms.sytue.eu/rooms/matrix/native/start?state=estado-ios",
		})
	}))
	defer srv.Close()
	start, err := api.NewRooms(srv.URL, nil, srv.Client()).MatrixNativeStart(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	flow := &matrixAuthorization{start: start, arrived: make(chan api.MatrixNativeCallback, 1)}
	s.app = consentApp{metadata: fyne.AppMetadata{Custom: map[string]string{"esquema": "sytue-rooms"}}}
	s.mu.Lock()
	s.principal.matrixConsent = flow
	s.mu.Unlock()

	var orden []string
	anteriorCerrar := cerrarOciosas
	cerrarOciosas = func() {
		if len(flow.arrived) != 0 {
			t.Error("recibirMatrix entregó el callback antes de cerrar conexiones ociosas")
		}
		orden = append(orden, "cerrar_ociosas")
	}
	t.Cleanup(func() { cerrarOciosas = anteriorCerrar })

	var vueltas int
	s.AlVolver(func() {
		vueltas++
		if len(flow.arrived) != 0 {
			t.Error("recibirMatrix entregó el callback antes de AlVolver")
		}
		orden = append(orden, "al_volver")
	})

	// La app pasa al fondo al abrir Safari.
	s.repartir(false)
	if !s.enFondo.Load() {
		t.Fatal("enFondo no quedó activo al pasar al fondo")
	}

	// Llega la vuelta por esquema ANTES de sceneDidBecomeActive:.
	cbURL, _ := url.Parse("sytue-rooms://matrix/callback?state=estado-ios&ticket=ticket-ios")
	s.recibirURL(cbURL)

	if len(flow.arrived) != 1 {
		t.Fatalf("callback no entregado: %d", len(flow.arrived))
	}
	if s.enFondo.Load() {
		t.Fatal("enFondo seguía activo tras recibir la vuelta del navegador")
	}
	if len(orden) != 2 || orden[0] != "cerrar_ociosas" || orden[1] != "al_volver" {
		t.Fatalf("orden al recibir URL = %v, quiero [cerrar_ociosas al_volver]", orden)
	}

	// El sceneDidBecomeActive: inmediato no debe disparar AlVolver por segunda vez.
	s.repartir(true)
	if vueltas != 1 {
		t.Fatalf("AlVolver se llamó %d veces, quiero 1", vueltas)
	}

	// Un nuevo ciclo fondo -> primer plano sin URL vuelve a disparar AlVolver normalmente.
	<-flow.arrived
	s.repartir(false)
	s.repartir(true)
	if vueltas != 2 {
		t.Fatalf("AlVolver tras ciclo normal = %d, quiero 2", vueltas)
	}
}

func TestOidcDeComparteTransporteDeAPI(t *testing.T) {
	o := oidcDe("sytue.eu", true)
	if o.HTTP == nil {
		t.Fatal("oidcDe dejó HTTP a nil (caía a http.DefaultTransport con 10 s)")
	}
	if o.HTTP.Transport != api.Transporte {
		t.Fatal("oidcDe no comparte api.Transporte")
	}
	if o.HTTP.Timeout < 30*time.Second {
		t.Fatalf("plazo OIDC = %v, quiero >= 30s", o.HTTP.Timeout)
	}
}
