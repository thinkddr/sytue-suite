// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package escritorio

// Los servicios de macOS (el menú Servicios de cualquier app y el botón derecho del Finder).
// Cuáles tiene cada app lo dice `servicios` en su FyneApp.toml, y `servicios_apple`
// (empaquetar.sh) lo pone en el Info.plist con estos mismos nombres.
const (
	// ServicioNota: una nota nueva con el texto seleccionado.
	ServicioNota = "nota"
	// ServicioCorreo: un correo nuevo con el texto seleccionado.
	ServicioCorreo = "correo"
	// ServicioAdjuntar: un correo nuevo con esos ficheros.
	ServicioAdjuntar = "adjuntar"
	// ServicioSubir: esos ficheros, a Drive.
	ServicioSubir = "subir"
)

// AlServicio apunta a quien atiende los servicios de esta app. Se le llama en su propia
// rutina, con el texto o las rutas que la persona tenía seleccionadas: llegan por el proceso,
// nunca por un enlace, así que ninguna web los puede fingir. Fuera de macOS no hace nada.
func AlServicio(f func(servicio, texto string, rutas []string)) { alServicio(f) }
