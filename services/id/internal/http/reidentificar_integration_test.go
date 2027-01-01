// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

package http

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/services/id/internal/domain"
	"git.sytue.eu/sytue/one/services/id/internal/totp"
)

// pedirConSesion hace un GET con la cookie de sesión dada y devuelve la respuesta.
func (l *liveServer) pedirConSesion(t *testing.T, uri string, sess *http.Cookie) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, uri, http.NoBody)
	req.AddCookie(sess)
	rec := httptest.NewRecorder()
	l.mux.ServeHTTP(rec, req)
	return rec
}

// pasoDelSegundoFactor comprueba que la respuesta manda al formulario del código
// con su continuación, lo rellena con un código TOTP bueno y devuelve la cookie de
// la sesión que abre y a dónde lleva.
func (l *liveServer) pasoDelSegundoFactor(t *testing.T, rec *httptest.ResponseRecorder) (*http.Cookie, string) {
	t.Helper()
	paso, err := url.Parse(rec.Header().Get("Location"))
	if rec.Code != http.StatusFound || err != nil || paso.Path != "/login/" || paso.Query().Get("step_up") != "1" {
		t.Fatalf("quiero el paso del segundo factor: status=%d Location=%q", rec.Code, rec.Header().Get("Location"))
	}
	cont := cookieNamed(rec.Result().Cookies(), mfaCookieName)
	if cont == nil {
		t.Fatal("el paso del segundo factor no trae su continuación: el código correcto acabaría en «vuelve a iniciar sesión»")
	}
	volver := paso.Query().Get("return_to")
	rr := l.postFormRR(t, "/login/mfa", url.Values{
		"code": {totp.Code(secretoEnrolado, time.Now())}, "return_to": {volver},
	}, cont)
	nueva := cookieNamed(rr.Result().Cookies(), sessionCookieName)
	if rr.Code != http.StatusFound || nueva == nil || rr.Header().Get("Location") != volver {
		t.Fatalf("código bueno: status=%d Location=%q; quiero sesión y %q", rr.Code, rr.Header().Get("Location"), volver)
	}
	return nueva, volver
}

// La reidentificación de una cuenta que entra por el SSO de su organización y
// tiene segundo factor, contra PostgreSQL real (hallazgo 26): `max_age=0` con la
// sesión SSO vieja → /login/; la vuelta con una sesión SSO recién abierta → el
// paso del segundo factor; el código TOTP → la sesión con `mfa`; y esa sesión
// emite el código, sin volver a /login/ ni al paso. Sin `mfa_enabled`, la misma
// vuelta emite el código directamente, como antes.
// TestSSOConMFAPideElSegundoFactorAlReidentificarse lo cubre sin base de datos.
func TestReidentificarseConSSOYSegundoFactor(t *testing.T) {
	t.Parallel()
	l := newLiveServer(t)
	org, err := l.st.CreateOrg(l.ctx, nil, domain.Organization{Slug: "reauth-sso", Name: "Reauth SSO"})
	if err != nil {
		t.Fatalf("CreateOrg: %v", err)
	}
	pedida := "/oauth2/authorize?" + url.Values{
		"client_id":             {"sytue-contacts"},
		"redirect_uri":          {"https://contacts.sytue.eu/contacts/auth/callback"},
		"response_type":         {"code"},
		"scope":                 {"openid profile email offline_access"},
		"state":                 {"st-1"},
		"code_challenge":        {"E9Melhoa2OwvFrEMTJguCHaoeK1t8URWbuGJSstw-cM"},
		"code_challenge_method": {"S256"},
		"max_age":               {"0"},
	}.Encode()
	// vueltaDelLogin recorre el primer tramo: la sesión SSO vieja manda a /login/.
	vueltaDelLogin := func(u domain.User) string {
		t.Helper()
		rec := l.pedirConSesion(t, pedida, l.sesionDesde(t, u.ID, org.ID, time.Hour, "federated"))
		login, err := url.Parse(rec.Header().Get("Location"))
		if rec.Code != http.StatusFound || err != nil || login.Path != "/login/" {
			t.Fatalf("sesión SSO de hace una hora con max_age=0: Location=%q, quiero /login/", rec.Header().Get("Location"))
		}
		return login.Query().Get("return_to")
	}

	// Con segundo factor.
	u := caOrgUser(t, l, org, "sso-mfa@id.test")
	l.enrollMFA(t, u.ID)
	vuelta := vueltaDelLogin(u)
	// Vuelve del IdP de la organización: la sesión que abre el callback federado.
	rec := l.pedirConSesion(t, vuelta, l.sesionDesde(t, u.ID, org.ID, 0, "federated"))
	elevada, volver := l.pasoDelSegundoFactor(t, rec)
	sess, err := l.st.GetSessionByToken(l.ctx, domain.HashToken(elevada.Value))
	if err != nil || !slices.Contains(sess.AMR, "mfa") {
		t.Fatalf("la sesión tras el segundo factor: amr=%v err=%v; quiero «mfa»", sess.AMR, err)
	}
	rec = l.pedirConSesion(t, volver, elevada)
	if loc := rec.Header().Get("Location"); rec.Code != http.StatusFound || !strings.Contains(loc, "code=") {
		t.Fatalf("tras el segundo factor, la vuelta %q lleva a %q: quiero el código, no otro login ni otro paso", volver, loc)
	}

	// Sin segundo factor: la vuelta con la sesión SSO recién abierta emite el código.
	v := caOrgUser(t, l, org, "sso-sin-mfa@id.test")
	vuelta = vueltaDelLogin(v)
	rec = l.pedirConSesion(t, vuelta, l.sesionDesde(t, v.ID, org.ID, 0, "federated"))
	if loc := rec.Header().Get("Location"); rec.Code != http.StatusFound || !strings.Contains(loc, "code=") {
		t.Fatalf("sin MFA en la cuenta, la vuelta %q lleva a %q: quiero el código, como antes", vuelta, loc)
	}
}

