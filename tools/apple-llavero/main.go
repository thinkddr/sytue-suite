// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Command apple-llavero es el llavero de Apple de UN job (ver
// tools/internal/llavero): crear, ruta, cli, importar, publicos,
// instalar-perfil, limpiar y verificar-publicos. Fue
// apps/fyne/scripts/apple_llavero.py; los workflows lo compilan y lo dejan en
// SYTUE_APPLE_KEYCHAIN_HELPER, que es lo que llaman los envoltorios de firma y
// apple-firma.sh.
package main

import (
	"os"

	"git.sytue.eu/sytue/one/tools/internal/llavero"
)

func main() {
	os.Exit(llavero.Principal(&llavero.Llavero{}, os.Args[1:], os.Stderr))
}
