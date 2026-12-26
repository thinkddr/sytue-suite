// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cms

import (
	"os"
	"path/filepath"
	"testing"
)

// FuzzInspectRecibida: ninguna firma que llegue de fuera hace caer al lector de
// CMS, ni el paso de BER a DER que va antes. Se lee o se rechaza con un error.
func FuzzInspectRecibida(f *testing.F) {
	for _, nombre := range []string{"eddsa-ed25519.p7s", "eddsa-ed448.p7s", "exponente-pss.p7s", "exponente-sha1.p7s"} {
		der, err := os.ReadFile(filepath.Join("testdata", nombre))
		if err != nil {
			f.Fatal(err)
		}
		f.Add(der)
	}
	// BER indefinido, anidado y con cadenas troceadas.
	f.Add([]byte{0x30, 0x80, 0x24, 0x80, 0x04, 0x01, 0x61, 0x04, 0x01, 0x62, 0x00, 0x00, 0x00, 0x00})
	contenido := []byte("contenido firmado")
	f.Fuzz(func(t *testing.T, der []byte) {
		if len(der) > 1<<16 {
			return
		}
		_, _ = berADer(der)
		_, _ = InspectRecibida(der, contenido)
		_, _, _ = InspectEncapsulatedRecibida(der, oidData)
	})
}
