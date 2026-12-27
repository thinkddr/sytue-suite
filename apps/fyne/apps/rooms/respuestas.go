// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rooms

import (
	"cmp"
	"slices"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/buscar"
	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
)

// Respuestas guardadas: textos que se escriben a menudo, con un nombre corto. Se meten en
// la caja con «/nombre» o desde el menú «+», y ahí se pueden retocar antes de enviar. Son
// de este dispositivo: el servicio no las ve. Gemelo de lib/respuestas.ts con los mismos
// casos (testdata/compartido.json).

// ClaveRespuestas es donde se guardan en el almacén por persona.
const ClaveRespuestas = "sytue-rooms-respuestas"

const (
	// TopeRespuestas son las que caben.
	TopeRespuestas       = 50
	letrasNombreResp     = 30
	letrasTextoRespuesta = 4000
)

// Respuesta es un texto guardado y su nombre.
type Respuesta struct {
	Nombre string `json:"nombre"`
	Texto  string `json:"texto"`
}

var (
	noEsDeNombre  = expresion.Perezosa(`[^a-z0-9]+`)
	principioRaro = expresion.Perezosa(`^[^a-z]+`)
	finDeGuiones  = expresion.Perezosa(`-+$`)
)

// NombreDeRespuesta es «Buenos días» → «buenos-dias»: lo que se teclea tras la barra.
func NombreDeRespuesta(s string) string {
	n := principioRaro.ReplaceAllString(noEsDeNombre.ReplaceAllString(buscar.Plegar(s), "-"), "")
	return finDeGuiones.ReplaceAllString(n[:min(len(n), letrasNombreResp)], "")
}

// NombreOcupado dice si ya es un comando —suyo, un alias o uno de la organización—: con ese
// nombre, la respuesta no se podría pedir con la barra.
func NombreOcupado(nombre string, remotos []api.RoomsCommand) bool {
	return slices.ContainsFunc(Comandos, func(c Comando) bool { return c.Nombre == nombre || slices.Contains(c.Alias, nombre) }) ||
		slices.ContainsFunc(remotos, func(c api.RoomsCommand) bool { return c.Name == nombre })
}

// SinRespuesta es la lista sin la de ese nombre.
func SinRespuesta(lista []Respuesta, nombre string) []Respuesta {
	return slices.DeleteFunc(slices.Clone(lista), func(r Respuesta) bool { return r.Nombre == nombre })
}

// ConRespuesta es la lista con esa, por nombre. Con el mismo nombre, se cambia el texto.
func ConRespuesta(lista []Respuesta, r Respuesta) []Respuesta {
	out := append(SinRespuesta(lista, r.Nombre), r)
	slices.SortFunc(out, func(a, b Respuesta) int { return cmp.Compare(a.Nombre, b.Nombre) })
	return out[:min(len(out), TopeRespuestas)]
}

// TextoConRespuesta es la caja con esa respuesta: detrás de lo escrito, o en su sitio si lo
// escrito es la propia «/orden». Una respuesta no se lleva por delante un borrador.
func TextoConRespuesta(antes, texto string) string {
	antes = strings.TrimRight(antes, " \t\r\n")
	if antes == "" || strings.HasPrefix(antes, "/") {
		return texto
	}
	return antes + "\n" + texto
}

// RespuestasPara son las que empiezan por lo tecleado tras la barra.
func RespuestasPara(lista []Respuesta, q string) []Respuesta {
	q = strings.ToLower(q)
	return slices.DeleteFunc(slices.Clone(lista), func(r Respuesta) bool { return !strings.HasPrefix(r.Nombre, q) })
}
