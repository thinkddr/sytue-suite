// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Un árbol de ML Kit de juguete para `preparar`: AAR y JAR hechos aquí, siempre iguales
// byte a byte (su suma va en el dependencias.tsv), con lo que el guion de Python miraba
// de cada uno. Sus salidas, en testdata/preparar, son las que dejaba android-mlkit.py
// con estos mismos ficheros.

const manifiestoAAR = `<?xml version="1.0" encoding="utf-8"?>
<manifest xmlns:android="http://schemas.android.com/apk/res/android"
    xmlns:tools="http://schemas.android.com/tools" package="%s">
    <uses-sdk android:minSdkVersion="26" />
    <!-- lo que pide al manifiesto de la app -->%s
</manifest>
`

const (
	permisoAICore = `
    <uses-permission android:name="com.google.android.apps.aicore.service.BIND_SERVICE" />`
	consultaAICore = `
    <queries>
        <package android:name="com.google.android.aicore" />
    </queries>`
	proveedorMLKit = `
        <provider android:name="com.google.mlkit.common.internal.MlKitInitProvider"
            android:authorities="${applicationId}.mlkitinitprovider" android:exported="false"
            android:initOrder="99" tools:node="merge" />`
	versionGMS = `
        <meta-data android:name="com.google.android.gms.version"
            android:value="@integer/google_play_services_version" />`
)

// servicioMLKit es el servicio de descubrimiento con sus registradores.
func servicioMLKit(registradores ...string) string {
	s := `
        <service android:name="com.google.mlkit.common.internal.MlKitComponentDiscoveryService"
            android:directBootAware="true" android:exported="false" tools:targetApi="n">`
	for i := 0; i+1 < len(registradores); i += 2 {
		s += fmt.Sprintf(`
            <meta-data android:name="com.google.firebase.components:%s"
                android:value="%s" />`, registradores[i], registradores[i+1])
	}
	return s + `
        </service>`
}

func aplicacion(dentro ...string) string {
	return "\n    <application>" + strings.Join(dentro, "") + "\n    </application>"
}

var fechaZip = time.Date(1981, 1, 1, 0, 0, 0, 0, time.UTC)

