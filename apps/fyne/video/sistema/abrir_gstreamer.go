// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build !js && !android && !darwin && !windows

package sistema

import "git.sytue.eu/sytue/one/apps/fyne/video"

// Abrir abre ruta con el descodificador del sistema, sin registrarlo: aquí, GStreamer, si
// está instalado.
func Abrir(ruta string) (video.Sistema, error) {
	p, err := BuscarGStreamer()
	if err != nil {
		return nil, err
	}
	return p.Abrir(ruta)
}
