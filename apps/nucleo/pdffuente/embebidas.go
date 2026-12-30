// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build !comprimido

package pdffuente

import (
	"embed"
	"io/fs"
)

//go:embed datos/*.ttf datos/*.otf datos/OFL-*.txt datos/LICENSE-*.txt
var datosEmbebidos embed.FS

func abrirDatos() (fs.FS, error) { return fs.Sub(datosEmbebidos, "datos") }
