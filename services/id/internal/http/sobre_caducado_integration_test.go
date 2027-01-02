// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

package http

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/url"
	"reflect"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/recoverywrap"
	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/services/id/internal/domain"
	"git.sytue.eu/sytue/one/services/id/internal/store"
)

// sobreSinArgon cierra un sobre válido con una KEK fija: el servidor no puede
// abrirlo ni lo intenta, así que aquí no hace falta derivarla de la contraseña
// (sobreDe lo hace con Argon2id, que cuesta segundos por sobre).
func sobreSinArgon(t *testing.T, kind, userID, cred string, kdf recoverywrap.KDF, key []byte) recoverywrap.Envelope {
	t.Helper()
	if kind == recoverywrap.KindPasskey {
		kdf = recoverywrap.KDF{Alg: recoverywrap.AlgPasskeyPRF, PRFSalt: recoverywrap.PasskeyPRFInput}
	}
	e, err := recoverywrap.SealEnvelope(bytes.Repeat([]byte{5}, 32), kind, userID, cred, kdf, key, nil)
	if err != nil {
		t.Fatal(err)
	}
	return e
}

// «Olvidé mi contraseña», el reset de administración y cambiarla sin que el
// navegador vuelva a cerrar el sobre dejan el sobre de contraseña de la clave de
// desbloqueo cerrado con la de antes. Desde la mig 0135 queda marcado caducado, sin
// borrarse, y deja de contar como forma de abrir la clave: la única passkey con
// sobre pasa a ser la última (`last_unlock_way`), aunque la cuenta tenga otra sin
// él. Volver a cerrarlo con la nueva (el relevo, o el cambio desde «Mi cuenta» con
// su sobre) quita la marca. Las salidas del candado nativo no cambian: deciden con
// la huella, que el sobre caducado conserva.
func TestRestablecerLaContrasenaCaducaSuSobreYLaPasskeyPasaASerLaUltima(t *testing.T) {
	t.Parallel()
	l := newLiveServer(t)
	org, admin := l.seedOrgAdmin(t, "acme")
	adminTok := l.token(t, admin.ID, org.Slug, []string{"admin"})
	ana := l.addMember(t, org, "ana@acme.test", domain.RoleMember)
	anaTok := l.token(t, ana.ID, org.Slug, []string{"member"})

	key, err := recoverywrap.NewUnlockKey()
	if err != nil {
		t.Fatal(err)
	}
	kdf := l.salDe(t, ana.Email)
	for _, cred := range []string{"llave-con-prf", "llave-sin-prf"} {
		if err := l.st.InsertCredential(l.ctx, nil, domain.WebAuthnCredential{UserID: ana.ID, CredID: []byte(cred), PublicKey: []byte{1}, Name: cred}); err != nil {
			t.Fatal(err)
		}
	}
	conPRF := b64u.EncodeToString([]byte("llave-con-prf"))
	sinPRF := b64u.EncodeToString([]byte("llave-sin-prf"))
	for _, e := range []recoverywrap.Envelope{
		sobreSinArgon(t, recoverywrap.KindPassword, ana.ID, "", kdf, key),
		sobreSinArgon(t, recoverywrap.KindPasskey, ana.ID, conPRF, kdf, key),
	} {
		raw, _ := json.Marshal(e)
		if err := l.st.PutUnlockEnvelope(l.ctx, ana.ID, e.Kind, e.CredentialID, base64.StdEncoding.EncodeToString(e.Hint), raw, false, l.vigenciaDe(t, ana.ID, e.Kind)); err != nil {
			t.Fatal(err)
		}
	}

	caducado := func() bool {
		t.Helper()
		rows, err := l.st.UnlockEnvelopes(l.ctx, ana.ID)
		if err != nil {
			t.Fatal(err)
		}
		for _, r := range rows {
			if r.Kind == recoverywrap.KindPassword {
				return r.Caducado
			}
		}
		t.Fatal("el sobre de contraseña ya no está: se borró en vez de marcarse")
		return false
	}
	ultimas := func() map[string]any {
		t.Helper()
		rr, cuerpo := l.do(t, http.MethodGet, "/api/v1/webauthn/credentials?unlock_ways=1", anaTok, nil)
		if rr.Code != http.StatusOK {
			t.Fatalf("passkeys: %d %s", rr.Code, rr.Body)
		}
		out := map[string]any{}
		lista, _ := cuerpo["credentials"].([]any)
		for _, item := range lista {
			m, _ := item.(map[string]any)
			id, _ := m["credential_id"].(string)
			out[id] = m["last_unlock_way"]
		}
		return out
	}
	salidas := func() map[string]any {
		t.Helper()
		rr, cuerpo := l.do(t, http.MethodGet, "/api/v1/me/unlock-exits", anaTok, nil)
		if rr.Code != http.StatusOK {
			t.Fatalf("salidas del candado: %d %s", rr.Code, rr.Body)
		}
		return cuerpo
	}
	quiero := func(paso string, marcado, ultimaConPRF bool) {
		t.Helper()
		if got := caducado(); got != marcado {
			t.Fatalf("%s: caducado=%v, quiero %v", paso, got, marcado)
		}
		u := ultimas()
		if u[conPRF] != ultimaConPRF || u[sinPRF] != false {
			t.Fatalf("%s: last_unlock_way %v, quiero %v para la que tiene sobre y false para la otra", paso, u, ultimaConPRF)
		}
	}

	quiero("con la contraseña al día", false, false)
	antes := salidas()
	// Sin pedirlo, la lista no lee los sobres: es la que carga la portada del portal.
	if rr, cuerpo := l.do(t, http.MethodGet, "/api/v1/webauthn/credentials", anaTok, nil); rr.Code != http.StatusOK {
		t.Fatalf("passkeys sin unlock_ways: %d %s", rr.Code, rr.Body)
	} else if lista, _ := cuerpo["credentials"].([]any); len(lista) != 2 {
		t.Fatalf("passkeys sin unlock_ways: %v", cuerpo)
	} else {
		for _, item := range lista {
			if _, esta := item.(map[string]any)["last_unlock_way"]; esta {
				t.Fatalf("sin ?unlock_ways=1 la lista trae last_unlock_way: %v", item)
			}
		}
	}

	// Olvidé mi contraseña.
	token, hash, err := domain.NewResetToken(l.srv.resetKey)
	if err != nil {
		t.Fatal(err)
	}
	if err := l.st.InTx(l.ctx, func(q pg.Querier) error {
		return l.st.InsertResetToken(l.ctx, q, hash, ana.ID, time.Now().Add(30*time.Minute))
	}); err != nil {
		t.Fatal(err)
	}
	const tras = "contraseña-tras-olvidarla"
	if rr := l.postForm(t, "/reset-password", url.Values{"token": {token}, "new_password": {tras}, "confirm_password": {tras}}); rr.Code != http.StatusOK {
		t.Fatalf("restablecer: %d %s", rr.Code, rr.Body)
	}
	quiero("tras olvidarla", true, true)
	if despues := salidas(); !reflect.DeepEqual(despues, antes) {
		t.Fatalf("las salidas del candado cambiaron con el sobre caducado: %v, antes %v", despues, antes)
	}

	// El relevo del siguiente inicio de sesión, en un navegador con la clave, lo
	// vuelve a cerrar con la nueva.
	sess := l.sesionDesde(t, ana.ID, org.ID, 0, "pwd")
	nuevo := sobreSinArgon(t, recoverywrap.KindPassword, ana.ID, "", kdf, key)
	if rec := l.desbloqueoPeticion(t, http.MethodPut, "/e2e/envelopes", sess, map[string]any{"envelope": nuevo, "sub": ana.ID}); rec.Code != http.StatusNoContent {
		t.Fatalf("volver a cerrarlo: %d %s", rec.Code, rec.Body)
	}
	quiero("vuelto a cerrar en el relevo", false, false)

	// El reset de administración.
	const deAdmin = "contraseña-puesta-por-admin"
	if rr, _ := l.do(t, http.MethodPost, "/api/v1/admin/users/"+ana.ID+"/password", adminTok, map[string]string{"new_password": deAdmin}); rr.Code != http.StatusOK {
		t.Fatalf("reset de administración: %d %s", rr.Code, rr.Body)
	}
	quiero("tras el reset de administración", true, true)

	// Cambiarla sabiendo la actual, con el sobre que el navegador cerró con la nueva:
	// no queda marcado.
	const tercera = "tercera-contraseña-de-ana"
	if rr, _ := l.do(t, http.MethodPost, "/api/v1/me/password", anaTok, map[string]any{
		"current_password": deAdmin, "new_password": tercera, "unlock_envelope": nuevo,
	}); rr.Code != http.StatusOK {
		t.Fatalf("cambio con su sobre: %d %s", rr.Code, rr.Body)
	}
	quiero("cambiada sabiendo la actual, con el sobre nuevo", false, false)

	// Sabiendo la actual pero sin sobre (el navegador no pudo cerrarlo): el sobre
	// solo abre con la de antes, y queda marcado.
	if rr, _ := l.do(t, http.MethodPost, "/api/v1/me/password", anaTok, map[string]any{
		"current_password": tercera, "new_password": "cuarta-contraseña-de-ana",
	}); rr.Code != http.StatusOK {
		t.Fatalf("cambio sin sobre: %d %s", rr.Code, rr.Body)
	}
	quiero("cambiada sin sobre nuevo", true, true)
}

// vigenciaDe es la vigencia con la que se guarda a mano un sobre de `kind`: la
// contraseña que la cuenta tiene ahora, sin sesión; nil para el de una passkey.
func (l *liveServer) vigenciaDe(t *testing.T, userID, kind string) *store.VigenciaDeContrasena {
	t.Helper()
	if kind != recoverywrap.KindPassword {
		return nil
	}
	u, err := l.st.GetUserByID(l.ctx, userID)
	if err != nil {
		t.Fatal(err)
	}
	return &store.VigenciaDeContrasena{Hash: u.PasswordHash}
}
