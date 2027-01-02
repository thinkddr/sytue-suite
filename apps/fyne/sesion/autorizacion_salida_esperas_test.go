// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package sesion

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func mockIDPDiscovery(t *testing.T) *httptest.Server {
	t.Helper()
	var idp *httptest.Server
	idp = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/.well-known/openid-configuration" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]string{
			"issuer":                 idp.URL,
			"authorization_endpoint": idp.URL + "/oauth2/authorize",
			"token_endpoint":         idp.URL + "/oauth2/token",
		})
	}))
	t.Cleanup(idp.Close)
	return idp
}

// D4: mientras una puerta de bóveda o panel espera la vuelta del navegador
// (EntrarParaDesbloquear / EntrarParaAnadirPasskey), el gancho registrado con
// RegistrarAntesDeSalir corta la espera en AutorizarSalida y salirProtegido antes de
// comprobar ErrTransicionPrivada, así «Cerrar sesión» sale limpiamente en vez de
// tropezar con ErrTransicionPrivada.
func TestRegistrarAntesDeSalirCancelaEsperaAntesDeTransicionPrivada(t *testing.T) {
	for _, via := range []string{"AutorizarSalida+Cerrar", "SalirConError", "Seccion"} {
		t.Run(via, func(t *testing.T) {
			s, _, _ := privateSuiteFixture(t)
			idp := mockIDPDiscovery(t)
			s.oidc.Issuer = idp.URL

			abierta := make(chan struct{}, 1)
			s.oidc.Open = func(string) error {
				abierta <- struct{}{}
				return nil
			}

			esperaCtx, cancelarEspera := context.WithCancel(context.Background())
			defer cancelarEspera()
			var canceladas atomic.Int32
			destino := s
			if via == "Seccion" {
				destino = s.Seccion("drive")
			}
			quitar := destino.RegistrarAntesDeSalir(func() {
				canceladas.Add(1)
				cancelarEspera()
			})
			defer quitar()

			finEntrar := make(chan error, 1)
			go func() {
				finEntrar <- s.EntrarParaDesbloquear(esperaCtx, "")
			}()
			select {
			case <-abierta:
			case err := <-finEntrar:
				t.Fatalf("EntrarParaDesbloquear terminó antes de esperar al navegador: %v", err)
			case <-time.After(5 * time.Second):
				t.Fatal("EntrarParaDesbloquear no llegó a abrir el navegador")
			}

			var err error
			switch via {
			case "SalirConError":
				err = s.SalirConError()
			default:
				var captured AutorizacionSalida
				captured, err = s.AutorizarSalida()
				if err != nil {
					t.Fatalf("AutorizarSalida falló: %v", err)
				}
				err = captured.Cerrar(t.Context(), false)
			}
			if err != nil {
				t.Fatalf("salir durante una espera al navegador falló (%s): %v", via, err)
			}
			if errors.Is(err, ErrTransicionPrivada) {
				t.Fatalf("salir devolvió ErrTransicionPrivada pese al gancho registrado")
			}
			if canceladas.Load() == 0 {
				t.Fatal("el gancho de RegistrarAntesDeSalir no llegó a ejecutarse")
			}
			select {
			case <-finEntrar:
			case <-time.After(3 * time.Second):
				t.Fatal("EntrarParaDesbloquear no terminó tras cancelarse su espera")
			}
		})
	}
}

func TestRegistrarAntesDeSalirRetirarEsIdempotente(t *testing.T) {
	s, _, _ := privateSuiteFixture(t)
	var llamadas atomic.Int32
	quitar := s.RegistrarAntesDeSalir(func() { llamadas.Add(1) })
	quitar()
	quitar()
	if _, err := s.AutorizarSalida(); err != nil {
		t.Fatalf("AutorizarSalida: %v", err)
	}
	if llamadas.Load() != 0 {
		t.Fatalf("el gancho retirado se ejecutó %d veces", llamadas.Load())
	}
}
