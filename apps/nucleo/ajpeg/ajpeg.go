// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package ajpeg pasa a JPEG, con lo que trae el sistema, una foto que no se abre en todas
// partes (HEIC, WebP, AVIF, RAW). Hoy lo hace en iOS y macOS con Image I/O.
//
// Está aparte de `carrete` porque aquel es la galería y enlaza PhotoKit: App Store Connect
// rechaza un binario que lo lleva sin decir para qué quiere las fotos
// (NSPhotoLibraryUsageDescription), y Notepads convierte la foto que se le mete en una nota
// sin acercarse a la galería (TestEmpaquetarPhotoKitVaConSuPermiso, tools/pruebasfyne). En
// Android la conversión sigue en `carrete`, con lo demás de su Java.
package ajpeg

import (
	"context"
	"errors"
)

// ErrNoDisponible: este sistema no convierte fotos.
var ErrNoDisponible = errors.New("ajpeg: este sistema no convierte fotos")

// Disponible dice si [Convertir] puede servir en este sistema.
func Disponible() bool { return disponible }

// Convertir deja en un fichero temporal la foto de `ruta` en JPEG, con sus metadatos (EXIF,
// GPS y orientación), y dice dónde. `limpiar` la borra, y hay que llamarla también con error.
func Convertir(ctx context.Context, ruta string) (jpeg string, limpiar func(), err error) {
	if err := ctx.Err(); err != nil {
		return "", func() {}, err
	}
	return convertir(ruta)
}
