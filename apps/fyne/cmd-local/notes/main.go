// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Command notes es Sytue Notepads de Sytue Office. Todo está en `local/apps/notes`, que es también lo
// que abre `cmd/notes` cuando se usa sin cuenta.
package main

import (
	"log/slog"
	"os"

	"git.sytue.eu/sytue/one/apps/fyne/local"
	"git.sytue.eu/sytue/one/apps/fyne/local/apps/notes"
)

func main() {
	if err := notes.Ejecutar(local.NuevaApp("eu.sytue.office.notes")); err != nil {
		slog.Error("notes", "error", err)
		os.Exit(1)
	}
}
