// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package http

import (
	"html"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/services/id/internal/domain"
	"git.sytue.eu/sytue/one/services/id/internal/i18n"
)

// Las pantallas que se abren desde un enlace o desde otra aplicación —verificar
// el correo, aceptar una invitación, «olvidé mi contraseña», el perfil de Apple y
// el inicio y el cierre de sesión SAML— salían en castellano para todo el mundo,
// aunque el marco de la página (el título de la pestaña, el pie de privacidad, el
// botón de reintentar) ya saliera en el idioma de la persona. Quien recibe una
// invitación en otro idioma es justo quien todavía no ha podido elegir el suyo
// en «Mi cuenta».
//
// Cada caso abre la pantalla en inglés, sin base de datos (todo lo que se mira
// ocurre antes de consultarla), y pide dos cosas: que salga el texto del catálogo
// y que no quede nada en castellano en lo que se lee.
//
// VISTO EN ROJO (2026-12-14): sobre el código anterior fallaron los once casos;
// por ejemplo, en «verificar: enlace no válido», «falta "Link not valid"
// (forgot.invalid_title)» y «queda texto en castellano: "Enlace no válido · Sytue ID
// Sytue ID Enlace no válido Este enlace de verificación no es válido o ha caducado.
// Inicia sesión y reenvía la verificación We do not sell your data […]"»; en
// «verificar: otro origen», «queda texto en castellano: "Something went wrong ·
// Sytue ID Sytue ID Something went wrong Petición rechazada: origen no permitido.
// Try again […]"».
func TestLasPantallasDeUnEnlaceSalenEnElIdiomaDeLaPersona(t *testing.T) {
	s := &Server{
		cfg:      Config{Issuer: "https://id.sytue.eu", RPOrigins: []string{"https://id.sytue.eu"}},
		resetKey: []byte("clave-de-prueba-de-32-bytes-1234"),
	}
	firmado, _, err := domain.NewResetToken(s.resetKey)
	if err != nil {
		t.Fatal(err)
	}
	const loc = "en"
	casos := []struct {
		nombre  string
		metodo  string
		ruta    string
		cuerpo  string
		ajeno   bool // la petición llega desde otro origen
		handler http.HandlerFunc
		status  int
		claves  []string
	}{
		{
			"verificar: enlace no válido", http.MethodGet, "/verify-email?token=inventado", "", false,
			s.handleVerifyEmailForm, http.StatusBadRequest,
			[]string{"forgot.invalid_title", "verify.invalid_body", "verify.resend"},
		},
		{
			"verificar: el botón", http.MethodGet, "/verify-email?token=" + firmado, "", false,
			s.handleVerifyEmailForm, http.StatusOK,
			[]string{"verify.title", "verify.body", "verify.submit"},
		},
		{
			"verificar: otro origen", http.MethodPost, "/verify-email", "token=x", true,
			s.handleVerifyEmailSubmit, http.StatusForbidden,
			[]string{"common.bad_origin"},
		},
		{
			"olvidé: otro origen", http.MethodPost, "/forgot-password", "email=ada@sytue.eu", true,
			s.handleForgotPasswordSubmit, http.StatusForbidden,
			[]string{"common.bad_origin"},
		},
		{
			"restablecer: no coinciden", http.MethodPost, "/reset-password",
			"token=" + firmado + "&new_password=una-larga-1&confirm_password=otra-larga-2", false,
			s.handleResetPasswordSubmit, http.StatusUnprocessableEntity,
			[]string{"forgot.new_title", "common.passwords_mismatch"},
		},
		{
			"invitación: no válida", http.MethodGet, "/accept-invitation?token=inventado", "", false,
			s.handleAcceptInvitationForm, http.StatusBadRequest,
			[]string{"invite.invalid_title", "invite.invalid_body", "login.title"},
		},
		{
			"invitación: no coinciden", http.MethodPost, "/accept-invitation",
			"token=" + firmado + "&new_password=una-larga-1&confirm_password=otra-larga-2", false,
			s.handleAcceptInvitationSubmit, http.StatusUnprocessableEntity,
			[]string{
				"invite.title", "invite.subtitle", "common.password", "forgot.repeat_password",
				"invite.submit", "common.passwords_mismatch",
			},
		},
		{
			"perfil de Apple: enlace sin token", http.MethodGet, "/account/apple-profile/", "", false,
			s.handleAppleProfileLink, http.StatusNotFound,
			[]string{"apple_profile.link_missing"},
		},
		{
			"SAML: inicio de sesión no válido", http.MethodGet, "/saml/idp/sso", "", false,
			s.handleSAMLIdPSSO, http.StatusBadRequest,
			[]string{"saml.bad_authn_request"},
		},
		{
			"SAML: aplicación desconocida", http.MethodGet, "/saml/idp/initiate/x", "", false,
			s.handleSAMLIdPInitiate, http.StatusNotFound,
			[]string{"saml.unknown_app"},
		},
		{
			"SAML: cierre de sesión no válido", http.MethodGet, "/saml/idp/slo", "", false,
			s.handleSAMLIdPSLO, http.StatusBadRequest,
			[]string{"saml.bad_logout_request"},
		},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			r := httptest.NewRequest(c.metodo, c.ruta, strings.NewReader(c.cuerpo))
			if c.cuerpo != "" {
				r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			}
			r.Header.Set("Accept-Language", "en-GB,en;q=0.9")
			if c.ajeno {
				r.Header.Set("Origin", "https://evil.example")
				r.Header.Set("Sec-Fetch-Site", "cross-site")
			}
			rec := httptest.NewRecorder()
			c.handler(rec, r)
			if rec.Code != c.status {
				t.Errorf("status=%d, quiero %d", rec.Code, c.status)
			}
			cuerpo := rec.Body.String()
			for _, k := range c.claves {
				if texto := i18n.T(loc, k); !strings.Contains(cuerpo, html.EscapeString(texto)) {
					t.Errorf("falta %q (%s)", texto, k)
				}
			}
			if resto := textoEnCastellano(cuerpo); resto != "" {
				t.Errorf("queda texto en castellano: %q", resto)
			}
		})
	}
}

var (
	etiquetaHTML = regexp.MustCompile(`(?s)<script.*?</script>|<style.*?</style>|<[^>]*>`)
	// Lo que no sale en una frase en inglés: vocales con tilde, eñe y los signos de
	// apertura. Basta para cazar cualquiera de los textos que había.
	letraCastellana = regexp.MustCompile(`[áéíóúñÁÉÍÓÚÑ¿¡]`)
)

// textoEnCastellano devuelve lo que se lee de una página (sin etiquetas, guiones
// ni estilos) si lleva alguna letra que delate el castellano, o "" si no.
func textoEnCastellano(pagina string) string {
	visible := strings.Join(strings.Fields(html.UnescapeString(etiquetaHTML.ReplaceAllString(pagina, " "))), " ")
	if letraCastellana.MatchString(visible) {
		return visible
	}
	return ""
}
