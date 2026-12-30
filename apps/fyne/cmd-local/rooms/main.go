// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Command rooms es Sytue Rooms de Sytue Office. Todo está en `local/apps/rooms`, que es también lo
// que abre `cmd/rooms` cuando se usa sin cuenta.
package main

import (
	"log/slog"
	"os"

	"git.sytue.eu/sytue/one/apps/fyne/local"
	"git.sytue.eu/sytue/one/apps/fyne/local/apps/rooms"
)

func main() {
	if err := rooms.Ejecutar(local.NuevaApp("")); err != nil {
		slog.Error("rooms", "error", err)
		os.Exit(1)
	}
}
