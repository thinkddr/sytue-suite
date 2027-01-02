// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

package http

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"html"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/services/id/internal/domain"
	"git.sytue.eu/sytue/one/services/id/internal/i18n"
)

// D20b de punta a punta: una cuenta con segundo factor y sin código TOTP que entró
// con una llave sin PIN (`webauthn` sin `mfa`). «Volver a entrar» de /account/delete
// (la marca) no manda al paso del segundo factor —solo ofrecería la misma llave y
// otra vuelta, sin fin—: la página explica qué falta. Los cableados se prueban sin
// base de datos en TestBorrarLaCuentaConLlaveSinPINExplicaQueFaltaYNoVaAlPaso.
func TestBorrarMiCuentaLlaveSinPINYSinCodigoExplicaQueFalta(t *testing.T) {
	t.Parallel()
	l := newLiveServer(t)
	org, err := l.st.CreateOrg(l.ctx, nil, domain.Organization{Slug: "acme-llave-sin-codigo", Name: "Acme"})
	if err != nil {
		t.Fatal(err)
	}
	_ = l.addMember(t, org, "duena-sin-codigo@id.test", domain.RoleOwner)
	u := caOrgUser(t, l, org, "llave-sin-codigo@id.test")
	if _, err := l.st.DB().Exec(l.ctx, `UPDATE users SET mfa_enabled = true WHERE id = $1`, u.ID); err != nil {
		t.Fatal(err)
	}
	c := l.sesionBorrado(t, u.ID, org.ID, time.Minute, "webauthn")
	rec := l.pedirConSesion(t, conReidentificar(rutaBorrarCuenta), c)
	loc := i18n.From(httptest.NewRequest(http.MethodGet, "/", http.NoBody))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), html.EscapeString(i18n.T(loc, "delete.reauth_verify"))) {
		t.Fatalf("llave sin PIN y sin código: %d Location=%q; quiero la página que explica qué falta", rec.Code, rec.Header().Get("Location"))
	}
	if cookieNamed(rec.Result().Cookies(), mfaCookieName) != nil {
		t.Fatal("abrió una continuación del paso del segundo factor: la vuelta daría vueltas sin fin")
	}
}

// D21 en el formulario de /account: con una sesión de hace diez minutos, crear una
// contraseña de aplicación vuelve a la tarjeta con su aviso y no crea nada; con una
// de hace un minuto, la crea. Los caminos de la API se prueban sin base de datos en
// TestCrearContrasenaDeAplicacionPideIdentificacionReciente.
func TestCrearContrasenaDeAplicacionDesdeMiCuentaPideIdentificacionReciente(t *testing.T) {
	t.Parallel()
	l := newLiveServer(t)
	org, err := l.st.CreateOrg(l.ctx, nil, domain.Organization{Slug: "acme-ap-reauth", Name: "Acme"})
	if err != nil {
		t.Fatal(err)
	}
	u := caOrgUser(t, l, org, "ap-reauth@id.test")
	vieja := l.sesionBorrado(t, u.ID, org.ID, 10*time.Minute, "pwd")
	rr := l.postFormRR(t, "/account/app-passwords", url.Values{"label": {"Thunderbird"}}, vieja)
	if rr.Code != http.StatusSeeOther || rr.Header().Get("Location") != "/account?sec="+secContrasenaAppVolverAEntrar+"#app-passwords" {
		t.Fatalf("sesión de hace diez minutos: %d Location=%q; quiero la tarjeta con su aviso", rr.Code, rr.Header().Get("Location"))
	}
	if lista, err := l.st.ListAppPasswords(l.ctx, u.ID); err != nil || len(lista) != 0 {
		t.Fatalf("sesión de hace diez minutos: hay %d contraseñas (%v)", len(lista), err)
	}
	reciente := l.sesionBorrado(t, u.ID, org.ID, time.Minute, "pwd")
	rr = l.postFormRR(t, "/account/app-passwords", url.Values{"label": {"Thunderbird"}}, reciente)
	if rr.Code != http.StatusOK {
		t.Fatalf("sesión de hace un minuto: %d", rr.Code)
	}
	if lista, err := l.st.ListAppPasswords(l.ctx, u.ID); err != nil || len(lista) != 1 {
		t.Fatalf("sesión de hace un minuto: hay %d contraseñas (%v)", len(lista), err)
	}
}

