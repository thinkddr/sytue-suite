// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package local

import (
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// prohibidos son los paquetes que un binario de Sytue Office no puede enlazar (R-SIN-SYTUE):
// el cifrado de la suite, el cliente de Matrix, los medios de las llamadas y el olm de C.
var prohibidos = []string{
	"git.sytue.eu/sytue/one/apps/fyne/cifrado",
	"git.sytue.eu/sytue/one/apps/nucleo/matrix",
	"git.sytue.eu/sytue/one/apps/fyne/sesion",
	// Copiar a la cuenta lo de este equipo: la edición no tiene cuenta.
	"git.sytue.eu/sytue/one/apps/fyne/subida",
	// Las llamadas: con `edicionlocal`, `apps/fyne/llamada` es solo su API vacía
	// (llamada_sin.go), y lo que no puede entrar son sus medios.
	"github.com/livekit/",
	"github.com/pion/",
	"maunium.net/go/mautrix/crypto/libolm",
	// La prueba de arranque (`local/prueba`, con el driver de pruebas de Fyne) es solo de
	// los `_test.go`: abre las puertas de prueba de `red` y de `local`.
	"git.sytue.eu/sytue/one/apps/fyne/local/prueba",
	"fyne.io/fyne/v2/test",
}

// TestLasAppsLocalesNoEnlazanCifradoNiMatrix recorre las dependencias de cada
// `cmd-local/*`, Rooms incluida: su proveedor de Matrix sin cifrar (§6.14) va por
// `nucleo/local/chat`, y lo de su pantalla compartida que nombra el cifrado de la suite y
// el cliente de Matrix (`apps/rooms/matrix.go`, `llamada_cifrada.go`) no entra con
// `edicionlocal`. VISTO EN ROJO quitando esa etiqueta de `apps/rooms/matrix.go` (y
// borrando el `matrix_local.go` que lo sustituye): `./cmd-local/rooms enlaza` el cliente
// de Matrix, `cifrado` y `sesion`.
//
// `sesion` (la sesión de Sytue ID) tampoco entra: `ui` lo nombra solo en `ui/suite.go`,
// que con `edicionlocal` cambia por una sesión que nunca entra (C-04), y lo que no es
// sesión vive en `apps/fyne/anfitrion`.
// `nucleo/auth` (el login de Sytue ID y su llavero) tampoco: TestAuthNoEntraEnLasApps.
func TestLasAppsLocalesNoEnlazanCifradoNiMatrix(t *testing.T) {
	if testing.Short() {
		t.Skip("recorre las dependencias con `go list`")
	}
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("sin la orden go")
	}
	apps, _ := filepath.Glob(filepath.Join("..", "cmd-local", "*", "main.go"))
	if len(apps) == 0 {
		t.Fatal("no hay apps en cmd-local")
	}
	for _, m := range apps {
		dir := "./" + filepath.ToSlash(filepath.Dir(filepath.Join("cmd-local", filepath.Base(filepath.Dir(m)), "x")))
		// Con las etiquetas con que se empaqueta la edición (empaquetar.sh, SYTUE_ARBOL=cmd-local).
		cmd := exec.Command("go", "list", "-tags", "goolm,edicionlocal", "-deps", dir)
		cmd.Dir = ".."
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("go list %s: %v", dir, err)
		}
		for dep := range strings.FieldsSeq(string(out)) {
			for _, p := range prohibidos {
				// El cliente de Matrix es el paquete exacto: `matrix/cierre` y
				// `matrix/sessionproof` son tipos pequeños que arrastra `sesion` (ver arriba).
				exacto := p == "git.sytue.eu/sytue/one/apps/nucleo/matrix" || p == "git.sytue.eu/sytue/one/apps/fyne/sesion"
				if dep == p || (!exacto && strings.HasPrefix(dep, p+"/")) || (strings.HasSuffix(p, "/") && strings.HasPrefix(dep, p)) {
					t.Errorf("%s enlaza %s", dir, dep)
				}
			}
		}
	}
}

// TestLosMainLocalesNoAbrenSesion: ni `cmd-local/*` ni el código de sus apps
// (`local/apps/*`) importan `sesion`, `auth` ni `cifrado`: la cáscara es `local`, y sin
// login no hay sesión que abrir. Las apps de siempre abren esas mismas apps sin cuenta.
func TestLosMainLocalesNoAbrenSesion(t *testing.T) {
	ficheros, _ := filepath.Glob(filepath.Join("..", "cmd-local", "*", "*.go"))
	apps, _ := filepath.Glob(filepath.Join("apps", "*", "*.go"))
	if len(ficheros) == 0 || len(apps) == 0 {
		t.Fatalf("%d ficheros en cmd-local y %d en local/apps", len(ficheros), len(apps))
	}
	for _, f := range append(ficheros, apps...) {
		src, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		arbol, err := parser.ParseFile(token.NewFileSet(), f, src, parser.ImportsOnly)
		if err != nil {
			t.Fatal(err)
		}
		for _, imp := range arbol.Imports {
			ruta := strings.Trim(imp.Path.Value, `"`)
			for _, no := range []string{"/apps/fyne/sesion", "/apps/fyne/cifrado", "/apps/nucleo/auth"} {
				if strings.HasSuffix(ruta, no) {
					t.Errorf("%s importa %s", f, ruta)
				}
			}
		}
	}
}

