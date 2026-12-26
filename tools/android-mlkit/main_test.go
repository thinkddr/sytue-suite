// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
)

func correr(args ...string) (int, string, string) {
	var salida, errores bytes.Buffer
	codigo := ejecutar(args, &salida, &errores)
	return codigo, salida.String(), errores.String()
}

func TestUnaOrdenMalEscritaSaleCon2(t *testing.T) {
	for _, c := range []struct {
		args  []string
		error string
	}{
		{nil, "the following arguments are required: orden"},
		{[]string{"instalar"}, "argument orden: invalid choice: 'instalar' (choose from 'resolver', 'bajar', 'preparar')"},
		{[]string{"bajar"}, "the following arguments are required: --cache"},
		{[]string{"preparar"}, "the following arguments are required: --cache, --salida"},
		{[]string{"preparar", "--cache", "c"}, "the following arguments are required: --salida"},
		{[]string{"bajar", "--cache"}, "argument --cache: expected one argument"},
		{[]string{"bajar", "--salida", "x", "--cache", "c"}, "unrecognized arguments: --salida"},
		{[]string{"bajar", "--cache", "c", "sobra"}, "unrecognized arguments: sobra"},
	} {
		codigo, salida, errores := correr(c.args...)
		if codigo != 2 || salida != "" || errores != uso+"android-mlkit: error: "+c.error+"\n" {
			t.Errorf("%q: %d %q %q", c.args, codigo, salida, errores)
		}
	}
	if codigo, salida, _ := correr("-h"); codigo != 0 || salida != uso {
		t.Errorf("-h: %d %q", codigo, salida)
	}
}

func TestLasOrdenesDeVerdad(t *testing.T) {
	dir := t.TempDir()
	fyne, cache := arbolDePrueba(t, dir, escenarios(t)["completo"])
	salida := filepath.Join(dir, "salida")
	// Abreviadas, con «=» y con --fyne en cualquier sitio, como con argparse.
	codigo, texto, errores := correr("--fyne", fyne, "preparar", "--ca="+cache, "--sal", salida)
	if codigo != 0 || errores != "" || !strings.HasPrefix(texto, "ML Kit: 9 JAR, 4 bibliotecas con recursos") {
		t.Fatalf("preparar: %d %q %q", codigo, texto, errores)
	}
	// Con la caché llena, bajar no sale a la red.
	codigo, texto, errores = correr("bajar", "--cache", cache, "--fyne", fyne)
	if codigo != 0 || errores != "" || texto != "ML Kit: 0 bibliotecas bajadas, el resto de la caché "+cache+"\n" {
		t.Fatalf("bajar: %d %q %q", codigo, texto, errores)
	}
	// Un error de los datos: su mensaje y 1, sin el uso.
	codigo, texto, errores = correr("preparar", "--cache", filepath.Join(dir, "no-existe"), "--salida", salida, "--fyne", fyne)
	if codigo != 1 || texto != "" || !strings.HasPrefix(errores, "falta com.google.mlkit:genai-prompt:1.0.0-beta5 en la caché ") {
		t.Fatalf("sin caché: %d %q %q", codigo, texto, errores)
	}
	// Cualquier otro, con el nombre de la orden delante.
	codigo, _, errores = correr("preparar", "--cache", cache, "--salida", salida, "--fyne", filepath.Join(dir, "no-existe"))
	if codigo != 1 || !strings.HasPrefix(errores, "android-mlkit: ") {
		t.Fatalf("sin fyne: %d %q", codigo, errores)
	}
}
