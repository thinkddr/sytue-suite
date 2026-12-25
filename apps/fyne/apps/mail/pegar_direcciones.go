// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"slices"
	"strings"
)

// PartirPegado son las direcciones de un texto PEGADO: además de la coma y el punto y coma
// separan el salto de línea y el tabulador —una columna de una hoja de cálculo—, y el espacio
// si todo lo que separa son direcciones. Lo que va entre comillas no se parte: «"Pérez, Ana"
// <ana@acme.eu>» es una.
//
// Casos con la web en testdata/pegar-direcciones.json.
func PartirPegado(texto string) []string {
	out := []string{}
	for _, trozo := range partirFuera(texto, ",;\n\r\t") {
		sueltas := strings.Fields(trozo)
		switch {
		case len(sueltas) == 0:
		case !slices.ContainsFunc(sueltas, func(s string) bool { return !formaDeCorreo.MatchString(s) }):
			out = append(out, sueltas...)
		default:
			out = append(out, strings.TrimSpace(trozo))
		}
	}
	return out
}

// Repetidas son los índices de las fichas que repiten la dirección de otra anterior. El
// nombre no cuenta: es la dirección la que recibe el correo dos veces.
func Repetidas(fichas []string) []int {
	vistas, out := map[string]bool{}, []int{}
	for i, f := range fichas {
		c := correoDe(f)
		if c != "" && vistas[c] {
			out = append(out, i)
		}
		vistas[c] = true
	}
	return out
}
