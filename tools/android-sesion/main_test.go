// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/tools/guiontest"
)

// La sesión de Android valida, cerrándose ante la duda, el catálogo público de firmantes
// finales de los builds (apps/fyne/android/session-signers.json). Estas pruebas vivían en
// tools/pruebasfyne y llamaban al guion de Python; ahora llaman a la Go directamente.

// rutasReales son las del repositorio.
func rutasReales(t *testing.T) (fyne string, r rutas) {
	t.Helper()
	fyne = filepath.Join(guiontest.Raiz(t), "apps", "fyne")
	return fyne, rutasDe(fyne)
}

func catalogoReal(t *testing.T) (bool, map[string][]string) {
	t.Helper()
	fyne, r := rutasReales(t)
	habilitado, items, err := catalogo(filepath.Join(fyne, "android", "session-signers.json"), r.metadatos)
	if err != nil {
		t.Fatal(err)
	}
	return habilitado, items
}

// catalogoOriginal es el catálogo revisado, como JSON genérico para mutarlo.
func catalogoOriginal(t *testing.T) map[string]any {
	t.Helper()
	var v map[string]any
	if err := json.Unmarshal([]byte(guiontest.Leer(t, "apps/fyne/android/session-signers.json")), &v); err != nil {
		t.Fatal(err)
	}
	return v
}

func copia(t *testing.T, v map[string]any) map[string]any {
	t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	var c map[string]any
	if err := json.Unmarshal(raw, &c); err != nil {
		t.Fatal(err)
	}
	return c
}

func appDe(v map[string]any, i int) map[string]any {
	return v["apps"].([]any)[i].(map[string]any)
}

// leerCatalogo escribe el catálogo en un temporal y lo lee con catalogo().
func leerCatalogo(t *testing.T, valor map[string]any) error {
	t.Helper()
	raw, err := json.Marshal(valor)
	if err != nil {
		t.Fatal(err)
	}
	ruta := filepath.Join(t.TempDir(), "catalog.json")
	guiontest.Escribir(t, ruta, string(raw))
	_, r := rutasReales(t)
	_, _, err = catalogo(ruta, r.metadatos)
	return err
}

func TestPinesFinalesRevisadosPorPaqueteYSinActivarEnEjecucion(t *testing.T) {
	habilitado, items := catalogoReal(t)
	_, r := rutasReales(t)
	java, err := java(habilitado, items, nil, "conectada", r)
	if err != nil {
		t.Fatal(err)
	}
	prods, err := productos(items, r)
	if err != nil {
		t.Fatal(err)
	}
	if habilitado {
		t.Fatal("la verificación de Binder/Keystore en un dispositivo no está registrada: runtime_enabled tiene que ser false")
	}
	if len(items) != 15 {
		t.Fatalf("se esperaban 15 apps y hay %d", len(items))
	}
	pines := map[string]bool{}
	for _, ps := range items {
		for _, p := range ps {
			pines[p] = true
		}
	}
	if len(pines) != 15 {
		t.Fatalf("se esperaban 15 pines distintos y hay %d", len(pines))
	}
	if pines["975e779a17f48687ae96be7726a49c96c01180460e6873b3b3e8f303289c5f82"] {
		t.Fatal("el firmante de subida del AAB no prueba el firmante del APK")
	}
	for _, s := range []string{"HABILITADO = false", "Collections.unmodifiableMap"} {
		if !strings.Contains(java, s) {
			t.Fatalf("el Java generado no contiene %q", s)
		}
	}
	valores := map[string]bool{}
	for _, app := range prods {
		valores[app] = true
	}
	if len(valores) != len(items) {
		t.Fatalf("los productos no cubren las apps: %v", prods)
	}
	for app := range items {
		if !valores[app] {
			t.Fatalf("ningún producto apunta a %s", app)
		}
	}
	if len(prods) != 15 {
		t.Fatalf("se esperaban 15 productos y hay %d", len(prods))
	}
	for producto, app := range map[string]string{"hub": "one", "docs": "docus", "sheets": "calcus", "slides": "diapos", "pdf": "certipdf"} {
		if prods[producto] != "eu.sytue."+app {
			t.Fatalf("producto %s → %q, no eu.sytue.%s", producto, prods[producto], app)
		}
		if linea := `products.put("` + producto + `", "eu.sytue.` + app + `");`; !strings.Contains(java, linea) {
			t.Fatalf("el Java generado no contiene %s", linea)
		}
	}
}

