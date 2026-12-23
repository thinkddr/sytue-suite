// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"os"
	"testing"
)

// TestMain deja las pruebas sin las fuentes de la máquina: lo que pinta una
// fuente sin incrustar no puede depender de lo que tenga instalado el runner.
// Las que prueban las fuentes del sistema ponen sus propios ficheros.
func TestMain(m *testing.M) {
	rutasFuentesCJK = func(string) []string { return nil }
	directoriosFuentesSistema = func() []string { return nil }
	os.Exit(m.Run())
}
