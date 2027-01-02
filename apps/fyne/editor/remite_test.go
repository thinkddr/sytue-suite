// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package editor

import "testing"

// El remite es de quien escribe, y sin nadie dentro no se guarda.
func TestElRemite(t *testing.T) {
	antes := Personal
	t.Cleanup(func() { Personal = antes })
	Personal = nil
	FijarRemite("Sytue")
	if Remite() != "" {
		t.Error("sin almacén no hay remite")
	}
	alm := &almacenDePrueba{persona: "sub-ana", datos: map[string]string{}}
	Personal = alm
	FijarRemite("Sytue\n«Madrid»")
	if Remite() != "Sytue\n«Madrid»" {
		t.Errorf("guardado: %q", alm.Leer(claveRemite))
	}
	FijarRemite(" \n")
	if alm.Leer(claveRemite) != "" {
		t.Error("en blanco se olvida")
	}
	for _, roto := range []string{"{", "3", "null", `["a"]`} {
		alm.Poner(claveRemite, roto)
		if Remite() != "" {
			t.Errorf("lo guardado mal se tolera: %s", roto)
		}
	}
}
