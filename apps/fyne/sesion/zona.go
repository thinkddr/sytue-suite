// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package sesion

import (
	"sync"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/sistema"
)

// La zona horaria que viaja en cada latido de presencia, como `zonaDelDispositivo` de
// presenceApi.ts: es de donde sale la hora local de esta persona en la ficha de Rooms.

// vidaZona es cada cuánto se vuelve a preguntar al sistema. Un latido sale cada pocos
// segundos y en Windows preguntarlo es arrancar `tzutil`; una zona cambia al viajar.
const vidaZona = time.Hour

var zonaRecordada struct {
	mu     sync.Mutex
	nombre string
	cuando time.Time
}

// zonaPropia es la zona IANA de este equipo, o "" si no se sabe.
func zonaPropia() string {
	z := &zonaRecordada
	z.mu.Lock()
	defer z.mu.Unlock()
	if ahora := time.Now(); z.cuando.IsZero() || ahora.Sub(z.cuando) >= vidaZona {
		z.nombre, z.cuando = zonaQueSeDice(sistema.ZonaIANA(time.Local), ahora), ahora
	}
	return z.nombre
}

// zonaQueSeDice quita el «UTC» con que [sistema.ZonaIANA] contesta cuando no ha sabido
// cuál es: si el reloj de aquí no va en UTC, los demás verían una hora que no es. Sin
// zona, la ficha no enseña ninguna.
func zonaQueSeDice(nombre string, ahora time.Time) string {
	if _, desfase := ahora.Zone(); nombre == "UTC" && desfase != 0 {
		return ""
	}
	return nombre
}
