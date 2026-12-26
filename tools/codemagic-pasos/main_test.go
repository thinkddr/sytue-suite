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
)

func TestArgumentosComoArgparse(t *testing.T) {
	o, ayuda, err := argumentos([]string{"--saltar", "a", "w.yml", "--seco", "j", "--saltar=b"})
	if err != nil || ayuda || o.Workflow != "w.yml" || o.Job != "j" || !o.Seco || !reflect.DeepEqual(o.Saltar, []string{"a", "b"}) {
		t.Fatalf("argumentos = %+v, %v, %v", o, ayuda, err)
	}
	for _, malos := range [][]string{{}, {"w.yml"}, {"w.yml", "j", "x"}, {"w.yml", "j", "--saltar"}, {"w.yml", "j", "--otra"}} {
		if _, _, err := argumentos(malos); err == nil {
			t.Errorf("argumentos(%q) no es un error de uso", malos)
		}
	}
}

func TestCodigosDeSalida(t *testing.T) {
	dir := t.TempDir()
	w := filepath.Join(dir, "w.yml")
	if err := os.WriteFile(w, []byte(`
jobs:
  bien:
    steps:
      - name: uno
        run: "true"
  mal:
    steps:
      - name: uno
        run: exit 4
  uses:
    steps:
      - uses: actions/checkout@v4
`), 0o600); err != nil {
		t.Fatal(err)
	}
	casos := []struct {
		args          []string
		codigo        int
		salida, error string
	}{
		{[]string{w, "bien"}, 0, "── uno\n", ""},
		{[]string{w, "bien", "--seco"}, 0, "── uno: se ejecutaría\n", ""},
		{[]string{w, "mal"}, 1, "── uno\n── uno: falló (4)\n", ""},
		{[]string{w, "uses"}, 2, "", "::error::el paso «(sin nombre)» usa una acción (actions/checkout@v4): aquí no se ejecutan\n"},
		{[]string{w, "otro"}, 2, "", "::error::el workflow no tiene el job otro\n"},
		{[]string{w}, 2, "", uso + "\n"},
		{[]string{"-h"}, 0, uso + "\n", ""},
	}
	for _, c := range casos {
		t.Run(strings.Join(c.args[1:], " "), func(t *testing.T) {
			var salida, errores bytes.Buffer
			codigo := correr(c.args, &salida, &errores)
			if codigo != c.codigo || salida.String() != c.salida || errores.String() != c.error {
				t.Fatalf("correr(%q) = %d\n%q\n%q", c.args, codigo, salida.String(), errores.String())
			}
		})
	}
}
