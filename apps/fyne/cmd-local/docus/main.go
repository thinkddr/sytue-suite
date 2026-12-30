// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Command docus es Sytue Docus de Sytue Office. Todo está en `local/apps/docus`, que es también lo
// que abre `cmd/docus` cuando se usa sin cuenta.
package main

import (
	"log/slog"
	"os"

	"git.sytue.eu/sytue/one/apps/fyne/local"
	"git.sytue.eu/sytue/one/apps/fyne/local/apps/docus"
)

func main() {
	if err := docus.Ejecutar(local.NuevaApp("")); err != nil {
		slog.Error("docus", "error", err)
		os.Exit(1)
	}
}
