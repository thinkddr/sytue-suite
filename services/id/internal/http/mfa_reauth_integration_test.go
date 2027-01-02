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
	"git.sytue.eu/sytue/one/services/id/internal/totp"
)

// formularioDeCuenta manda un formulario de /account como el navegador desde la
// propia página: mismo origen y con la cookie de la sesión.
func (l *liveServer) formularioDeCuenta(t *testing.T, ruta string, campos url.Values, sess *http.Cookie) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, ruta, strings.NewReader(campos.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Sec-Fetch-Site", "same-origin")
	req.AddCookie(sess)
	rec := httptest.NewRecorder()
	l.mux.ServeHTTP(rec, req)
	return rec
}

const vueltaSegundoFactorViejo = "/account?sec=mfa_reauth#seguridad"

// Con una sesión vieja (robada, o un portátil desatendido) no se consigue un segundo
// factor nuevo: ni se activa un TOTP propio, ni se confirma el que la persona dejó a
// medias (la página de /account enseña su secreto a quien tenga la sesión), ni se
// sacan códigos de recuperación nuevos. Con cualquiera de los tres el paso del
// segundo factor de /login/mfa abría una sesión fresca con `mfa`, que es lo que
// piden registrar una passkey y empezar de cero. Por las dos vías: los formularios
// de /account y la API de «Mi cuenta». Y quien acaba de entrar pasa sin más.
//
// Sin ver en rojo aquí: necesita Postgres, que en este entorno no hay. La verja de
// la API tiene prueba unitaria vista en rojo
// (TestConseguirUnSegundoFactorPideIdentificacionReciente).
func TestConseguirUnSegundoFactorConSesionViejaMandaAVolverAEntrar(t *testing.T) {
	t.Parallel()
	l := newLiveServer(t)
	u := l.mkUser(t, "segundo-factor-viejo@id.test", "")

	// 1. Activar un TOTP propio, sin tener ninguno.
	vieja := l.sesionDesde(t, u.ID, "", 10*time.Minute, "pwd")
	if rec := l.formularioDeCuenta(t, "/account/mfa/totp/enroll", nil, vieja); rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != vueltaSegundoFactorViejo {
		t.Fatalf("enroll por el formulario con una sesión de hace diez minutos: %d %q", rec.Code, rec.Header().Get("Location"))
	}
	if _, err := l.st.GetPendingTOTPSecret(l.ctx, u.ID); err == nil {
		t.Fatal("la sesión vieja dejó un secreto TOTP pendiente")
	}
	tokViejo := l.tokenDesde(t, u.ID, 10*time.Minute)
	if rr, _ := l.do(t, http.MethodPost, "/api/v1/me/mfa/totp/enroll", tokViejo, map[string]any{}); rr.Code != http.StatusForbidden || !strings.Contains(rr.Body.String(), "mfa_reauth") {
		t.Fatalf("enroll por la API con un token de hace diez minutos: %d %s", rr.Code, rr.Body)
	}

	// 2. Confirmar el que la persona dejó a medias: su secreto está a la vista en
	// /account. Confirmar tiene margen (quince minutos), así que la vieja es de veinte.
	secreto, err := totp.GenerateSecret()
	if err != nil {
		t.Fatal(err)
	}
	if err := l.st.UpsertTOTPSecret(l.ctx, nil, u.ID, secreto, false); err != nil {
		t.Fatal(err)
	}
	muyVieja := l.sesionDesde(t, u.ID, "", 20*time.Minute, "pwd")
	codigo := url.Values{"code": {totp.Code(secreto, time.Now())}}
	if rec := l.formularioDeCuenta(t, "/account/mfa/totp/confirm", codigo, muyVieja); rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != vueltaSegundoFactorViejo {
		t.Fatalf("confirm por el formulario con una sesión de hace veinte minutos: %d %q", rec.Code, rec.Header().Get("Location"))
	}
	if rr, _ := l.do(t, http.MethodPost, "/api/v1/me/mfa/totp/confirm", l.tokenDesde(t, u.ID, 20*time.Minute), map[string]string{"code": totp.Code(secreto, time.Now())}); rr.Code != http.StatusForbidden || !strings.Contains(rr.Body.String(), "mfa_reauth") {
		t.Fatalf("confirm por la API con un token de hace veinte minutos: %d %s", rr.Code, rr.Body)
	}
	if _, err := l.st.GetTOTPSecret(l.ctx, u.ID); err == nil {
		t.Fatal("la sesión vieja confirmó el TOTP pendiente")
	}

	// La salida, y que el secreto pendiente sigue sirviendo: quien entra otra vez
	// confirma con el mismo código de su app, sin volver a escanear. Una sesión de
	// hace ocho minutos ya no empezaría el alta, pero sí la acaba.
	ruta, _, _ := strings.Cut(vueltaSegundoFactorViejo, "#")
	req := httptest.NewRequest(http.MethodGet, ruta, http.NoBody)
	req.AddCookie(vieja)
	rec := httptest.NewRecorder()
	l.mux.ServeHTTP(rec, req)
	if !strings.Contains(rec.Body.String(), `href="/login/?return_to=%2Faccount%23seguridad"`) {
		t.Fatalf("la tarjeta no ofrece volver a entrar tras mfa_reauth: %d", rec.Code)
	}
	acabando := l.sesionDesde(t, u.ID, "", 8*time.Minute, "pwd")
	if rec := l.formularioDeCuenta(t, "/account/mfa/totp/confirm", codigo, acabando); rec.Code != http.StatusOK {
		t.Fatalf("confirm por el formulario a los ocho minutos de entrar: %d %q", rec.Code, rec.Header().Get("Location"))
	}
	if _, err := l.st.GetTOTPSecret(l.ctx, u.ID); err != nil {
		t.Fatalf("el TOTP no quedó activo tras confirmarlo a tiempo: %v", err)
	}

	// 3. Códigos de recuperación nuevos, con el TOTP ya activo: los que hay siguen
	// siendo los que hay.
	antes, err := l.st.CountRecoveryCodes(l.ctx, u.ID)
	if err != nil || antes == 0 {
		t.Fatalf("códigos tras activar: %d %v", antes, err)
	}
	if err := l.st.InsertRecoveryCodes(l.ctx, nil, u.ID, []string{domain.HashToken("codigo-de-la-persona")}); err != nil {
		t.Fatal(err)
	}
	if rec := l.formularioDeCuenta(t, "/account/mfa/totp/recovery/regenerate", nil, vieja); rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != vueltaSegundoFactorViejo {
		t.Fatalf("regenerar por el formulario con una sesión vieja: %d %q", rec.Code, rec.Header().Get("Location"))
	}
	if rr, _ := l.do(t, http.MethodPost, "/api/v1/me/mfa/totp/recovery-codes", tokViejo, nil); rr.Code != http.StatusForbidden || !strings.Contains(rr.Body.String(), "mfa_reauth") {
		t.Fatalf("regenerar por la API con un token viejo: %d %s", rr.Code, rr.Body)
	}
	if n, _ := l.st.CountRecoveryCodes(l.ctx, u.ID); n != 1 {
		t.Fatalf("la sesión vieja cambió los códigos de recuperación: quedan %d, quiero el 1 de la persona", n)
	}

	// Quien acaba de entrar los saca sin más.
	recien := l.sesionDesde(t, u.ID, "", time.Minute, "pwd", "mfa")
	if rec := l.formularioDeCuenta(t, "/account/mfa/totp/recovery/regenerate", nil, recien); rec.Code != http.StatusOK {
		t.Fatalf("regenerar recién entrada: %d %q", rec.Code, rec.Header().Get("Location"))
	}
	if rr, _ := l.do(t, http.MethodPost, "/api/v1/me/mfa/totp/recovery-codes", l.tokenDesde(t, u.ID, time.Minute), nil); rr.Code != http.StatusOK {
		t.Fatalf("regenerar por la API recién entrada: %d %s", rr.Code, rr.Body)
	}
}

