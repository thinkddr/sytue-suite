// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package main

import (
	"archive/zip"
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"testing"
)

// TestElZipEsLaCarpeta: trae lo mismo que ella, y dos veces sale el mismo fichero.
func TestElZipEsLaCarpeta(t *testing.T) {
	carpeta := filepath.Join(t.TempDir(), "x")
	if err := os.Mkdir(carpeta, 0o750); err != nil {
		t.Fatal(err)
	}
	quiero := map[string][]byte{"en.json": []byte(`{"a":"b"}`), "es.json": bytes.Repeat([]byte("ñ"), 9000)}
	for n, d := range quiero {
		if err := os.WriteFile(filepath.Join(carpeta, n), d, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	var salidas [2][]byte
	for i := range salidas {
		if _, _, err := comprimir(carpeta); err != nil {
			t.Fatal(err)
		}
		var err error
		if salidas[i], err = os.ReadFile(carpeta + ".zip"); err != nil {
			t.Fatal(err)
		}
	}
	if !bytes.Equal(salidas[0], salidas[1]) {
		t.Error("la salida no es determinista")
	}
	z, err := zip.NewReader(bytes.NewReader(salidas[0]), int64(len(salidas[0])))
	if err != nil {
		t.Fatal(err)
	}
	if len(z.File) != len(quiero) {
		t.Errorf("trae %d ficheros y son %d", len(z.File), len(quiero))
	}
	for n, d := range quiero {
		if got, err := fs.ReadFile(z, n); err != nil || !bytes.Equal(got, d) {
			t.Errorf("%s no vuelve igual (%v)", n, err)
		}
	}
}

// TestCadaCarpetaTieneSuEmbedComprimido: un catálogo nuevo que solo estuviera en el fichero
// de siempre compilaría en todas partes menos al empaquetar. Y uno que solo estuviera en el
// otro, al revés.
//
// VISTO EN ROJO quitando `rooms.zip` de catalogos/comprimidos.go.
func TestCadaCarpetaTieneSuEmbedComprimido(t *testing.T) {
	raiz := filepath.Join("..", "..")
	todas, err := carpetas(raiz)
	if err != nil {
		t.Fatal(err)
	}
	quiero := make([]string, 0, len(todas))
	for _, c := range todas {
		quiero = append(quiero, filepath.Base(c)+".zip")
	}
	var got []string
	embed := regexp.MustCompile(`(?m)^\s*//go:embed (\S+\.zip)$`)
	for _, f := range []string{
		"apps/fyne/catalogos/comprimidos.go", "apps/nucleo/i18n/comun_comprimido.go", "apps/nucleo/pdffuente/comprimidas.go",
	} {
		fuente, err := os.ReadFile(filepath.Join(raiz, f))
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range embed.FindAllSubmatch(fuente, -1) {
			got = append(got, string(m[1]))
		}
	}
	slices.Sort(quiero)
	slices.Sort(got)
	if !slices.Equal(quiero, got) {
		t.Errorf("se embeben %v y las carpetas son %v", got, quiero)
	}
}
