// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

package http

import (
	"net/http"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/services/id/internal/domain"
)

// El segundo paso es lo que la cuenta tiene (D25): desactivar el TOTP con passkeys lo
// deja encendido, quitar la última passkey sin TOTP lo apaga y vuelve a bastar la
// contraseña, una cuenta sin contraseña ni SSO no se queda sin su última passkey, y a
// quien su organización le exige el segundo paso no se le apaga.
//
// Sin ver en rojo aquí: necesita Postgres, que en este entorno no hay. Lo que estas
// pruebas vigilan además de las unitarias es el SQL: que FactoresDe lea bien cada
// factor y que segundoPasoExigido encuentre la política. Las reglas tienen prueba
// unitaria vista en rojo (store.TestElSegundoPasoEsLoQueQueda, que es también el valor
// que se guarda; TestApagarElSegundoPasoQueLaOrganizacionExige;
// domain.TestExigeSegundoPaso).

// darPasskey registra una passkey a mano y enciende el segundo paso, como el alta.
func (l *liveServer) darPasskey(t *testing.T, userID, nombre string) string {
	t.Helper()
	if err := l.st.InsertCredential(l.ctx, nil, domain.WebAuthnCredential{
		UserID: userID, CredID: []byte("cred-" + nombre + "-" + userID), PublicKey: []byte("pk"),
		AAGUID: make([]byte, 16), SignCount: 1, Name: nombre,
	}); err != nil {
		t.Fatalf("InsertCredential: %v", err)
	}
	if err := l.st.SetMFAEnabled(l.ctx, nil, userID, true); err != nil {
		t.Fatalf("SetMFAEnabled: %v", err)
	}
	creds, err := l.st.ListCredentialsForUser(l.ctx, userID)
	if err != nil {
		t.Fatalf("ListCredentialsForUser: %v", err)
	}
	for _, c := range creds {
		if c.Name == nombre {
			return c.ID
		}
	}
	t.Fatalf("no aparece la passkey %q", nombre)
	return ""
}

func (l *liveServer) mfaDe(t *testing.T, userID string) bool {
	t.Helper()
	u, err := l.st.GetUserByID(l.ctx, userID)
	if err != nil {
		t.Fatalf("GetUserByID: %v", err)
	}
	return u.MFAEnabled
}

func TestDesactivarElTOTPConPasskeysDejaElSegundoPaso(t *testing.T) {
	t.Parallel()
	l := newLiveServer(t)
	u := l.mkUser(t, "totp-y-llave@id.test", "una-contraseña-123")
	l.darPasskey(t, u.ID, "portátil")
	if err := l.st.UpsertTOTPSecret(l.ctx, nil, u.ID, []byte("0123456789abcdef01234567"), true); err != nil {
		t.Fatalf("UpsertTOTPSecret: %v", err)
	}
	tok := l.tokenDesde(t, u.ID, 0)

	rr, out := l.do(t, http.MethodDelete, "/api/v1/me/mfa/totp", tok, map[string]string{"password": "una-contraseña-123"})
	if rr.Code != http.StatusOK || out["mfa_enabled"] != true {
		t.Fatalf("apagar el TOTP con una passkey: %d %s; quiero 200 con mfa_enabled=true", rr.Code, rr.Body)
	}
	if !l.mfaDe(t, u.ID) {
		t.Fatal("con la passkey, el segundo paso tenía que seguir encendido")
	}
	if _, err := l.st.GetTOTPSecret(l.ctx, u.ID); err == nil {
		t.Fatal("el TOTP tenía que borrarse")
	}
	// Ya sin TOTP, otra vez: el código propio, no el genérico.
	if rr, _ := l.do(t, http.MethodDelete, "/api/v1/me/mfa/totp", tok, map[string]string{"password": "una-contraseña-123"}); rr.Code != http.StatusConflict || !strings.Contains(rr.Body.String(), "totp_not_on") {
		t.Fatalf("apagar sin TOTP: %d %s; quiero 409 totp_not_on", rr.Code, rr.Body)
	}
}

func TestDesactivarElTOTPSinPasskeysApagaElSegundoPaso(t *testing.T) {
	t.Parallel()
	l := newLiveServer(t)
	u := l.mkUser(t, "solo-totp@id.test", "una-contraseña-123")
	if err := l.st.UpsertTOTPSecret(l.ctx, nil, u.ID, []byte("0123456789abcdef01234567"), true); err != nil {
		t.Fatalf("UpsertTOTPSecret: %v", err)
	}
	if err := l.st.SetMFAEnabled(l.ctx, nil, u.ID, true); err != nil {
		t.Fatalf("SetMFAEnabled: %v", err)
	}
	rr, out := l.do(t, http.MethodDelete, "/api/v1/me/mfa/totp", l.tokenDesde(t, u.ID, 0), map[string]string{"password": "una-contraseña-123"})
	if rr.Code != http.StatusOK || out["mfa_enabled"] != false || l.mfaDe(t, u.ID) {
		t.Fatalf("apagar el único factor: %d %s; quiero 200 con mfa_enabled=false", rr.Code, rr.Body)
	}
}

