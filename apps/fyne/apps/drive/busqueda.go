// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package drive

import (
	"strings"
	"time"
)

// # Afinar la búsqueda (`lib/busqueda.ts`)
//
// Por fecha, por tamaño y a la carpeta abierta, sobre lo encontrado: el servicio no ve los
// ficheros de la bóveda. Los casos, los de la web en `testdata/mejoras.json`.

// Las fechas y los tamaños, en el orden en que se ofrecen. El primero de cada uno es «sin
// filtro».
var (
	FechasBusqueda  = []string{"siempre", "hoy", "semana", "mes", "anio"}
	TamanosBusqueda = []string{"todos", "pequeno", "mediano", "grande"}
)

// FiltroBusqueda es lo elegido. El valor cero no filtra nada.
type FiltroBusqueda struct {
	Fecha  string
	Tamano string
	// Aqui: solo lo que cuelga de la carpeta abierta.
	Aqui bool
}

func (f FiltroBusqueda) porFecha() bool  { return f.Fecha != "" && f.Fecha != "siempre" }
func (f FiltroBusqueda) porTamano() bool { return f.Tamano != "" && f.Tamano != "todos" }

// Puesto dice si quita algo.
func (f FiltroBusqueda) Puesto() bool { return f.porFecha() || f.porTamano() || f.Aqui }

// desde es a partir de cuándo cuenta: hoy, desde las cero horas de aquí; lo demás, días
// hacia atrás.
func (f FiltroBusqueda) desde(ahora time.Time) time.Time {
	d := time.Date(ahora.Year(), ahora.Month(), ahora.Day(), 0, 0, 0, 0, ahora.Location())
	switch f.Fecha {
	case "semana":
		return d.AddDate(0, 0, -6)
	case "mes":
		return d.AddDate(0, 0, -29)
	case "anio":
		return time.Date(ahora.Year(), 1, 1, 0, 0, 0, 0, ahora.Location())
	}
	return d
}

const megabyte = 1 << 20

// Pasa dice si `el` se queda. `carpeta` es la ruta de la abierta («/» es «Mi unidad»).
func (f FiltroBusqueda) Pasa(el Elemento, carpeta string, ahora time.Time) bool {
	// Sin fecha no se sabe: no pasa, que es lo que se espera de «modificado hoy».
	if f.porFecha() && (el.Modificado.IsZero() || el.Modificado.Before(f.desde(ahora))) {
		return false
	}
	if f.porTamano() {
		// Una carpeta no tiene tamaño propio.
		if el.Carpeta || el.Tamano < 0 {
			return false
		}
		switch {
		case f.Tamano == "pequeno" && el.Tamano >= megabyte,
			f.Tamano == "mediano" && (el.Tamano < megabyte || el.Tamano > 100*megabyte),
			f.Tamano == "grande" && el.Tamano <= 100*megabyte:
			return false
		}
	}
	return !f.Aqui || carpeta == "/" || strings.HasPrefix(el.Ruta, carpeta+"/")
}
