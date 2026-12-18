// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package http

import (
	"html"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/services/id/internal/i18n"
	"git.sytue.eu/sytue/one/services/id/internal/store"
)

// D4: la primera passkey de una cuenta que entra por el SSO le da códigos de
// recuperación, y ninguna otra alta los da. Con TOTP la cuenta ya tiene los suyos y un
// lote nuevo los invalidaría; sin SSO ni contraseña un código no completa nada; con
// contraseña la decisión no la cubre; con passkeys ya no es la primera.
//
// VISTO EN ROJO (2026-12-14): con la regla devolviendo `antes.Passkeys == 0` (sin mirar
// el SSO, la contraseña ni el TOTP) fallaron los casos de TOTP, con contraseña, sin SSO
// ni contraseña y solo contraseña.
func TestCodigosConLaPrimeraPasskey(t *testing.T) {
	casos := []struct {
		nombre string
		antes  store.FactoresDeEntrada
		quiero bool
	}{
		{"SSO sin contraseña, sin TOTP y sin passkeys", store.FactoresDeEntrada{ConSSO: true}, true},
		{"SSO con TOTP (ya tiene sus códigos)", store.FactoresDeEntrada{ConSSO: true, TOTP: true}, false},
		{"SSO con una passkey (no es la primera)", store.FactoresDeEntrada{ConSSO: true, Passkeys: 1}, false},
		{"SSO con contraseña", store.FactoresDeEntrada{ConSSO: true, ConContrasena: true}, false},
		{"sin SSO ni contraseña (la passkey es el primer factor)", store.FactoresDeEntrada{}, false},
		{"solo contraseña", store.FactoresDeEntrada{ConContrasena: true}, false},
	}
	for _, c := range casos {
		if got := codigosConLaPrimeraPasskey(c.antes); got != c.quiero {
			t.Errorf("%s: codigosConLaPrimeraPasskey = %v, quiero %v", c.nombre, got, c.quiero)
		}
	}
}

// El alta de una passkey (la tarjeta de «Mi cuenta» de Go y /e2e/passkey/nueva) lleva,
// oculto, el sitio donde alta.js enseña los códigos que da la primera passkey de una
// cuenta SSO: la misma maqueta que los demás códigos (recoveryCodesBody) con sus
// estilos, una casilla «los he guardado» y el botón que sigue, apagado hasta marcarla.
// Los códigos solo se ven esa vez: sin la casilla, un clic de más los perdía.
//
// VISTO EN ROJO (2026-12-14): sin el bloque, a /e2e/passkey/nueva le faltaban la
// casilla, la descarga, el botón y la hoja securityCSS; a la tarjeta, todo; y las dos
// claves no estaban en el catálogo.
func TestElAltaTieneDondeEnsenarLosCodigos(t *testing.T) {
	esc := html.EscapeString
	partes := []string{
		`<div id="pk-form"><div class="row2">`,
		`<div id="pk-codes" hidden>`,
		`<p class="rc-intro">` + esc(i18n.T("es", "passkeys.codes_intro")) + `</p>`,
		`<ul class="rc-list" id="pk-codes-list"></ul>`,
		`<input type="checkbox" id="pk-codes-ok"> ` + esc(i18n.T("es", "passkeys.codes_saved")),
		`<a class="rc-dl" id="pk-codes-dl" href="#" download="sytue-codigos-recuperacion.txt">` + esc(i18n.T("es", "common.download")) + `</a>`,
		`<button type="button" id="pk-codes-go" disabled>` + esc(i18n.T("es", "common.continue")) + `</button>`,
	}
	nueva := paginaPasskeyNueva("es", "/account", "", true, false)
	tarjeta := bloqueAltaPasskey("es", "/account#claves", "", "")
	// «Seguir sin desbloquear» lleva id para que alta.js lo esconda mientras se ven.
	for _, want := range append(partes, `<style>`+securityCSS+`</style>`, `<p class="alt" id="pk-skip">`) {
		if !strings.Contains(nueva, want) {
			t.Errorf("a /e2e/passkey/nueva le falta %.90s", want)
		}
	}
	for _, want := range partes {
		if !strings.Contains(tarjeta, want) {
			t.Errorf("a la tarjeta de «Mi cuenta» le falta %.90s", want)
		}
	}
	for _, clave := range []string{"passkeys.codes_intro", "passkeys.codes_saved"} {
		if i18n.T("es", clave) == clave {
			t.Errorf("la clave %s no está en el catálogo", clave)
		}
	}
}

// Activar después la app de autenticación cambia el lote de códigos de la cuenta
// por uno nuevo, y el de la primera passkey de una cuenta SSO deja de valer. El
// asistente de «Mi cuenta» y la página del formulario lo dicen cuando lo había;
// cuando no, nada cambia.
//
// VISTO EN ROJO (2026-12-14): con las dos funciones sin mirar `sustituidos`, «con
// códigos previos, la respuesta no dice que los sustituye» y «con códigos previos,
// la página no dice que dejan de servir».
//
// VISTO EN ROJO (2026-12-14): con introCodigosTOTP todavía en castellano en el código,
// fallaban es, en y de, con y sin códigos previos: el texto no era el del catálogo.
func TestActivarTOTPDiceQueSustituyeLosCodigos(t *testing.T) {
	con := respuestaTOTPActivada([]string{"a"}, true)
	if con["replaced_recovery_codes"] != true {
		t.Errorf("con códigos previos, la respuesta no dice que los sustituye: %v", con)
	}
	sin := respuestaTOTPActivada([]string{"a"}, false)
	if _, hay := sin["replaced_recovery_codes"]; hay {
		t.Errorf("sin códigos previos, la respuesta dice que sustituye unos: %v", sin)
	}
	// En el idioma de la página: estaba en castellano en el código.
	for _, loc := range []string{"es", "en", "de"} {
		anteriores := i18n.T(loc, "security.codes_replaced")
		if con := introCodigosTOTP(loc, true); !strings.Contains(con, anteriores) || !strings.Contains(con, i18n.T(loc, "security.codes_once")) {
			t.Errorf("%s: con códigos previos, la página no dice que dejan de servir: %q", loc, con)
		}
		if sin := introCodigosTOTP(loc, false); strings.Contains(sin, anteriores) || !strings.Contains(sin, i18n.T(loc, "security.codes_totp_intro")) {
			t.Errorf("%s: sin códigos previos, la página habla de unos anteriores o no dice qué son: %q", loc, sin)
		}
	}
}
