// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package main

import "testing"

// Lo mismo que ident y valor de generar.py: con otros identificadores o comillas,
// Xcode abriría el mismo proyecto, pero --comprobar lo daría por distinto.
func TestIdentEsElDeGenerarPy(t *testing.T) {
	if got := ident("a", "b"); got != "A7E86136543B019D72468CEE" {
		t.Errorf("ident(a, b) = %s", got)
	}
	if got := ident("proyecto"); got != "7B6581EE30595C57D6133265" {
		t.Errorf("ident(proyecto) = %s", got)
	}
}

func TestValorEsElDeGenerarPy(t *testing.T) {
	casos := []struct {
		v      any
		quiero string
	}{
		{"Sytue", "Sytue"},
		{"a b", `"a b"`},
		{"", `""`},
		{"x\"y\\z\nw\tq", `"x\"y\\z\nw\tq"`},
		{"$(SRCROOT)/x", `"$(SRCROOT)/x"`},
		{"eu.sytue.rooms", "eu.sytue.rooms"},
		{"-", `"-"`},
		{3, "3"},
		{[]string{"a", "b c"}, "(\n\t\t\ta,\n\t\t\t\"b c\",\n\t\t)"},
		{map[string]any{"b": "1", "a": []string{"x"}}, "{\n\t\t\ta = (\n\t\t\t\tx,\n\t\t\t);\n\t\t\tb = 1;\n\t\t}"},
		{map[string]any{"isa": "PBXGroup", "children": []string{}, "name": "x+y"}, "{\n\t\t\tchildren = (\n\t\t\t);\n\t\t\tisa = PBXGroup;\n\t\t\tname = \"x+y\";\n\t\t}"},
	}
	for _, c := range casos {
		if got := valor(c.v, "\t\t"); got != c.quiero {
			t.Errorf("valor(%#v) = %q, quiero %q", c.v, got, c.quiero)
		}
	}
}
