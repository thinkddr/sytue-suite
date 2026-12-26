// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ajustes

import (
	"testing"
)

func TestElCerrojoPideTiempoDeFondoHastaSoltarse(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	var pedidas, terminadas int
	AlSostenerCerrojo(func(string) func() {
		pedidas++
		return func() { terminadas++ }
	})
	t.Cleanup(func() { AlSostenerCerrojo(nil) })
	soltar, err := Cerrojo(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if pedidas != 1 || terminadas != 0 {
		t.Fatalf("con el cerrojo tomado: pedidas=%d terminadas=%d", pedidas, terminadas)
	}
	soltar()
	if terminadas != 1 {
		t.Fatalf("soltado el cerrojo, la tarea de fondo sigue: %d", terminadas)
	}
	AlSostenerCerrojo(nil)
	soltar, err = Cerrojo(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	soltar()
	if pedidas != 1 {
		t.Fatal("sin gancho no se pide nada")
	}
}
