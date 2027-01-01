// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pruebasfyne

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/tools/guiontest"
)

// --- LOS IDENTIFICADORES OAUTH DE SYTUE OFFICE EN iOS ---------------------------------
// `fyne package --target ios` compila con su propio `-ldflags=-w` en la orden, que pisa el
// de GOFLAGS: sin el `go` de paso (escribir_go_oauth) los identificadores no llegaban al
// .ipa. Aquí se ejecuta la función de verdad: escribe el `go` de paso y se compila con él
// un programa que imprime la variable, con el `-ldflags=-w` que pone la CLI.

// empaquetarGoOAuth escribe el `go` de paso en una carpeta temporal y la devuelve.
func empaquetarGoOAuth(t *testing.T) string {
	t.Helper()
	d := empaquetarDirs(t)
	funcion := empaquetarExtraerFunciones(empaquetarLeer(d.guion), false, "escribir_go_oauth")
	if !strings.Contains(funcion, "escribir_go_oauth()") {
		t.Fatal("empaquetar.sh no tiene escribir_go_oauth")
	}
	carpeta := filepath.Join(t.TempDir(), "ios-go")
	if r := guiontest.Bash(t, guiontest.Opciones{}, "set -euo pipefail\n"+funcion+"\nescribir_go_oauth \"$1\"", carpeta); r.Codigo != 0 {
		t.Fatalf("escribir_go_oauth: %s", r.Todo())
	}
	return carpeta
}