func TestPaquetesAusentesDuplicadosOAjenosNuncaAmplianLaConfianza(t *testing.T) {
	original := catalogoOriginal(t)
	ausente := copia(t, original)
	apps := ausente["apps"].([]any)
	ausente["apps"] = apps[:len(apps)-1]
	duplicado := copia(t, original)
	duplicado["apps"] = append(duplicado["apps"].([]any), duplicado["apps"].([]any)[0])
	ajeno := copia(t, original)
	appDe(ajeno, 0)["package_name"] = "evil.app"
	sinNombre := copia(t, original)
	delete(appDe(sinNombre, 0), "package_name")
	numerico := copia(t, original)
	appDe(numerico, 0)["package_name"] = 7
	sinLista := copia(t, original)
	sinLista["apps"] = map[string]any{}
	for nombre, invalido := range map[string]map[string]any{
		"ausente": ausente, "duplicado": duplicado, "ajeno": ajeno, "sin nombre": sinNombre, "numérico": numerico, "sin lista": sinLista,
	} {
		t.Run(nombre, func(t *testing.T) {
			if leerCatalogo(t, invalido) == nil {
				t.Fatal("se acepta")
			}
		})
	}
}

func TestHuellasYActivacionInvalidasSeRechazan(t *testing.T) {
	original := catalogoOriginal(t)
	for _, valor := range []any{
		[]any{},
		[]any{""},
		[]any{"certificate"},
		[]any{strings.Repeat("A", 64)},
		[]any{strings.Repeat("0", 64), strings.Repeat("0", 64)},
		[]any{strings.Repeat("0", 64), 7},
		[]any{"0", "1", "2", "3", "4", "5", "6", "7", "8"},
		strings.Repeat("0", 64),
	} {
		invalido := copia(t, original)
		appDe(invalido, 0)["certificate_sha256"] = valor
		if leerCatalogo(t, invalido) == nil {
			t.Errorf("se acepta la huella %v", valor)
		}
	}
	for _, valor := range []any{"true", 1, nil} {
		invalido := copia(t, original)
		invalido["runtime_enabled"] = valor
		if leerCatalogo(t, invalido) == nil {
			t.Errorf("se acepta runtime_enabled %v", valor)
		}
	}
	for _, valor := range []any{2, "1", nil, false} {
		invalido := copia(t, original)
		invalido["protocol_version"] = valor
		if leerCatalogo(t, invalido) == nil {
			t.Errorf("se acepta protocol_version %v", valor)
		}
	}
	// Python comparaba con `!= 1`, y para él 1.0 y True son 1: se sigue aceptando lo mismo.
	for _, valor := range []any{1.0, true} {
		valido := copia(t, original)
		valido["protocol_version"] = valor
		if err := leerCatalogo(t, valido); err != nil {
			t.Errorf("protocol_version %v: %v", valor, err)
		}
	}
}

func TestMapaDeProductosRechazaMetadatosAusentesDuplicadosOCambiados(t *testing.T) {
	_, items := catalogoReal(t)
	_, reales := rutasReales(t)
	fuentes, err := fyneApps(reales.metadatos)
	if err != nil || len(fuentes) == 0 {
		t.Fatalf("sin FyneApp.toml: %v", err)
	}
	for _, mutacion := range []string{"missing", "duplicate", "scheme", "package", "toml roto"} {
		t.Run(mutacion, func(t *testing.T) {
			raiz := filepath.Join(t.TempDir(), "cmd")
			for _, f := range fuentes {
				guiontest.Escribir(t, filepath.Join(raiz, filepath.Base(filepath.Dir(f)), "FyneApp.toml"), guiontest.Leer(t, f))
			}
			docs := filepath.Join(raiz, "docus", "FyneApp.toml")
			texto := guiontest.Leer(t, docs)
			switch mutacion {
			case "missing":
				if err := os.Remove(docs); err != nil {
					t.Fatal(err)
				}
			case "duplicate":
				guiontest.Escribir(t, filepath.Join(raiz, "another", "FyneApp.toml"), texto)
			case "scheme":
				guiontest.Escribir(t, docs, strings.ReplaceAll(texto, `"sytue-docs"`, `"sytue-slides"`))
			case "package":
				guiontest.Escribir(t, docs, strings.ReplaceAll(texto, `"eu.sytue.docus"`, `"eu.sytue.unknown"`))
			default:
				guiontest.Escribir(t, docs, texto+"\n[Details]\n")
			}
			r := reales
			r.metadatos = raiz
			if _, err := productos(items, r); err == nil {
				t.Fatal("se acepta")
			}
		})
	}
}

