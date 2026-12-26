// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package codemagicpasos

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// Las pruebas de contrato del job `tiendas` (y de la ejecución completa) están en
// tools/cicontratos/codemagic_pasos_test.go; aquí, lo que reproduce Python.

func TestTextoComoStrDePython(t *testing.T) {
	casos := []struct {
		v        any
		esperado string
	}{
		{"x", "x"},
		{nil, "None"},
		{true, "True"},
		{false, "False"},
		{5, "5"},
		{1.0, "1.0"},
		{0.5, "0.5"},
		{1e20, "1e+20"},
		{1.5e-7, "1.5e-07"},
		{[]any{"a", 1, nil}, "['a', 1, None]"},
		{map[string]any{"k": "it's"}, `{'k': "it's"}`},
	}
	for _, c := range casos {
		if got := textoPy(c.v); got != c.esperado {
			t.Errorf("textoPy(%#v) = %q, no %q", c.v, got, c.esperado)
		}
	}
}

func TestVerdadDeContinueOnError(t *testing.T) {
	for v, esperado := range map[any]bool{nil: false, true: true, false: false, "": false, "false": true, 0: false, 1: true} {
		if verdadPy(v) != esperado {
			t.Errorf("verdadPy(%#v) != %v", v, esperado)
		}
	}
}

func TestLeerResuelveAnclasYFusiones(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "w.yml")
	if err := os.WriteFile(ruta, []byte(`
on: push
jobs:
  j:
    steps:
      - &uno
        name: uno
        run: echo
      - *uno
      - <<: *uno
        name: dos
`), 0o600); err != nil {
		t.Fatal(err)
	}
	datos, err := Leer(ruta)
	if err != nil {
		t.Fatal(err)
	}
	pasos := datos["jobs"].(map[string]any)["j"].(map[string]any)["steps"].([]any)
	esperado := []any{
		map[string]any{"name": "uno", "run": "echo"},
		map[string]any{"name": "uno", "run": "echo"},
		map[string]any{"name": "dos", "run": "echo"},
	}
	if !reflect.DeepEqual(pasos, esperado) {
		t.Fatalf("pasos = %#v", pasos)
	}
	if _, ok := datos["on"]; !ok {
		t.Fatalf("`on` no se lee como cadena: %#v", datos)
	}
}

func TestLeerUnFicheroQueNoExisteOIlegibleEsUnError(t *testing.T) {
	dir := t.TempDir()
	roto := filepath.Join(dir, "roto.yml")
	if err := os.WriteFile(roto, []byte("jobs: [\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, ruta := range []string{filepath.Join(dir, "no.yml"), roto} {
		_, err := Leer(ruta)
		var e *Error
		if !errors.As(err, &e) {
			t.Errorf("Leer(%s) = %v; se esperaba *Error", ruta, err)
		}
	}
}

func TestCondicionLlevaSuccessImplicito(t *testing.T) {
	c := NuevoContexto(map[string]string{"SYTUE_MODO": "ios"})
	si := func(s string) *string { return &s }
	casos := []struct {
		si           *string
		fallo, corre bool
	}{
		{nil, false, true},
		{nil, true, false},
		{si("${{ inputs.solo_ios }}"), false, true},
		{si("inputs.solo_ios"), true, false},
		{si("always() && inputs.solo_mas"), true, false},
		{si("${{ always() }}"), true, true},
		{si("failure()"), true, true},
		{si("'0'"), false, false},
	}
	for _, caso := range casos {
		c.Fallo = caso.fallo
		corre, err := Condicion(caso.si, c)
		if err != nil || corre != caso.corre {
			texto := "<nil>"
			if caso.si != nil {
				texto = *caso.si
			}
			t.Errorf("Condicion(%q, fallo=%v) = %v, %v; no %v", texto, caso.fallo, corre, err, caso.corre)
		}
	}
}

func TestInterpolarEscribeLosBooleanosEnMinuscula(t *testing.T) {
	c := NuevoContexto(map[string]string{"SYTUE_MODO": "mas", "TAG": "v9"})
	got, err := Interpolar("a=${{ inputs.solo_mas }} b=${{ inputs.solo_ios == 'false' }} c=${{inputs.ref}}", c)
	if err != nil || got != "a=true b=true c=v9" {
		t.Fatalf("Interpolar = %q, %v", got, err)
	}
	if _, err := Interpolar("${{ vars.X }}", c); err == nil {
		t.Fatal("una expresión desconocida dentro de ${{ }} no es un error")
	}
}
