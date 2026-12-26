// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Command android-mlkit pone ML Kit GenAI (Gemini Nano) en la APK de Sytue Office, sin
// Gradle.
//
//	go run ./tools/android-mlkit resolver [--salida <dependencias.tsv>]   (red: solo quien sube la versión)
//	go run ./tools/android-mlkit bajar --cache <dir>                       (red o caché; sha256 siempre)
//	go run ./tools/android-mlkit preparar --cache <dir> --salida <dir>     (sin red)
//
// Las tres aceptan `--fyne <dir>` (por omisión apps/fyne desde la raíz, que es donde
// corre: `go -C "$RAIZ" run …`, el `herramienta_go` de empaquetar.sh).
//
// POR QUÉ EXISTE. La IA del sistema en Android (`android/java/eu/sytue/nativo/IASistema.java`)
// llama por reflexión a la Prompt API de ML Kit GenAI (`com.google.mlkit:genai-prompt`), que
// habla con AICore. La APK la arma `empaquetar.sh` con javac contra `android.jar` y d8, sin
// Gradle: nadie resuelve el árbol de dependencias de Maven, ni dexa los AAR, ni junta sus
// recursos y manifiestos. Esta orden hace esas tres cosas con lo MÍNIMO:
//
//   - `resolver` lee los POM desde `com.google.mlkit:genai-prompt` hacia abajo (alcance
//     compile y runtime, sin opcionales) y, si una biblioteca aparece con dos versiones,
//     se queda con la más alta, que es lo que hace Gradle, sin bajar de lo que piden las
//     restricciones de sus metadatos `.module` y sus BOM. Escribe
//     `android/mlkit/dependencias.tsv` con la versión, el repositorio, la licencia que
//     declara el POM y la SUMA de cada fichero. Ese fichero se revisa y se versiona: nada
//     se resuelve al empaquetar.
//   - `bajar` trae cada fichero de su repositorio (o de la caché) y comprueba su sha256
//     contra el fijado; uno que no case PARA el empaquetado.
//   - `preparar` deja en `<salida>`: `jars/` (el `classes.jar` y los `libs/*.jar` de cada
//     AAR, y los JAR tal cual) para d8; `res/<n>-<artefacto>/` con los recursos de cada
//     AAR que los trae y `rtxt/<paquete>.txt` con los símbolos de su R (las genera
//     `tools/android-widgets --edicion local` con los identificadores de cada app);
//     `servicios/META-INF/services`, los de ServiceLoader de los JAR; y `manifiesto.xml`,
//     lo que la Prompt API necesita declarado (ver `componentes`).
//
// LOS COMPONENTES NO SE MEZCLAN A CIEGAS. Gradle fundiría el manifiesto de cada AAR en el
// de la app, con sus permisos, servicios y receptores. Aquí entra SOLO lo que la Prompt
// API usa para arrancar en el proceso de la app —el proveedor que inicializa ML Kit y el
// servicio que descubre sus componentes— y la versión de Play Services que pide
// `play-services-basement`. Lo demás se deja fuera A PROPÓSITO: en particular, el
// transporte de registros de Google (`com.google.android.datatransport`, que ML Kit usa
// para mandar métricas de uso a Google) no tiene declarado su servicio de descubrimiento
// de canales, así que no encuentra a quién enviar nada (ver «ML Kit GenAI» en
// docs/operations.md). `preparar` falla si un AAR del árbol declara un componente que no
// está en `componentes` ni en `descartados`: así una versión nueva no cuela uno sin que
// alguien lo mire.
//
// Era apps/fyne/scripts/android-mlkit.py: las mismas órdenes, la misma resolución, el
// mismo dependencias.tsv (salvo la cabecera, que ahora nombra esta orden) y la misma
// carpeta de `preparar` byte a byte (el manifiesto, con tools/internal/xmlpy, como lo
// escribía ElementTree). Los errores de los datos salen con su mensaje y 1; una orden mal
// escrita, con el uso y 2, como argparse.
package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"git.sytue.eu/sytue/one/tools/internal/comopython"
)

func main() {
	os.Exit(ejecutar(os.Args[1:], os.Stdout, os.Stderr))
}

const uso = "usage: android-mlkit [-h] [--fyne FYNE] {resolver,bajar,preparar} ...\n"

var errAyuda = errors.New("ayuda")

// errUso es una orden mal escrita: código 2, como argparse.
type errUso struct{ error }

