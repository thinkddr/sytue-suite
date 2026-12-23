// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package comopython

import "testing"

// Los valores, de Python 3.13.
func TestReprComoPython(t *testing.T) {
	t.Parallel()
	for _, c := range [][2]string{
		{"a", `'a'`},
		{"it's", `"it's"`},
		{`dos "y" '`, `'dos "y" \''`},
		{"tab\there\nnl\\\\", `'tab\there\nnl\\\\'`},
		{"ñ€😀", `'ñ€😀'`},
		{"\x01\x7f\u0085\u00a0", `'\x01\x7f\x85\xa0'`},
		{"\u2028", `'\u2028'`},
	} {
		if got := Repr(c[0]); got != c[1] {
			t.Errorf("Repr(%q) = %s, Python: %s", c[0], got, c[1])
		}
	}
}

func TestRecortarComoStrip(t *testing.T) {
	t.Parallel()
	if got := Recortar(" \t\x1c\x1fa b\u0085\u00a0\u3000 "); got != "a b" {
		t.Errorf("Recortar = %q", got)
	}
}

func TestRutaComoPathlib(t *testing.T) {
	t.Parallel()
	for _, c := range [][2]string{
		{"", "."}, {".", "."}, {"a//b/", "a/b"}, {"./a/./b", "a/b"}, {"/a/../b/", "/a/../b"}, {"//x", "//x"}, {"///x", "/x"},
	} {
		if got := Ruta(c[0]); got != c[1] {
			t.Errorf("Ruta(%q) = %q, Python: %q", c[0], got, c[1])
		}
	}
}
