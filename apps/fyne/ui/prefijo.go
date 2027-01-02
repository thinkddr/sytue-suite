// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2027 Daniel Delgado Ramos

package ui

import (
	"strings"
	"time"
	"unicode"

	"git.sytue.eu/sytue/one/apps/nucleo/buscar"
)

// prefijoLista acumula teclas de una misma ráfaga sin mantener un temporizador.
type prefijoLista struct {
	texto  string
	ultima time.Time
}

// buscarDesde conserva la opción si aún coincide al afinar. Repetir la
// inicial recorre los homónimos, incluso al pasar por el final de la lista.
func (p *prefijoLista) buscarDesde(r rune, actual, n int, nombre func(int) string) int {
	if n == 0 || !unicode.IsPrint(r) || unicode.IsSpace(r) {
		return -1
	}
	letra := buscar.Plegar(string(r))
	if letra == "" {
		return -1
	}
	ahora := time.Now()
	if ahora.Sub(p.ultima) > time.Second || p.texto == letra {
		p.texto = ""
	}
	p.ultima = ahora
	inicio := actual + 1
	if p.texto != "" && actual >= 0 {
		inicio = actual
	}
	p.texto += letra
	for j := range n {
		i := (inicio + j) % n
		if strings.HasPrefix(buscar.Plegar(nombre(i)), p.texto) {
			return i
		}
	}
	p.texto = ""
	return -1
}
