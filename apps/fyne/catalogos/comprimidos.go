// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build comprimido

package catalogos

import (
	_ "embed"
	"io/fs"

	"git.sytue.eu/sytue/one/apps/nucleo/comprimido"
)

// Los mismos directorios de embebidos.go, cada uno en un zip que hace
// tools/comprimir-embebidos al empaquetar. No van a git: sin hacerlos, con la
// etiqueta no compila.
var (
	//go:embed bases.zip
	bases string
	//go:embed calendar.zip
	calendar string
	//go:embed cast.zip
	cast string
	//go:embed console.zip
	console string
	//go:embed contacts.zip
	contacts string
	//go:embed drive.zip
	drive string
	//go:embed erp.zip
	erp string
	//go:embed mail.zip
	mail string
	//go:embed notes.zip
	notes string
	//go:embed office.zip
	office string
	//go:embed photos.zip
	photos string
	//go:embed portal.zip
	portal string
	//go:embed rooms.zip
	rooms string
)

func abrir(zip, _ string) (fs.FS, error) { return comprimido.Abrir(zip) }
