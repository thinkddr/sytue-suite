// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Command drive es Sytue Drive de Sytue Office. Todo está en `local/apps/drive`, que es también lo
// que abre `cmd/drive` cuando se usa sin cuenta.
package main

import (
	"log/slog"
	"os"

	"git.sytue.eu/sytue/one/apps/fyne/local"
	"git.sytue.eu/sytue/one/apps/fyne/local/apps/drive"
)

func main() {
	if err := drive.Ejecutar(local.NuevaApp("")); err != nil {
		slog.Error("drive", "error", err)
		os.Exit(1)
	}
}
