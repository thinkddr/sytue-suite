// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Command codemagic-pasos ejecuta en Codemagic los pasos de un job de GitHub
// Actions, tal cual (ver tools/internal/codemagicpasos).
//
//	codemagic-pasos <workflow.yml> <job> [--saltar <nombre>]... [--seco]
//
// Sale 0 si todos los pasos que corren acaban bien, 1 si alguno falla y 2 si el
// workflow pide algo que no sabe emular (con `::error::` en el error estándar).
package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"git.sytue.eu/sytue/one/tools/internal/codemagicpasos"
)

const uso = "uso: codemagic-pasos <workflow.yml> <job> [--saltar <nombre>]... [--seco]"

func main() {
	os.Exit(correr(os.Args[1:], os.Stdout, os.Stderr))
}

var errUso = errors.New(uso)

// argumentos lee la línea de órdenes como el argparse de codemagic-pasos.py:
// las opciones pueden ir antes, entre o después de los dos posicionales.
func argumentos(args []string) (codemagicpasos.Opciones, bool, error) {
	var o codemagicpasos.Opciones
	var posicionales []string
	saltar, resto := false, false
	for _, a := range args {
		switch {
		case saltar:
			o.Saltar = append(o.Saltar, a)
			saltar = false
		case resto:
			posicionales = append(posicionales, a)
		case a == "-h" || a == "--help":
			return o, true, nil
		case a == "--seco":
			o.Seco = true
		case a == "--saltar":
			saltar = true
		case strings.HasPrefix(a, "--saltar="):
			o.Saltar = append(o.Saltar, strings.TrimPrefix(a, "--saltar="))
		case a == "--":
			resto = true
		case strings.HasPrefix(a, "-") && a != "-":
			return o, false, errUso
		default:
			posicionales = append(posicionales, a)
		}
	}
	if saltar || len(posicionales) != 2 {
		return o, false, errUso
	}
	o.Workflow, o.Job = posicionales[0], posicionales[1]
	return o, false, nil
}

func correr(args []string, salida, errores io.Writer) int {
	o, ayuda, err := argumentos(args)
	if ayuda {
		fmt.Fprintln(salida, uso)
		return 0
	}
	if err != nil {
		fmt.Fprintln(errores, uso)
		return 2
	}
	o.Salida = salida
	codigo, err := codemagicpasos.Ejecutar(o)
	if err != nil {
		fmt.Fprintln(errores, "::error::"+err.Error())
		return 2
	}
	return codigo
}
