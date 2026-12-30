// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/tools/internal/pyjson"
	"git.sytue.eu/sytue/one/tools/internal/xmlpy"
)

// TestComoElGuion corre cada caso de testdata/widgets con el aapt2 falso y compara lo
// que deja con lo que dejaba android-widgets.py: los mismos ficheros byte a byte (el
// manifiesto, los values de cada idioma, los iconos adaptativos, sytue-widget.json, las
// R de ML Kit), las mismas órdenes de aapt2 y los mismos errores.
func TestComoElGuion(t *testing.T) {
	for nombre, c := range casos {
		t.Run(nombre, func(t *testing.T) {
			base := t.TempDir()
			fyne := arbolDeJuguete(t, filepath.Join(base, "arbol"))
			raiz := filepath.Join(base, "raiz")
			o := montar(t, raiz, fyne, c)
			registro := filepath.Join(base, "registro")
			t.Setenv(variableAAPT2, "1")
			t.Setenv("AAPT2_FALSO_REGISTRO", registro)
			o.aapt2 = os.Args[0]
			var salida bytes.Buffer
			o.salida, o.errores = &salida, &salida
			var err error
			if c.office {
				err = prepararOffice(o)
			} else {
				err = preparar(o)
			}
			obtenido := volcado(t, raiz, registro, err)
			quiero, e := os.ReadFile(filepath.Join("testdata", "widgets", nombre+".txt"))
			if e != nil {
				t.Fatal(e)
			}
			if obtenido != string(quiero) {
				t.Fatalf("no deja lo que dejaba el guion:\n--- obtenido\n%s--- quiero\n%s--- aapt2\n%s", obtenido, quiero, salida.String())
			}
		})
	}
}

// TestElManifiestoYElCatalogoDeUnCaso mira por dentro lo que el caso «legado» deja: lo
// que las sumas de TestComoElGuion no explican.
func TestElManifiestoYElCatalogoDeUnCaso(t *testing.T) {
	base := t.TempDir()
	fyne := arbolDeJuguete(t, filepath.Join(base, "arbol"))
	o := montar(t, filepath.Join(base, "raiz"), fyne, casos["legado"])
	t.Setenv(variableAAPT2, "1")
	o.aapt2, o.salida, o.errores = os.Args[0], &bytes.Buffer{}, &bytes.Buffer{}
	if err := preparar(o); err != nil {
		t.Fatal(err)
	}
	// El aapt2 falso deja el manifiesto de texto tal cual lo escribió android-widgets.
	manifiesto, err := os.ReadFile(filepath.Join(o.apkRoot, "AndroidManifest.xml"))
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{
		`<?xml version='1.0' encoding='utf-8'?>` + "\n",
		`<receiver android:name="eu.sytue.nativo.Widgets" android:exported="false" android:label="Sytue Prueba's">`,
		`<meta-data android:name="android.appwidget.provider" android:resource="@xml/sytue_widget_info" />`,
		`android:icon="@mipmap/icon"`, "ExistingService", "eu.sytue.prueba.existing", "sytue-mail",
		`android:name="eu.sytue.nativo.RefrescoWidgets" android:permission="android.permission.BIND_JOB_SERVICE"`,
	} {
		if !strings.Contains(string(manifiesto), s) {
			t.Errorf("el manifiesto no lleva %s\n%s", s, manifiesto)
		}
	}
	for _, n := range []string{"classes.dex", "lib/arm64-v8a/libSytue_Prueba.so", "assets/existing.txt"} {
		if datos, _ := os.ReadFile(filepath.Join(o.apkRoot, n)); string(datos) != "existing artifact" {
			t.Errorf("%s cambió: %q", n, datos)
		}
	}
	es, _ := os.ReadFile(filepath.Join(o.apkRoot, "res", "values-es", "sytue_widget.xml"))
	if quiero := `<string name="sytue_widget_open" formatted="false">Ábrelo \'ya\'</string>`; !strings.Contains(string(es), quiero) {
		t.Errorf("values-es sin %s:\n%s", quiero, es)
	}
	if quiero := `<string name="sytue_widget_description" formatted="false">Correo (es)</string>`; !strings.Contains(string(es), quiero) {
		t.Errorf("values-es sin %s:\n%s", quiero, es)
	}
	datos, err := os.ReadFile(filepath.Join(o.apkRoot, "assets", "sytue-widget.json"))
	if err != nil {
		t.Fatal(err)
	}
	var config struct {
		Actions []string                  `json:"actions"`
		Locales map[string]map[string]any `json:"locales"`
	}
	if err := json.Unmarshal(datos, &config); err != nil {
		t.Fatal(err)
	}
	// «search» se ignora aunque el FyneApp.toml la declare (ADR 0078).
	if !reflect.DeepEqual(config.Actions, []string{"open", "compose"}) || len(config.Locales) != 3 {
		t.Fatalf("acciones %v, %d idiomas", config.Actions, len(config.Locales))
	}
	if config.Locales["es"]["complete"] != "complete · es" {
		t.Errorf("sin el rótulo de la casilla de una tarea: %v", config.Locales["es"])
	}
	if config.Locales["es"]["open"] != "Ábrelo 'ya'" || config.Locales["fr"]["description"] != "Correo (fr)" {
		t.Fatalf("rótulos %v", config.Locales)
	}
	if _, ok := config.Locales["en"]["unread"].(map[string]any); !ok {
		t.Fatalf("en.unread no es un diccionario: %v", config.Locales["en"]["unread"])
	}
}

