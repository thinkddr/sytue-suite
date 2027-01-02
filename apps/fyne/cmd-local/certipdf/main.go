// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Command certipdf es Sytue CertiPDF de Sytue Office. Todo está en `local/apps/certipdf`, que es también lo
// que abre `cmd/certipdf` cuando se usa sin cuenta.
package main

import (
	"log/slog"
	"os"

	"git.sytue.eu/sytue/one/apps/fyne/local"
	"git.sytue.eu/sytue/one/apps/fyne/local/apps/certipdf"
)

func main() {
	if err := certipdf.Ejecutar(local.NuevaApp("")); err != nil {
		slog.Error("certipdf", "error", err)
		os.Exit(1)
	}
}
