// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Command erp es Sytue ERP de Sytue Office. Todo está en `local/apps/erp`, que es también lo
// que abre `cmd/erp` cuando se usa sin cuenta.
package main

import (
	"log/slog"
	"os"

	"git.sytue.eu/sytue/one/apps/fyne/local"
	"git.sytue.eu/sytue/one/apps/fyne/local/apps/erp"
)

func main() {
	if err := erp.Ejecutar(local.NuevaApp("")); err != nil {
		slog.Error("erp", "error", err)
		os.Exit(1)
	}
}
