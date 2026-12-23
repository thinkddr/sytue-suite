// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"encoding/json"
	"slices"
)

// # Cómo mira cada persona su galería en este dispositivo
//
// El tamaño de las fotos, por qué se agrupan y cómo va el pase. Son preferencias de
// pantalla, no datos: van al almacén por persona, con la misma forma que la web guarda en
// `localStorage` (`lib/vista.ts`) y los mismos casos (`testdata/galeria.json`).

// ClaveVista es su clave del almacén por persona.
const ClaveVista = "sytue-fotos-vista"

// Almacen es donde se recuerdan las preferencias de quien ha entrado
// (`sesion.PorPersona`).
type Almacen interface {
	Leer(clave string) string
	Poner(clave, valor string)
}

// AjustesPase es cómo va la presentación.
type AjustesPase struct {
	Segundos  int  `json:"segundos"`
	Aleatorio bool `json:"aleatorio"`
	// Bucle: al llegar al final, vuelve a empezar.
	Bucle    bool `json:"bucle"`
	Completa bool `json:"completa"`
}

// ComoSeVe son las preferencias de la galería y del pase.
type ComoSeVe struct {
	Tamanyo string      `json:"tamanyo"`
	Agrupar string      `json:"agrupar"`
	Pase    AjustesPase `json:"pase"`
}

// Por qué se agrupan las fotos.
const (
	AgruparDia  = "dia"
	AgruparMes  = "mes"
	AgruparAnyo = "anyo"
)

// opcionVista es una opción del menú «Vista»: lo que se guarda, cómo se llama en el
// catálogo y, en los tamaños, cuánto crece o mengua la fila.
type opcionVista struct {
	id, clave string
	escala    float32
}

var (
	tamanyos     = []opcionVista{{"s", "gallery.tile_s", 0.65}, {"m", "gallery.tile_m", 1}, {"l", "gallery.tile_l", 1.6}}
	agrupaciones = []opcionVista{{id: AgruparDia, clave: "gallery.group_dia"}, {id: AgruparMes, clave: "gallery.group_mes"}, {id: AgruparAnyo, clave: "gallery.group_anyo"}}
	// segundosPase son los que ofrece el pase por foto.
	segundosPase = []int{2, 4, 7, 10, 20}
)

func opcion(lista []opcionVista, id string) (opcionVista, bool) {
	i := slices.IndexFunc(lista, func(o opcionVista) bool { return o.id == id })
	if i < 0 {
		return opcionVista{}, false
	}
	return lista[i], true
}

// deSiempre: filas medianas, por mes y 4 segundos por foto hasta la última.
var deSiempre = ComoSeVe{Tamanyo: "m", Agrupar: AgruparMes, Pase: AjustesPase{Segundos: 4}}

// Escala es cuánto se multiplica el alto de las filas.
func (c ComoSeVe) Escala() float32 {
	o, ok := opcion(tamanyos, c.Tamanyo)
	if !ok {
		return 1
	}
	return o.escala
}

// leerComoSeVe sanea lo guardado: lo que falta o no vale es lo de siempre.
func leerComoSeVe(guardada string) ComoSeVe {
	c := deSiempre
	if json.Unmarshal([]byte(guardada), &c) != nil {
		return deSiempre
	}
	if _, ok := opcion(tamanyos, c.Tamanyo); !ok {
		c.Tamanyo = deSiempre.Tamanyo
	}
	if _, ok := opcion(agrupaciones, c.Agrupar); !ok {
		c.Agrupar = deSiempre.Agrupar
	}
	if !slices.Contains(segundosPase, c.Pase.Segundos) {
		c.Pase.Segundos = deSiempre.Pase.Segundos
	}
	return c
}

// oLaDeSiempre es la de siempre si no se ha elegido nada.
func (c ComoSeVe) oLaDeSiempre() ComoSeVe {
	if c == (ComoSeVe{}) {
		return deSiempre
	}
	return c
}

// comoSeVe son las de quien ha entrado; las de siempre, sin almacén o sin nadie.
func (a *App) comoSeVe() ComoSeVe {
	if a.Almacen == nil {
		return a.sinAlmacen.oLaDeSiempre()
	}
	return leerComoSeVe(a.Almacen.Leer(ClaveVista))
}

// guardarComoSeVe cambia una preferencia sobre lo guardado, sin pisar las demás.
func (a *App) guardarComoSeVe(cambio func(*ComoSeVe)) {
	c := a.comoSeVe()
	cambio(&c)
	if a.Almacen == nil {
		a.sinAlmacen = c
	} else {
		b, _ := json.Marshal(c) // unas cadenas y unos números no fallan
		a.Almacen.Poner(ClaveVista, string(b))
	}
}
