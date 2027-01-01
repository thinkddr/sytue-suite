// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"time"

	"git.sytue.eu/sytue/one/apps/fyne/local/imagenes"
)

// # HEIC
//
// Una foto HEIC entra en la fototeca como el JPEG que saca el sistema (`local/imagenes`,
// el mismo camino que las notas de imagen de Notepads): el del propio sistema, `sips`,
// `heif-convert` o el ffmpeg de la persona. Sin nada de eso, no se puede importar y se
// dice.

// conHEICConvertidas cambia, en lo elegido con «Añadir fotos», cada HEIC por un JPEG
// convertido en un directorio temporal propio por fichero (evitando colisiones entre dos
// IMG_0001.HEIC de carpetas distintas) y devuelve la lista de directorios temporales que
// el llamante puede limpiar al cerrar.
func conHEICConvertidas(rutas []string) (convertidas, dirsTmp []string) {
	out := make([]string, 0, len(rutas))
	for _, r := range rutas {
		if !imagenes.EsHEIC(r) {
			out = append(out, r)
			continue
		}
		ctx, fin := context.WithTimeout(context.Background(), 2*time.Minute)
		jpeg, _, err := imagenes.Convertir(ctx, r)
		fin()
		if err != nil {
			out = append(out, r)
			continue
		}
		// Cada HEIC va en su propio subdirectorio temporal para no pisar homónimos.
		if dir, err := os.MkdirTemp("", "sytue-heic-"); err == nil {
			final := filepath.Join(dir, strings.TrimSuffix(filepath.Base(r), filepath.Ext(r))+".jpg")
			if os.Rename(jpeg, final) == nil {
				jpeg = final
				dirsTmp = append(dirsTmp, dir)
			} else {
				_ = os.RemoveAll(dir)
			}
		}
		out = append(out, jpeg)
	}
	return out, dirsTmp
}