// TestElReceptorOyeLoQueCambiaLoPintado: sin estos avisos, un cambio de hora, de zona o de
// idioma dejaba el widget con el día y los textos de antes hasta el siguiente repintado.
// Los mismos que entiende WidgetSnapshot.cambiaLoPintado, y el receptor sigue sin exportar.
func TestElReceptorOyeLoQueCambiaLoPintado(t *testing.T) {
	base := t.TempDir()
	fyne := arbolDeJuguete(t, filepath.Join(base, "arbol"))
	o := montar(t, filepath.Join(base, "raiz"), fyne, casos["legado"])
	t.Setenv(variableAAPT2, "1")
	o.aapt2, o.salida, o.errores = os.Args[0], &bytes.Buffer{}, &bytes.Buffer{}
	if err := preparar(o); err != nil {
		t.Fatal(err)
	}
	raiz, err := xmlpy.Leer(filepath.Join(o.apkRoot, "AndroidManifest.xml"))
	if err != nil {
		t.Fatal(err)
	}
	receptor := con(raiz.Primero("application"), "receiver", "eu.sytue.nativo.Widgets")
	if atributo(receptor, "exported") != "false" {
		t.Error("el receptor de los widgets se exporta")
	}
	java, err := os.ReadFile(filepath.Join("..", "..", "apps", "fyne", "android", "java", "eu", "sytue", "nativo", "WidgetSnapshot.java"))
	if err != nil {
		t.Fatal(err)
	}
	filtro := receptor.Primero("intent-filter")
	for _, accion := range []string{"TIME_SET", "TIMEZONE_CHANGED", "LOCALE_CHANGED"} {
		accion = "android.intent.action." + accion
		if con(filtro, "action", accion) == nil {
			t.Errorf("el receptor no declara %s", accion)
		}
		if !strings.Contains(string(java), `"`+accion+`".equals(accion)`) {
			t.Errorf("WidgetSnapshot.cambiaLoPintado no conoce %s", accion)
		}
	}
}

