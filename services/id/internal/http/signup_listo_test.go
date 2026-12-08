// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package http

import (
	"html"
	"net/http/httptest"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/services/id/internal/domain"
	"git.sytue.eu/sytue/one/services/id/internal/i18n"
)

// TestTodoListoOfreceUnaFormaDeRecuperar: «Todo listo» dice que el enlace de reseteo
// llega a un buzón que sin entrar no se lee, y ofrece añadir una passkey o un correo
// de recuperación (ADR 0041). Va DEBAJO del botón principal, que sigue siendo el
// primero y conserva su destino —Sytue Hub o la app que pidió entrar—: quien no
// quiera nada más no tiene ningún paso nuevo que saltar.
//
// El enlace a Mi cuenta solo sale cuando el botón lleva al Hub. Si el alta empezó en
// una app, el botón vuelve a su `/oauth2/authorize`, y una app nativa espera ese
// redirect en esta misma pestaña: sacarla de ahí la dejaría esperando. La frase sí
// sale en los dos casos.
//
// VISTO EN ROJO (2026-12-07): sin la frase y el enlace la página no los traía; con
// ellos delante del botón, el botón dejaba de ser lo primero; y con el enlace
// siempre, el alta que empezó en una app lo llevaba.
func TestTodoListoOfreceUnaFormaDeRecuperar(t *testing.T) {
	u := domain.User{Username: "ana", Email: "ana@sytue.eu", Phone: "+34600000000"}
	for _, c := range []struct {
		returnTo, destino string
		conEnlace         bool
	}{
		{"", "https://one.sytue.eu/", true},
		{"/oauth2/authorize?client_id=app", "/oauth2/authorize?client_id=app", false},
	} {
		rec := httptest.NewRecorder()
		signupListoPage(rec, "es", u, c.returnTo, "https://one.sytue.eu/")
		cuerpo := rec.Body.String()

		cta := strings.Index(cuerpo, `<a class="cta" href="`+html.EscapeString(c.destino)+`">`)
		frase := strings.Index(cuerpo, html.EscapeString(i18n.T("es", "signup.done_recovery")))
		enlace := strings.Index(cuerpo, `href="/account#recuperacion">`+
			html.EscapeString(i18n.T("es", "signup.done_recovery_link"))+`</a>`)
		switch {
		case cta < 0:
			t.Errorf("return_to=%q: el botón principal no lleva a %s", c.returnTo, c.destino)
		case frase < 0:
			t.Errorf("return_to=%q: falta la frase de la recuperación", c.returnTo)
		case frase < cta:
			t.Errorf("return_to=%q: el botón principal tiene que ir antes que la recuperación", c.returnTo)
		case c.conEnlace && enlace < frase:
			t.Errorf("return_to=%q: falta el enlace a «Acceso y recuperación» tras la frase", c.returnTo)
		case !c.conEnlace && strings.Contains(cuerpo, "/account#recuperacion"):
			t.Errorf("return_to=%q: el enlace a Mi cuenta sacaría el alta de la app que la pidió", c.returnTo)
		}
		if n := strings.Count(cuerpo, `class="cta"`); n != 1 {
			t.Errorf("return_to=%q: %d botones principales, quiero 1", c.returnTo, n)
		}
	}
}

// TestMovilConCuentaNoPrometeRecuperar: quien demuestra que un móvil es suyo y ese
// móvil ya tiene cuenta lee que entre con él y que con una passkey entra sin
// contraseña, con la misma frase que «olvidé mi contraseña». No lee que recupere la
// contraseña: una cuenta por @usuario sin passkey ni correo de recuperación fuera de
// Sytue no puede, porque el enlace llega a su buzón de Sytue (ADR 0041).
//
// VISTO EN ROJO (2026-12-07): con la página de antes faltaba la pista de la passkey,
// y el texto en español y en inglés decía «recupera la contraseña» / «reset the
// password».
func TestMovilConCuentaNoPrometeRecuperar(t *testing.T) {
	const viaje = "/oauth2/authorize?client_id=app"
	for _, loc := range []string{"es", "en"} {
		rec := httptest.NewRecorder()
		movilConCuentaPage(rec, loc, viaje)
		cuerpo := rec.Body.String()
		if rec.Code != 409 {
			t.Errorf("%s: status=%d, quiero 409", loc, rec.Code)
		}
		if !strings.Contains(cuerpo, html.EscapeString(i18n.T(loc, "forgot.passkey_hint"))) {
			t.Errorf("%s: no dice que con una passkey se entra sin contraseña", loc)
		}
		if !strings.Contains(cuerpo, html.EscapeString(withReturnTo("/login/", viaje))) {
			t.Errorf("%s: la vuelta al login pierde el viaje", loc)
		}
		texto := strings.ToLower(i18n.T(loc, "signup.phone_has_account"))
		for _, promesa := range []string{"recupera", "reset", "restablece"} {
			if strings.Contains(texto, promesa) {
				t.Errorf("%s: %q promete recuperar la contraseña (%q)", loc, texto, promesa)
			}
		}
	}
}
