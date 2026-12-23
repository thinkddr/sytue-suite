// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Los «binarios» son ficheros de texto que nunca se ejecutan: el ejecutor se
// sustituye por un doble que dice qué versión contestaría cada uno.

func fixture(t *testing.T, ruta, contenido string, modo os.FileMode) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(ruta), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(ruta, []byte(contenido), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(ruta, modo); err != nil {
		t.Fatal(err)
	}
}

func base(t *testing.T) string {
	t.Helper()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestDejaElOpenSSLSoloParaEsteJob(t *testing.T) {
	dir := base(t)
	ruta := filepath.Join(dir, "existente", "openssl")
	fixture(t, ruta, "fixture", 0o700)
	env, path := filepath.Join(dir, "env"), filepath.Join(dir, "path")
	t.Setenv("GITHUB_ENV", env)
	t.Setenv("GITHUB_PATH", path)
	bien := func([]string, []string) (int, []byte, error) { return 0, []byte("OpenSSL 3.6.0 1 Oct 2025\r\n"), nil }
	var salida, errores bytes.Buffer
	if c := correr([]string{ruta}, bien, &salida, &errores); c != 0 ||
		salida.String() != "OpenSSL 3 existente validado y seleccionado únicamente para este job.\n" || errores.Len() != 0 {
		t.Fatalf("código %d\n%s%s", c, salida.String(), errores.String())
	}
	leer := func(f string) string {
		raw, err := os.ReadFile(f) //nolint:gosec // G304: fichero del directorio temporal.
		if err != nil {
			t.Fatal(err)
		}
		return string(raw)
	}
	if got := leer(env); got != "SYTUE_OPENSSL="+ruta+"\nOPENSSL_CONF="+os.DevNull+"\n" {
		t.Fatalf("GITHUB_ENV:\n%s", got)
	}
	if got := leer(path); got != filepath.Dir(ruta)+"\n" {
		t.Fatalf("GITHUB_PATH:\n%s", got)
	}
	// Sin los ficheros del job, o sin OpenSSL 3, el mismo error y nada escrito.
	for _, caso := range []struct {
		nombre     string
		candidatos []string
		sinEnv     bool
	}{{"sin openssl", nil, false}, {"sin GITHUB_ENV", []string{ruta}, true}} {
		t.Run(caso.nombre, func(t *testing.T) {
			if caso.sinEnv {
				t.Setenv("GITHUB_ENV", "")
			}
			var salida, errores bytes.Buffer
			if c := correr(caso.candidatos, bien, &salida, &errores); c != 1 || salida.Len() != 0 ||
				errores.String() != "::error::se requiere OpenSSL 3 existente y verificable para leer perfiles Apple.\n" {
				t.Fatalf("código %d\n%s%s", c, salida.String(), errores.String())
			}
			if strings.Count(leer(path), "\n") != 1 {
				t.Fatal("escribió en GITHUB_PATH tras fallar")
			}
		})
	}
}
