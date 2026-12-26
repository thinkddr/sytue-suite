// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package main

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/pem"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func entornoDe(m map[string]string) func(string) (string, bool) {
	return func(k string) (string, bool) { v, ok := m[k]; return v, ok }
}

func pemDePrueba(t *testing.T) string {
	t.Helper()
	clave, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalPKCS8PrivateKey(clave)
	if err != nil {
		t.Fatal(err)
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}))
}

func TestGuardaElPEMNormalizadoConPermisos600(t *testing.T) {
	p := pemDePrueba(t)
	ruta := filepath.Join(t.TempDir(), "AuthKey.p8")
	var errores bytes.Buffer
	escapado := strings.ReplaceAll(strings.TrimSuffix(p, "\n"), "\n", `\n`)
	if c := correr([]string{ruta}, entornoDe(map[string]string{"APP_STORE_CONNECT_PRIVATE_KEY": escapado}), &errores); c != 0 {
		t.Fatalf("código %d: %s", c, errores.String())
	}
	datos, err := os.ReadFile(ruta)
	if err != nil {
		t.Fatal(err)
	}
	if string(datos) != p {
		t.Fatalf("PEM guardado distinto:\n%s", datos)
	}
	if info, _ := os.Stat(ruta); info.Mode().Perm() != 0o600 {
		t.Fatalf("permisos %o", info.Mode().Perm())
	}
}

func TestNoPisaNiImprimeLaCredencial(t *testing.T) {
	dir := t.TempDir()
	existente := filepath.Join(dir, "existe")
	if err := os.WriteFile(existente, []byte("previo"), 0o600); err != nil {
		t.Fatal(err)
	}
	secreto := "credencial-invalida-no-imprimir"
	for nombre, c := range map[string]struct {
		ruta    string
		entorno map[string]string
	}{
		"sin variable":   {filepath.Join(dir, "a"), map[string]string{}},
		"ilegible":       {filepath.Join(dir, "b"), map[string]string{"APP_STORE_CONNECT_PRIVATE_KEY": secreto}},
		"ya existe":      {existente, map[string]string{"APP_STORE_CONNECT_PRIVATE_KEY": pemDePrueba(t)}},
		"sin directorio": {filepath.Join(dir, "no", "c"), map[string]string{"APP_STORE_CONNECT_PRIVATE_KEY": pemDePrueba(t)}},
	} {
		t.Run(nombre, func(t *testing.T) {
			var errores bytes.Buffer
			if codigo := correr([]string{c.ruta}, entornoDe(c.entorno), &errores); codigo != 1 {
				t.Fatalf("código %d", codigo)
			}
			if errores.String() != fallo+"\n" {
				t.Fatalf("stderr %q", errores.String())
			}
		})
	}
	if datos, _ := os.ReadFile(existente); string(datos) != "previo" {
		t.Fatal("pisó un fichero existente")
	}
}

func TestUso(t *testing.T) {
	var errores bytes.Buffer
	if c := correr(nil, entornoDe(nil), &errores); c != 1 || !strings.HasPrefix(errores.String(), "uso: apple-clave") {
		t.Fatalf("código %d: %q", c, errores.String())
	}
}
