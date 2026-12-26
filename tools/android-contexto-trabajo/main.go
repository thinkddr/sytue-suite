// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Command android-contexto-trabajo cruza la identidad de trabajo de Go con el escritor
// JSON de Android de verdad, el fijado.
//
//	go run ./tools/android-contexto-trabajo [--source-cache <carpeta>] [--fyne <apps/fyne>]
//
// El android.jar público lleva los métodos vacíos, así que no sirve para probar cómo
// codifica JSON. Se compilan las fuentes de org.json de AOSP 16 tal cual: solo dos
// anotaciones que no están son declaraciones del compilador (SOURCE), y nada del JSON ni
// del entorno de ejecución es de mentira. Las fuentes de terceros se quedan en una carpeta
// temporal y se comprueba su huella antes de compilar. No hace falta el SDK de Android ni
// aceptar su licencia; sí `javac` y `java` (un JDK 17 o más).
//
// `--source-cache` reutiliza las fuentes públicas ya bajadas: cada lectura sigue
// comprobando su huella fijada, y una caché que no la cumple no se toca ni se da por
// buena. La bajada reintenta lo transitorio (429, 5xx, cortes y esperas de red) hasta
// cuatro veces, con la espera que pida Retry-After o 1, 2, 4 s, nunca más de 5.
//
// Se llama desde la raíz del repositorio (apps/fyne se busca ahí, o donde diga `--fyne`).
// Era apps/fyne/scripts/android-work-context-test.py: lo mismo, con el mismo código de
// salida (0 si la prueba de Java pasa, 1 si algo falla).
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

// fuente es un fichero de AOSP: dónde está y su SHA-256 fijado.
type fuente struct{ nombre, ruta, huella string }

const origen = "https://android.googlesource.com/platform/libcore/+/refs/tags/android-16.0.0_r1/"

// fuentes, en el orden en que se compilaban.
var fuentes = []fuente{
	{"JSON", "json/src/main/java/org/json/JSON.java", "a2cc5e4bf64bfe3edd73c6a14409f3200640454051d9947ee79f16a2396a19b1"},
	{"JSONArray", "json/src/main/java/org/json/JSONArray.java", "24f10dbe57a9228b8aec8a891355c26285e7fc4e070a2f826a080300e3ca4180"},
	{"JSONException", "json/src/main/java/org/json/JSONException.java", "26e10aae9c209dabbc8f15b4156fe9fdc87f5d9d2cb2d2f078b475a61ba0df7d"},
	{"JSONObject", "json/src/main/java/org/json/JSONObject.java", "b7770e43fdad8415e8f5c37a7dc06a7c1ffb3a16c557887ded1479f3116c868f"},
	{"JSONStringer", "json/src/main/java/org/json/JSONStringer.java", "8772ac80610cd62e906330152b09864c471a0921f199f4b9d670d98050e3d86c"},
	{"JSONTokener", "json/src/main/java/org/json/JSONTokener.java", "744c9ffb50c2472d7269c8d64a7d8331ea1a1691fb6536619ac9590e9ebbbd4b"},
	{"IntraCoreApi", "luni/src/main/java/libcore/api/IntraCoreApi.java", "038ffa562831ecffb5a354294b852e01a7a87023d3df7f7505bc33480178ed1a"},
	{"NonNull", "luni/src/main/java/libcore/util/NonNull.java", "26014a46096363d9fac392ac12a227c4795dd95db72530abd94746f4c1067cfc"},
	{"Nullable", "luni/src/main/java/libcore/util/Nullable.java", "0bde695a15d21a3735a24e61d6c0795123607b97df7d6a09193a563241a27afc"},
}

// declaraciones son las dos anotaciones que las fuentes nombran y no vienen con ellas.
var declaraciones = []struct{ nombre, texto string }{
	{"SystemApi", "package android.annotation; @java.lang.annotation.Retention(java.lang.annotation.RetentionPolicy.SOURCE) public @interface SystemApi { enum Client { MODULE_LIBRARIES } Client client(); }"},
	{"UnsupportedAppUsage", "package android.compat.annotation; @java.lang.annotation.Retention(java.lang.annotation.RetentionPolicy.SOURCE) public @interface UnsupportedAppUsage {}"},
}

