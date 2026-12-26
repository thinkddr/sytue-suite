// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build darwin && !ios

package voz

import (
	"strconv"
	"strings"
)

// leer es `say`: el texto por la entrada (una línea de órdenes tiene tope, un documento
// no) y la voz pedida, o la del idioma si la hay.
func leer(texto, idioma, nombre string, velocidad float64, alAcabar func()) (func(), error) {
	var args []string
	if nombre == "" {
		if lista, err := orden("say", "-v", "?").Output(); err == nil {
			nombre = vozDe(string(lista), idioma)
		}
	}
	if nombre != "" {
		args = append(args, "-v", nombre)
	}
	if velocidad != 1 {
		args = append(args, "-r", strconv.Itoa(palabrasPorMinuto(velocidad)))
	}
	o := orden("say", append(args, "-f", "-")...)
	o.Stdin = strings.NewReader(texto)
	return leerCon(o, alAcabar, nil)
}

func listar(idioma string) []string {
	lista, _ := orden("say", "-v", "?").Output()
	return vocesDe(string(lista), idioma)
}
