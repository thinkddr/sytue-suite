// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package llavero

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
)

func TestLaFronteraRealRechazaUnaPlataformaQueNoEsMacOS(t *testing.T) {
	if runtime.GOOS == "darwin" {
		t.Skip("en un Mac la frontera es la de verdad")
	}
	// Ningún flag de producto permite omitirla.
	_, _, _, err := ComprobarEntorno()
	var e *ErrorLlavero
	if !errors.As(err, &e) || e.Motivo != "mac_sin_privilegios_requerido" {
		t.Fatalf("entorno() fuera de macOS: %v", err)
	}
}

func TestPartirComoShlex(t *testing.T) {
	casos := map[string][]string{
		`    "/Users/x/Library/Keychains/login.keychain-db"` + "\n": {"/Users/x/Library/Keychains/login.keychain-db"},
		`"/a b/c" '/d e' f\ g "h\"i" "j\k"`:                         {"/a b/c", "/d e", "f g", `h"i`, `j\k`},
		`a""b ''`:                                                   {"ab", ""},
		"":                                                          nil,
	}
	for entrada, quiere := range casos {
		if got := partirShell(entrada); !reflect.DeepEqual(got, quiere) {
			t.Errorf("partirShell(%q) = %q, no %q", entrada, got, quiere)
		}
	}
	for _, malo := range []string{`"sin cerrar`, `barra\`} {
		func() {
			defer func() {
				if r, _ := recover().(*errorPython); r == nil || r.Tipo != "ValueError" {
					t.Errorf("partirShell(%q) no es ValueError", malo)
				}
			}()
			partirShell(malo)
		}()
	}
}

func TestRutasComoPathlib(t *testing.T) {
	for entrada, quiere := range map[string][3]string{
		"/a//b/./c/":   {"/a/b/c", "/a/b", "c"},
		"/a/../b":      {"/a/../b", "/a/..", "b"},
		"rel/x":        {"rel/x", "rel", "x"},
		"/":            {"/", "/", ""},
		"/estado.json": {"/estado.json", "/", "estado.json"},
	} {
		if got := [3]string{rutaPy(entrada), padre(entrada), nombre(entrada)}; got != quiere {
			t.Errorf("%q: %q, no %q", entrada, got, quiere)
		}
	}
}

func TestPropietarioExigeDuenoPermisosYSinEnlaces(t *testing.T) {
	dir := t.TempDir()
	if err := os.Chmod(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	f := filepath.Join(dir, "f")
	if err := os.WriteFile(f, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Propietario(f, false, true); err != nil {
		t.Fatal(err)
	}
	if _, err := Propietario(dir, true, true); err != nil {
		t.Fatal(err)
	}
	for _, caso := range []struct {
		preparar func()
		ruta     string
		dir      bool
		motivo   string
	}{
		{func() { _ = os.Chmod(f, 0o620) }, f, false, "ruta_propia_invalida"},
		{func() { _ = os.Chmod(f, 0o640) }, f, false, "permisos_privados_invalidos"},
		{func() { _ = os.Link(f, f+".2"); _ = os.Chmod(f, 0o600) }, f, false, "archivo_con_enlaces"},
		{func() {}, f, true, "ruta_propia_invalida"},
		{func() { _ = os.Symlink(dir, dir+"/enlace") }, dir + "/enlace", true, "ruta_propia_invalida"},
	} {
		caso.preparar()
		_, err := Propietario(caso.ruta, caso.dir, true)
		var e *ErrorLlavero
		if !errors.As(err, &e) || e.Motivo != caso.motivo {
			t.Errorf("%s: %v, no %s", caso.ruta, err, caso.motivo)
		}
	}
	if _, err := Propietario(filepath.Join(dir, "no"), false, false); TipoDeError(err) != "FileNotFoundError" {
		t.Errorf("sin fichero: %v", err)
	}
}

func TestMotivoFalloCLIPorDefectoYCodigos(t *testing.T) {
	for _, caso := range []struct {
		codigo int
		texto  string
		quiere string
	}{
		{9, "", "consulta_cli_excepcion_interna"},
		{2, "", "consulta_argumentos_cli_invalidos"},
		{1, "Timed out", "consulta_api_apple_red_o_servidor"},
		{1, "\xff\xfe returned 502", "consulta_api_apple_red_o_servidor"},
		{1, "", "consulta_de_material_existente_fallo"},
	} {
		if got := motivoFalloCLI(caso.codigo, nil, []byte(caso.texto)); got != caso.quiere {
			t.Errorf("motivoFalloCLI(%d, %q) = %s, no %s", caso.codigo, caso.texto, got, caso.quiere)
		}
	}
}
