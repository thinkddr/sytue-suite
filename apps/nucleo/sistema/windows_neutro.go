// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package sistema

// Lo que se decide con lo que dice Windows, sin etiqueta de sistema para que se pruebe en
// cualquiera. Quien pregunta es seguir_windows.go.

const (
	wmSysColorChange = 0x0015
	wmSettingChange  = 0x001A
	wmThemeChanged   = 0x031A

	// Lo que ha cambiado, en un WM_SETTINGCHANGE.
	spiSetNonClientMetrics    = 0x002A // el tamaño de texto, entre otros
	spiSetHighContrast        = 0x0043
	spiSetClientAreaAnimation = 0x1043
)

// esAjusteNuestro dice si un mensaje de Windows puede ser uno de los ajustes que miramos.
// WM_SETTINGCHANGE llega por muchas cosas: una red que cambia, el fondo de pantalla.
func esAjusteNuestro(mensaje uint32, w uintptr) bool {
	switch mensaje {
	case wmSysColorChange, wmThemeChanged: // el contraste alto cambia los colores y el tema
		return true
	case wmSettingChange:
		return w == spiSetNonClientMetrics || w == spiSetHighContrast || w == spiSetClientAreaAnimation
	}
	return false
}

// escalaDeTamano pasa a escala lo que Windows guarda en `TextScaleFactor`, que va de 100 a
// 225 por ciento. Lo que se sale no lo ha escrito Windows: tamaño normal.
func escalaDeTamano(porCiento uint64) float32 {
	if porCiento < 100 || porCiento > 225 {
		return 1
	}
	return float32(porCiento) / 100
}
