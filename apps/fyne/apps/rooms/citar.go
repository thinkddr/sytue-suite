// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rooms

import (
	"strings"
	"unicode"

	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
)

// «Responder citando», gemelo de lib/citar.ts con los mismos casos
// (testdata/compartido.json). Lo que se escribe es Markdown del que ya entiende cualquier
// versión de la app: no es un formato nuevo ni una referencia al original.

const (
	lineasCita = 5
	letrasCita = 400
)

var (
	// La cita de una cita no aporta, y una valla de código dentro de una cita rompe el resto.
	fueraDeLaCita = expresion.Perezosa("^\\s*(>|```)")
	marcasDeAutor = expresion.Perezosa(`[*\r\n]+`)
	comandoEmote  = expresion.Perezosa(`^/me\s+`)
)

// CuerpoCitado es `> **Autor:** …` y una línea en blanco, lista para escribir debajo.
func CuerpoCitado(cuerpo, autor string) string {
	var lineas []string
	for l := range strings.SplitSeq(strings.ReplaceAll(comandoEmote.ReplaceAllString(cuerpo, ""), "\r\n", "\n"), "\n") {
		if !fueraDeLaCita.MatchString(l) {
			lineas = append(lineas, l)
		}
	}
	texto := strings.TrimSpace(strings.Join(lineas, "\n"))
	recorte := false
	if cortado := strings.Split(texto, "\n"); len(cortado) > lineasCita {
		texto, recorte = strings.TrimRightFunc(strings.Join(cortado[:lineasCita], "\n"), unicode.IsSpace), true
	}
	if r := []rune(texto); len(r) > letrasCita {
		texto, recorte = strings.TrimRightFunc(string(r[:letrasCita]), unicode.IsSpace), true
	}
	texto = sinArrobas(texto)
	if recorte {
		texto += "…"
	}
	quien := strings.TrimSpace(marcasDeAutor.ReplaceAllString(autor, " "))
	cita := strings.TrimRightFunc("> **"+quien+":** "+texto, unicode.IsSpace)
	return strings.ReplaceAll(cita, "\n", "\n> ") + "\n\n"
}

// sinArrobas quita la arroba de las menciones: citar a quien menciona a otra persona —o a
// @channel— no vuelve a avisar. La de un correo se queda.
func sinArrobas(s string) string {
	r := []rune(s)
	var b strings.Builder
	for i, c := range r {
		if c == '@' && i+1 < len(r) && unicode.IsLetter(r[i+1]) &&
			(i == 0 || (!deNombre(r[i-1]) && r[i-1] != '@')) {
			continue
		}
		b.WriteRune(c)
	}
	return b.String()
}

// deNombre dice si una letra puede ir dentro de un nombre: `[\p{L}\p{N}_]`.
func deNombre(r rune) bool { return unicode.IsLetter(r) || unicode.IsNumber(r) || r == '_' }
