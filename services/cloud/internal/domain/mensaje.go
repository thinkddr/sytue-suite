// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package domain

import (
	"strings"
	"unicode/utf8"
)

// MaxErrorMsg es lo que se guarda de un mensaje de error de una compilación, un
// despliegue o un servicio.
const MaxErrorMsg = 1000

// TrimMessage deja un mensaje de error en condiciones de guardarse: UTF-8 válido, sin
// ceros y con un máximo de `limit` bytes sin partir un carácter. PostgreSQL rechaza lo
// demás, y entonces no se guardaba ni el mensaje ni el ESTADO: una compilación cuyo error
// se cortaba en mitad de una «ó» se quedaba «en curso» para siempre.
func TrimMessage(s string, limit int) string {
	s = strings.ReplaceAll(strings.ToValidUTF8(s, "?"), "\x00", "")
	if len(s) <= limit {
		return s
	}
	for limit > 0 && !utf8.RuneStart(s[limit]) {
		limit--
	}
	return s[:limit]
}