// TestLaMuestraDelSelectorEsLaDelProducto: una sola, con el nombre que lleva
// sytue_widget_info.xml, y en Calendar la de los dos eventos.
func TestLaMuestraDelSelectorEsLaDelProducto(t *testing.T) {
	info, err := os.ReadFile(filepath.Join("..", "..", "apps", "fyne", "android", "res", "xml", "sytue_widget_info.xml"))
	if err != nil {
		t.Fatal(err)
	}
	if quiero := `android:previewLayout="@layout/` + strings.TrimSuffix(muestra, ".xml") + `"`; !strings.Contains(string(info), quiero) {
		t.Errorf("sytue_widget_info.xml sin %s", quiero)
	}
	for producto, quiero := range map[string]string{"calendar": muestraCalendar, "mail": muestra} {
		res := filepath.Join(t.TempDir(), "res")
		if err := copiarArbol(filepath.Join("..", "..", "apps", "fyne", "android", "res"), res); err != nil {
			t.Fatal(err)
		}
		esperada, err := os.ReadFile(filepath.Join(res, "layout", quiero))
		if err != nil {
			t.Fatal(err)
		}
		if err := elegirMuestra(res, producto); err != nil {
			t.Fatal(err)
		}
		if queda, _ := os.ReadFile(filepath.Join(res, "layout", muestra)); !bytes.Equal(queda, esperada) {
			t.Errorf("%s no enseña %s", producto, quiero)
		}
		if _, err := os.Stat(filepath.Join(res, "layout", muestraCalendar)); err == nil {
			t.Errorf("%s: se queda %s", producto, muestraCalendar)
		}
	}
}

// --- Los componentes del widget con la app cerrada --------------------------

func manifiestoFondo(t *testing.T) (*xmlpy.Elemento, *xmlpy.Elemento) {
	t.Helper()
	raiz, err := xmlpy.Analizar([]byte(`<manifest xmlns:android="http://schemas.android.com/apk/res/android"
            package="eu.sytue.mail"><uses-permission android:name="android.permission.INTERNET" />
            <application android:label="Sytue Mail" /></manifest>`))
	if err != nil {
		t.Fatal(err)
	}
	app := raiz.Primero("application")
	return raiz, app
}

func con(e *xmlpy.Elemento, etiqueta, n string) *xmlpy.Elemento {
	if e == nil {
		return nil
	}
	return e.ConAtributo(etiqueta, nombre, n)
}

func atributo(e *xmlpy.Elemento, n string) string {
	if e == nil {
		return "<sin elemento>"
	}
	v, _ := e.Valor(attr + n)
	return v
}

func TestFondoSinGoSoloElTrabajoQueRepinta(t *testing.T) {
	raiz, app := manifiestoFondo(t)
	if err := fondo(raiz, app, "eu.sytue.mail", false); err != nil {
		t.Fatal(err)
	}
	servicio := con(app, "service", "eu.sytue.nativo.RefrescoWidgets")
	if servicio == nil || atributo(servicio, "permission") != "android.permission.BIND_JOB_SERVICE" || atributo(servicio, "exported") != "false" {
		t.Fatalf("servicio RefrescoWidgets: %v", servicio)
	}
	if v := atributo(con(servicio, "meta-data", "eu.sytue.widgets.go"), "value"); v != "false" {
		t.Fatalf("eu.sytue.widgets.go = %q, no false", v)
	}
	if con(app, "provider", "eu.sytue.nativo.RelevoWidgets") != nil {
		t.Fatal("sin Go no hay relevo y está")
	}
	if con(raiz, "uses-permission", "android.permission.ACCESS_NETWORK_STATE") != nil {
		t.Fatal("sin Go no hace falta ACCESS_NETWORK_STATE y se pidió")
	}
}

func TestFondoConGoElRelevoYElPermisoDeRed(t *testing.T) {
	raiz, app := manifiestoFondo(t)
	if err := fondo(raiz, app, "eu.sytue.mail", true); err != nil {
		t.Fatal(err)
	}
	if v := atributo(con(con(app, "service", "eu.sytue.nativo.RefrescoWidgets"), "meta-data", "eu.sytue.widgets.go"), "value"); v != "true" {
		t.Fatalf("eu.sytue.widgets.go = %q, no true", v)
	}
	relevo := con(app, "provider", "eu.sytue.nativo.RelevoWidgets")
	if atributo(relevo, "authorities") != "eu.sytue.mail.sytue.widgets" || atributo(relevo, "exported") != "true" {
		t.Fatalf("relevo %v", relevo)
	}
	permisos := raiz.Todos("uses-permission")
	nombres := make([]string, 0, len(permisos))
	for _, p := range permisos {
		nombres = append(nombres, atributo(p, "name"))
	}
	if !reflect.DeepEqual(nombres, []string{"android.permission.INTERNET", "android.permission.ACCESS_NETWORK_STATE"}) {
		t.Fatalf("permisos %v", nombres)
	}
	if raiz.Indice(permisos[len(permisos)-1]) > raiz.Indice(app) {
		t.Fatal("el último uses-permission va detrás de <application>")
	}
}

