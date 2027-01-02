// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Command calendar es Sytue Calendar de Sytue Office. Todo está en `local/apps/calendar`, que es también lo
// que abre `cmd/calendar` cuando se usa sin cuenta.
package main

import (
	"log/slog"
	"os"

	"git.sytue.eu/sytue/one/apps/fyne/local"
	"git.sytue.eu/sytue/one/apps/fyne/local/apps/calendar"
)

func main() {
	if err := calendar.Ejecutar(local.NuevaApp("eu.sytue.office.calendar")); err != nil {
		slog.Error("calendar", "error", err)
		os.Exit(1)
	}
}
