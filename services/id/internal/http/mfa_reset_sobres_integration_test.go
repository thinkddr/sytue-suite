// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

package http

import (
	"bytes"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/recoverywrap"
	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/services/id/internal/domain"
)

// Restablecer el segundo factor (lo hace un admin cuando se pierde el móvil) borra
// las passkeys y, con ellas, sus sobres de la clave de desbloqueo, que el
// autenticador perdido sí podría abrir. Si eran los únicos, queda la lápida con la
// huella, como al quitarlas a mano: sin ninguna fila, el siguiente inicio de sesión
// creaba otra clave en silencio y las bóvedas de Drive y Mail dejaban de abrirse.
// Con el sobre de la contraseña al lado, los de passkey se van enteros.
//
// Sin ver en rojo aquí: necesita Postgres, que en este entorno no hay.
func TestRestablecerElSegundoFactorDejaLaHuellaDeLaClave(t *testing.T) {
	t.Parallel()
	l := newLiveServer(t)
	org, err := l.st.CreateOrg(l.ctx, nil, domain.Organization{Slug: "acme", Name: "Acme"})
	if err != nil {
		t.Fatal(err)
	}
	prf := recoverywrap.KDF{Alg: recoverywrap.AlgPasskeyPRF, PRFSalt: recoverywrap.PasskeyPRFInput}
	restablecer := func(userID string) {
		t.Helper()
		if err := l.st.InTx(l.ctx, func(q pg.Querier) error { return l.st.ResetUserMFA(l.ctx, q, org.ID, userID) }); err != nil {
			t.Fatal(err)
		}
	}
	conPasskeys := func(email string) (string, *http.Cookie, []byte) {
		t.Helper()
		sess := l.memberSession(t, email, org.ID)
		stored, err := l.st.GetSessionByToken(l.ctx, domain.HashToken(sess.Value))
		if err != nil {
			t.Fatal(err)
		}
		key, _ := recoverywrap.NewUnlockKey()
		for _, nombre := range []string{"portatil", "movil"} {
			if err := l.st.InsertCredential(l.ctx, nil, domain.WebAuthnCredential{UserID: stored.UserID, CredID: []byte("cred-" + nombre), PublicKey: []byte{1}, Name: nombre}); err != nil {
				t.Fatal(err)
			}
			cred := base64.RawURLEncoding.EncodeToString([]byte("cred-" + nombre))
			pk := sobreDe(t, recoverywrap.KindPasskey, stored.UserID, cred, prf, "", bytes.Repeat([]byte{7}, 32), key)
			if rec := l.desbloqueoPeticion(t, http.MethodPut, "/e2e/envelopes", sess, map[string]any{"envelope": pk}); rec.Code != http.StatusNoContent {
				t.Fatalf("sobre de %s: %d %s", nombre, rec.Code, rec.Body)
			}
		}
		return stored.UserID, sess, key
	}

	// Solo passkeys: queda una fila, la lápida, con la huella y sin nada que abrir.
	ana, _, key := conPasskeys("ana@acme.example")
	huella := base64.StdEncoding.EncodeToString(sobreDe(t, recoverywrap.KindPassword, ana, "", l.salDe(t, "ana@acme.example"), "x", nil, key).Hint)
	restablecer(ana)
	if c, _ := l.st.ListCredentialsForUser(l.ctx, ana); len(c) != 0 {
		t.Fatalf("quedan %d passkeys tras restablecer", len(c))
	}
	rows, _ := l.st.UnlockEnvelopes(l.ctx, ana)
	if len(rows) != 1 || rows[0].Hint != huella || string(rows[0].Envelope) != "{}" {
		t.Fatalf("tras restablecer con solo passkeys: %+v", rows)
	}
	_, sobres, h, err := l.srv.unlockKDF(httptest.NewRequest(http.MethodGet, "/", http.NoBody), ana)
	if err != nil || len(sobres) != 0 || h != huella {
		t.Fatalf("el relevo ve %d sobres y la huella %q (%v); quiero 0 y %q", len(sobres), h, err, huella)
	}

	// Con el sobre de la contraseña: ese se queda y los de passkey se van enteros.
	bea, sess, key := conPasskeys("bea@acme.example")
	pwd := sobreDe(t, recoverywrap.KindPassword, bea, "", l.salDe(t, "bea@acme.example"), "contraseña", nil, key)
	if rec := l.desbloqueoPeticion(t, http.MethodPut, "/e2e/envelopes", sess, map[string]any{"envelope": pwd}); rec.Code != http.StatusNoContent {
		t.Fatalf("sobre de la contraseña: %d %s", rec.Code, rec.Body)
	}
	restablecer(bea)
	rows, _ = l.st.UnlockEnvelopes(l.ctx, bea)
	if len(rows) != 1 || rows[0].Kind != recoverywrap.KindPassword || string(rows[0].Envelope) == "{}" {
		t.Fatalf("tras restablecer con contraseña y passkeys: %+v", rows)
	}
}
