// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Command mail es Sytue Mail de Sytue Office. Todo está en `local/apps/mail`, que es también lo
// que abre `cmd/mail` cuando se usa sin cuenta.
package main

import (
	"log/slog"
	"os"

	"git.sytue.eu/sytue/one/apps/fyne/local"
	"git.sytue.eu/sytue/one/apps/fyne/local/apps/mail"
)

func main() {
	if err := mail.Ejecutar(local.NuevaApp("")); err != nil {
		slog.Error("mail", "error", err)
		os.Exit(1)
	}
}
