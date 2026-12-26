// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

const aarDePrueba = `<manifest xmlns:android="http://schemas.android.com/apk/res/android"
    xmlns:tools="http://schemas.android.com/tools" package="com.ejemplo">
    <uses-sdk android:minSdkVersion="21" />%s
</manifest>`

func TestLosComponentesRevisadosPasan(t *testing.T) {
	_, decl, err := declaraciones(fmt.Appendf(nil, aarDePrueba, `
            <uses-permission android:name="com.google.android.apps.aicore.service.BIND_SERVICE" />
            <queries><package android:name="com.google.android.aicore" /></queries>
            <application><provider android:name="com.google.mlkit.common.internal.MlKitInitProvider"
                android:authorities="${applicationId}.mlkitinitprovider" tools:node="merge" /></application>`), "prueba")
	if err != nil {
		t.Fatal(err)
	}
	hallado := map[declarado]bool{}
	for _, d := range decl {
		hallado[d.declarado] = true
	}
	quiero := map[declarado]bool{
		{"uses-permission", "com.google.android.apps.aicore.service.BIND_SERVICE"}: true,
		{"queries/package", "com.google.android.aicore"}:                           true,
		{"provider", "com.google.mlkit.common.internal.MlKitInitProvider"}:         true,
	}
	if fmt.Sprint(hallado) != fmt.Sprint(quiero) {
		t.Fatalf("declaraciones = %v, quiero %v", hallado, quiero)
	}
}

func TestUnComponenteSinRevisarParaElEmpaquetado(t *testing.T) {
	for _, nuevo := range []string{
		`<application><service android:name="com.google.Nuevo" /></application>`,
		`<uses-permission android:name="android.permission.READ_CONTACTS" />`,
		`<application android:usesCleartextTraffic="true" />`,
		`<uses-feature android:name="android.hardware.camera" />`,
	} {
		_, _, err := declaraciones(fmt.Appendf(nil, aarDePrueba, nuevo), "prueba")
		var fin errSalida
		if !errors.As(err, &fin) || !strings.Contains(fin.mensaje, "que no está revisado") {
			t.Errorf("%s: err = %v, quiero un SystemExit de «no está revisado»", nuevo, err)
		}
	}
}

func TestElCanalDeMetricasNuncaSeQueda(t *testing.T) {
	canal := 0
	for d := range descartados {
		if strings.Contains(d.nombre, "datatransport") {
			canal++
			if componentes[d] {
				t.Errorf("%v está en componentes y en descartados", d)
			}
		}
	}
	if canal != 3 {
		t.Fatalf("%d declaraciones del transporte en descartados, quiero 3", canal)
	}
	for d := range componentes {
		if strings.Contains(d.nombre, "datatransport") {
			t.Errorf("%v: el transporte de métricas no entra en el manifiesto", d)
		}
	}
}

// TestPrepararComoElGuion corre `preparar` en cada árbol de juguete y lo compara con lo
// que dejaba android-mlkit.py con los mismos AAR (testdata/preparar): el mensaje, cada
// fichero con su suma y, en el completo, el manifiesto entero.
func TestPrepararComoElGuion(t *testing.T) {
	casos := escenarios(t)
	casos["sin-cache"] = casos["completo"]
	for nombre, arbol := range casos {
		t.Run(nombre, func(t *testing.T) {
			dir := t.TempDir()
			fyne, cache := arbolDePrueba(t, dir, arbol)
			if nombre == "sin-cache" {
				comunes, _ := filepath.Glob(filepath.Join(cache, "*-common.aar"))
				if len(comunes) != 1 || os.Remove(comunes[0]) != nil {
					t.Fatalf("no puedo quitar common de la caché: %v", comunes)
				}
			}
			salida := filepath.Join(dir, "salida")
			// Una salida vieja se borra entera antes de empezar.
			if err := os.MkdirAll(filepath.Join(salida, "jars", "vieja"), 0o750); err != nil {
				t.Fatal(err)
			}
			var texto bytes.Buffer
			m := nuevoMLKit(fyne, &texto)
			obtenido := resultado(t, m.preparar(cache, salida), texto.String(), cache, salida)
			quiero, err := os.ReadFile(filepath.Join("testdata", "preparar", nombre+".txt"))
			if err != nil {
				t.Fatal(err)
			}
			if obtenido != string(quiero) {
				t.Fatalf("preparar no deja lo que dejaba el guion:\n--- obtenido\n%s--- quiero\n%s", obtenido, quiero)
			}
			if nombre != "completo" {
				return
			}
			manifiesto, _ := os.ReadFile(filepath.Join(salida, "manifiesto.xml"))
			quiero, _ = os.ReadFile(filepath.Join("testdata", "preparar", "manifiesto.xml"))
			if !bytes.Equal(manifiesto, quiero) {
				t.Fatalf("manifiesto.xml:\n%s\nquiero:\n%s", manifiesto, quiero)
			}
		})
	}
}

// resultado es el resumen de una corrida de preparar, en el formato de testdata/preparar:
// lo que dijo y cada carpeta o fichero de la salida, con su suma.
func resultado(t *testing.T, err error, texto, cache, salida string) string {
	t.Helper()
	var lineas []string
	var fin errSalida
	switch {
	case err == nil:
		lineas = append(lineas, "salida: "+strings.TrimRight(texto, "\n"))
	case errors.As(err, &fin):
		lineas = append(lineas, "error: "+strings.ReplaceAll(fin.mensaje, cache, "<cache>"))
	default:
		t.Fatalf("preparar: %v", err)
	}
	var rutas []string
	_ = filepath.WalkDir(salida, func(ruta string, d fs.DirEntry, err error) error {
		if err != nil || ruta == salida {
			return err
		}
		rel, _ := filepath.Rel(salida, ruta)
		rel = filepath.ToSlash(rel)
		if d.IsDir() {
			rutas = append(rutas, rel+"/")
			return nil
		}
		datos, err := os.ReadFile(ruta) //nolint:gosec // G304: la salida de la prueba.
		if err != nil {
			return err
		}
		suma := sha256.Sum256(datos)
		rutas = append(rutas, rel+" "+hex.EncodeToString(suma[:]))
		return nil
	})
	// El orden de `sorted(Path.rglob("*"))`: por componentes (la «/» de las carpetas solo
	// marca qué son).
	clave := func(r string) string { return strings.TrimSuffix(strings.Fields(r)[0], "/") }
	sort.SliceStable(rutas, func(i, j int) bool { return menorRuta(clave(rutas[i]), clave(rutas[j])) })
	return strings.Join(append(lineas, rutas...), "\n") + "\n"
}

// menorRuta es el orden de dos PurePosixPath: componente a componente.
func menorRuta(a, b string) bool {
	pa, pb := strings.Split(a, "/"), strings.Split(b, "/")
	for i := 0; i < len(pa) && i < len(pb); i++ {
		if pa[i] != pb[i] {
			return pa[i] < pb[i]
		}
	}
	return len(pa) < len(pb)
}
