// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package aspecto

import "git.sytue.eu/sytue/one/apps/nucleo/formula/analisis"

// Los periodos de una regla por fechas viven con los de los filtros de una tabla dinámica, en
// formula/analisis; aquí llevan su nombre de siempre.
var (
	Periodos       = analisis.Periodos
	FechaDeSerial  = analisis.FechaDeSerial
	SerialDeFecha  = analisis.SerialDeFecha
	DiaDeSemana    = analisis.DiaDeSemana
	SerialDeHoy    = analisis.SerialDeHoy
	TramoDePeriodo = analisis.TramoDePeriodo
)
