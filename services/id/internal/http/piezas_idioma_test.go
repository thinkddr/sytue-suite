// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package http

import (
	"errors"
	"html"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/services/id/internal/domain"
	"git.sytue.eu/sytue/one/services/id/internal/i18n"
	"git.sytue.eu/sytue/one/services/id/internal/saml"
)

// Las piezas de las pantallas de un enlace a las que no se llega sin base de datos
// (la confirmación de verificar el correo o de aceptar una invitación, el cierre
// de sesión, los formularios que reenvían a otra aplicación por SAML, el perfil de
// Apple) se miran aquí sueltas, en inglés: que lleven el texto del catálogo y que no
// quede nada en castellano. paginas_idioma_test.go mira las que sí se abren enteras.
//
// VISTO EN ROJO (2026-12-14): con cada pieza forzada a castellano a mano (loc = "es"
// al empezar la función), fallaron todos los casos; por ejemplo, «verificar: hecho:
// falta "Email verified" (verify.done_title)», «SAML: reenvío a la aplicación: falta
// lang="en"», «password.complexity: "La contraseña tiene que llevar letras y al menos
// un número.", quiero "The password must include letters and at least one number."»
// y «etiqueta por defecto "Perfil de Apple"». Con idiomaDelPerfil devolviendo
// siempre el de la cuenta, «con Accept-Language en, idioma "de"»; y devolviendo
// siempre el de la petición, «sin cabeceras, idioma "en"; quiero el de la cuenta, de».
func TestLasPiezasDeLasPantallasSalenEnElIdiomaPedido(t *testing.T) {
	const loc = "en"
	pedida := func() *http.Request {
		r := httptest.NewRequest(http.MethodGet, "/", http.NoBody)
		r.Header.Set("Accept-Language", "en-GB,en;q=0.9")
		return r
	}
	formulario := func(escribe func(w http.ResponseWriter, r *http.Request)) string {
		rec := httptest.NewRecorder()
		escribe(rec, pedida())
		return rec.Body.String()
	}
	s := &Server{}
	casos := []struct {
		nombre string
		pagina string
		claves []string
		textos []string
	}{
		{
			"verificar: hecho", verifyDonePage(loc),
			[]string{"verify.done_title", "verify.done_body", "verify.go_to_sytue"},
			nil,
		},
		{
			"invitación: cuenta nueva", inviteAcceptedPage(loc, "Acme", true),
			[]string{"invite.done_title", "login.title"},
			[]string{strings.ReplaceAll(i18n.T(loc, "invite.done_new"), "{org}", "Acme")},
		},
		{
			"invitación: cuenta que ya había", inviteAcceptedPage(loc, "Acme", false),
			[]string{"invite.done_title"},
			[]string{strings.ReplaceAll(i18n.T(loc, "invite.done_existing"), "{org}", "Acme")},
		},
		{
			"SAML: sesión cerrada", samlLoggedOutPage(loc, "saml.logged_out"),
			[]string{"saml.logged_out_title", "saml.logged_out"},
			nil,
		},
		{
			"SAML: ya estaba cerrada", samlLoggedOutPage(loc, "saml.already_logged_out"),
			[]string{"saml.logged_out_title", "saml.already_logged_out"},
			nil,
		},
		{
			"cierre de sesión", logoutSweepPage(loc, []string{"https://mail.sytue.eu/logout"}, "https://www.sytue.eu/"),
			[]string{"logout.title", "logout.sweeping", "common.continue"},
			[]string{`lang="en"`},
		},
		{"SAML: reenvío a la aplicación", formulario(func(w http.ResponseWriter, r *http.Request) {
			s.writeSAMLResponseForm(w, r, saml.ResponseForm{ACSURL: "https://app.example/acs", SAMLResponse: "eA=="})
		}), []string{"saml.redirecting", "saml.continue_to_app", "common.continue"}, []string{`lang="en"`}},
		{"SAML: reenvío al proveedor", formulario(func(w http.ResponseWriter, r *http.Request) {
			s.writeSAMLPostForm(w, r, []byte(`<form></form>`), "https://idp.example/sso")
		}), []string{"federated.redirecting", "federated.continue_to_idp"}, []string{`lang="en"`}},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			for _, k := range c.claves {
				if texto := i18n.T(loc, k); !strings.Contains(c.pagina, html.EscapeString(texto)) {
					t.Errorf("falta %q (%s)", texto, k)
				}
			}
			for _, texto := range c.textos {
				if !strings.Contains(c.pagina, html.EscapeString(texto)) && !strings.Contains(c.pagina, texto) {
					t.Errorf("falta %s", texto)
				}
			}
			if strings.Contains(c.pagina, "{org}") {
				t.Error("queda {org} sin sustituir")
			}
			if resto := textoEnCastellano(c.pagina); resto != "" {
				t.Errorf("queda texto en castellano: %q", resto)
			}
		})
	}

	t.Run("avisos de contraseña y de acceso federado", func(t *testing.T) {
		pares := map[string]string{
			passwordErrMsg(loc, domain.ErrPasswordComplexity):     "password.complexity",
			passwordErrMsg(loc, errors.New("corta")):              "password.too_short",
			federatedRefusalMessage(loc, errFedEmailUnverified):   "federated.refused_unverified",
			federatedRefusalMessage(loc, errFedCrossOrg):          "federated.refused_cross_org",
			federatedRefusalMessage(loc, errFedSuspended):         "federated.refused_suspended",
			federatedRefusalMessage(loc, errors.New("otra cosa")): "federated.refused_other",
		}
		if len(pares) != 6 {
			t.Errorf("hay avisos repetidos: %d distintos de 6", len(pares))
		}
		for texto, k := range pares {
			if texto != i18n.T(loc, k) {
				t.Errorf("%s: %q, quiero %q", k, texto, i18n.T(loc, k))
			}
		}
	})

	t.Run("perfil de Apple en el idioma pedido", func(t *testing.T) {
		pemTexto, _ := unCertificadoPEM(t)
		for clave, k := range map[string]string{"": "apple_profile.description_ask", "abcd-efgh-ijkm-npqr-stuv": "apple_profile.description_key"} {
			perfil, err := buildAppleProfile(loc, profileCfg(), profileUser, pemTexto, clave, false)
			if err != nil {
				t.Fatalf("buildAppleProfile: %v", err)
			}
			for _, k := range []string{k, "apple_profile.smime_ca"} {
				if texto := i18n.T(loc, k); !strings.Contains(string(perfil), html.EscapeString(texto)) {
					t.Errorf("falta %q (%s)", texto, k)
				}
			}
			if resto := textoEnCastellano(string(perfil)); resto != "" {
				t.Errorf("queda texto en castellano: %q", resto)
			}
		}
		if got := etiquetaPerfil(loc, ""); got != i18n.T(loc, "apple_profile.default_label") {
			t.Errorf("etiqueta por defecto %q", got)
		}
		if got := etiquetaPerfil(loc, "  Mi iPhone  "); got != "Mi iPhone" {
			t.Errorf("la etiqueta de la app se cambió: %q", got)
		}
	})

	// Las apps y el BFF del portal piden el perfil sin Accept-Language: ahí manda el
	// idioma guardado en la cuenta, no el inglés por defecto de i18n.From.
	t.Run("perfil: sin cabeceras manda la cuenta", func(t *testing.T) {
		cuenta := domain.User{Locale: "de"}
		if got := idiomaDelPerfil(httptest.NewRequest(http.MethodGet, "/", http.NoBody), cuenta); got != "de" {
			t.Errorf("sin cabeceras, idioma %q; quiero el de la cuenta, de", got)
		}
		if got := idiomaDelPerfil(pedida(), cuenta); got != "en" {
			t.Errorf("con Accept-Language en, idioma %q", got)
		}
		r := httptest.NewRequest(http.MethodGet, "/", http.NoBody)
		r.AddCookie(&http.Cookie{Name: i18n.CookieName, Value: "fr"})
		if got := idiomaDelPerfil(r, cuenta); got != "fr" {
			t.Errorf("con la cookie de idioma en fr, idioma %q", got)
		}
	})

	// Una petición que trae cabecera o cookie pero de la que no sale ningún idioma
	// del catálogo no ha elegido nada: el iPhone en catalán, el «*» que añade el
	// fetch de Node, una cookie vacía. Ahí manda la cuenta, no el inglés de reserva
	// de i18n.From.
	//
	// VISTO EN ROJO (2026-12-14): con idiomaDelPerfil mirando solo si la cabecera o
	// la cookie existen, fallaron los cinco casos con «idioma "en"; quiero el de la
	// cuenta, de».
	t.Run("perfil: sin un idioma que el catálogo tenga manda la cuenta", func(t *testing.T) {
		cuenta := domain.User{Locale: "de"}
		casos := []struct {
			nombre, accept, cookie string
			conCookie              bool
		}{
			{nombre: "Accept-Language de un idioma sin catálogo", accept: "ca-ES,ca;q=0.9"},
			{nombre: "Accept-Language comodín", accept: "*"},
			{nombre: "cookie vacía", conCookie: true},
			{nombre: "cookie de un idioma sin catálogo", cookie: "tr", conCookie: true},
			{nombre: "cookie vacía y comodín", accept: "*", conCookie: true},
		}
		for _, c := range casos {
			r := httptest.NewRequest(http.MethodGet, "/", http.NoBody)
			if c.accept != "" {
				r.Header.Set("Accept-Language", c.accept)
			}
			if c.conCookie {
				r.AddCookie(&http.Cookie{Name: i18n.CookieName, Value: c.cookie})
			}
			if got := idiomaDelPerfil(r, cuenta); got != "de" {
				t.Errorf("%s: idioma %q; quiero el de la cuenta, de", c.nombre, got)
			}
		}
	})
}
