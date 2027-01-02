// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package comprimido abre los datos que una app lleva dentro en un zip.
//
// Con la etiqueta de compilación `comprimido`, que ponen los empaquetados
// (apps/fyne/scripts/empaquetar.sh), los catálogos de idioma y las letras de los PDF van
// embebidos así y ocupan la tercera parte: de los primeros una app lee uno de veintiséis
// idiomas, y las segundas, casi nunca. Los zip los hace tools/comprimir-embebidos y no van
// a git: sin la etiqueta se embebe la carpeta tal cual, y no hay que hacer nada antes de
// compilar.
package comprimido

import (
	"archive/zip"
	"io/fs"
	"strings"
)

// Abrir es el contenido de un zip embebido. Descomprime cada fichero al leerlo.
func Abrir(z string) (fs.FS, error) { return zip.NewReader(strings.NewReader(z), int64(len(z))) }
