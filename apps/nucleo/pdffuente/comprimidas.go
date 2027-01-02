// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build comprimido

package pdffuente

import (
	_ "embed"
	"io/fs"

	"git.sytue.eu/sytue/one/apps/nucleo/comprimido"
)

// datosComprimidos es la carpeta datos/ en un zip, licencias incluidas. Lo hace
// tools/comprimir-embebidos al empaquetar.
//
//go:embed datos.zip
var datosComprimidos string

func abrirDatos() (fs.FS, error) { return comprimido.Abrir(datosComprimidos) }
