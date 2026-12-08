// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rc2

import (
	"bytes"
	"encoding/hex"
	"testing"
)

// Los vectores de RFC 2268 §5, todos: con la tabla o la expansión de la clave
// mal en un solo byte, no sale ninguno.
func TestVectoresDeLaRFC(t *testing.T) {
	casos := []struct {
		clave          string
		bits           int
		claro, cifrado string
	}{
		{"0000000000000000", 63, "0000000000000000", "ebb773f993278eff"},
		{"ffffffffffffffff", 64, "ffffffffffffffff", "278b27e42e2f0d49"},
		{"3000000000000000", 64, "1000000000000001", "30649edf9be7d2c2"},
		{"88", 64, "0000000000000000", "61a8a244adacccf0"},
		{"88bca90e90875a", 64, "0000000000000000", "6ccf4308974c267f"},
		{"88bca90e90875a7f0f79c384627bafb2", 64, "0000000000000000", "1a807d272bbe5db1"},
		{"88bca90e90875a7f0f79c384627bafb2", 128, "0000000000000000", "2269552ab0f85ca6"},
		{"88bca90e90875a7f0f79c384627bafb216f80a6f85920584c42fceb0be255daf1e", 129, "0000000000000000", "5b78d3a43dfff1f1"},
	}
	for _, c := range casos {
		clave, _ := hex.DecodeString(c.clave)
		claro, _ := hex.DecodeString(c.claro)
		cifrado, _ := hex.DecodeString(c.cifrado)
		b, err := New(clave, c.bits)
		if err != nil {
			t.Fatal(err)
		}
		out := make([]byte, BlockSize)
		b.Encrypt(out, claro)
		if !bytes.Equal(out, cifrado) {
			t.Errorf("clave %s/%d: cifra %x, quería %x", c.clave, c.bits, out, cifrado)
		}
		b.Decrypt(out, cifrado)
		if !bytes.Equal(out, claro) {
			t.Errorf("clave %s/%d: descifra %x, quería %x", c.clave, c.bits, out, claro)
		}
	}
}

func TestClavesFueraDeRango(t *testing.T) {
	if _, err := New(nil, 40); err == nil {
		t.Error("aceptó una clave vacía")
	}
	if _, err := New(make([]byte, 129), 40); err == nil {
		t.Error("aceptó una clave de 129 bytes")
	}
	if _, err := New([]byte{1}, 0); err == nil {
		t.Error("aceptó cero bits efectivos")
	}
}