func main() {
	os.Exit(ejecutar(os.Args[1:], os.Stderr))
}

func ejecutar(args []string, errores io.Writer) int {
	banderas := flag.NewFlagSet("android-contexto-trabajo", flag.ContinueOnError)
	banderas.SetOutput(errores)
	cache := banderas.String("source-cache", "", "reutilizar las fuentes públicas; cada lectura sigue comprobando su huella fijada")
	fyne := banderas.String("fyne", filepath.Join("apps", "fyne"), "la carpeta apps/fyne")
	if err := banderas.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if banderas.NArg() > 0 {
		fmt.Fprintf(errores, "android-contexto-trabajo: sobran argumentos: %v\n", banderas.Args())
		return 2
	}
	if err := cruzar(nuevoDescargador(), *cache, *fyne); err != nil {
		fmt.Fprintf(errores, "android-contexto-trabajo: %v\n", err)
		return 1
	}
	return 0
}

// cruzar baja (o lee de la caché) las fuentes, las compila con la clase de Sytue y su
// prueba, y corre la prueba contra el JSON que escribe Go.
func cruzar(d *descargador, cache, fyne string) error {
	if cache != "" {
		if err := os.MkdirAll(cache, 0o777); err != nil { //nolint:gosec // G301: como el mkdir de Python, con la umask de quien llama: la caché la comparten los trabajos del CI.
			return err
		}
	}
	raiz, err := os.MkdirTemp("", "sytue-android-work-json-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(raiz)

	var compilar []string
	for _, f := range fuentes {
		datos, err := d.leerFuente(f, cache)
		if err != nil {
			return err
		}
		ruta := filepath.Join(raiz, f.nombre+".java")
		if err := os.WriteFile(ruta, datos, 0o600); err != nil {
			return err
		}
		compilar = append(compilar, ruta)
	}
	for _, dcl := range declaraciones {
		ruta := filepath.Join(raiz, dcl.nombre+".java")
		if err := os.WriteFile(ruta, []byte(dcl.texto), 0o600); err != nil {
			return err
		}
		compilar = append(compilar, ruta)
	}
	clases := filepath.Join(raiz, "classes")
	// Las fuentes de la plataforma traen avisos propios (unchecked, raw, API antigua).
	if err := correr("javac", append([]string{"--release", "17", "-encoding", "UTF-8", "-Xlint:none", "-d", clases}, compilar...)...); err != nil {
		return err
	}
	if err := correr("javac", "--release", "17", "-encoding", "UTF-8", "-Xlint:all", "-Werror", "-cp", clases, "-d", clases,
		filepath.Join(fyne, "android", "java", "eu", "sytue", "nativo", "SesionContextoTrabajo.java"),
		filepath.Join(fyne, "android", "prueba", "eu", "sytue", "nativo", "SesionContextoTrabajoPrueba.java")); err != nil {
		return err
	}
	return correr("java", "-cp", clases, "eu.sytue.nativo.SesionContextoTrabajoPrueba",
		filepath.Join(fyne, "..", "nucleo", "auth", "testdata", "android-work-context.json"))
}

// correr lanza el JDK con la salida a la vista, como subprocess.run(check=True).
func correr(programa string, args ...string) error {
	cmd := exec.CommandContext(context.Background(), programa, args...) //nolint:gosec // G204: javac y java con rutas de esta misma orden.
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%s: %w", programa, err)
	}
	return nil
}

// Los topes de la bajada: intentos, espera máxima y lo que se lee de una respuesta.
const (
	maxIntentos    = 4
	maxEspera      = 5 * time.Second
	maxRespuesta   = 2_000_000 // bytes en base64
	maxCache       = 2_000_001 // bytes de una fuente en caché: uno más que no cabe
	tiempoDeEspera = 30 * time.Second
)
