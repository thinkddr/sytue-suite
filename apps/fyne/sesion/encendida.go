// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package sesion

import (
	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/ventana"
)

// PantallaEncendida pide que la pantalla no se apague mientras se ve un vídeo de Cast, o
// deja de pedirlo. Una llamada o una presentación lo piden por su cuenta, y la pantalla
// sigue encendida mientras lo pida alguien ([ventana.PantallaEncendida]).
func PantallaEncendida(a fyne.App, si bool) { ventana.PantallaEncendida(a, "cast", si) }