// La primera vez, sin segundo factor: quien acaba de entrar con la contraseña (o por
// SSO) lo activa por la API de «Mi cuenta» sin que se le pida nada más. Es la salida
// del `?mfa=required` de la consola: si esto pidiera algo que la cuenta no tiene,
// esa cuenta no podría entrar nunca en la consola.
//
// Sin ver en rojo aquí: necesita Postgres.
func TestActivarElPrimerSegundoFactorRecienEntrado(t *testing.T) {
	t.Parallel()
	l := newLiveServer(t)
	u := l.mkUser(t, "primer-factor@id.test", "")
	tok := l.tokenDesde(t, u.ID, time.Minute)
	rr, out := l.do(t, http.MethodPost, "/api/v1/me/mfa/totp/enroll", tok, map[string]any{})
	if rr.Code != http.StatusOK {
		t.Fatalf("enroll recién entrada: %d %s", rr.Code, rr.Body)
	}
	b32, _ := out["secret"].(string)
	secreto, err := totp.DecodeSecret(b32)
	if err != nil {
		t.Fatal(err)
	}
	if rr, _ := l.do(t, http.MethodPost, "/api/v1/me/mfa/totp/confirm", tok, map[string]string{"code": totp.Code(secreto, time.Now())}); rr.Code != http.StatusOK {
		t.Fatalf("confirm recién entrada: %d %s", rr.Code, rr.Body)
	}
}
