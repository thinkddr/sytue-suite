// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

package http

import (
	"encoding/base64"
	"encoding/json"
	"html"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/recoverywrap"
	"git.sytue.eu/sytue/one/services/id/internal/domain"
	"git.sytue.eu/sytue/one/services/id/internal/i18n"
)

// El formulario de /account quitaba una passkey de un clic, sin el aviso de los datos
// cifrados que da «Mi cuenta». Ahora el botón lleva a la confirmación (GET), que
// avisa si esa passkey es lo último que abre la clave de desbloqueo, y solo el POST
// con confirm=1 la quita; sin él, vuelve a la confirmación. Es lo que manda una
// pestaña que tenga abierta la /account de antes.
//
// El caso es el de D25: tras restablecer la contraseña, su sobre queda caducado (mig
// 0135) y lo único que abre la clave es la passkey con sobre, aunque la cuenta tenga
// otra sin él.
//
// Sin ver en rojo: necesita Postgres, que en este entorno no hay. Las piezas tienen
// prueba unitaria vista en rojo (account_passkeys_confirmar_test.go).
func TestQuitarUnaPasskeyPorElFormularioPideConfirmarlaConElAviso(t *testing.T) {
	t.Parallel()
	l := newLiveServer(t)
	u := l.mkUser(t, "confirma@id.test", "contrasena-de-prueba-1")
	for _, cred := range []string{"llave-con-sobre", "llave-sin-sobre"} {
		if err := l.st.InsertCredential(l.ctx, nil, domain.WebAuthnCredential{UserID: u.ID, CredID: []byte(cred), PublicKey: []byte{1}, Name: cred}); err != nil {
			t.Fatal(err)
		}
	}
	ids := map[string]string{}
	creds, err := l.st.ListCredentialsForUser(l.ctx, u.ID)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range creds {
		ids[c.Name] = c.ID
	}

	key, err := recoverywrap.NewUnlockKey()
	if err != nil {
		t.Fatal(err)
	}
	kdf := l.salDe(t, u.Email)
	for _, e := range []recoverywrap.Envelope{
		sobreSinArgon(t, recoverywrap.KindPassword, u.ID, "", kdf, key),
		sobreSinArgon(t, recoverywrap.KindPasskey, u.ID, b64u.EncodeToString([]byte("llave-con-sobre")), kdf, key),
	} {
		raw, _ := json.Marshal(e)
		if err := l.st.PutUnlockEnvelope(l.ctx, u.ID, e.Kind, e.CredentialID, base64.StdEncoding.EncodeToString(e.Hint), raw, false, l.vigenciaDe(t, u.ID, e.Kind)); err != nil {
			t.Fatal(err)
		}
	}
	// Restablecerla (como «olvidé mi contraseña») deja su sobre caducado.
	hash, err := domain.HashPassword("contrasena-de-prueba-2")
	if err != nil {
		t.Fatal(err)
	}
	if err := l.st.SetPassword(l.ctx, nil, u.ID, hash); err != nil {
		t.Fatal(err)
	}

	fresca := l.sesionDesde(t, u.ID, "", time.Minute, "pwd")
	pedir := func(metodo, ruta string, form url.Values) *httptest.ResponseRecorder {
		t.Helper()
		var cuerpo *strings.Reader
		if form != nil {
			cuerpo = strings.NewReader(form.Encode())
		} else {
			cuerpo = strings.NewReader("")
		}
		req := httptest.NewRequest(metodo, ruta, cuerpo)
		if form != nil {
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		}
		req.Header.Set("Sec-Fetch-Site", "same-origin")
		req.AddCookie(fresca)
		rec := httptest.NewRecorder()
		l.mux.ServeHTTP(rec, req)
		return rec
	}
	quedan := func() int {
		t.Helper()
		c, err := l.st.ListCredentialsForUser(l.ctx, u.ID)
		if err != nil {
			t.Fatal(err)
		}
		return len(c)
	}
	aviso := html.EscapeString(i18n.T("en", "passkeys.last_unlocks"))

	// La lista ya no quita de un clic: su botón es un GET a la confirmación.
	if rec := pedir(http.MethodGet, "/account", nil); !strings.Contains(rec.Body.String(), `<form method="get" action="/account/passkeys/delete">`) {
		t.Fatalf("la lista de /account no lleva a la confirmación: %d", rec.Code)
	}

	// Un POST sin confirm=1 no quita nada: vuelve a la confirmación.
	conSobre := ids["llave-con-sobre"]
	rec := pedir(http.MethodPost, "/account/passkeys/delete", url.Values{"credential_id": {conSobre}})
	confirmacion := "/account/passkeys/delete?" + url.Values{"credential_id": {conSobre}}.Encode()
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != confirmacion {
		t.Fatalf("POST sin confirmar: %d %q, quiero 303 a %q", rec.Code, rec.Header().Get("Location"), confirmacion)
	}
	if n := quedan(); n != 2 {
		t.Fatalf("un POST sin confirmar quitó la passkey: quedan %d", n)
	}

	// La confirmación de la que tiene sobre avisa; la de la otra, no.
	rec = pedir(http.MethodGet, confirmacion, nil)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), aviso) || !strings.Contains(rec.Body.String(), `name="confirm" value="1"`) {
		t.Fatalf("la confirmación de la passkey que abre los datos: %d, sin el aviso o sin confirm=1: %s", rec.Code, rec.Body)
	}
	rec = pedir(http.MethodGet, "/account/passkeys/delete?credential_id="+ids["llave-sin-sobre"], nil)
	if rec.Code != http.StatusOK || strings.Contains(rec.Body.String(), aviso) {
		t.Fatalf("la confirmación de la passkey sin sobre: %d, y avisa de los datos cifrados: %s", rec.Code, rec.Body)
	}
	// Una que no es suya (o que ya no está) vuelve a la lista.
	if rec = pedir(http.MethodGet, "/account/passkeys/delete?credential_id=6f0e5c1a-1d2b-4f61-8a3e-0b7f2c9d4e15", nil); rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/account#claves" {
		t.Fatalf("confirmación de una passkey ajena: %d %q", rec.Code, rec.Header().Get("Location"))
	}

	// Confirmada, se quita.
	rec = pedir(http.MethodPost, "/account/passkeys/delete", url.Values{"credential_id": {conSobre}, "confirm": {"1"}})
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/account?pk=borrada#claves" {
		t.Fatalf("POST confirmado: %d %q", rec.Code, rec.Header().Get("Location"))
	}
	if n := quedan(); n != 1 {
		t.Fatalf("tras confirmar quedan %d passkeys, quiero 1", n)
	}
}

