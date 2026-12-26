// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package loglines

import (
	"io"
	"slices"
	"strings"
	"testing"
	"testing/iotest"
)

func leer(t *testing.T, r io.Reader, tope int) []string {
	t.Helper()
	var out []string
	if err := Each(r, func(s string) bool { out = append(out, s); return tope <= 0 || len(out) < tope }); err != nil {
		t.Fatal(err)
	}
	return out
}

func TestEach(t *testing.T) {
	for in, quiero := range map[string][]string{
		"":              nil,
		"uno\ndos\n":    {"uno", "dos"},
		"uno\n\nsin":    {"uno", "", "sin"},
		"con retorno\r": {"con retorno\r"},
	} {
		if got := leer(t, strings.NewReader(in), 0); !slices.Equal(got, quiero) {
			t.Errorf("%q = %q", in, got)
		}
		if got := leer(t, iotest.OneByteReader(strings.NewReader(in)), 0); !slices.Equal(got, quiero) {
			t.Errorf("de uno en uno, %q = %q", in, got)
		}
	}
	if got := leer(t, strings.NewReader("a\nb\nc\n"), 2); !slices.Equal(got, []string{"a", "b"}) {
		t.Errorf("con tope = %q", got)
	}
}

// Una línea enorme se corta, se dice, y no se lleva por delante lo que viene detrás.
func TestUnaLineaEnormeNoTapaLasDemas(t *testing.T) {
	got := leer(t, strings.NewReader("antes\n"+strings.Repeat("ñ", 2*MaxLine)+"\ndespués\n"), 0)
	if len(got) != 3 || got[0] != "antes" || got[2] != "después" {
		t.Fatalf("%d líneas", len(got))
	}
	if !strings.HasSuffix(got[1], "ñ"+cutMark) || len(got[1]) > MaxLine+len(cutMark) {
		t.Errorf("la larga acaba en %q y mide %d", got[1][len(got[1])-40:], len(got[1]))
	}
}
