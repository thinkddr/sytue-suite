// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package main

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// Los casos de testdata/widgets: un árbol de juguete (un apps/fyne con una app, la demo
// y una de Sytue Office, sus recursos nativos y tres catálogos de i18n), un APK extraído
// con los iconos de cada caso y el aapt2 falso. Lo que android-widgets.py dejaba en cada
// caso con este mismo aapt2 está en testdata/widgets/<caso>.txt: el error o «bien»,
// cada orden de aapt2 y cada fichero con su suma.

const tomlPrueba = `Website = "https://sytue.eu"

[Details]
  Name = "Sytue Prueba's"
  ID = "eu.sytue.prueba"
  Icon = "Icon.png"

[Development]
  esquema = "sytue-mail"
  widget_acciones = "open,search,compose"
`

// rotulos son las claves de i18n que lee el widget.
func rotulos(locale string) map[string]any {
	r := map[string]any{"app.mail.description": "Correo (" + locale + ")"}
	for _, e := range etiquetas {
		r[e[1]] = e[0] + " · " + locale
	}
	for c, k := range muestras {
		r[k] = c + " · " + locale
	}
	r["widgets.updatedAt"] = "{time} · " + locale
	r["notifications.unread"] = map[string]any{"one": "{count} sin leer", "other": "{count} sin leer"}
	return r
}

