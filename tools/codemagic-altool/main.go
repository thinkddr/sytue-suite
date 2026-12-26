// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// codemagic-altool <venv>: verifica el altool de codemagic-cli-tools que
// instalar-cli.sh acaba de instalar en el venv del job y, si es exactamente la
// fuente original revisada, le aplica el backport (tools/internal/codemagicaltool).
// No toca el Python ni el llavero de la persona: solo ese venv.
package main

import (
	"fmt"
	"io"
	"os"

	"git.sytue.eu/sytue/one/tools/internal/codemagicaltool"
)

func main() {
	os.Exit(principal(os.Args[1:], os.Stdout, os.Stderr))
}

func principal(args []string, salida, errores io.Writer) int {
	if len(args) != 1 || args[0] == "" {
		_, _ = fmt.Fprintln(errores, "uso: codemagic-altool <venv del job>")
		return 2
	}
	ruta, version, err := codemagicaltool.Localizar(args[0])
	if err == nil {
		err = codemagicaltool.Corregir(ruta, version)
	}
	if err != nil {
		_, _ = fmt.Fprintf(errores, "::error::codemagic altool: %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintln(salida, "codemagic altool: backport de salida multilínea verificado por SHA-256")
	return 0
}
