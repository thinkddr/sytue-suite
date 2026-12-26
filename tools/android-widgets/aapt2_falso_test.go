// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
	"time"
)

// Un aapt2 de mentira y determinista, para probar sin el SDK: el binario de la prueba
// hace de aapt2 si lo lanzan con ANDROID_WIDGETS_AAPT2_FALSO. `compile` mete la carpeta
// en un ZIP; `link` junta el manifiesto de texto, los compilados como res/, una tabla
// de mentira y, si se lo piden, los símbolos. Cada orden queda en el fichero de
// AAPT2_FALSO_REGISTRO, una línea JSON por llamada.

const variableAAPT2 = "ANDROID_WIDGETS_AAPT2_FALSO"

func TestMain(m *testing.M) {
	if os.Getenv(variableAAPT2) != "" {
		if err := aapt2Falso(os.Args[1:]); err != nil {
			fmt.Fprintln(os.Stderr, "aapt2 falso:", err)
			os.Exit(1)
		}
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func aapt2Falso(args []string) error {
	if registro := os.Getenv("AAPT2_FALSO_REGISTRO"); registro != "" {
		linea, _ := json.Marshal(args)
		f, err := os.OpenFile(registro, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600) //nolint:gosec // G304: el registro de la prueba.
		if err != nil {
			return err
		}
		_, err = f.Write(append(linea, '\n'))
		if e := f.Close(); err == nil {
			err = e
		}
		if err != nil {
			return err
		}
	}
	valor := func(opcion string) string {
		for i, a := range args {
			if a == opcion && i+1 < len(args) {
				return args[i+1]
			}
		}
		return ""
	}
	switch {
	case len(args) > 0 && args[0] == "compile":
		return compilarFalso(valor("--dir"), valor("-o"))
	case len(args) > 0 && args[0] == "link":
		return enlazarFalso(args, valor("-o"), valor("--manifest"), valor("--output-text-symbols"))
	}
	return fmt.Errorf("orden desconocida: %v", args)
}

func compilarFalso(dir, salida string) error {
	entradas := map[string][]byte{}
	err := filepath.WalkDir(dir, func(ruta string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, err := filepath.Rel(dir, ruta)
		if err != nil {
			return err
		}
		datos, err := os.ReadFile(ruta) //nolint:gosec // G304: la carpeta que compila la prueba.
		entradas["compiled/"+filepath.ToSlash(rel)] = datos
		return err
	})
	if err != nil {
		return err
	}
	return zipFalso(salida, entradas)
}

var reValores = regexp.MustCompile(`<(string|integer|bool|color|dimen)\s+name="([^"]+)"`)

func enlazarFalso(args []string, salida, manifiesto, simbolos string) error {
	var entradas []string
	for i := 1; i < len(args); i++ {
		switch a := args[i]; {
		case a == "-R":
			entradas = append(entradas, args[i+1])
			i++
		case a == "-o" || a == "--manifest" || a == "-I" || a == "--min-sdk-version" ||
			a == "--target-sdk-version" || a == "--output-text-symbols":
			i++
		case strings.HasPrefix(a, "--"):
		default:
			entradas = append(entradas, a)
		}
	}
	texto, err := os.ReadFile(manifiesto) //nolint:gosec // G304: el manifiesto que enlaza la prueba.
	if err != nil {
		return err
	}
	ficheros := map[string][]byte{"AndroidManifest.xml": texto, "resources.arsc": []byte("tabla")}
	vistos := map[[2]string]bool{}
	for _, entrada := range entradas {
		z, err := zip.OpenReader(entrada)
		if err != nil {
			return err
		}
		for _, f := range z.File {
			r, err := f.Open()
			if err != nil {
				return err
			}
			var b bytes.Buffer
			_, err = b.ReadFrom(r)
			_ = r.Close()
			if err != nil {
				return err
			}
			rel := strings.TrimPrefix(f.Name, "compiled/")
			ficheros["res/"+rel] = b.Bytes()
			carpeta, fichero, _ := strings.Cut(rel, "/")
			tipo, _, _ := strings.Cut(carpeta, "-")
			if tipo == "values" {
				for _, m := range reValores.FindAllStringSubmatch(b.String(), -1) {
					vistos[[2]string{m[1], m[2]}] = true
				}
			} else {
				vistos[[2]string{tipo, strings.TrimSuffix(fichero, filepath.Ext(fichero))}] = true
			}
		}
		_ = z.Close()
	}
	if err := zipFalso(salida, ficheros); err != nil {
		return err
	}
	if simbolos == "" {
		return nil
	}
	claves := make([][2]string, 0, len(vistos))
	for k := range vistos {
		claves = append(claves, k)
	}
	sort.Slice(claves, func(i, j int) bool {
		return claves[i][0] < claves[j][0] || claves[i][0] == claves[j][0] && claves[i][1] < claves[j][1]
	})
	var b strings.Builder
	for i, k := range claves {
		fmt.Fprintf(&b, "int %s %s 0x7f%06x\n", k[0], k[1], i)
	}
	b.WriteString("int[] styleable Cosa { 0x7f000001, 0x7f000002 }\n")
	return os.WriteFile(simbolos, []byte(b.String()), 0o600)
}

func zipFalso(ruta string, entradas map[string][]byte) error {
	nombres := make([]string, 0, len(entradas))
	for n := range entradas {
		nombres = append(nombres, n)
	}
	sort.Strings(nombres)
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	for _, n := range nombres {
		w, err := z.CreateHeader(&zip.FileHeader{Name: n, Method: zip.Store, Modified: time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)})
		if err != nil {
			return err
		}
		if _, err := w.Write(entradas[n]); err != nil {
			return err
		}
	}
	if err := z.Close(); err != nil {
		return err
	}
	return os.WriteFile(ruta, b.Bytes(), 0o600)
}
