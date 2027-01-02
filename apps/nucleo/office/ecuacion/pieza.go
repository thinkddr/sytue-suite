// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ecuacion

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// Pieza es lo que se escribe al pulsar una plantilla o un símbolo, y en qué runa le queda el siguiente
// hueco (-1, ninguno). Lo elegido pasa a su primer hueco, y una plantilla que empieza por uno
// («□^{□}») se apoya en lo que haya delante. Es `insertarPieza` de ecuaciones.ts, sin el campo.
func Pieza(antes, elegido, pieza string) (texto string, hueco int) {
	desde := 0
	switch i := strings.Index(pieza, Hueco); {
	case i >= 0 && elegido != "" && elegido != Hueco:
		pieza = pieza[:i] + elegido + pieza[i+len(Hueco):]
		desde = i + len(elegido)
	case i == 0 && elegido == "" && seApoya(antes):
		pieza = pieza[len(Hueco):]
	}
	if hueco = strings.Index(pieza[desde:], Hueco); hueco >= 0 {
		hueco = utf8.RuneCountInString(pieza[:desde+hueco])
	}
	return pieza, hueco
}

// seApoya dice si lo escrito acaba en algo que puede llevar un índice.
func seApoya(antes string) bool {
	r, n := utf8.DecodeLastRuneInString(antes)
	return n > 0 && !unicode.IsSpace(r) && !strings.ContainsRune("{}&([=+-<>,", r)
}