// La confirmación no pregunta lo que el POST va a negar: a quien su organización le
// exige el segundo paso y quita su última passkey sin aplicación de autenticación, la
// confirmación le decía «se desactivará el segundo paso y volverá a bastar tu
// contraseña», y al confirmar se negaba con ?pk=exigido. Ahora va derecha a esa
// negativa, y la última passkey de una cuenta sin contraseña ni SSO, a ?pk=ultima.
// Con otra passkey sí pregunta, y sin el aviso del segundo paso.
//
// Sin ver en rojo: necesita Postgres, que en este entorno no hay. La regla tiene prueba
// unitaria vista en rojo (TestLaConfirmacionDeQuitarDiceLoQueHaraElServidor).
func TestLaConfirmacionDeQuitarNoPreguntaLoQueSeVaANegar(t *testing.T) {
	t.Parallel()
	l := newLiveServer(t)
	confirmar := func(userID, credID string) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(http.MethodGet, "/account/passkeys/delete?"+url.Values{"credential_id": {credID}}.Encode(), http.NoBody)
		req.Header.Set("Sec-Fetch-Site", "same-origin")
		req.AddCookie(l.sesionDesde(t, userID, "", time.Minute, "pwd"))
		rec := httptest.NewRecorder()
		l.mux.ServeHTTP(rec, req)
		return rec
	}

	exigida := l.mkUser(t, "confirma-exigida@id.test", "una-contraseña-123")
	llave := l.darPasskey(t, exigida.ID, "llave")
	l.orgQueExigeElSegundoPaso(t, "confirma-exige", exigida)
	if rec := confirmar(exigida.ID, llave); rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/account?pk=exigido#claves" {
		t.Fatalf("la última passkey con el segundo paso exigido: %d %q; quiero 303 a /account?pk=exigido#claves\n%s",
			rec.Code, rec.Header().Get("Location"), rec.Body)
	}
	// Con otra passkey quitarla no apaga nada: pregunta, sin decir que se apaga.
	otra := l.darPasskey(t, exigida.ID, "portátil")
	apaga := html.EscapeString(strings.ReplaceAll(i18n.T("en", "passkeys.remove_last_confirm"), "{name}", "portátil"))
	if rec := confirmar(exigida.ID, otra); rec.Code != http.StatusOK || strings.Contains(rec.Body.String(), apaga) {
		t.Fatalf("una de dos passkeys con el segundo paso exigido: %d, o dice que se apaga\n%s", rec.Code, rec.Body)
	}

	sinNada := l.mkUser(t, "confirma-sin-nada@id.test", "")
	unica := l.darPasskey(t, sinNada.ID, "móvil")
	if rec := confirmar(sinNada.ID, unica); rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/account?pk=ultima#claves" {
		t.Fatalf("la única passkey sin contraseña ni SSO: %d %q; quiero 303 a /account?pk=ultima#claves",
			rec.Code, rec.Header().Get("Location"))
	}
	if creds, _ := l.st.ListCredentialsForUser(l.ctx, sinNada.ID); len(creds) != 1 {
		t.Fatalf("la confirmación quitó algo: quedan %d", len(creds))
	}
}