// errSalida es el `raise SystemExit("…")` del guion: el mensaje tal cual y 1.
type errSalida struct{ mensaje string }

func (e errSalida) Error() string { return e.mensaje }

func salir(formato string, args ...any) error { return errSalida{fmt.Sprintf(formato, args...)} }

func ejecutar(args []string, salida, errores io.Writer) int {
	o, err := analizar(args)
	if errors.Is(err, errAyuda) {
		fmt.Fprint(salida, uso)
		return 0
	}
	if err == nil {
		m := nuevoMLKit(o.fyne, salida)
		switch o.orden {
		case "resolver":
			err = m.resolver(o.salida)
		case "bajar":
			err = m.bajar(o.cache)
		default:
			err = m.preparar(o.cache, o.salida)
		}
	}
	var mal errUso
	var fin errSalida
	switch {
	case err == nil:
		return 0
	case errors.As(err, &mal):
		fmt.Fprintf(errores, "%sandroid-mlkit: error: %v\n", uso, mal.error)
		return 2
	case errors.As(err, &fin):
		fmt.Fprintln(errores, fin.mensaje)
		return 1
	default:
		fmt.Fprintf(errores, "android-mlkit: %v\n", err)
		return 1
	}
}

type opciones struct {
	orden, salida, cache, fyne string
}

// opcionesDe son las de cada orden, y si son obligatorias.
var opcionesDe = map[string]map[string]bool{
	"resolver": {"salida": false, "fyne": false},
	"bajar":    {"cache": true, "fyne": false},
	"preparar": {"cache": true, "salida": true, "fyne": false},
}

func analizar(args []string) (opciones, error) {
	o := opciones{fyne: filepath.Join("apps", "fyne")}
	dadas := map[string]bool{}
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "-h" || a == "--help":
			return o, errAyuda
		case !strings.HasPrefix(a, "-") && o.orden == "":
			if opcionesDe[a] == nil {
				return o, errUso{fmt.Errorf("argument orden: invalid choice: '%s' (choose from 'resolver', 'bajar', 'preparar')", a)}
			}
			o.orden = a
		case strings.HasPrefix(a, "--") && len(a) > 2:
			nombre, valor, conIgual := strings.Cut(a[2:], "=")
			nombre, err := o.opcion(nombre)
			if err != nil {
				return o, err
			}
			if !conIgual {
				if i+1 >= len(args) || strings.HasPrefix(args[i+1], "-") {
					return o, errUso{fmt.Errorf("argument --%s: expected one argument", nombre)}
				}
				i++
				valor = args[i]
			}
			o.poner(nombre, valor)
			dadas[nombre] = true
		default:
			return o, errUso{fmt.Errorf("unrecognized arguments: %s", a)}
		}
	}
	if o.orden == "" {
		return o, errUso{errors.New("the following arguments are required: orden")}
	}
	var faltan []string
	for _, n := range []string{"cache", "salida"} {
		if opcionesDe[o.orden][n] && !dadas[n] {
			faltan = append(faltan, "--"+n)
		}
	}
	if len(faltan) > 0 {
		return o, errUso{fmt.Errorf("the following arguments are required: %s", strings.Join(faltan, ", "))}
	}
	if o.orden == "resolver" && !dadas["salida"] {
		o.salida = rutaFijado(o.fyne)
	}
	return o, nil
}

// opcion es el nombre entero de una opción de la orden (o de --fyne), abreviada si no
// hay duda.
func (o opciones) opcion(nombre string) (string, error) {
	validas := map[string]bool{"fyne": false}
	if o.orden != "" {
		validas = opcionesDe[o.orden]
	}
	var hay []string
	for n := range validas {
		if n == nombre {
			return n, nil
		}
		if nombre != "" && strings.HasPrefix(n, nombre) {
			hay = append(hay, n)
		}
	}
	if len(hay) == 1 {
		return hay[0], nil
	}
	return "", errUso{fmt.Errorf("unrecognized arguments: --%s", nombre)}
}

func (o *opciones) poner(nombre, valor string) {
	switch nombre {
	case "salida":
		o.salida = valor
	case "cache":
		o.cache = valor
	default: // fyne
		o.fyne = valor
	}
}

// rutaFijado es android/mlkit/dependencias.tsv dentro de fyne.
func rutaFijado(fyne string) string {
	return filepath.Join(fyne, "android", "mlkit", "dependencias.tsv")
}

// ruta es `str(Path(s))`, para los mensajes.
func ruta(s string) string { return comopython.Ruta(s) }
