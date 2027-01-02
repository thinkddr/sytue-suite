// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

package http

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/services/id/internal/domain"
	"git.sytue.eu/sytue/one/services/id/internal/totp"
)

// cuentaSSO crea una cuenta sin contraseña enlazada al proveedor de identidad,
// habilitado, de una organización: la que entra por el SSO.
func (l *liveServer) cuentaSSO(t *testing.T, email, slug string) domain.User {
	t.Helper()
	u := l.mkUser(t, email, "")
	org, err := l.st.CreateOrg(l.ctx, nil, domain.Organization{Slug: slug, Name: slug})
	if err != nil {
		t.Fatalf("CreateOrg: %v", err)
	}
	if err := l.st.UpsertMembership(l.ctx, nil, domain.Membership{OrgID: org.ID, UserID: u.ID, Role: domain.RoleMember}); err != nil {
		t.Fatalf("UpsertMembership: %v", err)
	}
	p, err := l.st.CreateIdentityProvider(l.ctx, nil, domain.IdentityProvider{
		OrgID: org.ID, Type: "oidc", Name: "IdP " + slug, Slug: slug,
		Issuer: "https://" + slug + ".example", ClientID: "cliente", ClientSecret: "secreto",
		Scopes: "openid email", AuthorizationEndpoint: "https://" + slug + ".example/authorize",
		TokenEndpoint: "https://" + slug + ".example/token", JWKSURI: "https://" + slug + ".example/jwks",
		PKCE: true, Enabled: true,
	})
	if err != nil {
		t.Fatalf("CreateIdentityProvider: %v", err)
	}
	if err := l.st.LinkFederatedIdentity(l.ctx, nil, p.ID, "sub-"+slug, u.ID); err != nil {
		t.Fatalf("LinkFederatedIdentity: %v", err)
	}
	return u
}

