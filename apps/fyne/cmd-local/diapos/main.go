// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Command diapos es Sytue Diapos de Sytue Office. Todo está en `local/apps/diapos`, que es también lo
// que abre `cmd/diapos` cuando se usa sin cuenta.
package main

import (
	"log/slog"
	"os"

	"git.sytue.eu/sytue/one/apps/fyne/local"
	"git.sytue.eu/sytue/one/apps/fyne/local/apps/diapos"
)

func main() {
	if err := diapos.Ejecutar(local.NuevaApp("")); err != nil {
		slog.Error("diapos", "error", err)
		os.Exit(1)
	}
}
