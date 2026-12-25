// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package conjunto

import (
	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/sesion"
	"git.sytue.eu/sytue/one/apps/nucleo/sistema/escritorio"
)

// servicioDe es qué producto atiende cada servicio de macOS.
var servicioDe = map[string]string{
	escritorio.ServicioNota:     "notes",
	escritorio.ServicioCorreo:   "mail",
	escritorio.ServicioAdjuntar: "mail",
	escritorio.ServicioSubir:    "drive",
}

// alServicio y traerVentana son las puertas al sistema; los guardianes las sustituyen.
var (
	alServicio   = escritorio.AlServicio
	traerVentana = sesion.MostrarVentana
)

// atenderServicios lleva cada servicio a la sección de su producto, que `abrir` pone al
// frente (nil si este binario no la lleva), con la ventana delante.
func atenderServicios(w fyne.Window, abrir func(producto string) *Montada) {
	alServicio(func(servicio, texto string, rutas []string) {
		fyne.Do(func() {
			if m := abrir(servicioDe[servicio]); m != nil && m.AlServicio != nil {
				traerVentana(w)
				m.AlServicio(servicio, texto, rutas)
			}
		})
	})
}
