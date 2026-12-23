// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func correr(args ...string) (int, string, string) {
	var salida, errores bytes.Buffer
	codigo := principal(args, &salida, &errores)
	return codigo, salida.String(), errores.String()
}

func TestUsoSinVenv(t *testing.T) {
	for _, args := range [][]string{nil, {""}, {"a", "b"}} {
		if codigo, salida, errores := correr(args...); codigo != 2 || salida != "" || errores != "uso: codemagic-altool <venv del job>\n" {
			t.Errorf("%q: código %d, salida %q, errores %q", args, codigo, salida, errores)
		}
	}
}

func TestSinLaCLIEnElVenvEsUnErrorDeGitHub(t *testing.T) {
	codigo, salida, errores := correr(t.TempDir())
	if codigo != 1 || salida != "" || errores != "::error::codemagic altool: No package metadata was found for codemagic-cli-tools\n" {
		t.Fatalf("código %d, salida %q, errores %q", codigo, salida, errores)
	}
}

func TestUnaFuenteDistintaNoSeModifica(t *testing.T) {
	venv := t.TempDir()
	sitio := filepath.Join(venv, "lib", "python3.13", "site-packages")
	for ruta, contenido := range map[string]string{
		"codemagic_cli_tools-0.73.3.dist-info/METADATA": "Name: codemagic-cli-tools\nVersion: 0.73.3\n",
		"codemagic/models/altool/altool.py":             "# otra fuente\n",
	} {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(sitio, ruta)), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(sitio, ruta), []byte(contenido), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	codigo, salida, errores := correr(venv)
	if codigo != 1 || salida != "" ||
		errores != "::error::codemagic altool: la fuente de altool no coincide con la huella revisada; no se modifica\n" {
		t.Fatalf("código %d, salida %q, errores %q", codigo, salida, errores)
	}
	if b, err := os.ReadFile(filepath.Join(sitio, "codemagic", "models", "altool", "altool.py")); err != nil || string(b) != "# otra fuente\n" {
		t.Fatalf("la fuente cambió: %q (%v)", b, err)
	}
}
