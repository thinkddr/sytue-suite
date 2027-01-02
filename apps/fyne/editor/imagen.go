// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package editor

import (
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/nucleo/photos/render"
)

// SelectorImagen abre un selector y da los bytes de la imagen elegida; sin elección, nada.
type SelectorImagen func(listo func(datos []byte))

// ElegirImagen es «Insertar → Imagen»: el selector de ficheros del SISTEMA
// (`ficheros.Elegir`); la web dice `accept="image/*"`. En el móvil es el que pone la sesión
// (`anfitrion/elegir_movil.go`), con lo elegido ya copiado a una ruta.
func ElegirImagen(listo func(datos []byte)) {
	ElegirDelSistema(func(rutas []string) {
		if !slices.Contains([]string{".png", ".jpg", ".jpeg", ".gif", ".webp"}, strings.ToLower(filepath.Ext(rutas[0]))) {
			return
		}
		datos, err := os.ReadFile(rutas[0]) //nolint:gosec // G304: la ruta la ha elegido la persona en el diálogo del sistema
		if err != nil {
			slog.Warn("editor: no se ha podido leer la imagen elegida", "error", err)
			return
		}
		listo(datos)
	})
}

// Topes de `encodeSlideImage`: el dataURL por debajo de 700 KiB y 1600 px de lado.
const (
	maxCaracteresImagen = 700 * 1024
	maxLadoImagen       = 1600
)

// ErrImagenGrande: ni al mínimo cabe la imagen en el tope.
var ErrImagenGrande = render.ErrNoCabe

// CodificarImagen es `encodeSlideImage`: la imagen reducida a esos topes, como dataURL.
func CodificarImagen(datos []byte) (string, error) {
	return render.DataURL(datos, maxLadoImagen, maxCaracteresImagen)
}

// PedirImagen abre el selector y da la imagen elegida ya reducida. Reescalar una foto de doce
// megapíxeles cuesta: va fuera del hilo de la interfaz, y `listo`, en él.
func PedirImagen(elegir SelectorImagen, listo func(src string, err error)) {
	elegir(func(datos []byte) {
		go func() {
			src, err := CodificarImagen(datos)
			fyne.Do(func() { listo(src, err) })
		}()
	})
}
