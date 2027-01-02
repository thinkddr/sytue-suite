// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Command calcus es Sytue Calcus de Sytue Office. Todo está en `local/apps/calcus`, que es también lo
// que abre `cmd/calcus` cuando se usa sin cuenta.
package main

import (
	"log/slog"
	"os"

	"git.sytue.eu/sytue/one/apps/fyne/local"
	"git.sytue.eu/sytue/one/apps/fyne/local/apps/calcus"
)

func main() {
	if err := calcus.Ejecutar(local.NuevaApp("")); err != nil {
		slog.Error("calcus", "error", err)
		os.Exit(1)
	}
}
