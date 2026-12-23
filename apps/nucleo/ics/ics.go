// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package ics son las dos reglas que hacen falta para ESCRIBIR iCalendar bien (RFC 5545):
// el escape de un valor TEXT y el plegado a 75 octetos. Sin la primera, una nota con una
// coma parte el evento en dos campos; sin la segunda, Apple Calendar rechaza el fichero.
//
// Las usan las obligaciones fiscales de ERP, la exportación de Calendar y los cumpleaños
// de Contacts. Para LEER iCalendar está `calendar/event`, con go-ical.
package ics

import "strings"

var escapes = strings.NewReplacer(`\`, `\\`, ";", `\;`, ",", `\,`, "\r\n", `\n`, "\n", `\n`)

// Escapar escapa un valor TEXT (§3.3.11).
func Escapar(s string) string { return escapes.Replace(s) }

// Plegar corta la línea en trozos de como mucho 75 octetos sin partir ninguna secuencia
// UTF-8; cada continuación empieza por un espacio (§3.1). No pone el CRLF del final.
func Plegar(s string) string {
	const tope = 75
	if len(s) <= tope {
		return s
	}
	var b strings.Builder
	largo := 0
	for _, r := range s {
		n := len(string(r))
		if largo+n > tope {
			b.WriteString("\r\n ")
			largo = 1
		}
		b.WriteRune(r)
		largo += n
	}
	return b.String()
}
