// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Command photos es Sytue Photos de Sytue Office. Todo está en `local/apps/photos`, que es también lo
// que abre `cmd/photos` cuando se usa sin cuenta.
package main

import (
	"log/slog"
	"os"

	"git.sytue.eu/sytue/one/apps/fyne/local"
	"git.sytue.eu/sytue/one/apps/fyne/local/apps/photos"
)

func main() {
	if err := photos.Ejecutar(local.NuevaApp("")); err != nil {
		slog.Error("photos", "error", err)
		os.Exit(1)
	}
}
