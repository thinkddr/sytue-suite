// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Zonas horarias IANA para la expansión de recurrencias con DST correcto
// (RFC 5545 3.3.5: DATE-TIME con TZID). La tzdata la aporta la stdlib (embebida
// vía time/tzdata en el binario, ver cmd/calendar); aquí solo cacheamos las
// *time.Location resueltas para no repetir la I/O de time.LoadLocation.
package event

import (
	"sync"
	"time"
)

// locCache memoiza TZID IANA -> zona cargada (zonaCargada). La expansión de una serie
// resuelve MUCHAS ocurrencias con la MISMA zona, y leer un calendario, el DTSTART de cada
// evento; cargar tzdata cada vez dispararía el coste a escala. sync.Map: lecturas
// concurrentes sin contención, escritura rara.
var locCache sync.Map // string -> zonaCargada

// zonaCargada es lo que dio time.LoadLocation para un TZID, error incluido.
type zonaCargada struct {
	loc *time.Location
	err error
}

// CargarZona es time.LoadLocation guardado: lo mismo, error incluido, sin volver a leer
// la tzdata; y si no la conoce pero es una zona de Windows, que es como las escribe
// Outlook, su IANA (ZonaDeWindows). Leer 20.000 eventos con su TZID la cargaba 20.000
// veces desde go-ical (el 10 % de abrir Calendar en la prueba de carga del almacén, §5.6).
func CargarZona(tzid string) (*time.Location, error) {
	if v, ok := locCache.Load(tzid); ok {
		if z, ok := v.(zonaCargada); ok {
			return z.loc, z.err
		}
	}
	loc, err := time.LoadLocation(tzid)
	if iana, ok := ZonaDeWindows(tzid); ok && err != nil {
		loc, err = time.LoadLocation(iana)
	}
	locCache.Store(tzid, zonaCargada{loc, err})
	return loc, err
}

// LoadLocationCached resuelve un TZID IANA (p. ej. "Europe/Madrid") o de Windows
// ("Romance Standard Time") a su *time.Location, cacheado. Un TZID vacío o desconocido
// degrada a UTC (nunca devuelve nil ni rompe la expansión). El fallo también queda
// guardado (CargarZona), para no reintentar la carga de una zona inexistente en cada
// llamada.
func LoadLocationCached(tzid string) *time.Location {
	if tzid == "" || tzid == "UTC" {
		return time.UTC
	}
	loc, err := CargarZona(tzid)
	if err != nil {
		return time.UTC // TZID desconocido: floating/UTC en vez de fallar.
	}
	return loc
}

// Location es la zona en la que se generan las ocurrencias de un evento: la
// de su TZID para eventos con hora; UTC (FLOTANTE) para los de día completo, que
// caen el mismo día natural en cualquier zona y no deben desplazarse por DST.
func Location(tzid string, allDay bool) *time.Location {
	if allDay {
		return time.UTC
	}
	return LoadLocationCached(tzid)
}
