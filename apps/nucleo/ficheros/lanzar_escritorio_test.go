// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build (darwin || windows || linux) && !ios && !android

package ficheros

import (
	"errors"
	"os"
	"testing"
)

// TestUnaPruebaNoLanzaProgramasDelSistema: sin pedirlo, un `go test` no abre el visor ni el
// gestor de ficheros de quien usa el equipo. Lo que se intenta lanzar es este mismo binario
// sin ninguna prueba dentro, para que en rojo tampoco moleste a nadie.
func TestUnaPruebaNoLanzaProgramasDelSistema(t *testing.T) {
	if err := lanzar(os.Args[0], "-test.run=^$"); !errors.Is(err, ErrNoDisponible) {
		t.Fatalf("una prueba ha lanzado un programa del sistema: %v", err)
	}
}
