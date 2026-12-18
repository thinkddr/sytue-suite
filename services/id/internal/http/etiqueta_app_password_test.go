// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package http

import (
	"strings"
	"testing"
	"unicode/utf8"
)

// La etiqueta de una contraseña de aplicación se acortaba a 60 BYTES. Con una letra
// de dos bytes justo en el corte («…ñ») quedaba media letra, y Postgres no guarda
// texto que no es UTF-8 válido: crear la contraseña, o canjear el enlace del perfil
// de Apple con esa etiqueta, acababa en un 500.
//
// VISTO EN ROJO (2026-12-14): con el corte en bytes, «etiqueta
// "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa\xc3": no es UTF-8
// válido», en las dos.
func TestLaEtiquetaNoPartesUnaLetra(t *testing.T) {
	larga := strings.Repeat("a", 59) + "ñandú"
	for _, got := range []string{acotarEtiqueta(larga), etiquetaPerfil("es", larga)} {
		if !utf8.ValidString(got) {
			t.Errorf("etiqueta %q: no es UTF-8 válido", got)
		}
		if n := utf8.RuneCountInString(got); n != 60 {
			t.Errorf("etiqueta de %d letras, quiero 60", n)
		}
	}
	if got := acotarEtiqueta("  iPhone de Ada  "); got != "iPhone de Ada" {
		t.Errorf("etiqueta corta cambiada: %q", got)
	}
}
