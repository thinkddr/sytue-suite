// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package http

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/recoverywrap"
	"git.sytue.eu/sytue/one/services/id/internal/domain"
	"git.sytue.eu/sytue/one/services/id/internal/store"
)

// filaDeSobre cierra un sobre de verdad (para que pase Validate) y lo devuelve como
// fila del almacén. La KEK es aleatoria: aquí no se abre nada, solo se mira qué
// cuenta como forma de abrir la clave.
func filaDeSobre(t *testing.T, kind, cred string, key []byte, caducado bool) store.UnlockEnvelopeRow {
	t.Helper()
	kek := bytes.Repeat([]byte{9}, 32)
	kdf := recoverywrap.KDF{Alg: recoverywrap.AlgPasskeyPRF, PRFSalt: recoverywrap.PasskeyPRFInput}
	if kind == recoverywrap.KindPassword {
		kdf = recoverywrap.KDF{
			Alg: recoverywrap.AlgArgon2id, Memory: recoverywrap.DefaultMemoryKiB,
			Time: recoverywrap.DefaultTime, Threads: recoverywrap.DefaultThreads,
			Salt: bytes.Repeat([]byte{1}, 16),
		}
	}
	e, err := recoverywrap.SealEnvelope(kek, kind, "u", cred, kdf, key, nil)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(e)
	if err != nil {
		t.Fatal(err)
	}
	return store.UnlockEnvelopeRow{
		Kind: kind, CredentialID: cred, Hint: base64.StdEncoding.EncodeToString(e.Hint),
		Envelope: raw, Caducado: caducado,
	}
}

// Tras «olvidé mi contraseña» el sobre de contraseña sigue en su fila, pero cerrado
// con la contraseña de antes (mig 0135). Si lo único que abre la clave es entonces
// una passkey, esa es la última forma de abrirla aunque la cuenta tenga otras
// passkeys sin sobre: quitarla tiene que avisar. Antes el servidor no sabía nada de
// esto, y «Mi cuenta» solo avisaba al quitar la última passkey de la lista.
//
// VISTO EN ROJO (2026-12-14): con abreLaClave contando el sobre de contraseña caducado
// como bueno, «contraseña caducada y una passkey con sobre» y «contraseña caducada,
// una passkey con sobre y otra sin él» daban "" y no la passkey con sobre; y con
// ultimaQueAbre contando como forma de abrir una passkey sin sobre, el segundo de los
// dos (el único con esa otra passkey en la cuenta).
func TestUnSobreDeContrasenaCaducadoNoCuentaComoFormaDeAbrir(t *testing.T) {
	key, err := recoverywrap.NewUnlockKey()
	if err != nil {
		t.Fatal(err)
	}
	conSobre := b64u.EncodeToString([]byte("passkey-con-sobre"))
	segunda := b64u.EncodeToString([]byte("passkey-segunda"))
	ida := b64u.EncodeToString([]byte("passkey-que-ya-no-esta"))
	// La cuenta tiene una passkey o dos; la segunda, con sobre o sin él según el caso.
	una := []domain.WebAuthnCredential{{CredID: []byte("passkey-con-sobre")}}
	dos := []domain.WebAuthnCredential{{CredID: []byte("passkey-con-sobre")}, {CredID: []byte("passkey-segunda")}}
	contrasena := filaDeSobre(t, recoverywrap.KindPassword, "", key, false)
	caducada := filaDeSobre(t, recoverywrap.KindPassword, "", key, true)
	pk := filaDeSobre(t, recoverywrap.KindPasskey, conSobre, key, false)
	deLaSegunda := filaDeSobre(t, recoverywrap.KindPasskey, segunda, key, false)
	deLaQueSeFue := filaDeSobre(t, recoverywrap.KindPasskey, ida, key, false)
	lapida := store.UnlockEnvelopeRow{Kind: recoverywrap.KindPasskey, CredentialID: ida, Hint: pk.Hint, Envelope: []byte(`{}`)}

	for _, c := range []struct {
		nombre string
		filas  []store.UnlockEnvelopeRow
		creds  []domain.WebAuthnCredential
		quiero string
	}{
		{"la contraseña también abre", []store.UnlockEnvelopeRow{contrasena, pk}, una, ""},
		{"contraseña caducada y una passkey con sobre", []store.UnlockEnvelopeRow{caducada, pk}, una, conSobre},
		// La segunda passkey existe pero no tiene sobre: no abre la clave.
		{"contraseña caducada, una passkey con sobre y otra sin él", []store.UnlockEnvelopeRow{caducada, pk}, dos, conSobre},
		{"contraseña caducada y dos passkeys con sobre", []store.UnlockEnvelopeRow{caducada, pk, deLaSegunda}, dos, ""},
		{"la lápida de otra passkey no abre", []store.UnlockEnvelopeRow{lapida, pk}, una, conSobre},
		{"el sobre de una passkey que ya no está no abre", []store.UnlockEnvelopeRow{deLaQueSeFue, pk}, una, conSobre},
		{"solo la contraseña", []store.UnlockEnvelopeRow{contrasena}, dos, ""},
		{"solo la contraseña caducada: nada la abre", []store.UnlockEnvelopeRow{caducada}, dos, ""},
		{"sin sobres", nil, dos, ""},
	} {
		if got := ultimaQueAbre(c.filas, c.creds); got != c.quiero {
			t.Errorf("%s: %q, quiero %q", c.nombre, got, c.quiero)
		}
	}
}

// El relevo sigue recibiendo el sobre caducado: con él dice «tu contraseña cambió»
// (relay.js, `changed`) en vez de tratar a la persona como si su cuenta no tuviera
// sobre de contraseña. Y la sal sigue siendo la suya, para que el sobre que el relevo
// vuelva a cerrar con la contraseña nueva lleve la misma.
//
// VISTO EN ROJO (2026-12-14): con sobresDeLaPersona saltándose las filas caducadas,
// «sobres para el relevo: []».
func TestElRelevoSigueRecibiendoElSobreCaducado(t *testing.T) {
	key, err := recoverywrap.NewUnlockKey()
	if err != nil {
		t.Fatal(err)
	}
	s := &Server{unlockSaltKey: []byte("sal-del-servicio")}
	caducada := filaDeSobre(t, recoverywrap.KindPassword, "", key, true)
	kdf, sobres, huella := s.sobresDeLaPersona("u", []store.UnlockEnvelopeRow{caducada})
	if len(sobres) != 1 || sobres[0].Kind != recoverywrap.KindPassword {
		t.Fatalf("sobres para el relevo: %+v", sobres)
	}
	if huella != caducada.Hint || !bytes.Equal(kdf.Salt, bytes.Repeat([]byte{1}, 16)) {
		t.Fatalf("huella %q y sal %x: quiero las del sobre caducado", huella, kdf.Salt)
	}
}