// D20c de punta a punta: quien trabaja en su SEGUNDA organización y da el segundo
// factor con una passkey sale del paso en esa organización, la de la continuación, y
// no en la primera de sus membresías. orgDeLaContinuacion se prueba sin base de
// datos en TestElPasoConPasskeyConservaLaOrganizacion.
func TestElPasoConPasskeySaleEnLaOrganizacionDeLaContinuacion(t *testing.T) {
	t.Parallel()
	l := newLiveServer(t)
	a, err := l.st.CreateOrg(l.ctx, nil, domain.Organization{Slug: "paso-org-a", Name: "A"})
	if err != nil {
		t.Fatal(err)
	}
	b, err := l.st.CreateOrg(l.ctx, nil, domain.Organization{Slug: "paso-org-b", Name: "B"})
	if err != nil {
		t.Fatal(err)
	}
	u := caOrgUser(t, l, a, "paso-org@id.test")
	if err := l.st.UpsertMembership(l.ctx, nil, domain.Membership{OrgID: b.ID, UserID: u.ID, Role: domain.RoleMember}); err != nil {
		t.Fatal(err)
	}
	l.enrollMFA(t, u.ID)
	mems, err := l.st.ListMembershipsForUser(l.ctx, u.ID)
	if err != nil || len(mems) != 2 {
		t.Fatalf("membresías: %v %v", mems, err)
	}
	otra := a.ID // la que NO es mems[0]: con mems[0] la prueba pasaría por casualidad
	if mems[0].OrgID == a.ID {
		otra = b.ID
	}

	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	credID := []byte("credential-paso-org-0001")
	if err := l.st.InsertCredential(l.ctx, nil, domain.WebAuthnCredential{
		UserID: u.ID, CredID: credID, PublicKey: coseKeyES256(t, &priv.PublicKey),
		Transports: []string{}, Name: "Passkey del paso",
	}); err != nil {
		t.Fatal(err)
	}

	// Una sesión SSO reciente en la otra organización pide el segundo factor para
	// borrar la cuenta: la continuación nace con esa organización.
	sso := l.sesionDesde(t, u.ID, otra, 0, "federated")
	rec := l.pedirConSesion(t, conReidentificar(rutaBorrarCuenta), sso)
	cont := cookieNamed(rec.Result().Cookies(), mfaCookieName)
	if rec.Code != http.StatusFound || cont == nil {
		t.Fatalf("quiero el paso del segundo factor con su continuación: %d %q", rec.Code, rec.Header().Get("Location"))
	}

	// El paso se da con la passkey.
	rr := l.postJSON(t, "/login/webauthn/begin", map[string]any{"email": "paso-org@id.test"})
	var opts struct {
		Challenge string `json:"challenge"`
	}
	if rr.Code != http.StatusOK || json.Unmarshal(rr.Body.Bytes(), &opts) != nil {
		t.Fatalf("begin: %d %s", rr.Code, rr.Body)
	}
	b64 := base64.RawURLEncoding.EncodeToString
	ad := buildAuthData(l.srv.cfg.RPID, 0x05, 1)
	cdj := []byte(`{"type":"webauthn.get","challenge":"` + opts.Challenge + `","origin":"` + itIssuer + `"}`)
	cuerpo, _ := json.Marshal(map[string]any{
		"id": b64(credID), "rawId": b64(credID), "type": "public-key",
		"response": map[string]any{
			"authenticatorData": b64(ad), "clientDataJSON": b64(cdj),
			"signature": b64(signAssertion(t, priv, ad, cdj)), "userHandle": b64([]byte(u.ID)),
		},
		"return_to": conReidentificar(rutaBorrarCuenta),
	})
	req := httptest.NewRequest(http.MethodPost, "/login/webauthn/finish", bytes.NewReader(cuerpo))
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(cont)
	fin := httptest.NewRecorder()
	l.mux.ServeHTTP(fin, req)
	nueva := cookieNamed(fin.Result().Cookies(), sessionCookieName)
	if fin.Code != http.StatusOK || nueva == nil {
		t.Fatalf("finish: %d %s", fin.Code, fin.Body)
	}
	sess, err := l.st.GetSessionByToken(l.ctx, domain.HashToken(nueva.Value))
	if err != nil || sess.OrgID != otra {
		t.Fatalf("la sesión del paso con passkey está en %q (%v); quiero la de la continuación, %q", sess.OrgID, err, otra)
	}
}