// VISTO EN ROJO (2026-12-06) quitando « $x» del caso `-ldflags=*` del `go` de paso: el
// programa compilado con `-ldflags=-w` imprimió «» en vez de «cliente-de-prueba».
func TestEmpaquetarOAuthEnIOSEntraEnElBinario(t *testing.T) {
	t.Parallel()
	goReal, err := exec.LookPath("go")
	if err != nil {
		t.Skip("sin go en el PATH")
	}
	carpeta := empaquetarGoOAuth(t)
	modulo := t.TempDir()
	for nombre, texto := range map[string]string{
		"go.mod":  "module ejemplo\n\ngo 1.21\n",
		"main.go": "package main\n\nvar Cliente string\n\nfunc main() { print(Cliente) }\n",
	} {
		if err := os.WriteFile(filepath.Join(modulo, nombre), []byte(texto), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	binario := filepath.Join(modulo, "app")
	o := guiontest.Opciones{Dir: modulo, Env: []string{
		"SYTUE_GO_REAL=" + goReal,
		// Con el espacio delante, como lo da ldflags_oauth.
		"SYTUE_OAUTH_LDFLAGS= -X=main.Cliente=cliente-de-prueba",
		"GOFLAGS=", "GOWORK=off", "CGO_ENABLED=0",
	}}
	// Como la CLI: `go build -ldflags=-w -o=<salida> <paquete>` (build_iosapp.go).
	if r := guiontest.Ejecutar(t, o, filepath.Join(carpeta, "go"), "build", "-ldflags=-w", "-o="+binario, "."); r.Codigo != 0 {
		t.Fatalf("go build por el go de paso: %s", r.Todo())
	}
	r := guiontest.Ejecutar(t, guiontest.Opciones{}, binario)
	if r.Codigo != 0 || r.Todo() != "cliente-de-prueba" {
		t.Errorf("el binario no lleva el identificador: imprimió %q", r.Todo())
	}
}

// VISTO EN ROJO (2026-12-06), cada caso con su inversión:
//   - sin el caso de dos argumentos: ["build" "-ldflags=-X=a.B=c -X=a.D=e" "-ldflags" "-s"
//     "./src"], y Go se queda con el último `-ldflags` (sin los identificadores);
//   - ejecutando `orden` tal cual en vez de la última línea, que añade un `-ldflags`
//     cuando no hay ninguno: ["build" "-o=/x" "."];
//   - dejando pasar cualquier orden por la rama de build: `go list -m` llegó como
//     ["build" "-ldflags=-X=a.B=c -X=a.D=e" "-m"].
func TestEmpaquetarOAuthEnIOSSoloTocaElLdflagsDeBuild(t *testing.T) {
	t.Parallel()
	carpeta := empaquetarGoOAuth(t)
	falso := filepath.Join(t.TempDir(), "go-falso")
	if err := os.WriteFile(falso, []byte("#!/usr/bin/env bash\nprintf '%s\\n' \"$@\"\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	x := "-X=a.B=c -X=a.D=e"
	casos := []struct {
		nombre string
		args   []string
		quiere []string
		sinX   bool
	}{
		{
			nombre: "con =",
			args:   []string{"build", "-tags", "ios", "-ldflags=-w", "-o=/x", "./src"},
			quiere: []string{"build", "-tags", "ios", "-ldflags=-w " + x, "-o=/x", "./src"},
		},
		{
			nombre: "en dos argumentos",
			args:   []string{"build", "-ldflags", "-s", "./src"},
			quiere: []string{"build", "-ldflags", "-s " + x, "./src"},
		},
		{
			nombre: "sin -ldflags",
			args:   []string{"build", "-o=/x", "."},
			quiere: []string{"build", "-ldflags=" + x, "-o=/x", "."},
		},
		{nombre: "otra orden", args: []string{"list", "-m"}, quiere: []string{"list", "-m"}},
		{
			nombre: "sin identificadores",
			args:   []string{"build", "-ldflags=-w", "."},
			quiere: []string{"build", "-ldflags=-w", "."},
			sinX:   true,
		},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			ldflags := "SYTUE_OAUTH_LDFLAGS= " + x
			if c.sinX {
				ldflags = "SYTUE_OAUTH_LDFLAGS="
			}
			r := guiontest.Ejecutar(t, guiontest.Opciones{Env: []string{"SYTUE_GO_REAL=" + falso, ldflags}}, filepath.Join(carpeta, "go"), c.args...)
			if r.Codigo != 0 {
				t.Fatalf("el go de paso falló: %s", r.Todo())
			}
			if got := strings.Split(r.Texto(), "\n"); strings.Join(got, "|") != strings.Join(c.quiere, "|") {
				t.Errorf("argumentos al go real:\n got %q\nwant %q", got, c.quiere)
			}
		})
	}
}

// VISTO EN ROJO (2026-12-06) poniendo un aviso en vez del `go` de paso en la rama de iOS:
// «la rama de iOS no pone el go de paso en el PATH: falta escribir_go_oauth
// "$ESCENARIO/ios-go"» (y las otras tres piezas).
func TestEmpaquetarOAuthEnIOSLaRamaLoUsa(t *testing.T) {
	t.Parallel()
	guion := empaquetarLeer(empaquetarDirs(t).guion)
	i := strings.Index(guion, `if [ "$plataforma" = ios ]; then
      # -trimpath`)
	if i < 0 {
		t.Fatal("no encuentro la rama de iOS de `fyne package` en empaquetar.sh")
	}
	rama, _, cerrada := strings.Cut(guion[i:], "\n    fi\n")
	if !cerrada {
		t.Fatal("la rama de iOS de `fyne package` no se cierra con su `fi`")
	}
	for _, quiere := range []string{
		`escribir_go_oauth "$ESCENARIO/ios-go"`,
		`"SYTUE_GO_REAL=$(command -v go)"`,
		`"SYTUE_OAUTH_LDFLAGS=$(ldflags_oauth)"`,
		`ruta_ios="$ESCENARIO/ios-go:$ruta_ios"`,
		`entorno_movil+=("PATH=$ruta_ios")`,
	} {
		if !strings.Contains(rama, quiere) {
			t.Errorf("la rama de iOS no pone el go de paso en el PATH: falta %s", quiere)
		}
	}
	if strings.Contains(rama, "no entran en $app") {
		t.Error("la rama de iOS sigue avisando de que los identificadores no entran")
	}
}