func TestFondoLosComponentesNoSeDeclaranDosVeces(t *testing.T) {
	raiz, app := manifiestoFondo(t)
	if err := fondo(raiz, app, "eu.sytue.mail", true); err != nil {
		t.Fatal(err)
	}
	if err := fondo(raiz, app, "eu.sytue.mail", true); err == nil || !strings.Contains(err.Error(), "duplicado") {
		t.Fatalf("la segunda vez: %v", err)
	}
}

func TestFondoGoEncendidoPorDecisionDelDueno(t *testing.T) {
	// Encendido por decisión del dueño (2026-11-07), aún sin la prueba del runbook en un
	// teléfono. Apagarlo es un commit revisado: esta prueba cambia con él.
	if !fondoGo {
		t.Fatal("fondoGo = false")
	}
}

// --- El árbol de verdad -----------------------------------------------------

// fyneDelArbol es apps/fyne desde esta carpeta.
var fyneDelArbol = filepath.Join("..", "..", "apps", "fyne")

// sinLaConectada: un árbol autónomo de Sytue Office no trae la edición conectada
// (apps/fyne/cmd) y sí el vendor/ de su espacio de trabajo en la raíz; allí los widgets
// de la conectada no tienen app con que probarse y los prueba sytue-one. En sytue-one
// es siempre falso.
func sinLaConectada(t *testing.T) {
	t.Helper()
	_, errCmd := os.Stat(filepath.Join(fyneDelArbol, "cmd"))
	info, errVendor := os.Stat(filepath.Join(fyneDelArbol, "..", "..", "vendor", "modules.txt"))
	if errCmd != nil && errVendor == nil && info.Mode().IsRegular() {
		t.Skip("sin apps/fyne/cmd (sytue-office): los widgets de la conectada los prueba sytue-one")
	}
}

func TestLaDemoSeEmpaquetaSinWidgets(t *testing.T) {
	sinLaConectada(t)
	// Ni lee su manifiesto ni llama a aapt2: con todo lo demás vacío, no falla.
	if err := preparar(opciones{appdir: filepath.Join(fyneDelArbol, "cmd", "demo")}); err != nil {
		t.Fatalf("la demo no lleva widgets y preparar falló: %v", err)
	}
}

func TestElCatalogoUsaLosMetadatosDeCadaAppNativa(t *testing.T) {
	sinLaConectada(t)
	tomls, err := filepath.Glob(filepath.Join(fyneDelArbol, "cmd", "*", "FyneApp.toml"))
	if err != nil {
		t.Fatal(err)
	}
	vistos := map[string]bool{}
	for _, ruta := range tomls {
		app := filepath.Dir(ruta)
		if filepath.Base(app) == "demo" {
			continue
		}
		w, err := metadatos(fyneDelArbol, app)
		if err != nil {
			t.Fatalf("%s: %v", app, err)
		}
		if vistos[w.id] {
			t.Fatalf("id repetido: %s", w.id)
		}
		vistos[w.id] = true
		esquema, _ := w.json.Valor("scheme")
		producto, _ := w.json.Valor("product")
		if esquema != "sytue-"+producto.(string) {
			t.Errorf("%s: esquema %v y producto %v", w.id, esquema, producto)
		}
		// «Buscar» ya no es una acción de los widgets (ADR 0078, 2026-11-24): cada uno
		// abre su app y, si la tiene, su acción rápida (formato 3, enmienda del mismo día).
		acciones, _ := w.json.Valor("actions")
		if a := acciones.([]string); len(a) == 0 || a[0] != "open" || slices.Contains(a, "search") {
			t.Errorf("%s: acciones %v", w.id, a)
		}
		locales, _ := w.json.Valor("locales")
		for _, l := range locales.(pyjson.Objeto) {
			rotulosDe := l.Valor.(pyjson.Objeto)
			if _, ok := rotulosDe.Valor("search"); ok {
				t.Errorf("%s/%s: rótulo «search»", w.id, l.Clave)
			}
			for _, k := range []string{"open", "calendars", "address_books", "description"} {
				if v, _ := rotulosDe.Valor(k); v == "" || v == nil {
					t.Errorf("%s/%s: falta la etiqueta %s", w.id, l.Clave, k)
				}
			}
			if v, _ := rotulosDe.Valor("updated_at"); strings.Count(v.(string), "{time}") != 1 {
				t.Errorf("%s/%s: updated_at %q no lleva un {time}", w.id, l.Clave, v)
			}
		}
	}
	if len(vistos) != 15 {
		t.Fatalf("%d apps con widget, no 15", len(vistos))
	}
}