func TestQuitarLaUltimaPasskeyConContrasenaApagaElSegundoPaso(t *testing.T) {
	t.Parallel()
	l := newLiveServer(t)
	u := l.mkUser(t, "solo-llave@id.test", "una-contraseña-123")
	id := l.darPasskey(t, u.ID, "llave")
	tok := l.tokenDesde(t, u.ID, 0)

	if rr, me := l.do(t, http.MethodGet, "/api/v1/me", tok, nil); rr.Code != http.StatusOK || me["has_password"] != true {
		t.Fatalf("GET /me: %d has_password=%v; quiero true", rr.Code, me["has_password"])
	}
	if rr, _ := l.do(t, http.MethodDelete, "/api/v1/webauthn/credentials/"+id, tok, nil); rr.Code != http.StatusNoContent {
		t.Fatalf("quitar la última passkey con contraseña: %d %s; quiero 204", rr.Code, rr.Body)
	}
	if l.mfaDe(t, u.ID) {
		t.Fatal("sin TOTP ni passkeys, el segundo paso tenía que apagarse")
	}
}

func TestLaUltimaPasskeySinContrasenaNoSeQuita(t *testing.T) {
	t.Parallel()
	l := newLiveServer(t)
	u := l.mkUser(t, "sin-contraseña@id.test", "")
	primera := l.darPasskey(t, u.ID, "móvil")
	segunda := l.darPasskey(t, u.ID, "llave")
	tok := l.tokenDesde(t, u.ID, 0)

	if rr, me := l.do(t, http.MethodGet, "/api/v1/me", tok, nil); rr.Code != http.StatusOK || me["has_password"] != false {
		t.Fatalf("GET /me: %d has_password=%v; quiero false", rr.Code, me["has_password"])
	}
	// Con dos, una se va.
	if rr, _ := l.do(t, http.MethodDelete, "/api/v1/webauthn/credentials/"+primera, tok, nil); rr.Code != http.StatusNoContent {
		t.Fatalf("quitar una de dos: %d %s; quiero 204", rr.Code, rr.Body)
	}
	// La última, no: sin contraseña la cuenta se quedaría sin forma de entrar.
	rr, _ := l.do(t, http.MethodDelete, "/api/v1/webauthn/credentials/"+segunda, tok, nil)
	if rr.Code != http.StatusConflict || !strings.Contains(rr.Body.String(), "passkey_only_way_in") {
		t.Fatalf("quitar la última sin contraseña: %d %s; quiero 409 passkey_only_way_in", rr.Code, rr.Body)
	}
	if creds, _ := l.st.ListCredentialsForUser(l.ctx, u.ID); len(creds) != 1 {
		t.Fatalf("quedan %d passkeys; la negativa no tenía que borrar nada", len(creds))
	}
	if !l.mfaDe(t, u.ID) {
		t.Fatal("la negativa no tenía que tocar el segundo paso")
	}
}

// orgQueExigeElSegundoPaso crea una organización con una política require_mfa para
// todas las personas y mete a `u` en ella.
func (l *liveServer) orgQueExigeElSegundoPaso(t *testing.T, slug string, u domain.User) domain.Organization {
	t.Helper()
	org, err := l.st.CreateOrg(l.ctx, nil, domain.Organization{Slug: slug, Name: "Exige " + slug})
	if err != nil {
		t.Fatalf("CreateOrg: %v", err)
	}
	if err := l.st.UpsertMembership(l.ctx, nil, domain.Membership{OrgID: org.ID, UserID: u.ID, Role: domain.RoleMember}); err != nil {
		t.Fatalf("UpsertMembership: %v", err)
	}
	if _, err := l.st.CreateAccessPolicy(l.ctx, nil, domain.AccessPolicy{
		OrgID: org.ID, Name: "Exigir MFA", Enabled: true, Action: domain.AccessRequireMFA,
		StartMinute: -1, EndMinute: -1,
	}); err != nil {
		t.Fatalf("CreateAccessPolicy: %v", err)
	}
	return org
}

