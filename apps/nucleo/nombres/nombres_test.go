// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package nombres

import "testing"

func TestLimpio(t *testing.T) {
	for entrada, quiero := range map[string]string{
		"factura\u202Efdp.exe": "facturafdp.exe",
		"a\x00b\nc.txt":        "abc.txt",
		"\u2066x\u2069.pdf":    "x.pdf",
		"Informe año 2026.pdf": "Informe año 2026.pdf",
		"👍🏽.png":               "👍🏽.png",
	} {
		if got := Limpio(entrada); got != quiero {
			t.Errorf("Limpio(%q) = %q, quiero %q", entrada, got, quiero)
		}
	}
}

func TestEnWindows(t *testing.T) {
	for entrada, quiero := range map[string]string{
		"Acta 10:30?.txt": "Acta 10_30_.txt",
		"fin. ":           "fin__",
		"a/b\\c|d.txt":    "a_b_c_d.txt",
		"informe.v2.pdf":  "informe.v2.pdf",
		"...":             "...",
		"日本語.txt":         "日本語.txt",
	} {
		if got := EnWindows(entrada); got != quiero {
			t.Errorf("EnWindows(%q) = %q, quiero %q", entrada, got, quiero)
		}
	}
}
