// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Command contacts es Sytue Contacts de Sytue Office. Todo está en `local/apps/contacts`, que es también lo
// que abre `cmd/contacts` cuando se usa sin cuenta.
package main

import (
	"log/slog"
	"os"

	"git.sytue.eu/sytue/one/apps/fyne/local"
	"git.sytue.eu/sytue/one/apps/fyne/local/apps/contacts"
)

func main() {
	if err := contacts.Ejecutar(local.NuevaApp("eu.sytue.office.contacts")); err != nil {
		slog.Error("contacts", "error", err)
		os.Exit(1)
	}
}
