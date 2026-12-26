// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/tools/internal/catalogo"
)

// El árbol versionado es la referencia: lo que genera esta herramienta tiene que ser
// eso, byte a byte (la misma prueba que el paso de ci-desktop.yml).
func TestElArbolVersionadoEsElQueSeGenera(t *testing.T) {
	raiz, err := catalogo.BuscarRaiz(".")
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("SYTUE_WIDGETS_APPLE", "")
	t.Setenv("SYTUE_DESPERTAR_APPLE", "")
	var salida, errores bytes.Buffer
	if codigo := ejecutar(raiz, true, &salida, &errores); codigo != 0 {
		t.Fatalf("salida %d:\n%s%s", codigo, salida.String(), errores.String())
	}
	if !strings.HasPrefix(salida.String(), "ok - Sytue.xcodeproj es el de las ") || errores.Len() != 0 {
		t.Errorf("salida %q, errores %q", salida.String(), errores.String())
	}
}

func escribirArbol(t *testing.T, raiz string, ficheros map[string]string) {
	t.Helper()
	for ruta, contenido := range ficheros {
		final := filepath.Join(raiz, filepath.FromSlash(ruta))
		if err := os.MkdirAll(filepath.Dir(final), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(final, []byte(contenido), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

// Lo propio es el proyecto (sin xcuserdata ni xcodecloud), los idiomas de los widgets
// y las carpetas de las apps, también la de una app que ya no existe si aún tiene su
// tienda.entitlements; lo demás de apps/fyne/xcode no se toca.
func TestFicherosPropios(t *testing.T) {
	aqui := t.TempDir()
	escribirArbol(t, aqui, map[string]string{
		"Sytue.xcodeproj/project.pbxproj":                                          "p",
		"Sytue.xcodeproj/xcuserdata/yo.xcuserdatad/UserInterfaceState.xcuserstate": "x",
		"Sytue.xcodeproj/project.xcworkspace/xcodecloud/manifest.json":             "x",
		"widgets/locales/es.lproj/Localizable.strings":                             "w",
		"widgets/Widgets.swift":                                                    "a mano",
		"rooms/tienda.entitlements":                                                "r",
		"rooms/widgets/Icon.png":                                                   "i",
		"vieja/tienda.entitlements":                                                "v",
		"vieja/PrivacyInfo.xcprivacy":                                              "v",
		"otra/tienda.entitlements/no-es-fichero":                                   "o",
		"ci_scripts/ci_post_clone.sh":                                              "c",
		"Sytue.xcconfig":                                                           "c",
	})
	if err := os.Symlink("../rooms/widgets", filepath.Join(aqui, "rooms", "enlace")); err != nil {
		t.Fatal(err)
	}
	hay, err := ficherosPropios(aqui, []string{"rooms", "nueva"})
	if err != nil {
		t.Fatal(err)
	}
	quiero := map[string]bool{
		"Sytue.xcodeproj/project.pbxproj":              true,
		"widgets/locales/es.lproj/Localizable.strings": true,
		"rooms/tienda.entitlements":                    true,
		"rooms/widgets/Icon.png":                       true,
		"rooms/enlace":                                 true,
		"vieja/tienda.entitlements":                    true,
		"vieja/PrivacyInfo.xcprivacy":                  true,
	}
	if !reflect.DeepEqual(hay, quiero) {
		t.Errorf("propios %v\nquiero %v", hay, quiero)
	}
}

// Escribir cambia lo distinto (también un enlace donde va un fichero) y borra lo que
// sobra; un fichero igual no se reescribe.
func TestActualizar(t *testing.T) {
	aqui := t.TempDir()
	escribirArbol(t, aqui, map[string]string{"a/igual": "1", "a/distinto": "viejo", "b/sobra": "s"})
	if err := os.Symlink("igual", filepath.Join(aqui, "a", "enlace")); err != nil {
		t.Fatal(err)
	}
	g := &generador{contenido: map[string][]byte{
		"a/igual": []byte("1"), "a/distinto": []byte("nuevo"),
		"a/enlace": []byte("fichero"), "c/d/nuevo": []byte("n"),
	}}
	var distintos []string
	for _, r := range []string{"a/igual", "a/distinto", "a/enlace", "c/d/nuevo"} {
		if !igual(filepath.Join(aqui, r), g.contenido[r]) {
			distintos = append(distintos, r)
		}
	}
	if !reflect.DeepEqual(distintos, []string{"a/distinto", "a/enlace", "c/d/nuevo"}) {
		t.Fatalf("distintos %v", distintos)
	}
	if err := actualizar(aqui, g, distintos, []string{"b/sobra"}); err != nil {
		t.Fatal(err)
	}
	for r, c := range g.contenido {
		info, err := os.Lstat(filepath.Join(aqui, r))
		if err != nil || !info.Mode().IsRegular() {
			t.Errorf("%s: %v %v", r, info, err)
			continue
		}
		if datos, _ := os.ReadFile(filepath.Join(aqui, r)); !bytes.Equal(datos, c) { //nolint:gosec // G304: fichero de la prueba.
			t.Errorf("%s = %q", r, datos)
		}
	}
	if _, err := os.Lstat(filepath.Join(aqui, "b", "sobra")); !os.IsNotExist(err) {
		t.Errorf("b/sobra sigue: %v", err)
	}
}
