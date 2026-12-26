// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Command apple-firma-sonda firma copias temporales de /usr/bin/true con la
// identidad de Developer ID y el llavero efímero del job, y solo imprime
// certificados públicos y resultados: `SYTUE_FIRMA_SONDA={...}` (JSON con las
// claves ordenadas, como json.dumps(sort_keys=True)). Sale 0 si la firma de
// producción vale y 1 si no.
//
//	apple-firma-sonda <llavero> <identidad>
//
// Lo llama `apple-firma.sh sondear-macos`. Solo dentro de un job de GitHub
// Actions (el runner sytue-macos) con SYTUE_PRUEBA=si: toca el llavero.
// Fue apps/fyne/scripts/apple_firma_sonda.py.
package main

import (
	"fmt"
	"io"
	"os"

	"git.sytue.eu/sytue/one/tools/internal/pyjson"
)

func principal(args []string, getenv func(string) string, correr correrFn, salidaOK, errores io.Writer) int {
	if getenv("GITHUB_ACTIONS") != "true" || getenv("SYTUE_PRUEBA") != "si" {
		_, _ = fmt.Fprintln(errores, "sonda: solo en un job de GitHub Actions (runner sytue-macos) con SYTUE_PRUEBA=si")
		return 1
	}
	if len(args) < 2 {
		_, _ = fmt.Fprintln(errores, "uso: apple-firma-sonda <llavero> <identidad>")
		return 1
	}
	resultado, err := sondear(args[0], args[1], correr)
	if err != nil {
		resultado = map[string]any{"production_ok": false, "error_type": tipoDeError(err)}
	}
	_, _ = fmt.Fprintln(salidaOK, "SYTUE_FIRMA_SONDA="+pyjson.Debe(resultado, true))
	if resultado["production_ok"] == true {
		return 0
	}
	return 1
}

func main() {
	os.Exit(principal(os.Args[1:], os.Getenv, ejecutar, os.Stdout, os.Stderr))
}
