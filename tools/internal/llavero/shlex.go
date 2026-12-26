// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package llavero

import "strings"

// partirShell es shlex.split de Python (modo POSIX, sin comentarios): lo que usa
// apple_llavero.py para leer las rutas entrecomilladas de `security
// list-keychains` y `default-keychain`. Una comilla sin cerrar o una barra al
// final son ValueError.
func partirShell(s string) []string { //nolint:gocyclo // la máquina de estados de shlex.
	var (
		tokens   []string
		actual   strings.Builder
		hay      bool
		comilla  rune
		escapado bool
	)
	for _, r := range s {
		switch {
		case escapado:
			// Dentro de comillas dobles solo se escapan la comilla y la barra.
			if comilla == '"' && r != '"' && r != '\\' {
				actual.WriteRune('\\')
			}
			actual.WriteRune(r)
			escapado = false
		case comilla == '\'':
			if r == '\'' {
				comilla = 0
			} else {
				actual.WriteRune(r)
			}
		case comilla == '"':
			switch r {
			case '"':
				comilla = 0
			case '\\':
				escapado = true
			default:
				actual.WriteRune(r)
			}
		case r == '\\':
			escapado, hay = true, true
		case r == '\'' || r == '"':
			comilla, hay = r, true
		case r == ' ' || r == '\t' || r == '\r' || r == '\n':
			if hay {
				tokens = append(tokens, actual.String())
				actual.Reset()
				hay = false
			}
		default:
			actual.WriteRune(r)
			hay = true
		}
	}
	if escapado || comilla != 0 {
		lanzar("ValueError")
	}
	if hay {
		tokens = append(tokens, actual.String())
	}
	return tokens
}