// paqueteAuth es `nucleo/auth`: el login OIDC de Sytue ID, los almacenes de la sesión,
// el llavero de la suite (con cgo en Apple: `llavero_apple.go`, `compartido_darwin.go`,
// `store_apple.c`) y sus migraciones. El cliente `api`, la caché `offline`, el OAuth de
// las nubes y las pantallas compartidas usan de él solo los testigos, los reclamos, sus
// dos errores y la vuelta a 127.0.0.1, que viven en la hoja `nucleo/autorizacion`;
// `offline` usa además el llavero de la suite para su caché cifrada, que con
// `edicionlocal` no existe (`offline/system_secrets_local.go`).
const paqueteAuth = "git.sytue.eu/sytue/one/apps/nucleo/auth"

// sistemasDeLaEdicion son los sistemas para los que se empaqueta Sytue Office, con la
// variante de la tienda de macOS (`tienda`, empaquetar.sh). Cada uno elige sus ficheros
// (`//go:build darwin`, `ios`…) y un importador que solo exista en uno no se ve desde
// los demás; CGO_ENABLED=1 porque los del llavero de Apple son cgo. `go list` no compila
// nada: no hace falta el SDK de cada sistema.
var sistemasDeLaEdicion = []struct{ goos, goarch, etiquetas string }{
	{"linux", "amd64", ""},
	{"windows", "amd64", ""},
	{"darwin", "arm64", ""},
	{"darwin", "arm64", ",tienda"},
	{"ios", "arm64", ""},
	{"android", "arm64", ""},
}

// TestAuthNoEntraEnLasApps: ningún `cmd-local/*` enlaza `nucleo/auth`, en ningún
// sistema de la edición, Rooms incluida (su `cifrado` y su cliente de Matrix, que lo
// traían, se quedan fuera con `edicionlocal`; VISTO EN ROJO como el guardián de arriba,
// con `cifrado`, `sesion`, el cliente de Matrix, `documentos`, `nube` y los widgets de
// importadores). Si falla, dice quién lo importa: lo que haga falta de `auth` va a
// `nucleo/autorizacion` (con alias en `auth`) o detrás de `//go:build !edicionlocal`.
func TestAuthNoEntraEnLasApps(t *testing.T) {
	if testing.Short() {
		t.Skip("recorre las dependencias con `go list`")
	}
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("sin la orden go")
	}
	apps, _ := filepath.Glob(filepath.Join("..", "cmd-local", "*", "main.go"))
	dirs := make([]string, 0, len(apps))
	for _, m := range apps {
		dirs = append(dirs, "./cmd-local/"+filepath.Base(filepath.Dir(m)))
	}
	if len(dirs) == 0 {
		t.Fatal("no hay apps en cmd-local")
	}
	for _, so := range sistemasDeLaEdicion {
		sistema := so.goos + "/" + so.goarch + so.etiquetas
		if got := importadoresDeAuth(t, so.goos, so.goarch, so.etiquetas, dirs...); len(got) > 0 {
			t.Errorf("en %s, %s entra en Sytue Office por:\n  %s", sistema, paqueteAuth, strings.Join(got, "\n  "))
		}
	}
}

// importadoresDeAuth son, ordenados, los paquetes que importan `nucleo/auth` en las
// dependencias de dirs compiladas para goos/goarch con las etiquetas de la edición.
func importadoresDeAuth(t *testing.T, goos, goarch, etiquetas string, dirs ...string) []string {
	t.Helper()
	args := append([]string{"list", "-tags", "goolm,edicionlocal" + etiquetas, "-deps", "-f", "{{.ImportPath}} {{join .Imports \" \"}}"}, dirs...)
	cmd := exec.Command("go", args...)
	cmd.Dir = ".."
	cmd.Env = append(os.Environ(), "GOOS="+goos, "GOARCH="+goarch, "CGO_ENABLED=1")
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("go list (%s/%s%s): %v", goos, goarch, etiquetas, err)
	}
	var importadores []string
	for linea := range strings.SplitSeq(string(out), "\n") {
		campos := strings.Fields(linea)
		if len(campos) > 0 && slices.Contains(campos[1:], paqueteAuth) {
			importadores = append(importadores, campos[0])
		}
	}
	slices.Sort(importadores)
	return slices.Compact(importadores)
}
