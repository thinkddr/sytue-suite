// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package auth

import (
	"net/url"
	"strings"
	"testing"
	"time"
)

// D4: el candado de una cuenta que entra por el SSO y no tiene clave de desbloqueo
// abre en el navegador el alta de una passkey de Sytue ID, con la autorización de la
// app como vuelta. Sytue ID solo sigue vueltas suyas (destinoDelAlta: una ruta de su
// origen), así que va relativa; y sin `max_age` ni `prompt`, que tras el alta, que
// tarda minutos, mandaban a entrar otra vez y al paso del segundo factor (la cuenta ya
// lo tiene con la passkey nueva) antes de volver a la app.
//
// VISTO EN ROJO (2026-12-14): con PeticionLogin.AnadirPasskey sin usar, el destino era
// https://id.example/oauth2/authorize?…&max_age=60&prompt=login…, no /e2e/passkey/nueva.
// Y sin pasar PeticionLogin.Cuenta al alta, «el alta no dice de qué cuenta es: sub=""».
func TestAnadirPasskeyAbreElAltaConLaAutorizacionDeVuelta(t *testing.T) {
	o := &OIDC{Issuer: "https://id.example", MaxAge: 60}
	o.endpoints.Authorization = "https://id.example/oauth2/authorize"
	entrega := claveDeEntrega()
	const cuenta = "0b9d7a4e-1c2f-4a7b-9e51-3f6c2d8a9b10"
	destino, _, state := o.autorizar(redirectURI, "secreto", entrega, PeticionLogin{AnadirPasskey: true, Prompt: "login", Cuenta: cuenta})
	u, err := url.Parse(destino)
	if err != nil || u.Scheme != "https" || u.Host != "id.example" || u.Path != "/e2e/passkey/nueva" {
		t.Fatalf("el alta de la passkey es /e2e/passkey/nueva de Sytue ID: %s", destino)
	}
	// La cuenta de la app, para que Sytue ID no dé de alta la passkey en otra que el
	// navegador tenga abierta (otraCuentaEnElAlta).
	if u.Query().Get("sub") != cuenta {
		t.Errorf("el alta no dice de qué cuenta es: sub=%q", u.Query().Get("sub"))
	}
	vuelta, err := url.Parse(u.Query().Get("return_to"))
	if err != nil || vuelta.Scheme != "" || vuelta.Host != "" || vuelta.Path != "/oauth2/authorize" {
		t.Fatalf("la vuelta es la autorización, como ruta de Sytue ID: %q", u.Query().Get("return_to"))
	}
	q := vuelta.Query()
	for clave, quiero := range map[string]string{
		"client_id": ClientID, "redirect_uri": redirectURI, "state": state,
		"response_type": "code", "code_challenge_method": "S256",
	} {
		if q.Get(clave) != quiero {
			t.Errorf("%s = %q; quiero %q", clave, q.Get(clave), quiero)
		}
	}
	for _, clave := range []string{"code_challenge", "sytue_unlock_key", "sytue_device"} {
		if q.Get(clave) == "" {
			t.Errorf("a la vuelta le falta %s", clave)
		}
	}
	for _, clave := range []string{"max_age", "prompt"} {
		if q.Has(clave) {
			t.Errorf("la vuelta no lleva %s: %s", clave, vuelta)
		}
	}
	if esperaDe(PeticionLogin{}) != esperaLogin || esperaDe(PeticionLogin{AnadirPasskey: true}) < 10*time.Minute {
		t.Errorf("espera: %v el login, %v el alta; el alta (entrar, la passkey, los códigos) pasa de tres minutos",
			esperaDe(PeticionLogin{}), esperaDe(PeticionLogin{AnadirPasskey: true}))
	}
}

// Si el discovery pone la autorización en otro origen, Sytue ID no la tomaría como
// vuelta suya (se quedaría en «Mi cuenta»): se abre el login de siempre, que al menos
// devuelve a la app.
//
// VISTO EN ROJO (2026-12-14): sin mirar el origen, el destino era
// https://id.example/e2e/passkey/nueva?return_to=%2Foauth2%2Fauthorize… con la
// autorización de https://otro.example cambiada por una ruta de Sytue ID.
func TestAnadirPasskeyConLaAutorizacionEnOtroOrigenEsElLoginDeSiempre(t *testing.T) {
	o := &OIDC{Issuer: "https://id.example"}
	o.endpoints.Authorization = "https://otro.example/oauth2/authorize"
	destino, _, _ := o.autorizar(redirectURI, "", nil, PeticionLogin{AnadirPasskey: true})
	if !strings.HasPrefix(destino, "https://otro.example/oauth2/authorize?") {
		t.Fatalf("con otro origen, la autorización tal cual: %s", destino)
	}
}
