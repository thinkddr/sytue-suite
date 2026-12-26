// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"strings"
	"unicode/utf8"

	"git.sytue.eu/sytue/one/apps/nucleo/buscar"
)

const (
	// letrasParaBuscar es desde cuántas se busca: con una sola coincide todo.
	letrasParaBuscar = 2
	// ladoFragmento es cuánto texto se enseña a cada lado de lo encontrado.
	ladoFragmento  = 40
	topeFragmentos = 20
)

// Fragmento es un trozo del mensaje con lo que se buscaba en medio.
type Fragmento struct {
	Antes    string `json:"antes"`
	Coincide string `json:"coincide"`
	Despues  string `json:"despues"`
}

// BuscarEnTexto dice cuántas veces sale la consulta en el texto y los primeros trozos donde
// sale. Los espacios seguidos cuentan como uno: un correo parte la línea donde le cabe, y
// «informe anual» no puede dejar de salir porque caiga en el salto.
//
// Casos con la web en testdata/buscar-en-conversacion.json.
func BuscarEnTexto(texto, consulta string) (total int, fragmentos []Fragmento) {
	q := unEspacio(consulta)
	if utf8.RuneCountInString(q) < letrasParaBuscar {
		return 0, nil
	}
	r := []rune(unEspacio(texto))
	rangos := buscar.Rangos(r, q)
	for _, x := range rangos[:min(len(rangos), topeFragmentos)] {
		fragmentos = append(fragmentos, Fragmento{
			Antes:    string(r[max(x[0]-ladoFragmento, 0):x[0]]),
			Coincide: string(r[x[0]:x[1]]),
			Despues:  string(r[x[1]:min(x[1]+ladoFragmento, len(r))]),
		})
	}
	return len(rangos), fragmentos
}

func unEspacio(s string) string { return strings.Join(strings.Fields(s), " ") }
