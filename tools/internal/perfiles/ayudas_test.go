// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package perfiles

import (
	"encoding/base64"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/tools/internal/appstore"
	"git.sytue.eu/sytue/one/tools/internal/capacidades"
	"git.sytue.eu/sytue/one/tools/internal/catalogo"
	"git.sytue.eu/sytue/one/tools/internal/pyjson"
)

// j es json.loads de Python: objetos con su orden, números como json.Number.
func j(t testing.TB, s string) any {
	t.Helper()
	v, err := pyjson.LeerOrdenado([]byte(s))
	if err != nil {
		t.Fatalf("JSON de la prueba ilegible: %v\n%s", err, s)
	}
	return v
}

// b64 es el base64 de s.
func b64(s string) string { return base64.StdEncoding.EncodeToString([]byte(s)) }

// jtexto es json.dumps de Python, para comparar valores.
func jtexto(t testing.TB, v any) string {
	t.Helper()
	s, err := pyjson.Codificar(v, pyjson.Opciones{Unicode: true})
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// tomlApp es un FyneApp.toml mínimo con lo que lee el catálogo.
func tomlApp(clave, id string, widget, archivos bool) string {
	s := "[Details]\nIcon = \"icono.png\"\nName = \"" + clave + "\"\nID = \"" + id + "\"\n\n[Migrations]\nesquema = \"sytue-" + clave + "\"\n"
	if widget {
		s += "widget_acciones = \"open\"\n"
	}
	if archivos {
		s += "archivos = \"si\"\n"
	}
	return s
}

// raizFalsa es un árbol con solo el catálogo (un FyneApp.toml por app) y el App
// Group de la suite.
func raizFalsa(t *testing.T, tomls map[string]string) string {
	t.Helper()
	raiz := t.TempDir()
	for clave, toml := range tomls {
		dir := filepath.Join(raiz, "apps", "fyne", "cmd", clave)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "FyneApp.toml"), []byte(toml), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	ajustes := filepath.Join(raiz, "apps", "nucleo", "ajustes")
	if err := os.MkdirAll(ajustes, 0o755); err != nil {
		t.Fatal(err)
	}
	grupo := "package ajustes\n\nconst GrupoContenedorSuite = \"group.eu.sytue.suite\"\n"
	if err := os.WriteFile(filepath.Join(ajustes, "grupo_apple.go"), []byte(grupo), 0o600); err != nil {
		t.Fatal(err)
	}
	return raiz
}

// raizCatalogo es un árbol con el catálogo de las pruebas del recibo: hub
// (eu.sytue.one) y catorce apps más, todas con widget y solo drive con File
// Provider: 31 destinos.
func raizCatalogo(t *testing.T) string {
	t.Helper()
	tomls := map[string]string{"hub": tomlApp("hub", "eu.sytue.one", true, false)}
	for _, n := range []string{
		"bases", "calcus", "calendar", "cast", "certipdf", "contacts", "docs", "drive", "erp",
		"mail", "notes", "photos", "rooms", "sheets",
	} {
		tomls[n] = tomlApp(n, "eu.sytue."+n, true, n == "drive")
	}
	return raizFalsa(t, tomls)
}

// catalogoFalso es el catálogo de raizCatalogo.
func catalogoFalso(t *testing.T) *catalogo.Catalogo {
	t.Helper()
	cat, err := catalogo.Cargar(raizCatalogo(t))
	if err != nil {
		t.Fatal(err)
	}
	return cat
}

// entornoDe es un appstore.Entorno de un mapa.
func entornoDe(m map[string]string) appstore.Entorno {
	return func(v string) (string, bool) {
		s, ok := m[v]
		return s, ok
	}
}

// programaDePrueba es un Programa sin sistema: las órdenes las contesta
// ejecutar y el validador falla la prueba si no se sustituye.
func programaDePrueba(raiz string, ejecutar func(argv, entorno []string) (string, error)) *Programa {
	return &Programa{
		Raiz: raiz, Entorno: entornoDe(nil), Ejecutar: ejecutar, Ahora: time.Now,
		Verificar: func([]string, io.Writer) int { panic("verificar no esperado") },
	}
}

// sinOrdenes es un ejecutar que falla la prueba si se le llama.
func sinOrdenes(t *testing.T) func(argv, entorno []string) (string, error) {
	return func(argv, _ []string) (string, error) {
		t.Errorf("orden no esperada: %q", argv)
		return "", nil
	}
}

// atrapar es capacidades.Atrapar con el resultado: la excepción como error.
func atrapar[T any](f func() T) (T, error) {
	var r T
	err := capacidades.Atrapar(func() { r = f() })
	return r, err
}

// exigirExcepcion comprueba que err es una excepción del tipo de Python dado
// cuyo texto contiene fragmento.
func exigirExcepcion(t *testing.T, que string, err error, tipo, fragmento string) {
	t.Helper()
	if !capacidades.EsExcepcion(err, tipo) {
		t.Errorf("%s: se esperaba %s, hay %v", que, tipo, err)
		return
	}
	if !strings.Contains(err.Error(), fragmento) {
		t.Errorf("%s: %q no contiene %q", que, err.Error(), fragmento)
	}
}
