// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Command hub es el Hub de Sytue Office. Todo está en `local/apps/hub`, que es también lo
// que abre `cmd/hub` cuando se usa sin cuenta.
package main

import (
	"log/slog"
	"os"

	"git.sytue.eu/sytue/one/apps/fyne/local"
	"git.sytue.eu/sytue/one/apps/fyne/local/apps/hub"
)

func main() {
	if err := hub.Ejecutar(local.NuevaApp("")); err != nil {
		slog.Error("hub", "error", err)
		os.Exit(1)
	}
}
