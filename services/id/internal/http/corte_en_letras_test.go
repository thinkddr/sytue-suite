// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package http

import (
	"strings"
	"testing"
	"unicode/utf8"
)

// La búsqueda de la consola y de la agenda, y el nombre del dispositivo de una
// sesión, se acotaban en BYTES: con una letra de dos bytes en el corte quedaba
// media letra. La búsqueda va a Postgres, que no acepta texto que no es UTF-8
// válido, y una búsqueda larga con una tilde justo en el corte acababa en un 500.
//
// VISTO EN ROJO (2026-12-14): con el corte en bytes de antes (q[:128] y ua[:48]),
// «la búsqueda acotada no es UTF-8 válido: "aaa[…127 «a»]\xc3"» y «el dispositivo
// acotado no es UTF-8 válido: "Agente/1.0 (compatible; xxx[…]\xc3…"».
func TestLosCortesNoPartenUnaLetra(t *testing.T) {
	// 127 bytes de «a» y una «á» (2 bytes): el byte 128 es la mitad de la «á».
	q := strings.Repeat("a", 127) + "á" + "bcd"
	got := acotarBusqueda("  " + q + "  ")
	if !utf8.ValidString(got) {
		t.Errorf("la búsqueda acotada no es UTF-8 válido: %q", got)
	}
	if want := strings.Repeat("a", 127) + "á"; got != want {
		t.Errorf("búsqueda acotada %q; quiero las 128 primeras letras %q", got, want)
	}
	if got := acotarBusqueda("  ana  "); got != "ana" {
		t.Errorf("una búsqueda corta cambió: %q", got)
	}

	// Un agente que no reconoce: se enseña tal cual, acotado a 48 letras.
	ua := "Agente/1.0 (compatible; " + strings.Repeat("x", 23) + "ñandú raro)"
	got = deviceES("es", ua)
	if !utf8.ValidString(got) {
		t.Errorf("el dispositivo acotado no es UTF-8 válido: %q", got)
	}
	if !strings.HasSuffix(got, "…") || utf8.RuneCountInString(got) != 49 {
		t.Errorf("dispositivo acotado %q; quiero 48 letras y «…»", got)
	}
	if got := deviceES("es", "Agente/1.0"); got != "Agente/1.0" {
		t.Errorf("un agente corto cambió: %q", got)
	}
}
