// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build !comprimido

package catalogos

import (
	"embed"
	"io/fs"
)

// Los directorios se llaman como la app de la WEB de la que salen, que es lo que hace
// que el generador y el guardián no necesiten ninguna tabla: la ruta de la fuente es
// `apps/frontend/apps/<directorio>/src/i18n/messages`, salvo `office`, que es el
// paquete común de la ofimática (`apps/frontend/packages/office`).
var (
	//go:embed bases/*.json
	bases embed.FS
	//go:embed calendar/*.json
	calendar embed.FS
	//go:embed cast/*.json
	cast embed.FS
	//go:embed console/*.json
	console embed.FS
	//go:embed contacts/*.json
	contacts embed.FS
	//go:embed drive/*.json
	drive embed.FS
	//go:embed erp/*.json
	erp embed.FS
	//go:embed mail/*.json
	mail embed.FS
	//go:embed notes/*.json
	notes embed.FS
	//go:embed office/*.json
	office embed.FS
	//go:embed photos/*.json
	photos embed.FS
	//go:embed portal/*.json
	portal embed.FS
	//go:embed rooms/*.json
	rooms embed.FS
)

func abrir(f embed.FS, dir string) (fs.FS, error) { return fs.Sub(f, dir) }
