// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

import (
	"bufio"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// TestNingunLayoutRecortaDesdeLoYaRecortado: Truncar y Cortar reciben el texto
// COMPLETO. Un Layout que les pasa `x.Text` —lo que pintó la vez anterior— pierde el
// texto la primera vez que le toca un ancho estrecho: Fyne coloca con el tamaño de
// arranque de la ventana, el título se queda en «» o en «Docu…», y al ensanchar ya no
// vuelve. Es lo que dejaba la cabecera de «Documentos» de Drive sin título a 1280
// (auditoría del 2026-12-20). El texto entero se guarda aparte.
//
// Las excepciones son piezas que se CONSTRUYEN a cada ancho: su `canvas.Text` acaba de
// nacer con el texto entero y no se vuelve a colocar.
// VISTO EN ROJO (2026-12-20) con los diez Layout que lo hacían.
func TestNingunLayoutRecortaDesdeLoYaRecortado(t *testing.T) {
	llamada := regexp.MustCompile(`\b(?:Truncar|TruncarCara|Cortar)\(\s*([\w.]+),\s*([\w.]+)\.Text\b`)
	excepciones := map[string]string{
		"apps/erp/facturacion_mes.go": "el aviso de «recortada» se crea en la misma función, a ese ancho",
		"apps/erp/ia.go":              "cabeceraConAcciones arma la cabecera de cero a cada ancho",
		"apps/erp/informe.go":         "la cifra se crea en la misma función, a ese ancho",
	}
	usadas := map[string]bool{}
	var malas []string
	vistos := 0
	raiz := ".." // el módulo apps/fyne
	err := filepath.WalkDir(raiz, func(ruta string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if n := d.Name(); n != ".." && (strings.HasPrefix(n, ".") || n == "node_modules" || n == "upstream" || n == "patches") {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(ruta, ".go") || strings.HasSuffix(ruta, "_test.go") {
			return nil
		}
		vistos++
		rel, _ := filepath.Rel(raiz, ruta)
		rel = filepath.ToSlash(rel)
		f, err := os.Open(ruta) //nolint:gosec // G304: código del propio módulo
		if err != nil {
			return err
		}
		defer f.Close()
		lector := bufio.NewScanner(f)
		lector.Buffer(make([]byte, 0, 1<<16), 1<<22)
		for num := 1; lector.Scan(); num++ {
			linea := strings.TrimSpace(lector.Text())
			if strings.HasPrefix(linea, "//") {
				continue
			}
			for _, m := range llamada.FindAllStringSubmatch(linea, -1) {
				if m[1] != m[2] {
					continue
				}
				if _, ok := excepciones[rel]; ok {
					usadas[rel] = true
					continue
				}
				malas = append(malas, rel+":"+strconv.Itoa(num)+": "+linea)
			}
		}
		return lector.Err()
	})
	if err != nil {
		t.Fatal(err)
	}
	if vistos < 500 {
		t.Fatalf("solo se leyeron %d ficheros: ¿ha cambiado la raíz?", vistos)
	}
	for _, m := range malas {
		t.Errorf("recorta desde lo ya recortado; guarda el texto entero aparte:\n  %s", m)
	}
	for rel := range excepciones {
		if !usadas[rel] {
			t.Errorf("la excepción de %s ya no hace falta: quítala", rel)
		}
	}
}