// altaDePasskey hace begin y finish desde la tarjeta de «Mi cuenta» (con la cookie),
// con una ceremonia falsa del autenticador, y devuelve lo que contesta finish.
func (l *liveServer) altaDePasskey(t *testing.T, userID, credID string) map[string]any {
	t.Helper()
	origen := l.srv.cfg.RPOrigins[0]
	pedir := func(ruta, cuerpo string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, ruta, strings.NewReader(cuerpo))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Origin", origen)
		req.AddCookie(l.cookieDeSesion(t, userID))
		rec := httptest.NewRecorder()
		l.mux.ServeHTTP(rec, req)
		return rec
	}
	rec := pedir("/account/passkeys/begin", "{}")
	if rec.Code != http.StatusOK {
		t.Fatalf("begin: %d %s", rec.Code, rec.Body)
	}
	var opts struct {
		Challenge string `json:"challenge"`
		RP        struct {
			ID string `json:"id"`
		} `json:"rp"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &opts); err != nil {
		t.Fatalf("opciones: %v", err)
	}
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	id := []byte(credID)
	authData := authDataConCredencial(t, opts.RP.ID, id, coseES256Test(t, &priv.PublicKey))
	clientData := []byte(`{"type":"webauthn.create","challenge":"` + opts.Challenge + `","origin":"` + origen + `"}`)
	b64 := base64.RawURLEncoding.EncodeToString
	cuerpo, _ := json.Marshal(map[string]string{
		"id": b64(id), "rawId": b64(id), "type": "public-key", "name": credID,
		"attestationObject": b64(attestationNone(authData)), "clientDataJSON": b64(clientData),
	})
	rec = pedir("/account/passkeys/finish", string(cuerpo))
	if rec.Code != http.StatusCreated {
		t.Fatalf("finish: %d %s", rec.Code, rec.Body)
	}
	var out map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("finish ilegible: %v", err)
	}
	return out
}

// D4: la primera passkey de una cuenta SSO le da diez códigos de recuperación, una
// vez y en la misma respuesta; la segunda no da otros (invalidarían los guardados), y
// una cuenta con contraseña no los recibe por la passkey.
//
// Sin ver en rojo aquí: necesita Postgres, que en este entorno no hay. La regla tiene
// su prueba unitaria vista en rojo (TestCodigosConLaPrimeraPasskey).
func TestLaPrimeraPasskeyDeUnaCuentaSSODaCodigos(t *testing.T) {
	t.Parallel()
	l := newLiveServer(t)
	u := l.cuentaSSO(t, "sso-codigos@id.test", "corp-codigos")

	out := l.altaDePasskey(t, u.ID, "primera-passkey-sso")
	codigos, _ := out["recovery_codes"].([]any)
	if len(codigos) != 10 {
		t.Fatalf("la primera passkey de una cuenta SSO: recovery_codes = %v, quiero diez", out["recovery_codes"])
	}
	if n, err := l.st.CountRecoveryCodes(l.ctx, u.ID); err != nil || n != 10 {
		t.Fatalf("códigos guardados = %d (%v), quiero 10", n, err)
	}
	// El paso del segundo factor los acepta: es lo que normaliza /login/mfa.
	primero, _ := codigos[0].(string)
	if domain.NormalizeRecoveryCode(primero) == "" {
		t.Fatalf("el código %q no es de la forma que acepta el segundo paso", primero)
	}

	out = l.altaDePasskey(t, u.ID, "segunda-passkey-sso")
	if _, hay := out["recovery_codes"]; hay {
		t.Fatalf("la segunda passkey dio códigos otra vez: %v", out)
	}
	if n, _ := l.st.CountRecoveryCodes(l.ctx, u.ID); n != 10 {
		t.Fatalf("tras la segunda passkey quedan %d códigos, quiero los 10 de la primera", n)
	}

	conContrasena := l.mkUser(t, "pwd-codigos@id.test", "una-contraseña-123")
	if out := l.altaDePasskey(t, conContrasena.ID, "passkey-con-pwd"); out["recovery_codes"] != nil {
		t.Fatalf("una cuenta con contraseña recibió códigos con su passkey: %v", out)
	}
	if n, _ := l.st.CountRecoveryCodes(l.ctx, conContrasena.ID); n != 0 {
		t.Fatalf("una cuenta con contraseña tiene %d códigos sin haber activado el TOTP", n)
	}
}

// D4: GET /me/unlock-exits dice si la primera passkey crearía la clave de desbloqueo,
// con la misma regla que el aviso del puente (passkeyCreaLaPrimeraClave): sí a una
// cuenta sin contraseña y sin huella; no con contraseña. Y si la cuenta ya tiene
// passkeys, con las que «Iniciar sesión» sigue siendo una salida del candado. GET /me
// ya no lo trae: lo pide solo el candado nativo.
//
// Sin ver en rojo aquí: necesita Postgres, que en este entorno no hay. La regla tiene
// su prueba unitaria vista en rojo (TestSalidasDelCandado).
func TestUnlockExitsDiceSiLaPasskeyCreaLaClave(t *testing.T) {
	t.Parallel()
	l := newLiveServer(t)
	salidas := func(u domain.User) map[string]any {
		t.Helper()
		rr, out := l.do(t, http.MethodGet, "/api/v1/me/unlock-exits", l.tokenDesde(t, u.ID, 0), nil)
		if rr.Code != http.StatusOK {
			t.Fatalf("GET /me/unlock-exits de %s: %d %s", u.Email, rr.Code, rr.Body)
		}
		return out
	}
	sso := l.cuentaSSO(t, "sso-me@id.test", "corp-me")
	if out := salidas(sso); out["passkey_creates_unlock_key"] != true || out["has_passkeys"] != false {
		t.Fatalf("cuenta SSO sin clave ni passkeys: %v, quiero crea=true y sin passkeys", out)
	}
	// Una passkey dada de alta sin pasar por /e2e/passkey: sin sobre ni huella.
	l.altaDePasskey(t, sso.ID, "passkey-sin-sobre")
	if out := salidas(sso); out["passkey_creates_unlock_key"] != true || out["has_passkeys"] != true {
		t.Fatalf("cuenta SSO con una passkey sin sobre: %v, quiero crea=true y con passkeys", out)
	}
	pwd := l.mkUser(t, "pwd-me@id.test", "una-contraseña-123")
	if out := salidas(pwd); out["passkey_creates_unlock_key"] != false || out["has_passkeys"] != false {
		t.Fatalf("cuenta con contraseña: %v, quiero crea=false y sin passkeys", out)
	}
	if rr, out := l.do(t, http.MethodGet, "/api/v1/me", l.tokenDesde(t, sso.ID, 0), nil); rr.Code != http.StatusOK {
		t.Fatalf("GET /me: %d", rr.Code)
	} else if _, hay := out["passkey_creates_unlock_key"]; hay {
		t.Fatalf("GET /me sigue leyendo los sobres: %v", out)
	}
}

// activarTOTP da de alta y confirma la app de autenticación desde «Mi cuenta» (la
// API JSON del asistente) y devuelve lo que contesta la confirmación.
func (l *liveServer) activarTOTP(t *testing.T, userID string) map[string]any {
	t.Helper()
	token := l.tokenDesde(t, userID, 0)
	rr, out := l.do(t, http.MethodPost, "/api/v1/me/mfa/totp/enroll", token, nil)
	if rr.Code != http.StatusOK {
		t.Fatalf("enroll: %d %s", rr.Code, rr.Body)
	}
	b32, _ := out["secret"].(string)
	secreto, err := totp.DecodeSecret(b32)
	if err != nil {
		t.Fatal(err)
	}
	rr, out = l.do(t, http.MethodPost, "/api/v1/me/mfa/totp/confirm", token, map[string]string{"code": totp.Code(secreto, time.Now())})
	if rr.Code != http.StatusOK {
		t.Fatalf("confirm: %d %s", rr.Code, rr.Body)
	}
	return out
}

// D4: activar la app de autenticación después de la primera passkey de una cuenta
// SSO cambia sus códigos por un lote nuevo, y la respuesta lo dice
// (`replaced_recovery_codes`) para que el asistente avise de que los de la passkey
// ya no valen. Una cuenta sin códigos previos no recibe el aviso.
//
// Sin ver en rojo aquí: necesita Postgres, que en este entorno no hay. La respuesta
// tiene su prueba unitaria vista en rojo (TestActivarTOTPDiceQueSustituyeLosCodigos).
func TestActivarTOTPTrasLaPrimeraPasskeyAvisaDeLosCodigos(t *testing.T) {
	t.Parallel()
	l := newLiveServer(t)
	sso := l.cuentaSSO(t, "sso-totp@id.test", "corp-totp")
	if out := l.altaDePasskey(t, sso.ID, "passkey-antes-del-totp"); out["recovery_codes"] == nil {
		t.Fatalf("la primera passkey de la cuenta SSO no dio códigos: %v", out)
	}
	out := l.activarTOTP(t, sso.ID)
	if out["replaced_recovery_codes"] != true {
		t.Fatalf("el TOTP sustituye los códigos de la passkey sin decirlo: %v", out)
	}
	if codigos, _ := out["recovery_codes"].([]any); len(codigos) != 10 {
		t.Fatalf("recovery_codes = %v, quiero diez", out["recovery_codes"])
	}
	if n, _ := l.st.CountRecoveryCodes(l.ctx, sso.ID); n != 10 {
		t.Fatalf("quedan %d códigos, quiero solo los diez nuevos", n)
	}

	sinCodigos := l.mkUser(t, "pwd-totp@id.test", "una-contraseña-123")
	if out := l.activarTOTP(t, sinCodigos.ID); out["replaced_recovery_codes"] != nil {
		t.Fatalf("una cuenta sin códigos previos recibe el aviso de sustituirlos: %v", out)
	}
}
