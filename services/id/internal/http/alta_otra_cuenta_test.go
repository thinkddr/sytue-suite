// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package http

import (
	"html"
	"net/url"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/services/id/internal/i18n"
)

// D4: el candado de una app nativa abre /e2e/passkey/nueva en el navegador del
// sistema, que puede tener abierta otra cuenta. Con `sub` (la cuenta de la app), si la
// sesión es de otra, la página no deja dar de alta nada: lo dice y lleva a entrar con
// la de la app, de vuelta aquí con el mismo `sub`. Antes la passkey se añadía a la
// otra cuenta sin que la página dijera de quién era.
//
// VISTO EN ROJO (2026-12-14): con otraCuentaEnElAlta devolviendo siempre false, «con
// sub=… y la sesión de otra cuenta no se para»; y con urlDelAlta sin el `sub`, «la
// vuelta del alta pierde la cuenta o el destino».
func TestElAltaDeOtraCuentaNoDejaAnadirla(t *testing.T) {
	const ana, otra = "0b9d7a4e-1c2f-4a7b-9e51-3f6c2d8a9b10", "5e2f1c3a-7d4b-4e8a-b1c9-0a2d3f4e5b6c"
	if !otraCuentaEnElAlta(ana, otra) {
		t.Fatalf("con sub=%s y la sesión de otra cuenta no se para", ana)
	}
	if otraCuentaEnElAlta(ana, ana) || otraCuentaEnElAlta("", otra) {
		t.Fatal("con la misma cuenta, o sin sub (el puente web), el alta sigue como siempre")
	}
	// Un sub mal formado no se puede arreglar entrando con ninguna cuenta: se ignora.
	if cuentaDelAlta("no-es-un-id") != "" || cuentaDelAlta(ana) != ana {
		t.Fatal("cuentaDelAlta solo toma ids de cuenta")
	}

	const next = "/oauth2/authorize?client_id=sytue-desktop&state=x"
	aqui := urlDelAlta(next, ana)
	u, err := url.Parse(aqui)
	if err != nil || u.Path != "/e2e/passkey/nueva" || u.Query().Get("sub") != ana || u.Query().Get("return_to") != next {
		t.Fatalf("la vuelta del alta pierde la cuenta o el destino: %s", aqui)
	}
	pagina := paginaAltaDeOtraCuenta("es", aqui)
	for _, want := range []string{
		html.EscapeString(i18n.T("es", "e2e.passkey_other_account")),
		`href="` + html.EscapeString(withReturnTo("/login/", aqui)) + `">` + html.EscapeString(i18n.T("es", "e2e.passkey_switch_account")),
	} {
		if !strings.Contains(pagina, want) {
			t.Errorf("a la página de otra cuenta le falta %.100s", want)
		}
	}
	// Ni el alta ni «Seguir sin desbloquear», que llevaría a la app con los tokens de
	// la otra cuenta.
	for _, sobra := range []string{`id="pk-add"`, html.EscapeString(i18n.T("es", "e2e.continue"))} {
		if strings.Contains(pagina, sobra) {
			t.Errorf("la página de otra cuenta no lleva %s", sobra)
		}
	}
	// Las salidas de la página del alta (volver a entrar, el alta sin PRF) conservan la
	// cuenta: si no, tras entrar otra vez el alta seguía sin comprobarla.
	nueva := paginaPasskeyNueva("es", next, ana, true, false)
	if n := strings.Count(nueva, ana); n < 2 {
		t.Errorf("la página del alta enlaza %d veces con sub=%s; quiero la vuelta de entrar otra vez y la del alta sin PRF", n, ana)
	}
	for _, i := range []string{"e2e.passkey_other_account", "e2e.passkey_switch_account"} {
		if i18n.T("es", i) == i {
			t.Errorf("la clave %s no está en el catálogo", i)
		}
	}
}
