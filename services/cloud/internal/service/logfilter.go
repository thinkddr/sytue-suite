// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package service

import (
	"io"
	"slices"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/buscar"
	"git.sytue.eu/sytue/one/services/cloud/internal/loglines"
)

// maxBuildLogLines acota las líneas devueltas del log de build: las ÚLTIMAS N, o las
// últimas N que casan con el filtro. El error está al final: con las primeras, una
// compilación larga que fallaba enseñaba la descarga de dependencias y nada más. Es la
// cota de memoria de la respuesta; la de lo que se lee es maxBuildLogBytes.
const maxBuildLogLines = 5000

// filterLogLines lee r línea a línea y devuelve las que casan el filtro (streaming:
// solo acumula las líneas devueltas). q casa por subcadena case-insensitive; level
// (ya sea INFO/WARN/ERROR… de Kaniko/logrus) casa como token de la línea. q y level
// combinan en AND. maxLines <= 0 o por encima del tope => maxBuildLogLines.
func filterLogLines(r io.Reader, q, level string, maxLines int) string {
	if maxLines <= 0 || maxLines > maxBuildLogLines {
		maxLines = maxBuildLogLines
	}
	q = buscar.Plegar(q)
	level = strings.ToUpper(strings.TrimSpace(level))

	kept := make([]string, 0, 256)
	first := 0 // kept es circular una vez lleno: la más antigua está aquí
	// Un fallo a mitad de la lectura no tira lo leído: medio registro vale más que ninguno.
	_ = loglines.Each(r, func(line string) bool {
		if (q != "" && !strings.Contains(buscar.Plegar(line), q)) || (level != "" && !lineHasLevel(line, level)) {
			return true
		}
		if len(kept) < maxLines {
			kept = append(kept, line)
		} else {
			kept[first] = line
			first = (first + 1) % maxLines
		}
		return true
	})
	if len(kept) == 0 {
		return ""
	}
	return strings.Join(slices.Concat(kept[first:], kept[:first]), "\n") + "\n"
}

// lineHasLevel indica si line contiene level (ya en mayúsculas) como TOKEN,
// delimitado por caracteres no alfabéticos: así "INFO" casa "INFO[0007] paso" pero
// no "INFORMATION". Best-effort: los logs de build no tienen un esquema fijo.
func lineHasLevel(line, level string) bool {
	up := strings.ToUpper(line)
	from := 0
	for {
		i := strings.Index(up[from:], level)
		if i < 0 {
			return false
		}
		i += from
		before := i == 0 || !isASCIILetter(up[i-1])
		after := i+len(level) == len(up) || !isASCIILetter(up[i+len(level)])
		if before && after {
			return true
		}
		from = i + 1
	}
}

func isASCIILetter(b byte) bool {
	return (b >= 'A' && b <= 'Z') || (b >= 'a' && b <= 'z')
}