// zipDe es un ZIP con estas entradas, en este orden (un nombre puede repetirse; uno que
// acaba en «/» es una carpeta).
func zipDe(t testing.TB, entradas ...string) []byte {
	t.Helper()
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	for i := 0; i+1 < len(entradas); i += 2 {
		w, err := z.CreateHeader(&zip.FileHeader{Name: entradas[i], Method: zip.Deflate, Modified: fechaZip})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(entradas[i+1])); err != nil {
			t.Fatal(err)
		}
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// biblioteca es una fila del árbol de juguete con su fichero.
type biblioteca struct {
	coordenada string
	tipo, repo string
	datos      []byte
}

// arbolDePrueba escribe en dir un fyne con su dependencias.tsv y una caché con cada
// fichero, y devuelve las dos rutas.
func arbolDePrueba(t testing.TB, dir string, bibliotecas []biblioteca) (fyne, cache string) {
	t.Helper()
	fyne, cache = filepath.Join(dir, "fyne"), filepath.Join(dir, "cache")
	if err := os.MkdirAll(filepath.Join(fyne, "android", "mlkit"), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(cache, 0o750); err != nil {
		t.Fatal(err)
	}
	texto := cabeceraFijado
	for _, b := range bibliotecas {
		suma := "-"
		if b.tipo != "pom" {
			h := sha256.Sum256(b.datos)
			suma = hex.EncodeToString(h[:])
			artefacto := strings.Split(b.coordenada, ":")[1]
			if err := os.WriteFile(filepath.Join(cache, suma+"-"+artefacto+"."+b.tipo), b.datos, 0o600); err != nil {
				t.Fatal(err)
			}
		}
		texto += fmt.Sprintf("%s\t%s\t%s\t%s\tApache 2.0\n", b.coordenada, b.tipo, b.repo, suma)
	}
	if err := os.WriteFile(rutaFijado(fyne), []byte(texto), 0o600); err != nil {
		t.Fatal(err)
	}
	return fyne, cache
}

// escenarios son los árboles de juguete, por nombre: uno completo, que sale bien, y uno
// por cada error de `preparar`.
func escenarios(t testing.TB) map[string][]biblioteca {
	t.Helper()
	servicios := zipDe(t,
		"META-INF/", "",
		"META-INF/services/", "",
		"META-INF/services/com.ejemplo.Servicio", "# cabecera\ncom.ejemplo.Uno\n  com.ejemplo.Dos  # tras\n\ncom.ejemplo.Uno\r\nNombre\u2028Partido\n",
		"com/ejemplo/Uno.class", "\xca\xfe\xba\xbe")
	ayuda := zipDe(t,
		"META-INF/services/com.ejemplo.Servicio", "com.ejemplo.Tres\ncom.ejemplo.Dos\n",
		"META-INF/services/com.ejemplo.Otro", "com.ejemplo.OtroImpl",
		"META-INF/services/com.ejemplo.Vacio", "# nada\n")
	raiz := biblioteca{"com.google.mlkit:genai-prompt:1.0.0-beta5", "aar", "google", zipDe(t,
		"AndroidManifest.xml", fmt.Sprintf(manifiestoAAR, "com.google.mlkit.genai.prompt",
			permisoAICore+"\n    <uses-permission android:name=\"android.permission.INTERNET\" />"+consultaAICore+
				aplicacion(servicioMLKit("com.google.mlkit.genai.prompt.internal.PromptRegistrar",
					"com.google.firebase.components.ComponentRegistrar"))),
		"classes.jar", string(servicios),
		"res/", "",
		"res/values/", "",
		"res/values/values.xml", "<resources><string name=\"genai\">Prompt</string></resources>\n",
		"R.txt", "int string genai 0x0\n",
		"libs/ayuda.jar", string(ayuda),
		"libs/.jar", string(zipDe(t, "a.txt", "a")),
		"proguard.txt", "-keep class com.ejemplo.** { *; }\n")}
	common := biblioteca{"com.google.mlkit:common:18.11.0", "aar", "google", zipDe(t,
		"AndroidManifest.xml", fmt.Sprintf(manifiestoAAR, "com.google.mlkit.common",
			aplicacion(proveedorMLKit, servicioMLKit(
				"com.google.mlkit.common.internal.CommonComponentRegistrar", "com.google.firebase.components.ComponentRegistrar",
				"com.google.mlkit.genai.prompt.internal.PromptRegistrar", "otro"))),
		"classes.jar", string(zipDe(t, "com/google/mlkit/common/A.class", "x")),
		"R.txt", "int layout viejo 0x0\n",
		"res/layout/caja.xml", "<FrameLayout xmlns:android=\"http://schemas.android.com/apk/res/android\" />\n",
		"R.txt", "int layout caja 0x0\n")}
	basement := biblioteca{"com.google.android.gms:play-services-basement:18.1.0", "aar", "google", zipDe(t,
		"AndroidManifest.xml", fmt.Sprintf(manifiestoAAR, "com.google.android.gms.common",
			aplicacion(versionGMS, "\n        <activity android:name=\".api.GoogleApiActivity\" android:exported=\"false\" />")),
		"classes.jar", string(zipDe(t, "B.class", "b")),
		"res/values/values.xml", "<resources><integer name=\"google_play_services_version\">12451000</integer></resources>\n",
		"R.txt", "  \n\t\n")}
	transporte := biblioteca{"com.google.android.datatransport:transport-runtime:3.1.9", "aar", "google", zipDe(t,
		"AndroidManifest.xml", fmt.Sprintf(manifiestoAAR, "com.google.android.datatransport.runtime",
			"\n    <uses-permission android:name=\"android.permission.ACCESS_NETWORK_STATE\" />"+aplicacion(`
        <service android:name="com.google.android.datatransport.runtime.backends.TransportBackendDiscovery" android:exported="false">
            <meta-data android:name="backend:com.google.android.datatransport.cct.CctBackendFactory" android:value="cct" />
        </service>
        <service android:name="com.google.android.datatransport.runtime.scheduling.jobscheduling.JobInfoSchedulerService"
            android:permission="android.permission.BIND_JOB_SERVICE" android:exported="false" />
        <receiver android:name="com.google.android.datatransport.runtime.scheduling.jobscheduling.AlarmManagerSchedulerBroadcastReceiver"
            android:exported="false" />`)),
		"classes.jar", string(zipDe(t, "C.class", "c")),
		"R.txt", "int string transporte 0x0\n")}
	core := biblioteca{"androidx.core:core:1.13.1", "aar", "google", zipDe(t,
		"AndroidManifest.xml", strings.Replace(fmt.Sprintf(manifiestoAAR, "androidx.core", `
    <permission android:name="${applicationId}.DYNAMIC_RECEIVER_NOT_EXPORTED_PERMISSION" android:protectionLevel="signature" />
    <uses-permission android:name="${applicationId}.DYNAMIC_RECEIVER_NOT_EXPORTED_PERMISSION" />`+aplicacion(`
        <provider android:name="androidx.startup.InitializationProvider" android:authorities="${applicationId}.androidx-startup"
            android:exported="false" tools:node="merge" />`)),
			"<application>", `<application android:appComponentFactory="androidx.core.app.CoreComponentFactory" tools:replace="android:appComponentFactory">`, 1),
		"classes.jar", string(zipDe(t, "D.class", "d")),
		"res/values-es/values.xml", "<resources><string name=\"anadir\">Añadir</string></resources>\n",
		"res/values/values.xml", "<resources><string name=\"anadir\">Add</string></resources>\n",
		"R.txt", "int string anadir 0x0\n")}
	stdlib := biblioteca{"org.jetbrains.kotlin:kotlin-stdlib:2.0.0", "jar", "central", zipDe(t,
		"META-INF/services/", "",
		"META-INF/services/kotlin.Servicio", "kotlin.Impl\n",
		"META-INF/services/com.ejemplo.Servicio", "com.ejemplo.Cuatro # de kotlin\n",
		"kotlin/K.class", "k")}
	bom := biblioteca{"org.example:bom:1.0", "pom", "central", nil}
	tareas := biblioteca{"com.google.android.gms:play-services-tasks:18.0.1", "aar", "google", zipDe(t,
		"AndroidManifest.xml", fmt.Sprintf(manifiestoAAR, "com.google.android.gms.tasks",
			permisoAICore+consultaAICore+aplicacion(strings.Replace(proveedorMLKit, `android:initOrder="99"`, `android:initOrder="1"`, 1))),
		"classes.jar", string(zipDe(t, "E.class", "e")))}
	completo := []biblioteca{raiz, common, basement, transporte, core, stdlib, bom, tareas}

	conAAR := func(arbol []biblioteca, b biblioteca) []biblioteca {
		return append(append([]biblioteca{}, arbol...), b)
	}
	sinRegistradores := biblioteca{raiz.coordenada, "aar", "google", zipDe(t,
		"AndroidManifest.xml", fmt.Sprintf(manifiestoAAR, "com.google.mlkit.genai.prompt",
			permisoAICore+consultaAICore+aplicacion(proveedorMLKit, versionGMS, servicioMLKit())),
		"classes.jar", string(servicios))}
	sinConsulta := biblioteca{raiz.coordenada, "aar", "google", zipDe(t,
		"AndroidManifest.xml", fmt.Sprintf(manifiestoAAR, "com.google.mlkit.genai.prompt",
			permisoAICore+aplicacion(servicioMLKit("x.Registrar", "y"))),
		"classes.jar", string(servicios))}
	return map[string][]biblioteca{
		"completo": completo,
		"sin-revisar": conAAR(completo, biblioteca{"com.ejemplo:camara:1.0", "aar", "central", zipDe(t,
			"AndroidManifest.xml", fmt.Sprintf(manifiestoAAR, "com.ejemplo.camara",
				`
    <uses-feature android:name="android.hardware.camera" />`),
			"classes.jar", string(zipDe(t, "F.class", "f")))}),
		"nativo": conAAR(completo, biblioteca{"com.ejemplo:nativo:1.0", "aar", "central", zipDe(t,
			"AndroidManifest.xml", fmt.Sprintf(manifiestoAAR, "com.ejemplo.nativo", ""),
			"libs/a.jar", string(zipDe(t, "G.class", "g")),
			"jni/arm64-v8a/libnativo.so", "\x7fELF",
			"classes.jar", string(zipDe(t, "H.class", "h")))}),
		"sin-registradores": {sinRegistradores, basement},
		"falta-uno":         {sinConsulta, common, basement},
	}
}
