// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ics

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestEscapar(t *testing.T) {
	if got := Escapar("a\\b; c, d\r\ne\nf"); got != `a\\b\; c\, d\ne\nf` {
		t.Fatalf("escapado: %q", got)
	}
}

// TestPlegarNoParteLetras: ninguna línea pasa de 75 octetos, ninguna letra se corta y al
// desplegar sale lo mismo.
func TestPlegarNoParteLetras(t *testing.T) {
	largo := "SUMMARY:" + strings.Repeat("ñandú €", 40)
	plegada := Plegar(largo)
	for l := range strings.SplitSeq(plegada, "\r\n") {
		if len(l) > 75 || !utf8.ValidString(l) {
			t.Errorf("línea de %d octetos (UTF-8 válido: %v): %q", len(l), utf8.ValidString(l), l)
		}
	}
	if strings.ReplaceAll(plegada, "\r\n ", "") != largo {
		t.Error("al desplegarla no sale la línea de partida")
	}
	if Plegar("corta") != "corta" {
		t.Error("una línea corta no se toca")
	}
}
