// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package openssl3

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"slices"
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

func nuncaEjecuta(t *testing.T) Ejecutor {
	return func(argv, _ []string) (int, []byte, error) {
		t.Fatalf("ejecutó un binario no confiable: %q", argv)
		return 0, nil, nil
	}
}

func TestRechazaLibreSSLYSeleccionaOpenSSL3SinInstalar(t *testing.T) {
	dir := base(t)
	primero := filepath.Join(dir, "sistema", "openssl")
	segundo := filepath.Join(dir, "existente", "openssl")
	for _, ruta := range []string{primero, segundo} {
		fixture(t, ruta, "fixture, no ejecutar", 0o700)
	}
	var llamadas [][]string
	var conf []string
	responder := func(argv, entorno []string) (int, []byte, error) {
		llamadas = append(llamadas, argv)
		for _, kv := range entorno {
			if v, ok := strings.CutPrefix(kv, "OPENSSL_CONF="); ok {
				conf = append(conf, v) // el último gana, como en exec
			}
		}
		if argv[0] == primero {
			return 0, []byte("LibreSSL 3.3.6\n"), nil
		}
		return 0, []byte("OpenSSL 3.6.0 1 Oct 2025\n"), nil
	}
	elegido, err := Seleccionar([]string{primero, segundo}, responder)
	if err != nil || elegido != segundo {
		t.Fatalf("eligió %q (%v), no el OpenSSL 3 %q", elegido, err, segundo)
	}
	// Cada candidato se pregunta solo por `version` y sin leer la configuración del Mac.
	if !reflect.DeepEqual(llamadas, [][]string{{primero, "version"}, {segundo, "version"}}) {
		t.Fatalf("llamadas %v", llamadas)
	}
	if len(conf) < 2 || conf[len(conf)-1] != os.DevNull {
		t.Fatalf("OPENSSL_CONF %v, no %s", conf, os.DevNull)
	}
}

func TestNoEjecutaArchivoEscribiblePorOtrosNiRutaRelativa(t *testing.T) {
	ruta := filepath.Join(base(t), "openssl")
	fixture(t, ruta, "no ejecutar", 0o777)
	if _, err := Seleccionar([]string{ruta, "openssl", ruta + "\n", ""}, nuncaEjecuta(t)); !errors.Is(err, ErrSinOpenSSL3) {
		t.Fatalf("err = %v", err)
	}
}

func TestNoEjecutaLoQueNoSeLlamaOpensslNiSeRepite(t *testing.T) {
	dir := base(t)
	otro := filepath.Join(dir, "libressl")
	fixture(t, otro, "no ejecutar", 0o700)
	enlace := filepath.Join(dir, "bin", "openssl")
	if err := os.MkdirAll(filepath.Dir(enlace), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(otro, enlace); err != nil {
		t.Fatal(err)
	}
	if _, err := Seleccionar([]string{enlace, filepath.Join(dir, "no-existe", "openssl")}, nuncaEjecuta(t)); !errors.Is(err, ErrSinOpenSSL3) {
		t.Fatalf("err = %v", err)
	}
	verdadero := filepath.Join(dir, "verdadero", "openssl")
	fixture(t, verdadero, "fixture", 0o700)
	veces := 0
	contar := func([]string, []string) (int, []byte, error) {
		veces++
		return 0, []byte("OpenSSL 1.1.1w\n"), nil
	}
	if _, err := Seleccionar([]string{verdadero, verdadero}, contar); !errors.Is(err, ErrSinOpenSSL3) || veces != 1 {
		t.Fatalf("err = %v, %d llamadas", err, veces)
	}
}

func TestNoAceptaOpenSSLAntiguoNiFalloDelEjecutable(t *testing.T) {
	ruta := filepath.Join(base(t), "openssl")
	fixture(t, ruta, "fixture", 0o700)
	for nombre, r := range map[string]struct {
		codigo int
		salida string
	}{
		"antiguo":    {0, "OpenSSL 1.1.1w\n"},
		"codigo1":    {1, "OpenSSL 3.6.0\n"},
		"dos lineas": {0, "OpenSSL 3.6.0\nmás\n"},
		"enorme":     {0, "OpenSSL 3.6.0 " + strings.Repeat("x", 1024) + "\n"},
	} {
		t.Run(nombre, func(t *testing.T) {
			responder := func([]string, []string) (int, []byte, error) { return r.codigo, []byte(r.salida), nil }
			if _, err := Seleccionar([]string{ruta}, responder); !errors.Is(err, ErrSinOpenSSL3) {
				t.Fatalf("err = %v", err)
			}
		})
	}
}

func TestEjecutaDeVerdadSoloVersionYSinConfiguracion(t *testing.T) {
	dir := base(t)
	ruta := filepath.Join(dir, "openssl")
	traza := filepath.Join(dir, "traza")
	fixture(t, ruta, "#!/bin/sh\necho \"$# $1 $OPENSSL_CONF\" > '"+traza+"'\necho 'OpenSSL 3.0.13 30 Jan 2024'\n", 0o700)
	t.Setenv("OPENSSL_CONF", "/etc/ssl/openssl.cnf")
	elegido, err := Seleccionar([]string{ruta}, Ejecutar)
	if err != nil || elegido != ruta {
		t.Fatalf("eligió %q (%v)", elegido, err)
	}
	if raw, _ := os.ReadFile(traza); string(raw) != "1 version "+os.DevNull+"\n" { //nolint:gosec // G304: fichero del directorio temporal.
		t.Fatalf("el openssl se llamó así: %q", raw)
	}
}

func TestCandidatosMiraElDeHomebrew(t *testing.T) {
	if !slices.Contains(Candidatos(), "/opt/homebrew/opt/openssl@3/bin/openssl") {
		t.Fatal("los candidatos por defecto ya no miran el OpenSSL 3 de Homebrew")
	}
}