func TestMapaDeProductosRechazaProductoDeAlmacenamientoDuplicadoODesconocido(t *testing.T) {
	_, items := catalogoReal(t)
	_, reales := rutasReales(t)
	lista := strings.Fields(guiontest.Leer(t, "apps/nucleo/storage/products.txt"))
	for _, cambio := range []string{"duplicate", "unknown", "mayúsculas", "falta"} {
		t.Run(cambio, func(t *testing.T) {
			l := append([]string(nil), lista...)
			switch cambio {
			case "duplicate":
				l[len(l)-1] = l[0]
			case "unknown":
				l[len(l)-1] = "foreign"
			case "mayúsculas":
				l[len(l)-1] = strings.ToUpper(l[len(l)-1])
			default:
				l = l[:len(l)-1]
			}
			r := reales
			r.catalogoProductos = filepath.Join(t.TempDir(), "products.txt")
			guiontest.Escribir(t, r.catalogoProductos, strings.Join(l, "\n"))
			if _, err := productos(items, r); err == nil {
				t.Fatal("se acepta")
			}
		})
	}
}

func TestElManifiestoDeclaraSoloLosQuincePaquetesConocidos(t *testing.T) {
	_, items := catalogoReal(t)
	mail := "eu.sytue.mail"
	queries, err := manifiesto(items, "queries", &mail)
	if err != nil {
		t.Fatal(err)
	}
	proveedor, err := manifiesto(items, "components", &mail)
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(queries, "<package "); n != 15 {
		t.Fatalf("queries declara %d paquetes, no 15\n%s", n, queries)
	}
	if strings.Contains(queries, "QUERY_ALL_PACKAGES") {
		t.Fatal("queries pide QUERY_ALL_PACKAGES")
	}
	for _, s := range []string{`android:authorities="eu.sytue.mail.sytue.sesion"`, `android:exported="false"`, `android:grantUriPermissions="false"`} {
		if !strings.Contains(proveedor, s) {
			t.Fatalf("el proveedor no contiene %s\n%s", s, proveedor)
		}
	}
	demo := "eu.sytue.fyne.demo"
	if _, err := manifiesto(items, "components", &demo); err == nil {
		t.Fatal("la demo declara un broker de sesión")
	}
	if _, err := manifiesto(items, "queries", nil); err == nil {
		t.Fatal("sin --package se declara un broker de sesión")
	}
}

// Sytue Office (SYTUE_ARBOL=cmd-local) no comparte sesión con nadie: su SesionFirmas sale
// deshabilitada, sin pines ni productos, y nada le da un broker o un pin (docs/roadmap.md,
// «Sytue Office»).
func TestSesionDeSytueOfficeNoConfiaEnNadieYQuedaDeshabilitada(t *testing.T) {
	java, err := java(false, nil, nil, "local", rutas{})
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"HABILITADO = false", "PAQUETES = Collections.unmodifiableMap(pins);"} {
		if !strings.Contains(java, s) {
			t.Fatalf("la SesionFirmas de la edición no contiene %q\n%s", s, java)
		}
	}
	for _, s := range []string{"pins.put(", "products.put("} {
		if strings.Contains(java, s) {
			t.Fatalf("la SesionFirmas de la edición confía en alguien (%q)\n%s", s, java)
		}
	}
	if strings.Contains(strings.ReplaceAll(java, "package eu.sytue.nativo;", ""), "eu.sytue.") {
		t.Fatalf("la SesionFirmas de la edición nombra un paquete de la conectada\n%s", java)
	}
}

