// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Command bases es Sytue Dashboards de Sytue Office. Todo está en `local/apps/bases`, que es también lo
// que abre `cmd/bases` cuando se usa sin cuenta.
package main

import (
	"log/slog"
	"os"

	"git.sytue.eu/sytue/one/apps/fyne/local"
	"git.sytue.eu/sytue/one/apps/fyne/local/apps/bases"
)

func main() {
	if err := bases.Ejecutar(local.NuevaApp("")); err != nil {
		slog.Error("bases", "error", err)
		os.Exit(1)
	}
}
