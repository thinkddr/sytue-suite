// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package sesion

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/nucleo/auth"
)

// D4: «Añadir una passkey» del candado de una cuenta SSO sin clave abre en el
// navegador el alta de Sytue ID con la autorización de la app como vuelta
// (auth.PeticionLogin.AnadirPasskey), no la autorización sola, que volvía sin clave.
//
// VISTO EN ROJO (2026-12-14): con EntrarParaAnadirPasskey entrando como
// EntrarParaDesbloquear, se abría <idp>/oauth2/authorize?…; y sin la cuenta en la
// petición, «el alta no lleva la cuenta de la sesión: sub=""». Y con el puerto de
// vuelta ocupado, la versión que esperaba lo abierto sin plazo se colgó hasta el
// -timeout de `go test`; esta falla al momento con «no se abrió el navegador».
func TestEntrarParaAnadirPasskeyAbreElAltaDeSytueID(t *testing.T) {
	aparte(t)
	a := test.NewApp()
	defer a.Quit()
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
	defer idp.Close()

	s := Abrir(a, "sytue.eu")
	s.oidc.Issuer = idp.URL
	// La cuenta de la app, que el alta lleva para que Sytue ID no la dé de alta en otra
	// que el navegador tenga abierta.
	const cuenta = "0b9d7a4e-1c2f-4a7b-9e51-3f6c2d8a9b10"
	s.Sesion.Sincronizar(auth.Tokens{Issuer: idp.URL, Subject: cuenta})
	ctx, parar := context.WithCancel(context.Background())
	defer parar()
	abierta := make(chan string, 1)
	s.oidc.Open = func(d string) error {
		abierta <- d
		parar() // la persona no vuelve: basta con ver qué se abrió
		return nil
	}
	err := s.EntrarParaAnadirPasskey(ctx)
	if err == nil {
		t.Fatal("sin vuelta del navegador no se puede haber entrado")
	}
	// EntrarParaAnadirPasskey llama a Open antes de volver, así que lo abierto ya
	// está en el canal o no se abrió nada. Esperarlo sin más se colgaba hasta el
	// plazo de `go test` si el puerto fijo de vuelta (127.0.0.1:8921) estaba
	// ocupado —otra app de Sytue entrando, o las pruebas de nucleo/auth a la vez—:
	// WaitLoopback falla antes de abrir el navegador.
	var d string
	select {
	case d = <-abierta:
	default:
		t.Fatalf("no se abrió el navegador (¿el puerto de vuelta ocupado?): %v", err)
	}
	u, err := url.Parse(d)
	if err != nil || u.Path != "/e2e/passkey/nueva" || !strings.HasPrefix(u.Query().Get("return_to"), "/oauth2/authorize?") {
		t.Fatalf("ha abierto %s; quiero /e2e/passkey/nueva con la autorización de vuelta", d)
	}
	if u.Query().Get("sub") != cuenta {
		t.Fatalf("el alta no lleva la cuenta de la sesión: sub=%q", u.Query().Get("sub"))
	}
}
