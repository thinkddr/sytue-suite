// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build darwin && !ios

package ficheros

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// TestUnaPruebaNoAbreLosSelectores: sin pedirlo, un `go test` no enseña ningún panel del
// Finder. El `osascript` del PATH es de mentira y solo deja constancia, para que en rojo
// tampoco moleste a nadie.
func TestUnaPruebaNoAbreLosSelectores(t *testing.T) {
	dir := t.TempDir()
	apunte := filepath.Join(dir, "apunte")
	if err := os.WriteFile(filepath.Join(dir, "osascript"), []byte("#!/bin/sh\n: > '"+apunte+"'\n"), 0o755); err != nil { //nolint:gosec // G306: tiene que poder ejecutarse
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	for nombre, abrir := range map[string]func() error{
		"Elegir":           func() error { _, err := Elegir(); return err },
		"ElegirConTipos":   func() error { _, err := ElegirConTipos("x", "pdf"); return err },
		"ElegirCarpeta":    func() error { _, err := ElegirCarpeta("x"); return err },
		"ElegirAplicacion": func() error { _, err := elegirAplicacion("x"); return err },
		"GuardarComo":      func() error { _, err := GuardarComo("x", "x", "pdf"); return err },
	} {
		if err := abrir(); !errors.Is(err, ErrNoDisponible) {
			t.Errorf("%s en una prueba da %v, no ErrNoDisponible", nombre, err)
		}
		if _, err := os.Stat(apunte); err == nil {
			t.Errorf("%s ha abierto el selector del sistema", nombre)
			_ = os.Remove(apunte)
		}
	}
}
