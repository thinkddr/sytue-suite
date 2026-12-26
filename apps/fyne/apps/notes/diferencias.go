// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import "slices"

// QUÉ HA CAMBIADO entre dos textos, línea a línea: `diferencias` y `plegarIguales` de la web,
// con los mismos casos (`testdata/diferencias.json`).

// lineaDif es una línea de la comparación: «=» igual, «-» quitada, «+» añadida o «…», un pliegue
// de N líneas iguales.
type lineaDif struct {
	T string `json:"t"`
	S string `json:"s"`
	N int    `json:"n"`
}

// maxLineasDif es lo que se compara al detalle: la tabla crece con el producto de los dos lados.
const maxLineasDif = 2000

// diferencias son las líneas de los dos textos en orden de lectura; en un empate, primero lo
// quitado.
func diferencias(antes, ahora []string) []lineaDif {
	var out []lineaDif
	poner := func(t string, lineas ...string) {
		for _, s := range lineas {
			out = append(out, lineaDif{T: t, S: s})
		}
	}
	if len(antes) > maxLineasDif || len(ahora) > maxLineasDif {
		pre := 0
		for pre < min(len(antes), len(ahora)) && antes[pre] == ahora[pre] {
			pre++
		}
		suf := 0
		for suf < min(len(antes), len(ahora))-pre && antes[len(antes)-1-suf] == ahora[len(ahora)-1-suf] {
			suf++
		}
		poner("=", antes[:pre]...)
		poner("-", antes[pre:len(antes)-suf]...)
		poner("+", ahora[pre:len(ahora)-suf]...)
		poner("=", antes[len(antes)-suf:]...)
		return out
	}
	// largo[i][j] es la subsecuencia común más larga de lo que queda desde i y desde j.
	largo := make([][]int32, len(antes)+1)
	for i := range largo {
		largo[i] = make([]int32, len(ahora)+1)
	}
	for i, a := range slices.Backward(antes) {
		for j, b := range slices.Backward(ahora) {
			if a == b {
				largo[i][j] = largo[i+1][j+1] + 1
			} else {
				largo[i][j] = max(largo[i+1][j], largo[i][j+1])
			}
		}
	}
	i, j := 0, 0
	for i < len(antes) && j < len(ahora) {
		switch {
		case antes[i] == ahora[j]:
			poner("=", antes[i])
			i, j = i+1, j+1
		case largo[i+1][j] >= largo[i][j+1]:
			poner("-", antes[i])
			i++
		default:
			poner("+", ahora[j])
			j++
		}
	}
	poner("-", antes[i:]...)
	poner("+", ahora[j:]...)
	return out
}

// plegarIguales deja más de tres iguales seguidas en la primera, un pliegue y la última.
func plegarIguales(d []lineaDif) []lineaDif {
	var out []lineaDif
	for i := 0; i < len(d); {
		j := i
		for j < len(d) && d[j].T == "=" {
			j++
		}
		switch {
		case j == i:
			out = append(out, d[i])
			j++
		case j-i > 3:
			out = append(out, d[i], lineaDif{T: "…", N: j - i - 2}, d[j-1])
		default:
			out = append(out, d[i:j]...)
		}
		i = j
	}
	return out
}