// TestMailEnElArbolDeVerdad: el catálogo de Mail, que la prueba con aapt2 de verdad
// también mira (26 idiomas, «Abrir», los no leídos con plural).
func TestMailEnElArbolDeVerdad(t *testing.T) {
	sinLaConectada(t)
	w, err := metadatos(fyneDelArbol, filepath.Join(fyneDelArbol, "cmd", "mail"))
	if err != nil {
		t.Fatal(err)
	}
	texto, err := pyjson.Codificar(w.json, pyjson.Opciones{Unicode: true, Compacto: true})
	if err != nil {
		t.Fatal(err)
	}
	comprobarCatalogoMail(t, []byte(texto))
}

func comprobarCatalogoMail(t *testing.T, datos []byte) {
	t.Helper()
	var config struct {
		Actions []string                  `json:"actions"`
		Locales map[string]map[string]any `json:"locales"`
	}
	if err := json.Unmarshal(datos, &config); err != nil {
		t.Fatal(err)
	}
	// Mail declara «open,compose» (y «search», si aún la tuviera, se ignora: ADR 0078).
	if !reflect.DeepEqual(config.Actions, []string{"open", "compose"}) {
		t.Fatalf("acciones %v", config.Actions)
	}
	if config.Locales["es"]["open"] != "Abrir" {
		t.Fatalf("es.open = %v", config.Locales["es"]["open"])
	}
	if _, ok := config.Locales["en"]["unread"].(map[string]any); !ok {
		t.Fatalf("en.unread no es un diccionario: %v", config.Locales["en"]["unread"])
	}
	if len(config.Locales) != 26 {
		t.Fatalf("%d idiomas, no 26", len(config.Locales))
	}
}

func TestUnaRSinSuSimboloFalla(t *testing.T) {
	_, err := rJava("int string otro 0x7f010000\n", "int string lib_texto 0x0\n", "com.example.lib")
	if err == nil || !strings.Contains(err.Error(), "no está en la tabla") {
		t.Fatalf("err = %v", err)
	}
	_, err = rJava("int[] string lib_texto 0x7f010000\n", "int string lib_texto 0x0\n", "com.example.lib")
	if err == nil || !strings.Contains(err.Error(), "cambia de tipo") {
		t.Fatalf("err = %v", err)
	}
	r, err := rJava("int string lib_texto 0x7f010000\nint[] styleable Cosa { 0x7f000001 }\n",
		"int string lib_texto 0x0\nint[] styleable Cosa { 0 }\n", "com.example.lib")
	if err != nil {
		t.Fatal(err)
	}
	for _, re := range []string{
		`package com\.example\.lib;`, `public static final int lib_texto = 0x7f010000;`,
		`public static final int\[\] Cosa = \{ 0x7f000001 \};`,
	} {
		if !regexp.MustCompile(re).MatchString(r) {
			t.Errorf("R.java sin %s:\n%s", re, r)
		}
	}
}
