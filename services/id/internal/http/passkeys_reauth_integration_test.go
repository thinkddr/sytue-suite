// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

package http

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/services/id/internal/domain"
	"git.sytue.eu/sytue/one/services/id/internal/oidc"
)

// tokenDesde emite un access token de la suite identificado hace `hace`: es lo que
// reenvía el BFF de «Mi cuenta» con una sesión SSO de hace días.
func (l *liveServer) tokenDesde(t *testing.T, sub string, hace time.Duration) string {
	t.Helper()
	ahora := time.Now().UTC()
	raw, err := l.iss.IssueAccessToken(oidc.TokenClaims{
		Subject: sub, Audience: "sytue-console", Scope: "openid",
		AuthTime: ahora.Add(-hace), AMR: []string{"pwd"},
	}, ahora)
	if err != nil {
		t.Fatalf("IssueAccessToken: %v", err)
	}
	return raw
}

// pasarPorPasskeys llama a una ruta de passkeys de /account como el script de la
// tarjeta: fetch desde el propio origen, con la cookie de sesión.
func (l *liveServer) pasarPorPasskeys(t *testing.T, ruta string, sess *http.Cookie) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, ruta, strings.NewReader("{}"))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", l.srv.cfg.RPOrigins[0])
	req.AddCookie(sess)
	rec := httptest.NewRecorder()
	l.mux.ServeHTTP(rec, req)
	return rec
}