// arbolDeJuguete escribe el árbol en dir y devuelve su apps/fyne.
func arbolDeJuguete(t testing.TB, dir string) string {
	t.Helper()
	fyne := filepath.Join(dir, "apps", "fyne")
	escribirPrueba(t, filepath.Join(fyne, "cmd", "prueba", "FyneApp.toml"), tomlPrueba)
	escribirPrueba(t, filepath.Join(fyne, "cmd", "prueba", "Icon.png"), "\x89PNG icono")
	escribirPrueba(t, filepath.Join(fyne, "cmd", "demo", "FyneApp.toml"), "[Details]\n  ID = \"eu.sytue.fyne.demo\"\n")
	escribirPrueba(t, filepath.Join(fyne, "cmd-local", "docus", "FyneApp.toml"), "[Details]\n  ID = \"eu.sytue.office.docus\"\n")
	escribirPrueba(t, filepath.Join(fyne, "android", "res", "layout", "sytue_widget.xml"), "<LinearLayout><TextView android:id=\"@+id/titulo\" /></LinearLayout>\n")
	for _, m := range []string{muestra, muestraCalendar} {
		escribirPrueba(t, filepath.Join(fyne, "android", "res", "layout", m), "<LinearLayout><!-- "+m+" --></LinearLayout>\n")
	}
	escribirPrueba(t, filepath.Join(fyne, "android", "res", "xml", "sytue_widget_info.xml"), "<appwidget-provider android:initialLayout=\"@layout/sytue_widget\" />\n")
	escribirPrueba(t, filepath.Join(fyne, "android", "res", "values", "colors.xml"), "<resources><color name=\"sytue_fondo\">#fff</color></resources>\n")
	locales := filepath.Join(dir, "apps", "nucleo", "i18n", "locales")
	for _, l := range []string{"en", "es", "fr"} {
		r := rotulos(l)
		if l == "es" {
			r["widgets.open"] = "Ábrelo 'ya'"
		}
		datos, err := json.MarshalIndent(r, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		escribirPrueba(t, filepath.Join(locales, l+".json"), string(datos))
	}
	escribirPrueba(t, filepath.Join(locales, "LEEME.md"), "no es un catálogo")
	return fyne
}

func escribirPrueba(t testing.TB, ruta, texto string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(ruta), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(ruta, []byte(texto), 0o600); err != nil {
		t.Fatal(err)
	}
}

const manifiestoConectada = `<manifest xmlns:android="http://schemas.android.com/apk/res/android"
            package="%PAQUETE%" android:versionCode="77" android:versionName="9.1.2">
            <uses-permission android:name="android.permission.INTERNET" />%ARRIBA%
            <application android:label="Sytue Prueba" android:debuggable="false">
            <!-- lo que dejó Fyne -->
            <activity android:name="org.golang.app.GoNativeActivity" android:exported="true"
                android:launchMode="singleTask">
                <meta-data android:name="android.app.lib_name" android:value="Sytue_Prueba" />
                <intent-filter><action android:name="android.intent.action.VIEW" />
                <data android:scheme="sytue-mail" /></intent-filter></activity>
            <service android:name="eu.sytue.nativo.ExistingService" android:exported="false" />
            <provider android:name="eu.sytue.nativo.ExistingProvider"
                android:authorities="eu.sytue.prueba.existing" android:exported="false" />%DENTRO%
            </application></manifest>`

const manifiestoOffice = `<manifest xmlns:android="http://schemas.android.com/apk/res/android"
        package="%PAQUETE%" android:versionCode="5" android:versionName="1.2.3">
        <uses-permission android:name="android.permission.INTERNET" />%ARRIBA%
        <application android:label="Sytue Docus Office" android:debuggable="false">
        <activity android:name="org.golang.app.GoNativeActivity" android:exported="true">
            <meta-data android:name="android.app.lib_name" android:value="Sytue_Docus_Office" />
        </activity>%DENTRO%
        </application></manifest>`

// caso es uno de testdata/widgets.
type caso struct {
	app, paquete  string
	office, mlkit bool
	iconos        []string          // bajo res/ del APK: los .xml, «compiled XML»; el resto, el icono
	extra         map[string]string // más ficheros del APK
	arriba        string            // en <manifest>, tras INTERNET
	dentro        string            // al final de <application>
}

var casos = map[string]caso{
	"legado":     {app: "cmd/prueba", paquete: "eu.sytue.prueba", iconos: []string{"mipmap-xxxhdpi/icon.png"}},
	"legado-v4":  {app: "cmd/prueba", paquete: "eu.sytue.prueba", iconos: []string{"mipmap-xxxhdpi-v4/icon.png"}},
	"dos-legado": {app: "cmd/prueba", paquete: "eu.sytue.prueba", iconos: []string{"mipmap-xxhdpi/icon.png", "mipmap-xxxhdpi/icon.png"}},
	"adaptativo": {app: "cmd/prueba", paquete: "eu.sytue.prueba", iconos: []string{
		"mipmap-xxxhdpi/ic_launcher_background.png", "mipmap-xxxhdpi/ic_launcher_foreground.png",
		"mipmap-xxxhdpi/ic_launcher_monochrome.png", "mipmap-anydpi-v26/ic_launcher.xml",
		"mipmap-anydpi-v26/ic_launcher_round.xml", "mipmap-anydpi-v33/ic_launcher.xml",
		"mipmap-anydpi-v33/ic_launcher_round.xml",
	}},
	"adaptativo-sin-monocromo": {app: "cmd/prueba", paquete: "eu.sytue.prueba", iconos: []string{
		"mipmap-xxxhdpi/ic_launcher_background.png", "mipmap-xxxhdpi/ic_launcher_foreground.png",
		"mipmap-anydpi-v26/ic_launcher.xml", "mipmap-anydpi-v26/ic_launcher_round.xml",
	}},
	"sin-fondo": {app: "cmd/prueba", paquete: "eu.sytue.prueba", iconos: []string{
		"mipmap-xxxhdpi/ic_launcher_foreground.png", "mipmap-anydpi-v26/ic_launcher.xml",
	}},
	"inesperado": {
		app: "cmd/prueba", paquete: "eu.sytue.prueba", iconos: []string{"mipmap-xxxhdpi/icon.png"},
		extra: map[string]string{"res/raw/important.txt": "must survive"},
	},
	"drawable-sin-guion": {app: "cmd/prueba", paquete: "eu.sytue.prueba", iconos: []string{"drawable/icon.png"}},
	"sin-icono":          {app: "cmd/prueba", paquete: "eu.sytue.prueba"},
	"paquete-ajeno":      {app: "cmd/prueba", paquete: "eu.sytue.otra", iconos: []string{"mipmap-xxxhdpi/icon.png"}},
	"receptor-duplicado": {
		app: "cmd/prueba", paquete: "eu.sytue.prueba", iconos: []string{"mipmap-xxxhdpi/icon.png"},
		dentro: `<receiver android:name="eu.sytue.nativo.Widgets" />`,
	},
	"refresco-duplicado": {
		app: "cmd/prueba", paquete: "eu.sytue.prueba", iconos: []string{"mipmap-xxxhdpi/icon.png"},
		dentro: `<service android:name="eu.sytue.nativo.RefrescoWidgets" />`,
	},
	"red-ya-pedida": {
		app: "cmd/prueba", paquete: "eu.sytue.prueba", iconos: []string{"mipmap-xxxhdpi/icon.png"},
		arriba: `<uses-permission android:name="android.permission.ACCESS_NETWORK_STATE" />`,
	},
	"demo":   {app: "cmd/demo", paquete: "eu.sytue.fyne.demo", iconos: []string{"mipmap-xxxhdpi/icon.png"}},
	"office": {app: "cmd-local/docus", paquete: "eu.sytue.office.docus", office: true, iconos: []string{"mipmap-xxxhdpi/icon.png"}},
	"office-adaptativo": {app: "cmd-local/docus", paquete: "eu.sytue.office.docus", office: true, iconos: []string{
		"mipmap-xxxhdpi/ic_launcher_background.png", "mipmap-xxxhdpi/ic_launcher_foreground.png",
		"mipmap-anydpi-v26/ic_launcher.xml",
	}},
	"office-mlkit": {app: "cmd-local/docus", paquete: "eu.sytue.office.docus", office: true, mlkit: true, iconos: []string{"mipmap-xxxhdpi/icon.png"}},
	"office-sesion": {
		app: "cmd-local/docus", paquete: "eu.sytue.office.docus", office: true, iconos: []string{"mipmap-xxxhdpi/icon.png"},
		dentro: `<provider android:name="eu.sytue.nativo.SesionProveedor" android:authorities="eu.sytue.office.docus.sytue.sesion" android:exported="true" />`,
	},
	"office-conectada": {app: "cmd-local/docus", paquete: "eu.sytue.docs", office: true, iconos: []string{"mipmap-xxxhdpi/icon.png"}},
}

// montar prepara un caso en raiz: el APK extraído, su manifiesto y, si va, la carpeta
// de ML Kit. Devuelve las opciones con que se llama.
func montar(t testing.TB, raiz, fyne string, c caso) opciones {
	t.Helper()
	apk := filepath.Join(raiz, "apk")
	for _, n := range []string{"classes.dex", "lib/arm64-v8a/libSytue_Prueba.so", "assets/existing.txt"} {
		escribirPrueba(t, filepath.Join(apk, n), "existing artifact")
	}
	for _, rel := range c.iconos {
		contenido := "\x89PNG icono"
		if strings.HasSuffix(rel, ".xml") {
			contenido = "compiled XML"
		}
		escribirPrueba(t, filepath.Join(apk, "res", rel), contenido)
	}
	for rel, texto := range c.extra {
		escribirPrueba(t, filepath.Join(apk, rel), texto)
	}
	plantilla := manifiestoConectada
	if c.office {
		plantilla = manifiestoOffice
	}
	texto := strings.NewReplacer("%PAQUETE%", c.paquete, "%ARRIBA%", c.arriba, "%DENTRO%", c.dentro).Replace(plantilla)
	escribirPrueba(t, filepath.Join(raiz, "AndroidManifest.xml"), texto)
	o := opciones{
		appdir: filepath.Join(fyne, filepath.FromSlash(c.app)), manifiesto: filepath.Join(raiz, "AndroidManifest.xml"),
		apkRoot: apk, androidJar: "/opt/sdk/platforms/android.jar", minSDK: 24, targetSDK: 36, fyne: fyne,
		edicion: "conectada",
	}
	if c.office {
		o.edicion = "local"
	}
	if c.mlkit {
		m := filepath.Join(raiz, "mlkit")
		escribirPrueba(t, filepath.Join(m, "res", "01-lib", "values", "values.xml"),
			"<resources>\n<integer name=\"google_play_services_version\">12451000</integer>\n<string name=\"lib_texto\">hola</string></resources>")
		escribirPrueba(t, filepath.Join(m, "res", "02-otra", "drawable", "x.xml"), "<shape/>")
		escribirPrueba(t, filepath.Join(m, "rtxt", "com.example.lib.txt"),
			"int integer google_play_services_version 0x0\nint string lib_texto 0x0\nint[] styleable Cosa { 0, 0 }\n")
		escribirPrueba(t, filepath.Join(m, "rtxt", "com.otra.txt"), "int drawable x 0x0\n")
		escribirPrueba(t, filepath.Join(m, "manifiesto.xml"), "<?xml version='1.0' encoding='utf-8'?>\n"+
			`<manifest xmlns:android="http://schemas.android.com/apk/res/android">`+
			`<uses-permission android:name="com.google.android.apps.aicore.service.BIND_SERVICE" />`+
			`<queries><package android:name="com.google.android.aicore" /></queries><application>`+
			`<meta-data android:name="com.google.android.gms.version" android:value="@integer/google_play_services_version" />`+
			`<provider android:name="com.google.mlkit.common.internal.MlKitInitProvider" android:authorities="${applicationId}.mlkitinitprovider" android:exported="false" />`+
			`<service android:name="S" android:exported="false"><meta-data android:name="k" android:value="${applicationId}" /></service>`+
			`</application></manifest>`)
		o.mlkit, o.conMLKit = m, true
		o.rJava, o.conRJava = filepath.Join(raiz, "r"), true
	}
	return o
}

// volcado es lo que deja un caso, en el formato de testdata/widgets: el error o «bien»,
// cada orden de aapt2 (con raiz y las carpetas temporales en abstracto) y cada fichero
// de raiz con su suma, en el orden de `sorted(Path.rglob("*"))`.
func volcado(t testing.TB, raiz, registro string, err error) string {
	t.Helper()
	lineas := []string{"bien"}
	if err != nil {
		lineas[0] = "error: " + err.Error()
	}
	if f, e := os.Open(registro); e == nil { //nolint:gosec // G304: el registro de la prueba.
		s := bufio.NewScanner(f)
		for s.Scan() {
			var args []string
			if e := json.Unmarshal(s.Bytes(), &args); e != nil {
				t.Fatal(e)
			}
			for i, a := range args {
				if strings.HasPrefix(a, raiz) {
					args[i] = "<raiz>" + strings.TrimPrefix(a, raiz)
				} else if strings.HasPrefix(a, os.TempDir()) {
					args[i] = "<tmp>/" + filepath.Base(a)
				}
			}
			lineas = append(lineas, "aapt2 "+strings.Join(args, " "))
		}
		_ = f.Close()
	}
	var ficheros []string
	_ = filepath.WalkDir(raiz, func(ruta string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || ruta == registro {
			return err
		}
		datos, err := os.ReadFile(ruta) //nolint:gosec // G304: la carpeta de la prueba.
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(raiz, ruta)
		suma := sha256.Sum256(datos)
		ficheros = append(ficheros, filepath.ToSlash(rel)+" "+hex.EncodeToString(suma[:]))
		return nil
	})
	sort.SliceStable(ficheros, func(i, j int) bool {
		a, b := strings.Split(strings.Fields(ficheros[i])[0], "/"), strings.Split(strings.Fields(ficheros[j])[0], "/")
		for k := 0; k < len(a) && k < len(b); k++ {
			if a[k] != b[k] {
				return a[k] < b[k]
			}
		}
		return len(a) < len(b)
	})
	return strings.Join(append(lineas, ficheros...), "\n") + "\n"
}
