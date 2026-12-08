// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cms

import (
	"bytes"
	"crypto/ecdsa"
	"errors"
	"os"
	"testing"
)

// TestFirmasBrainpoolDeOpenSSL lee lo que firma OpenSSL con una clave en cada curva
// Brainpool (`openssl cms -sign`, con la autoridad dentro): antes, x509 rechazaba
// el certificado del firmante y la firma salía ilegible.
func TestFirmasBrainpoolDeOpenSSL(t *testing.T) {
	contenido, err := os.ReadFile("../brainpool/testdata/contenido.txt")
	if err != nil {
		t.Fatal(err)
	}
	for _, curva := range []string{"256", "320", "384", "512"} {
		t.Run(curva, func(t *testing.T) {
			der, err := os.ReadFile("../brainpool/testdata/firma-p" + curva + ".p7s")
			if err != nil {
				t.Fatal(err)
			}
			sig, err := InspectRecibida(der, contenido)
			if err != nil {
				t.Fatalf("no se lee: %v", err)
			}
			k, ok := sig.Signer.PublicKey.(*ecdsa.PublicKey)
			if !ok || k.Curve.Params().Name != "brainpoolP"+curva+"r1" {
				t.Fatalf("clave %T", sig.Signer.PublicKey)
			}
			if len(sig.Certificates) != 2 || sig.ResumenDebil {
				t.Fatalf("%d certificados, débil %v", len(sig.Certificates), sig.ResumenDebil)
			}
			// Con otro contenido, el resumen no cuadra.
			otro := bytes.Replace(contenido, []byte("Brainpool"), []byte("brainpool"), 1)
			if _, err := InspectRecibida(der, otro); !errors.Is(err, ErrNoCorresponde) {
				t.Fatalf("otro contenido: %v", err)
			}
			// Y con la firma ECDSA cambiada, tampoco: la comprueba la curva.
			falsa := bytes.Clone(der)
			falsa[len(falsa)-10] ^= 1
			if _, err := InspectRecibida(falsa, contenido); !errors.Is(err, ErrNoCorresponde) {
				t.Fatalf("una firma alterada: %v", err)
			}
		})
	}
}
