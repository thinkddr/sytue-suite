// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ventana

import (
	"sync"

	"fyne.io/fyne/v2"
)

var (
	encendidaMu sync.Mutex
	encendida   = map[string]bool{}
	// encender es la puerta al sistema (encendida_*.go), para que una prueba la sustituya.
	encender = alSistema
)

// PantallaEncendida pide que la pantalla no se apague ni se bloquee el equipo mientras
// `clave` lo necesite —una llamada, una presentación, un vídeo—, o deja de pedirlo. Se
// apaga cuando no lo pide nadie: terminar la llamada no deja a oscuras el vídeo.
func PantallaEncendida(a fyne.App, clave string, si bool) {
	encendidaMu.Lock()
	antes := len(encendida) > 0
	if si {
		encendida[clave] = true
	} else {
		delete(encendida, clave)
	}
	ahora := len(encendida) > 0
	encendidaMu.Unlock()
	if ahora != antes && a != nil {
		encender(a, ahora)
	}
}

// LaPide dice si esa clave está pidiendo ahora que la pantalla no se apague.
func LaPide(clave string) bool {
	encendidaMu.Lock()
	defer encendidaMu.Unlock()
	return encendida[clave]
}