// Con una política require_mfa, el login deniega a quien no tiene el segundo paso, y
// antes de entrar no se puede dar de alta: ni la última passkey ni el TOTP sin passkeys
// se quitan (mfa_required_by_org). Lo que no lo apaga, sí: el TOTP con una passkey.
func TestLaOrganizacionQueExigeElSegundoPasoNoDejaApagarlo(t *testing.T) {
	t.Parallel()
	l := newLiveServer(t)
	llave := l.mkUser(t, "exigida-llave@id.test", "una-contraseña-123")
	id := l.darPasskey(t, llave.ID, "llave")
	l.orgQueExigeElSegundoPaso(t, "exige-llave", llave)
	tok := l.tokenDesde(t, llave.ID, 0)

	if rr, me := l.do(t, http.MethodGet, "/api/v1/me", tok, nil); rr.Code != http.StatusOK || me["mfa_required_by_org"] != true {
		t.Fatalf("GET /me: %d mfa_required_by_org=%v; quiero true", rr.Code, me["mfa_required_by_org"])
	}
	rr, _ := l.do(t, http.MethodDelete, "/api/v1/webauthn/credentials/"+id, tok, nil)
	if rr.Code != http.StatusConflict || !strings.Contains(rr.Body.String(), "mfa_required_by_org") {
		t.Fatalf("quitar la última passkey con la política: %d %s; quiero 409 mfa_required_by_org", rr.Code, rr.Body)
	}
	if creds, _ := l.st.ListCredentialsForUser(l.ctx, llave.ID); len(creds) != 1 || !l.mfaDe(t, llave.ID) {
		t.Fatalf("la negativa tenía que dejarlo todo como estaba: %d passkeys, mfa=%v", len(creds), l.mfaDe(t, llave.ID))
	}

	totp := l.mkUser(t, "exigida-totp@id.test", "una-contraseña-123")
	if err := l.st.UpsertTOTPSecret(l.ctx, nil, totp.ID, []byte("0123456789abcdef01234567"), true); err != nil {
		t.Fatalf("UpsertTOTPSecret: %v", err)
	}
	if err := l.st.SetMFAEnabled(l.ctx, nil, totp.ID, true); err != nil {
		t.Fatalf("SetMFAEnabled: %v", err)
	}
	l.orgQueExigeElSegundoPaso(t, "exige-totp", totp)
	tokTOTP := l.tokenDesde(t, totp.ID, 0)
	rr, _ = l.do(t, http.MethodDelete, "/api/v1/me/mfa/totp", tokTOTP, map[string]string{"password": "una-contraseña-123"})
	if rr.Code != http.StatusConflict || !strings.Contains(rr.Body.String(), "mfa_required_by_org") {
		t.Fatalf("desactivar el único TOTP con la política: %d %s; quiero 409 mfa_required_by_org", rr.Code, rr.Body)
	}
	if _, err := l.st.GetTOTPSecret(l.ctx, totp.ID); err != nil || !l.mfaDe(t, totp.ID) {
		t.Fatalf("la negativa tenía que dejar el TOTP y el segundo paso: %v, mfa=%v", err, l.mfaDe(t, totp.ID))
	}

	// Con una passkey, quitar el TOTP no apaga nada y se deja.
	l.darPasskey(t, totp.ID, "portátil")
	rr, out := l.do(t, http.MethodDelete, "/api/v1/me/mfa/totp", tokTOTP, map[string]string{"password": "una-contraseña-123"})
	if rr.Code != http.StatusOK || out["mfa_enabled"] != true {
		t.Fatalf("desactivar el TOTP con una passkey y la política: %d %s; quiero 200 con mfa_enabled=true", rr.Code, rr.Body)
	}
}

// Quien entra por el SSO de su organización tiene con qué entrar sin contraseña: su
// última passkey se quita, y el segundo paso se apaga si no tiene TOTP.
func TestConSSOLaUltimaPasskeySeQuita(t *testing.T) {
	t.Parallel()
	l := newLiveServer(t)
	u := l.mkUser(t, "federada@id.test", "")
	org, err := l.st.CreateOrg(l.ctx, nil, domain.Organization{Slug: "con-sso", Name: "Con SSO"})
	if err != nil {
		t.Fatalf("CreateOrg: %v", err)
	}
	if err := l.st.UpsertMembership(l.ctx, nil, domain.Membership{OrgID: org.ID, UserID: u.ID, Role: domain.RoleMember}); err != nil {
		t.Fatalf("UpsertMembership: %v", err)
	}
	p, err := l.st.CreateIdentityProvider(l.ctx, nil, domain.IdentityProvider{
		OrgID: org.ID, Type: "oidc", Name: "Corp IdP", Slug: "corp",
		Issuer: "https://idp.example", ClientID: "cliente", ClientSecret: "secreto",
		Scopes: "openid email", AuthorizationEndpoint: "https://idp.example/authorize",
		TokenEndpoint: "https://idp.example/token", JWKSURI: "https://idp.example/jwks",
		PKCE: true, Enabled: true,
	})
	if err != nil {
		t.Fatalf("CreateIdentityProvider: %v", err)
	}
	if err := l.st.LinkFederatedIdentity(l.ctx, nil, p.ID, "sub-federada", u.ID); err != nil {
		t.Fatalf("LinkFederatedIdentity: %v", err)
	}
	id := l.darPasskey(t, u.ID, "llave")

	if rr, _ := l.do(t, http.MethodDelete, "/api/v1/webauthn/credentials/"+id, l.tokenDesde(t, u.ID, 0), nil); rr.Code != http.StatusNoContent {
		t.Fatalf("quitar la última passkey con SSO: %d %s; quiero 204", rr.Code, rr.Body)
	}
	if l.mfaDe(t, u.ID) {
		t.Fatal("sin TOTP ni passkeys, el segundo paso tenía que apagarse")
	}
}