func TestSesionDeSytueOfficeNuncaAceptaUnBrokerNiUnPin(t *testing.T) {
	apps := map[string][]string{"eu.sytue.drive": {strings.Repeat("a", 64)}}
	for caso, f := range map[string]func() (string, error){
		"habilitada": func() (string, error) { return java(true, nil, nil, "local", rutas{}) },
		"con pines":  func() (string, error) { return java(false, apps, nil, "local", rutas{}) },
		"con productos": func() (string, error) {
			return java(false, nil, map[string]string{"drive": "eu.sytue.drive"}, "local", rutas{})
		},
		"edición desconocida": func() (string, error) { return java(false, nil, nil, "otra", rutas{}) },
	} {
		if _, err := f(); err == nil {
			t.Errorf("%s: se acepta", caso)
		}
	}
}

// --- la orden, sobre un árbol de mentira --------------------------------------------
// Quince apps inventadas con su catálogo, su products.txt y una demo. Las huellas de lo
// que imprime son las que daba android-sesion.py sobre este mismo árbol (medidas con él,
// con python3, antes de borrarlo): el Java y el manifiesto salen byte a byte iguales.

func arbolDeMentira(t *testing.T) string {
	t.Helper()
	raiz := t.TempDir()
	fyne := filepath.Join(raiz, "fyne")
	prods := []string{"bases", "calcus", "calendar", "cast", "certipdf", "contacts", "diapos", "docus", "drive", "erp", "hub", "mail", "notes", "photos", "rooms"}
	apps := make([]any, 0, len(prods))
	for i, p := range prods {
		app, esquema := p+"app", "sytue-"+p
		if p == "hub" {
			app, esquema = "uno", "sytue-one"
		}
		guiontest.Escribir(t, filepath.Join(fyne, "cmd", app, "FyneApp.toml"),
			fmt.Sprintf("Website = \"x\"\n[Details]\n  ID = %q\n  Build = 1\n[Development]\n  esquema = %q\n", "eu.sytue."+app, esquema))
		var pines []any
		for k := i % 3; k >= 0; k-- {
			s := sha256.Sum256(fmt.Appendf(nil, "%s%d", app, k))
			pines = append(pines, hex.EncodeToString(s[:]))
		}
		apps = append(apps, map[string]any{"package_name": "eu.sytue." + app, "certificate_sha256": pines})
	}
	guiontest.Escribir(t, filepath.Join(fyne, "cmd", "demo", "FyneApp.toml"), "[Details]\nID = \"eu.sytue.fyne.demo\"\n")
	catalogo, err := json.MarshalIndent(map[string]any{"protocol_version": 1, "runtime_enabled": false, "apps": apps}, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	guiontest.Escribir(t, filepath.Join(fyne, "android", "session-signers.json"), string(catalogo))
	guiontest.Escribir(t, filepath.Join(raiz, "nucleo", "storage", "products.txt"), strings.Join(prods, "\n")+"\n")
	return fyne
}

type resultado struct {
	codigo          int
	salida, errores string
}

func correr(args ...string) resultado {
	var salida, errores bytes.Buffer
	codigo := ejecutar(args, &salida, &errores)
	return resultado{codigo, salida.String(), errores.String()}
}

func huella(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])
}

