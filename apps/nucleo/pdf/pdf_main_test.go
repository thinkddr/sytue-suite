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
//
// Y sin el reloj al comparar: con el detector de carreras y el runner ocupado, a los
// 15 segundos aún quedaban páginas por leer y salían menos cambios de los que hay (v4.1.3).
// La que prueba el plazo pone el suyo.
func TestMain(m *testing.M) {
	rutasFuentesCJK = func(string) []string { return nil }
	directoriosFuentesSistema = func() []string { return nil }
	plazoDeComparacion, plazoDeImagenes = 0, 0
	os.Exit(m.Run())
}
