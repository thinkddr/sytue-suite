// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package comopython

import (
	"strings"
)

// Recortar es `s.strip()` (Strip): quita los blancos de Python por los dos lados.
func Recortar(s string) string { return Strip(s) }

// Ruta es `str(pathlib.Path(s))`: sin barras repetidas, sin componentes «.» y sin la
// barra final; los «..» se quedan, "" es "." y dos barras iniciales (solo dos) se
// conservan, como en POSIX.
func Ruta(s string) string {
	var partes []string
	for p := range strings.SplitSeq(s, "/") {
		if p != "" && p != "." {
			partes = append(partes, p)
		}
	}
	cuerpo := strings.Join(partes, "/")
	switch {
	case strings.HasPrefix(s, "//") && !strings.HasPrefix(s, "///"):
		return "//" + cuerpo
	case strings.HasPrefix(s, "/"):
		return "/" + cuerpo
	case cuerpo == "":
		return "."
	}
	return cuerpo
}