func TestLaOrdenSacaLoMismoQueElGuion(t *testing.T) {
	fyne := arbolDeMentira(t)
	for _, c := range []struct {
		args   []string
		huella string
	}{
		{[]string{"java", "-"}, "ba424f1333b93316e3a0e4ce4c44d7489aa205d76615a63293ab8356cef48e7b"},
		{[]string{"queries", "-", "--package", "eu.sytue.mailapp"}, "7b131f5d36450658babd9454c2ffbc4c000654a582a10d586a0aa5a945c76617"},
		{[]string{"components", "-", "--package=eu.sytue.uno"}, "30da7f6bae195090703747831711f6b8c15ce5d2ff7292f6efe4542608025343"},
		{[]string{"--edicion", "local", "java", "-"}, "9251898da0c13a74a29bf760a95b8ce08a61158594e5a81e21eff0a8640ddf23"},
	} {
		r := correr(append(c.args, "--fyne", fyne)...)
		if r.codigo != 0 || huella(r.salida) != c.huella {
			t.Errorf("%v: código %d, huella %s\n%s%s", c.args, r.codigo, huella(r.salida), r.salida, r.errores)
		}
	}
	// A un fichero: el mismo texto sin el salto que añade `print`, y su carpeta creada.
	destino := filepath.Join(t.TempDir(), "generated", "eu", "sytue", "nativo", "SesionFirmas.java")
	if r := correr("java", destino, "--fyne", fyne); r.codigo != 0 || r.salida != "" {
		t.Fatalf("%+v", r)
	}
	if escrito := guiontest.Leer(t, destino); huella(escrito+"\n") != "ba424f1333b93316e3a0e4ce4c44d7489aa205d76615a63293ab8356cef48e7b" {
		t.Fatalf("el fichero no es el Java del guion:\n%s", escrito)
	}
	// La edición local no lee nada de la conectada: ni siquiera hace falta que exista.
	if r := correr("java", "-", "--edicion", "local", "--fyne", filepath.Join(t.TempDir(), "nada")); r.codigo != 0 {
		t.Fatalf("la edición local lee la conectada: %+v", r)
	}
}

func TestCodigosDeSalidaComoArgparse(t *testing.T) {
	fyne := arbolDeMentira(t)
	for _, c := range []struct {
		args   []string
		codigo int
	}{
		{[]string{"components", "-", "--package", "eu.sytue.fyne.demo"}, 1},
		{[]string{"components", "-"}, 1},
		{[]string{"java", "-", "--catalog", filepath.Join(fyne, "no-existe.json")}, 1},
		{[]string{"components", "-", "--edicion", "local"}, 2},
		{[]string{"java"}, 2},
		{[]string{}, 2},
		{[]string{"otra", "-"}, 2},
		{[]string{"java", "-", "--edicion", "otra"}, 2},
		{[]string{"java", "-", "sobra"}, 2},
		{[]string{"java", "-", "--package"}, 2},
		{[]string{"java", "-", "--desconocida", "x"}, 2},
		{[]string{"java", "-", "-x"}, 2},
		{[]string{"--ed", "local", "java", "-"}, 0},
		{[]string{"java", "-", "--", "x"}, 2},
		{[]string{"--help"}, 0},
	} {
		if r := correr(append(c.args, "--fyne", fyne)...); r.codigo != c.codigo {
			t.Errorf("%v: código %d, no %d\n%s", c.args, r.codigo, c.codigo, r.errores)
		}
	}
}

// Los finales de línea de Windows en un FyneApp.toml se leían como en Python (modo
// texto): el mismo resultado.
func TestFyneAppConFinalesDeWindows(t *testing.T) {
	fyne := arbolDeMentira(t)
	docs := filepath.Join(fyne, "cmd", "docusapp", "FyneApp.toml")
	guiontest.Escribir(t, docs, strings.ReplaceAll(guiontest.Leer(t, docs), "\n", "\r\n"))
	if r := correr("java", "-", "--fyne", fyne); r.codigo != 0 || huella(r.salida) != "ba424f1333b93316e3a0e4ce4c44d7489aa205d76615a63293ab8356cef48e7b" {
		t.Fatalf("%+v", r)
	}
}

// json.dumps de Python, para las cadenas que van al Java.
func TestCadenaJSONComoPython(t *testing.T) {
	for entrada, salida := range map[string]string{
		"eu.sytue.mail": `"eu.sytue.mail"`,
		`a"b\c`:         `"a\"b\\c"`,
		"\n\t\x01":      `"\n\t\u0001"`,
		"é😀":            `"\u00e9\ud83d\ude00"`,
		"<&>":           `"<&>"`,
		"\x7f":          `"\u007f"`,
	} {
		if got := cadenaJSON(entrada); got != salida {
			t.Errorf("cadenaJSON(%q) = %s, no %s", entrada, got, salida)
		}
	}
}