// Borrar la cuenta entrando por SSO con segundo factor: la página ofrece volver a
// entrar con la marca; con la sesión vieja eso lleva a /login/ y vuelve con la
// marca; con la recién abierta, al paso del segundo factor; y tras el código la
// página deja borrar. Antes, volver a entrar por el SSO devolvía la misma página
// con el mismo «vuelve a entrar»: la cuenta no se podía borrar nunca.
func TestBorrarLaCuentaConSSOYSegundoFactor(t *testing.T) {
	t.Parallel()
	l := newLiveServer(t)
	org, err := l.st.CreateOrg(l.ctx, nil, domain.Organization{Slug: "borrar-sso", Name: "Borrar SSO"})
	if err != nil {
		t.Fatalf("CreateOrg: %v", err)
	}
	_ = l.addMember(t, org, "duena-sso@id.test", domain.RoleOwner)
	u := caOrgUser(t, l, org, "sso-se-va@id.test")
	l.enrollMFA(t, u.ID)
	conMarca := rutaBorrarCuenta + "?" + paramReidentificar + "=1"

	vieja := l.sesionDesde(t, u.ID, org.ID, time.Hour, "federated")
	rec := l.pedirConSesion(t, rutaBorrarCuenta, vieja)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `href="`+strings.ReplaceAll(conMarca, "&", "&amp;")+`"`) {
		t.Fatalf("la página de borrar con una sesión SSO vieja: status=%d; quiero el enlace %q", rec.Code, conMarca)
	}
	rec = l.pedirConSesion(t, conMarca, vieja)
	if loc := rec.Header().Get("Location"); rec.Code != http.StatusFound || loc != withReturnTo("/login/", conMarca) {
		t.Fatalf("con la sesión vieja, la marca lleva a %q; quiero %q", loc, withReturnTo("/login/", conMarca))
	}

	recien := l.sesionDesde(t, u.ID, org.ID, 0, "federated")
	rec = l.pedirConSesion(t, conMarca, recien)
	elevada, volver := l.pasoDelSegundoFactor(t, rec)
	if volver != conMarca {
		t.Fatalf("el paso del segundo factor vuelve a %q; quiero %q", volver, conMarca)
	}
	rec = l.pedirConSesion(t, volver, elevada)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `name="confirm"`) {
		t.Fatalf("tras el segundo factor, la página: status=%d Location=%q; quiero el formulario de borrar", rec.Code, rec.Header().Get("Location"))
	}
	if rr := l.borrar(t, elevada, "same-origin", url.Values{"confirm": {"sso-se-va@id.test"}}); rr.Code != http.StatusOK && rr.Code != http.StatusSeeOther {
		t.Fatalf("borrar tras el segundo factor: %d %s", rr.Code, rr.Body)
	}
	if s, propia := l.estado(t, u.ID); s != "deleted" || !propia {
		t.Fatalf("tras borrar, la cuenta está %q (propia=%v); quiero deleted por ella misma", s, propia)
	}
}
