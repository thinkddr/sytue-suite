// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calendario

import (
	"encoding/json"
	"math"
	"strings"
)

// Los conjuntos de calendarios y las plantillas de evento: listas con nombre que la persona
// guarda en este dispositivo, con el MISMO JSON que la web (lib/preferencias.ts).
const (
	ClaveConjuntos  = "sytue.calendar.conjuntos"
	ClavePlantillas = "sytue.calendar.plantillas"

	MaxConjuntos  = 20
	MaxPlantillas = 20
	// MaxNombre es lo que cabe en una fila de la barra lateral.
	MaxNombre = 60
)

// Conjunto es una selección de calendarios con nombre («Trabajo», «Familia») para encender
// esos y apagar el resto de una vez.
type Conjunto struct {
	Nombre      string   `json:"nombre"`
	Calendarios []string `json:"calendarios"`
}

// Plantilla es un evento que se repite sin fecha fija («Entrevista», «Clase»), para no
// teclearlo.
type Plantilla struct {
	Nombre string `json:"nombre"`
	Titulo string `json:"titulo"`
	// Duracion son minutos; en una de día completo, 1440 por día.
	Duracion    int      `json:"duracion"`
	TodoElDia   bool     `json:"todoElDia"` //nolint:tagliatelle // el JSON es el de la web
	Lugar       string   `json:"lugar"`
	Descripcion string   `json:"descripcion"`
	Invitados   []string `json:"invitados"`
	// Recordatorios son los minutos antes de cada uno.
	Recordatorios []int `json:"recordatorios"`
}

func (c Conjunto) nombre() string  { return c.Nombre }
func (p Plantilla) nombre() string { return p.Nombre }

// conNombre es la lista con `nuevo` puesto y si ha entrado. Con el mismo nombre (sin mirar
// mayúsculas) sustituye al que había, en su sitio: guardar dos veces «Trabajo» es
// corregirlo, no duplicarlo. Con la lista llena no entra, y quien llama lo dice.
func conNombre[X interface{ nombre() string }](lista []X, nuevo X, maximo int) ([]X, bool) {
	out := append([]X(nil), lista...)
	for i, x := range out {
		if strings.EqualFold(x.nombre(), nuevo.nombre()) {
			out[i] = nuevo
			return out, true
		}
	}
	if len(out) >= maximo {
		return out, false
	}
	return append(out, nuevo), true
}

// sinNombre es la lista sin el que se llama así.
func sinNombre[X interface{ nombre() string }](lista []X, nombre string) []X {
	var out []X
	for _, x := range lista {
		if x.nombre() != nombre {
			out = append(out, x)
		}
	}
	return out
}

// leerLista son los objetos de un JSON guardado; lo que no lo sea, fuera.
func leerLista(texto string) []map[string]any {
	var datos []any
	if json.Unmarshal([]byte(texto), &datos) != nil {
		return nil
	}
	var out []map[string]any
	for _, d := range datos {
		if m, ok := d.(map[string]any); ok {
			out = append(out, m)
		}
	}
	return out
}

func textoCorto(v any, maximo int) string {
	s, _ := v.(string)
	return recortar(s, maximo)
}

func textosCortos(v any, maximo int) []string {
	l, _ := v.([]any)
	out := []string{}
	for _, x := range l {
		if s, ok := x.(string); ok && len(out) < maximo {
			out = append(out, s)
		}
	}
	return out
}

// enteroEntre es `v` si es un entero de [desde, hasta].
func enteroEntre(v any, desde, hasta float64) (int, bool) {
	n, ok := v.(float64)
	return int(n), ok && n == math.Trunc(n) && n >= desde && n <= hasta
}

// LeerConjuntos son los guardados; el que no tenga nombre o calendarios se descarta.
func LeerConjuntos(texto string) []Conjunto {
	var out []Conjunto
	for _, d := range leerLista(texto) {
		c := Conjunto{Nombre: strings.TrimSpace(textoCorto(d["nombre"], MaxNombre)), Calendarios: textosCortos(d["calendarios"], maxOcultos)}
		if c.Nombre != "" && len(c.Calendarios) > 0 && len(out) < MaxConjuntos {
			out = append(out, c)
		}
	}
	return out
}

// LeerPlantillas son las guardadas; la que no tenga nombre se descarta.
func LeerPlantillas(texto string) []Plantilla {
	var out []Plantilla
	for _, d := range leerLista(texto) {
		p := Plantilla{
			Nombre: strings.TrimSpace(textoCorto(d["nombre"], MaxNombre)), Titulo: textoCorto(d["titulo"], 500),
			Duracion: AjustesPorDefecto().Duracion, TodoElDia: d["todoElDia"] == true,
			Lugar: textoCorto(d["lugar"], 1000), Descripcion: textoCorto(d["descripcion"], 10_000),
			Invitados: textosCortos(d["invitados"], 100), Recordatorios: []int{},
		}
		if n, ok := d["duracion"].(float64); ok && n >= 0 && n <= 43_200 {
			p.Duracion = int(math.Round(n))
		}
		l, _ := d["recordatorios"].([]any)
		for _, x := range l {
			if n, ok := enteroEntre(x, 0, 40_320); ok && len(p.Recordatorios) < 10 {
				p.Recordatorios = append(p.Recordatorios, n)
			}
		}
		if p.Nombre != "" && len(out) < MaxPlantillas {
			out = append(out, p)
		}
	}
	return out
}

// textoLista es lo que se guarda; vacía, "" (que borra la clave).
func textoLista[X any](lista []X) string {
	if len(lista) == 0 {
		return ""
	}
	datos, _ := json.Marshal(lista)
	return string(datos)
}