// Con una sesión vieja (robada, o un portátil desatendido) ni se da de alta una
// passkey ni se quita: alta por las dos vías (cookie y Bearer), baja por el
// formulario de /account y por la API (las dos con verjaPasskeys). Cada rechazo dice passkey_reauth, y el
// formulario vuelve a la tarjeta con la salida. Quien acaba de entrar pasa, sin que
// se le pida segundo factor: una llave sin PIN recién usada sirve para añadir otra.
//
// Sin ver en rojo aquí: necesita Postgres, que en este entorno no hay. La verja de
// los handlers con Bearer tiene prueba unitaria vista en rojo
// (TestAltaYBajaDePasskeyPidenIdentificacionReciente).
func TestPasskeysConIdentificacionViejaMandanAVolverAEntrar(t *testing.T) {
	t.Parallel()
	l := newLiveServer(t)
	u := l.mkUser(t, "vieja@id.test", "")
	vieja := l.sesionDesde(t, u.ID, "", 10*time.Minute, "pwd")

	if rec := l.pasarPorPasskeys(t, "/account/passkeys/begin", vieja); rec.Code != http.StatusForbidden || !strings.Contains(rec.Body.String(), "passkey_reauth") {
		t.Fatalf("begin con una sesión de hace diez minutos: %d %s", rec.Code, rec.Body)
	}
	// finish tiene el margen del alta (quince minutos): la ceremonia que empezó a
	// tiempo acaba aunque cruce la ventana de begin, y una sesión de hace veinte no.
	if rec := l.pasarPorPasskeys(t, "/account/passkeys/finish", l.sesionDesde(t, u.ID, "", 20*time.Minute, "pwd")); rec.Code != http.StatusForbidden || !strings.Contains(rec.Body.String(), "passkey_reauth") {
		t.Fatalf("finish con una sesión de hace veinte minutos: %d %s", rec.Code, rec.Body)
	}
	if rec := l.pasarPorPasskeys(t, "/account/passkeys/finish", l.sesionDesde(t, u.ID, "", 8*time.Minute, "pwd")); rec.Code == http.StatusForbidden {
		t.Fatalf("finish a los ocho minutos de entrar: %d %s, quiero que pase de la verja", rec.Code, rec.Body)
	}
	tokViejo := l.tokenDesde(t, u.ID, 10*time.Minute)
	if rr, _ := l.do(t, http.MethodPost, "/api/v1/webauthn/register/begin", tokViejo, map[string]any{}); rr.Code != http.StatusForbidden || !strings.Contains(rr.Body.String(), "passkey_reauth") {
		t.Fatalf("alta por la API con un token de hace diez minutos: %d %s", rr.Code, rr.Body)
	}

	// Una passkey ya registrada no se va con la sesión vieja, por ninguna de las dos vías.
	if err := l.st.InsertCredential(l.ctx, nil, domain.WebAuthnCredential{UserID: u.ID, CredID: []byte("cred-vieja"), PublicKey: []byte{1}, Name: "portátil"}); err != nil {
		t.Fatal(err)
	}
	creds, err := l.st.ListCredentialsForUser(l.ctx, u.ID)
	if err != nil || len(creds) != 1 {
		t.Fatalf("credenciales: %d %v", len(creds), err)
	}
	id := creds[0].ID
	form := url.Values{"credential_id": {id}}.Encode()
	req := httptest.NewRequest(http.MethodPost, "/account/passkeys/delete", strings.NewReader(form))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Sec-Fetch-Site", "same-origin")
	req.AddCookie(vieja)
	rec := httptest.NewRecorder()
	l.mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/account?pk=reauth#claves" {
		t.Fatalf("baja por el formulario con una sesión vieja: %d %q", rec.Code, rec.Header().Get("Location"))
	}
	if rr, _ := l.do(t, http.MethodDelete, "/api/v1/webauthn/credentials/"+id, tokViejo, nil); rr.Code != http.StatusForbidden || !strings.Contains(rr.Body.String(), "passkey_reauth") {
		t.Fatalf("baja por la API con un token viejo: %d %s", rr.Code, rr.Body)
	}
	if c, _ := l.st.ListCredentialsForUser(l.ctx, u.ID); len(c) != 1 {
		t.Fatalf("la sesión vieja quitó la passkey: quedan %d", len(c))
	}

	// La salida: volver a entrar. La tarjeta lo dice con el enlace al formulario.
	if err := l.st.SetMFAEnabled(l.ctx, nil, u.ID, true); err != nil {
		t.Fatal(err)
	}
	llaveSinPIN := l.sesionDesde(t, u.ID, "", time.Minute, "webauthn")
	if rec := l.pasarPorPasskeys(t, "/account/passkeys/begin", llaveSinPIN); rec.Code != http.StatusOK {
		t.Fatalf("alta recién entrada con una llave sin PIN: %d %s", rec.Code, rec.Body)
	}
	req = httptest.NewRequest(http.MethodGet, "/account?pk=reauth", http.NoBody)
	req.AddCookie(llaveSinPIN)
	rec = httptest.NewRecorder()
	l.mux.ServeHTTP(rec, req)
	if !strings.Contains(rec.Body.String(), `href="/login/?return_to=%2Faccount%23claves"`) {
		t.Fatalf("la tarjeta no ofrece volver a entrar tras passkey_reauth: %d", rec.Code)
	}
	if err := l.st.SetMFAEnabled(l.ctx, nil, u.ID, false); err != nil {
		t.Fatal(err)
	}
	// La cuenta no tiene contraseña: la última passkey es su única forma de entrar y no
	// se quita (passkey_only_way_in, D25), con identificación reciente o sin ella. Con
	// otra, la verja de la identificación es lo único que queda por pasar.
	if err := l.st.InsertCredential(l.ctx, nil, domain.WebAuthnCredential{UserID: u.ID, CredID: []byte("cred-otra"), PublicKey: []byte{1}, Name: "móvil"}); err != nil {
		t.Fatal(err)
	}
	if rr, _ := l.do(t, http.MethodDelete, "/api/v1/webauthn/credentials/"+id, l.tokenDesde(t, u.ID, time.Minute), nil); rr.Code != http.StatusNoContent {
		t.Fatalf("baja por la API recién entrada: %d %s", rr.Code, rr.Body)
	}
}
