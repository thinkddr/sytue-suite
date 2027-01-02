// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Command cast es Sytue Cast de Sytue Office. Todo está en `local/apps/cast`, que es también lo
// que abre `cmd/cast` cuando se usa sin cuenta.
package main

import (
	"log/slog"
	"os"

	"git.sytue.eu/sytue/one/apps/fyne/local"
	"git.sytue.eu/sytue/one/apps/fyne/local/apps/cast"
)

func main() {
	if err := cast.Ejecutar(local.NuevaApp("")); err != nil {
		slog.Error("cast", "error", err)
		os.Exit(1)
	}
}
