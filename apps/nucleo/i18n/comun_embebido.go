// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build !comprimido

package i18n

import (
	"embed"
	"io/fs"
)

//go:embed locales/*.json
var comunEmbebido embed.FS

func abrirComun() (fs.FS, error) { return fs.Sub(comunEmbebido, "locales") }
