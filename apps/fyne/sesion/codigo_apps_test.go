// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package sesion

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// ficherosDeApp son los ficheros, sin pruebas, que montan la app `app` (el nombre de su
// `cmd`): los de `cmd/<app>` y, si su cableado ya se ha sacado a una sección importable
// (`apps/fyne/conjunto`), los de `secciones/<app>`. Los guardianes que leen «el `main`
// de cada app» leen esto: mover lo de `cmd/<app>/main.go` a `secciones/<app>` no los
// deja mirando un `main` de una línea.
func ficherosDeApp(t *testing.T, app string) []string {
	t.Helper()
	var todos []string
	for _, dir := range []string{filepath.Join("..", "cmd", app), filepath.Join("..", "secciones", app)} {
		ficheros, err := filepath.Glob(filepath.Join(dir, "*.go"))
		if err != nil {
			t.Fatal(err)
		}
		for _, f := range ficheros {
			if !strings.HasSuffix(f, "_test.go") {
				todos = append(todos, f)
			}
		}
	}
	return todos
}

// codigoDeApp es el texto de ficherosDeApp, seguido.
func codigoDeApp(t *testing.T, app string) string {
	t.Helper()
	var todo strings.Builder
	for _, ruta := range ficherosDeApp(t, app) {
		texto, err := os.ReadFile(ruta)
		if err != nil {
			t.Fatal(err)
		}
		todo.Write(texto)
		todo.WriteByte('\n')
	}
	return todo.String()
}
