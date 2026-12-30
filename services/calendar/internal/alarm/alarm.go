// SPDX-License-Identifier: Apache-2.0
// Package alarm retains the server contract over device-side reminder evaluation.
package alarm

import (
	"time"

	privatealarm "git.sytue.eu/sytue/one/apps/nucleo/calendar/alarm"
	"git.sytue.eu/sytue/one/apps/nucleo/calendar/ical"
)

// Trigger es un disparo absoluto de una ocurrencia.
type Trigger = privatealarm.Trigger

// Aviso es un disparo con la ocurrencia a la que pertenece.
type Aviso = ical.Aviso

// Triggers son los disparos de una sola ocurrencia, la que va de start a end.
func Triggers(data string, start, end time.Time) ([]Trigger, error) {
	return privatealarm.Triggers(data, start, end)
}

// Proximos son los avisos del primer instante después de `despues` en que el recurso
// avisa, contando las repeticiones.
func Proximos(data string, despues time.Time) ([]Aviso, error) {
	return ical.ProximosAvisos(data, despues)
}

// Entre son todos los avisos del recurso en (despues, hasta].
func Entre(data string, despues, hasta time.Time) ([]Aviso, error) {
	return ical.AvisosEntre(data, despues, hasta)
}
