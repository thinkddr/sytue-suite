// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package main

import (
	"archive/zip"
	"bytes"
	"context"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// Las pruebas con el aapt2 y el android.jar del SDK que pasa empaquetar.sh
// (SYTUE_AAPT2 y SYTUE_ANDROID_JAR): recursos compilados de verdad, con las apps de
// apps/fyne. Sin ellos se saltan; lo demás lo prueba el aapt2 falso.

// recursosReales es un APK ya extraído, con sus artefactos y el manifiesto que dejó Fyne.
type recursosReales struct {
	opciones
	raiz string
}

func conAAPT2(t *testing.T) (aapt2, jar string) {
	t.Helper()
	aapt2, jar = os.Getenv("SYTUE_AAPT2"), os.Getenv("SYTUE_ANDROID_JAR")
	if aapt2 == "" || jar == "" {
		t.Skip("faltan SYTUE_AAPT2 y SYTUE_ANDROID_JAR (el aapt2 y el android.jar del SDK que pasa empaquetar.sh): la prueba no puede compilar recursos")
	}
	return aapt2, jar
}

const manifiestoMail = `<manifest xmlns:android="http://schemas.android.com/apk/res/android"
            package="eu.sytue.mail" android:versionCode="77" android:versionName="9.1.2">
            <uses-permission android:name="android.permission.INTERNET" />
            <application android:label="Sytue Mail" android:debuggable="false">
            <activity android:name="org.golang.app.GoNativeActivity" android:exported="true"
                android:launchMode="singleTask">
                <meta-data android:name="android.app.lib_name" android:value="Sytue_Mail" />
                <intent-filter><action android:name="android.intent.action.VIEW" />
                <data android:scheme="sytue-mail" /></intent-filter></activity>
            <service android:name="eu.sytue.nativo.ExistingService" android:exported="false" />
            <provider android:name="eu.sytue.nativo.ExistingProvider"
                android:authorities="eu.sytue.mail.existing" android:exported="false" />
            </application></manifest>`

var artefactosMail = []string{"classes.dex", "lib/arm64-v8a/libSytue_Mail.so", "assets/existing.txt"}

func montarReal(t *testing.T, app, manifiesto string) *recursosReales {
	t.Helper()
	aapt2, jar := conAAPT2(t)
	raiz := t.TempDir()
	r := &recursosReales{raiz: raiz, opciones: opciones{
		appdir: filepath.Join(fyneDelArbol, filepath.FromSlash(app)), manifiesto: filepath.Join(raiz, "AndroidManifest.xml"),
		apkRoot: filepath.Join(raiz, "apk"), aapt2: aapt2, androidJar: jar, minSDK: 24, targetSDK: 36,
		fyne: fyneDelArbol, edicion: "conectada", salida: os.Stdout, errores: os.Stderr,
	}}
	escribirPrueba(t, r.manifiesto, manifiesto)
	for _, n := range artefactosMail {
		escribirPrueba(t, filepath.Join(r.apkRoot, n), "existing artifact")
	}
	return r
}

func (r *recursosReales) icono(t *testing.T, relativo string) {
	t.Helper()
	datos, err := os.ReadFile(filepath.Join(r.appdir, "Icon.png"))
	if err != nil {
		t.Fatal(err)
	}
	escribirPrueba(t, filepath.Join(r.apkRoot, "res", relativo), string(datos))
}

// volcar empaqueta el APK extraído y devuelve `aapt2 dump xmltree` de una entrada.
func (r *recursosReales) volcar(t *testing.T, entrada string) string {
	t.Helper()
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	err := filepath.WalkDir(r.apkRoot, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, err := filepath.Rel(r.apkRoot, p)
		if err != nil {
			return err
		}
		w, err := z.Create(filepath.ToSlash(rel))
		if err != nil {
			return err
		}
		datos, err := os.ReadFile(p) //nolint:gosec // G304: el APK de la prueba.
		if err != nil {
			return err
		}
		_, err = w.Write(datos)
		return err
	})
	if err != nil || z.Close() != nil {
		t.Fatal(err)
	}
	ruta := filepath.Join(r.raiz, "resources.apk")
	if err := os.WriteFile(ruta, b.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	salida, err := exec.CommandContext(context.Background(), r.aapt2, "dump", "xmltree", ruta, "--file", entrada).Output() //nolint:gosec // G204: el aapt2 del SDK.
	if err != nil {
		t.Fatalf("aapt2 dump %s: %v", entrada, err)
	}
	return string(salida)
}

func (r *recursosReales) verificar(t *testing.T) string {
	t.Helper()
	if err := preparar(r.opciones); err != nil {
		t.Fatal(err)
	}
	dump := r.volcar(t, "AndroidManifest.xml")
	for _, v := range []string{
		"eu.sytue.nativo.Widgets", "android.appwidget.provider", "sytue-mail",
		"Sytue_Mail", "ExistingService", "ExistingProvider", "eu.sytue.mail.existing",
		"eu.sytue.nativo.RefrescoWidgets", "android.permission.BIND_JOB_SERVICE",
		"versionCode(0x0101021b)=77", "minSdkVersion(0x0101020c)=24", "targetSdkVersion(0x01010270)=36",
	} {
		if !strings.Contains(dump, v) {
			t.Fatalf("el manifiesto compilado no contiene %s\n%s", v, dump)
		}
	}
	if !regexp.MustCompile(`resource\(0x01010025\)=@0x7f[0-9a-f]+`).MatchString(dump) {
		t.Fatalf("el manifiesto no enlaza el recurso del widget\n%s", dump)
	}
	if info := r.volcar(t, "res/xml/sytue_widget_info.xml"); !regexp.MustCompile(`initialLayout\(0x01010251\)=@0x7f[0-9a-f]+`).MatchString(info) {
		t.Fatalf("sytue_widget_info.xml sin initialLayout\n%s", info)
	}
	if layout := r.volcar(t, "res/layout/sytue_widget.xml"); !strings.Contains(layout, "TextView") {
		t.Fatalf("el layout del widget no tiene TextView\n%s", layout)
	}
	for _, n := range artefactosMail {
		if datos, _ := os.ReadFile(filepath.Join(r.apkRoot, n)); string(datos) != "existing artifact" {
			t.Fatalf("%s cambió", n)
		}
	}
	datos, err := os.ReadFile(filepath.Join(r.apkRoot, "assets", "sytue-widget.json"))
	if err != nil {
		t.Fatal(err)
	}
	comprobarCatalogoMail(t, datos)
	return dump
}

func TestAAPT2RecursosYManifiestoAntiguosSobreviven(t *testing.T) {
	sinLaConectada(t)
	r := montarReal(t, "cmd/mail", manifiestoMail)
	r.icono(t, "mipmap-xxxhdpi/icon.png")
	r.verificar(t)
}

func TestAAPT2LosParchesBinariosAceptanElManifiestoEnlazado(t *testing.T) {
	sinLaConectada(t)
	r := montarReal(t, "cmd/mail", manifiestoMail)
	r.icono(t, "mipmap-xxxhdpi-v4/icon.png")
	if err := preparar(r.opciones); err != nil {
		t.Fatal(err)
	}
	// Los parches de empaquetar.sh (tools/android-binario), desde la raíz como allí.
	manifiesto, err := filepath.Abs(filepath.Join(r.apkRoot, "AndroidManifest.xml"))
	if err != nil {
		t.Fatal(err)
	}
	for _, orden := range [][]string{
		{"min-sdk", manifiesto, "24"},
		{"target-sdk", manifiesto, "36"},
		{"servicio-en-primer-plano", manifiesto, "eu.sytue.nativo.ExistingService", "0x20"},
		{"imagen-en-imagen", manifiesto},
	} {
		c := exec.CommandContext(context.Background(), "go", append([]string{"run", "./tools/android-binario"}, orden...)...)
		c.Dir = filepath.Join("..", "..")
		if salida, err := c.CombinedOutput(); err != nil {
			t.Fatalf("android-binario %v: %v\n%s", orden, err, salida)
		}
	}
	dump := r.volcar(t, "AndroidManifest.xml")
	for _, s := range []string{"foregroundServiceType(0x01010599)=0x00000020", "supportsPictureInPicture(0x010104f7)=true", "eu.sytue.nativo.Widgets"} {
		if !strings.Contains(dump, s) {
			t.Fatalf("el manifiesto parcheado no contiene %s\n%s", s, dump)
		}
	}
}

func TestAAPT2CapasAdaptativasYMonocromaSobreviven(t *testing.T) {
	sinLaConectada(t)
	r := montarReal(t, "cmd/mail", manifiestoMail)
	for _, capa := range []string{"background", "foreground", "monochrome"} {
		r.icono(t, "mipmap-xxxhdpi/ic_launcher_"+capa+".png")
	}
	for _, version := range []string{"26", "33"} {
		for _, n := range []string{"ic_launcher", "ic_launcher_round"} {
			escribirPrueba(t, filepath.Join(r.apkRoot, "res", "mipmap-anydpi-v"+version, n+".xml"), "compiled XML")
		}
	}
	r.verificar(t)
	if !strings.Contains(r.volcar(t, "res/mipmap-anydpi-v33/ic_launcher.xml"), "monochrome") {
		t.Fatal("el icono adaptativo v33 perdió la capa monocroma")
	}
	if strings.Contains(r.volcar(t, "res/mipmap-anydpi-v26/ic_launcher.xml"), "monochrome") {
		t.Fatal("el icono adaptativo v26 lleva una capa monocroma")
	}
}

func TestAAPT2RecursosInesperadosNoSeBorranEnSilencio(t *testing.T) {
	sinLaConectada(t)
	r := montarReal(t, "cmd/mail", manifiestoMail)
	r.icono(t, "mipmap-xxxhdpi/icon.png")
	importante := filepath.Join(r.apkRoot, "res", "raw", "important.txt")
	escribirPrueba(t, importante, "must survive")
	if err := preparar(r.opciones); err == nil || !strings.Contains(err.Error(), "recurso Fyne nuevo") {
		t.Fatalf("err = %v", err)
	}
	if datos, _ := os.ReadFile(importante); string(datos) != "must survive" {
		t.Fatal("se borró un recurso que no se conocía")
	}
}

// --- Sytue Office (--edicion local) ------------------------------------------

const manifiestoDocus = `<manifest xmlns:android="http://schemas.android.com/apk/res/android"
        package="eu.sytue.office.docus" android:versionCode="5" android:versionName="1.2.3">
        <uses-permission android:name="android.permission.INTERNET" />
        <application android:label="Sytue Docus Office" android:debuggable="false">
        <activity android:name="org.golang.app.GoNativeActivity" android:exported="true">
            <meta-data android:name="android.app.lib_name" android:value="Sytue_Docus_Office" />
        </activity>
        </application></manifest>`

func montarOffice(t *testing.T) *recursosReales {
	t.Helper()
	r := montarReal(t, "cmd-local/docus", manifiestoDocus)
	r.edicion = "local"
	r.icono(t, "mipmap-xxxhdpi/icon.png")
	return r
}

func TestAAPT2OfficeIconosSinWidgetsNiSesion(t *testing.T) {
	r := montarOffice(t)
	if err := prepararOffice(r.opciones); err != nil {
		t.Fatal(err)
	}
	dump := r.volcar(t, "AndroidManifest.xml")
	if !strings.Contains(dump, "Sytue_Docus_Office") || !regexp.MustCompile(`icon\(0x01010002\)=@0x7f[0-9a-f]+`).MatchString(dump) {
		t.Fatalf("sin la app o sin su icono\n%s", dump)
	}
	for _, ajeno := range []string{"eu.sytue.nativo.Widgets", "RefrescoWidgets", "SesionProveedor", "queries"} {
		if strings.Contains(dump, ajeno) {
			t.Fatalf("Sytue Office lleva %s\n%s", ajeno, dump)
		}
	}
	if _, err := os.Stat(filepath.Join(r.apkRoot, "assets", "sytue-widget.json")); err == nil {
		t.Fatal("Sytue Office no lleva assets/sytue-widget.json")
	}
}

func TestAAPT2OfficeMLKitManifiestoRecursosYR(t *testing.T) {
	r := montarOffice(t)
	m := filepath.Join(r.raiz, "mlkit")
	escribirPrueba(t, filepath.Join(m, "res", "01-lib", "values", "values.xml"), `<resources>
            <integer name="google_play_services_version">12451000</integer>
            <string name="lib_texto">hola</string></resources>`)
	escribirPrueba(t, filepath.Join(m, "rtxt", "com.example.lib.txt"), "int integer google_play_services_version 0x0\nint string lib_texto 0x0\n")
	escribirPrueba(t, filepath.Join(m, "manifiesto.xml"), `<manifest xmlns:android="http://schemas.android.com/apk/res/android">
            <uses-permission android:name="com.google.android.apps.aicore.service.BIND_SERVICE" />
            <queries><package android:name="com.google.android.aicore" /></queries>
            <application>
            <meta-data android:name="com.google.android.gms.version" android:value="@integer/google_play_services_version" />
            <provider android:name="com.google.mlkit.common.internal.MlKitInitProvider"
                android:authorities="${applicationId}.mlkitinitprovider" android:exported="false" />
            </application></manifest>`)
	r.mlkit, r.conMLKit = m, true
	r.rJava, r.conRJava = filepath.Join(r.raiz, "r"), true
	if err := prepararOffice(r.opciones); err != nil {
		t.Fatal(err)
	}
	dump := r.volcar(t, "AndroidManifest.xml")
	for _, v := range []string{
		"com.google.android.apps.aicore.service.BIND_SERVICE", "com.google.android.aicore",
		"eu.sytue.office.docus.mlkitinitprovider", "com.google.android.gms.version",
	} {
		if !strings.Contains(dump, v) {
			t.Fatalf("el manifiesto no lleva %s\n%s", v, dump)
		}
	}
	if strings.Contains(dump, "${applicationId}") {
		t.Fatalf("queda ${applicationId} sin sustituir\n%s", dump)
	}
	datos, err := os.ReadFile(filepath.Join(r.raiz, "r", "com", "example", "lib", "R.java"))
	if err != nil {
		t.Fatal(err)
	}
	for _, re := range []string{
		`package com\.example\.lib;`, `public static final int lib_texto = 0x7f[0-9a-f]{6};`,
		`public static final int google_play_services_version = 0x7f[0-9a-f]{6};`,
	} {
		if !regexp.MustCompile(re).Match(datos) {
			t.Fatalf("R.java sin %s:\n%s", re, datos)
		}
	}
}
