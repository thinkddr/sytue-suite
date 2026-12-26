// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cms

import (
	"bytes"
	"encoding/asn1"
	"testing"
)

// TestTLVComoEncodingASN1: el largo en su forma más corta, de cualquier tamaño.
// El que se escribía a mano en el PDF paraba en tres bytes y, de 16 MiB en
// adelante, cortaba el largo sin avisar.
func TestTLVComoEncodingASN1(t *testing.T) {
	for _, n := range []int{0, 1, 0x7F, 0x80, 0xFF, 0x100, 0xFFFF, 0x10000, 1 << 24} {
		contenido := bytes.Repeat([]byte{0xAB}, n)
		quiere, err := asn1.Marshal(asn1.RawValue{Class: asn1.ClassUniversal, Tag: asn1.TagOctetString, Bytes: contenido})
		if err != nil {
			t.Fatalf("asn1.Marshal(%d): %v", n, err)
		}
		if got := TLV(0x04, contenido); !bytes.Equal(got, quiere) {
			t.Errorf("TLV de %d bytes: cabecera % x, quería % x", n, got[:min(len(got), 6)], quiere[:min(len(quiere), 6)])
		}
	}
}
