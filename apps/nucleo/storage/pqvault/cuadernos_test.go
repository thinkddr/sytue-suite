// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pqvault

import (
	"bytes"
	"errors"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

var cuadernoDePrueba = NotebookKeyRef{ID: "11111111-2222-4333-8444-555555555555", Salt: "AAECAwQFBgcICQoLDA0ODw==", Iterations: 600_000}

// TestElNombreDeLaClaveEsElDeLaWeb: el mismo vector que `notebook-keys.test.ts`. Si uno de
// los dos cambia, lo que guarda la web no lo encuentra el nativo y al revés.
func TestElNombreDeLaClaveEsElDeLaWeb(t *testing.T) {
	t.Parallel()
	const quiero = "ec3de83722d59d5eff7d7fcaf279b923f94b5794a1638fd6df2f511d04c108d3"
	if got, err := cuadernoDePrueba.Name(); err != nil || got != quiero {
		t.Fatalf("nombre %q (%v), y el de la web es %q", got, err, quiero)
	}
	for _, mal := range []NotebookKeyRef{{}, {ID: "a", Salt: "b"}, {ID: "a\x00", Salt: "b", Iterations: 1}} {
		if _, err := mal.Name(); !errors.Is(err, storage.ErrRecord) {
			t.Errorf("%+v tiene nombre", mal)
		}
	}
}

// TestLaClaveDeUnCuadernoLlegaAOtroEquipo: la guarda uno y la lee otro que abre la bóveda
// con la misma clave de desbloqueo. Con otra contraseña (otra sal) no hay nada, y una clave
// guardada no se sustituye.
func TestLaClaveDeUnCuadernoLlegaAOtroEquipo(t *testing.T) {
	t.Parallel()
	scope := storage.Scope{Tenant: "acme", Subject: "persona-1", Product: "notes"}
	server, cfg := newFake(t, scope)
	cfg.Registry = nil
	uno, err := Open(t.Context(), withKey(cfg, unlockKey(1)))
	if err != nil {
		t.Fatal(err)
	}
	defer uno.Close()
	if len(server.Signing) != 0 {
		t.Fatal("Notepads no firma nada: su bóveda no registra clave de firma")
	}
	clave := bytes.Repeat([]byte{7}, 32)
	if err := uno.WriteNotebookKey(t.Context(), cuadernoDePrueba, clave); err != nil {
		t.Fatal(err)
	}
	if err := uno.WriteNotebookKey(t.Context(), cuadernoDePrueba, clave); err != nil {
		t.Fatalf("guardarla otra vez vale: %v", err)
	}
	if err := uno.WriteNotebookKey(t.Context(), cuadernoDePrueba, bytes.Repeat([]byte{8}, 32)); err == nil {
		t.Fatal("una clave guardada se sustituye por otra")
	}
	if err := uno.WriteNotebookKey(t.Context(), cuadernoDePrueba, clave[:16]); !errors.Is(err, storage.ErrRecord) {
		t.Fatalf("se guarda una clave de 16 bytes: %v", err)
	}

	otro, err := Open(t.Context(), withKey(cfg, unlockKey(1)))
	if err != nil {
		t.Fatal(err)
	}
	defer otro.Close()
	got, hay, err := otro.ReadNotebookKey(t.Context(), cuadernoDePrueba)
	if err != nil || !hay || !bytes.Equal(got, clave) {
		t.Fatalf("en el otro equipo: %x %v %v", got, hay, err)
	}
	otraContrasena := cuadernoDePrueba
	otraContrasena.Salt = "EBESExQVFhcYGRobHB0eHw=="
	if _, hay, err := otro.ReadNotebookKey(t.Context(), otraContrasena); hay || err != nil {
		t.Fatalf("con la contraseña cambiada sigue saliendo la de antes: %v %v", hay, err)
	}
}
