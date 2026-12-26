// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Command android-widgets añade los recursos del widget al APK intermedio, antes de
// convertirlo en AAB.
//
//	go run ./tools/android-widgets --appdir DIR --manifest FICHERO --apk-root DIR \
//	    --aapt2 RUTA --android-jar RUTA --min-sdk N --target-sdk N [--fyne DIR] \
//	    [--edicion conectada|local] [--mlkit DIR] [--r-java DIR]
//
// Fyne no acepta res/ propios. Se enlazan juntos sus iconos y los recursos nativos,
// con aapt2 y el manifiesto fuente completo; dex, bibliotecas y assets se conservan.
// El catálogo y las acciones salen de FyneApp.toml (las acciones permitidas, de
// tools/internal/catalogo), y los rótulos de i18n generado.
//
// Con `--edicion local` (Sytue Office, SYTUE_ARBOL=cmd-local) no hay widgets ni broker
// de sesión (PLAN-EDICION-LOCAL §7.2): solo los iconos y, con --mlkit, lo que
// `tools/android-mlkit preparar` deja de ML Kit GenAI, con las clases R de cada
// biblioteca en --r-java.
//
// Se llama desde la raíz del repositorio (`go -C "$RAIZ" run …`, el `herramienta_go`
// de empaquetar.sh) con rutas absolutas; apps/fyne se busca ahí, o donde diga --fyne.
//
// Era apps/fyne/scripts/android-widgets.py: las mismas opciones, el mismo manifiesto,
// los mismos recursos y el mismo assets/sytue-widget.json byte a byte (xmlpy y pyjson
// escriben como ElementTree y json.dumps), y aapt2 con los mismos argumentos. Un error
// de los datos sale con 1; una orden mal escrita, con el uso y 2, como argparse.
package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"git.sytue.eu/sytue/one/tools/internal/comopython"
)

func main() {
	os.Exit(ejecutar(os.Args[1:], os.Stdout, os.Stderr))
}

const uso = "usage: android-widgets [-h] --appdir APPDIR --manifest MANIFEST --apk-root APK_ROOT --aapt2 AAPT2\n" +
	"                       --android-jar ANDROID_JAR --min-sdk MIN_SDK --target-sdk TARGET_SDK\n" +
	"                       [--fyne FYNE] [--edicion {conectada,local}] [--mlkit MLKIT] [--r-java R_JAVA]\n"

var errAyuda = errors.New("ayuda")

// errUso es una orden mal escrita: código 2, como argparse.
type errUso struct{ error }

// opciones son las de la orden; mlkit y rJava vacíos son el None de argparse.
type opciones struct {
	appdir, manifiesto, apkRoot, aapt2, androidJar string
	minSDK, targetSDK                              int
	fyne, edicion                                  string
	mlkit, rJava                                   string
	conMLKit, conRJava                             bool
	salida                                         io.Writer // lo que aapt2 escribe
	errores                                        io.Writer
}

func ejecutar(args []string, salida, errores io.Writer) int {
	o, err := analizar(args)
	if errors.Is(err, errAyuda) {
		fmt.Fprint(salida, uso)
		return 0
	}
	if err == nil {
		o.salida, o.errores = salida, errores
		switch {
		case o.edicion == "local":
			err = prepararOffice(o)
		case o.conMLKit || o.conRJava:
			err = errUso{errors.New("--mlkit y --r-java son de --edicion local")}
		default:
			err = preparar(o)
		}
	}
	var mal errUso
	switch {
	case err == nil:
		return 0
	case errors.As(err, &mal):
		fmt.Fprintf(errores, "%sandroid-widgets: error: %v\n", uso, mal.error)
		return 2
	default:
		fmt.Fprintf(errores, "android-widgets: %v\n", err)
		return 1
	}
}

var nombresOpciones = []string{
	"appdir", "manifest", "apk-root", "aapt2", "android-jar", "min-sdk", "target-sdk",
	"fyne", "edicion", "mlkit", "r-java", "help",
}

var obligatorias = []string{"appdir", "manifest", "apk-root", "aapt2", "android-jar", "min-sdk", "target-sdk"}

// analizar lee los argumentos como argparse: `--opcion valor` o `--opcion=valor`, y
// abreviadas si no hay duda.
func analizar(args []string) (opciones, error) {
	o := opciones{fyne: filepath.Join("apps", "fyne"), edicion: "conectada"}
	dadas := map[string]bool{}
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "-h" {
			return o, errAyuda
		}
		if !strings.HasPrefix(a, "--") || a == "--" {
			return o, errUso{fmt.Errorf("unrecognized arguments: %s", strings.Join(args[i:], " "))}
		}
		nombre, valor, conIgual := strings.Cut(a[2:], "=")
		nombre, err := opcion(nombre)
		if err != nil {
			return o, err
		}
		if nombre == "help" {
			return o, errAyuda
		}
		if !conIgual {
			if i+1 >= len(args) || (strings.HasPrefix(args[i+1], "-") && args[i+1] != "-") {
				return o, errUso{fmt.Errorf("argument --%s: expected one argument", nombre)}
			}
			i++
			valor = args[i]
		}
		if err := o.poner(nombre, valor); err != nil {
			return o, err
		}
		dadas[nombre] = true
	}
	var faltan []string
	for _, n := range obligatorias {
		if !dadas[n] {
			faltan = append(faltan, "--"+n)
		}
	}
	if len(faltan) > 0 {
		return o, errUso{fmt.Errorf("the following arguments are required: %s", strings.Join(faltan, ", "))}
	}
	return o, nil
}

func opcion(nombre string) (string, error) {
	var hay []string
	for _, n := range nombresOpciones {
		if n == nombre {
			return n, nil
		}
		if nombre != "" && strings.HasPrefix(n, nombre) {
			hay = append(hay, n)
		}
	}
	switch len(hay) {
	case 1:
		return hay[0], nil
	case 0:
		return "", errUso{fmt.Errorf("unrecognized arguments: --%s", nombre)}
	}
	return "", errUso{fmt.Errorf("ambiguous option: --%s could match --%s", nombre, strings.Join(hay, ", --"))}
}

func (o *opciones) poner(nombre, valor string) error {
	switch nombre {
	case "min-sdk", "target-sdk":
		n, err := strconv.Atoi(strings.TrimSpace(valor))
		if err != nil {
			return errUso{fmt.Errorf("argument --%s: invalid int value: '%s'", nombre, valor)}
		}
		if nombre == "min-sdk" {
			o.minSDK = n
		} else {
			o.targetSDK = n
		}
	case "edicion":
		if valor != "conectada" && valor != "local" {
			return errUso{fmt.Errorf("argument --edicion: invalid choice: '%s' (choose from 'conectada', 'local')", valor)}
		}
		o.edicion = valor
	case "mlkit":
		o.mlkit, o.conMLKit = comopython.Ruta(valor), true
	case "r-java":
		o.rJava, o.conRJava = comopython.Ruta(valor), true
	default:
		*o.campo(nombre) = comopython.Ruta(valor)
	}
	return nil
}

func (o *opciones) campo(nombre string) *string {
	switch nombre {
	case "appdir":
		return &o.appdir
	case "manifest":
		return &o.manifiesto
	case "apk-root":
		return &o.apkRoot
	case "aapt2":
		return &o.aapt2
	case "android-jar":
		return &o.androidJar
	default: // fyne
		return &o.fyne
	}
}
