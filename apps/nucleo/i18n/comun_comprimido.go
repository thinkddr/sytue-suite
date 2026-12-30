// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build comprimido

package i18n

import (
	_ "embed"
	"io/fs"

	"git.sytue.eu/sytue/one/apps/nucleo/comprimido"
)

// comunComprimido es la carpeta locales/ en un zip. Lo hace tools/comprimir-embebidos al
// empaquetar.
//
//go:embed locales.zip
var comunComprimido string

func abrirComun() (fs.FS, error) { return comprimido.Abrir(comunComprimido) }
