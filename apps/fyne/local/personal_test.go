// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package local

import (
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/local/espacio"
)

func TestPersonalFusionaClavesSinPisarOtrasPantallas(t *testing.T) {
	esp, err := espacio.Abrir(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	appA := &App{Espacio: esp}
	appB := &App{Espacio: esp}

	p1 := appA.Personal()
	p2 := appA.Personal()
	if p1 != p2 {
		t.Fatal("Personal() debe reutilizar la misma instancia por App")
	}
	p3 := appB.Personal()

	p1.Poner("tsa", "https://tsa.example")
	p3.Poner("erp", "acme")

	if got := p1.Leer("erp"); got != "acme" {
		t.Fatalf("p1 no ve la clave escrita por otra app: %q", got)
	}
	if got := p3.Leer("tsa"); got != "https://tsa.example" {
		t.Fatalf("p3 pisó o perdió la clave de p1: %q", got)
	}
}
