// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rooms

import (
	"strings"
	"unicode"
)

// Plegar un mensaje largo, gemelo de lib/plegar.ts con los mismos casos
// (testdata/compartido.json). Se recorta el TEXTO y no el alto de la caja: así la web y
// esto pliegan por el mismo sitio y nada queda medio cortado.
const (
	// Desde aquí se pliega.
	lineasLargo = 16
	letrasLargo = 1400
	// Y hasta aquí se enseña. La diferencia es para no plegar por esconder dos líneas.
	lineasVisibles = 10
	letrasVisibles = 900
)

// CuerpoPlegado es el principio del mensaje, o "" si se enseña entero.
func CuerpoPlegado(cuerpo string) string {
	lineas := strings.Split(cuerpo, "\n")
	if len(lineas) <= lineasLargo && len([]rune(cuerpo)) <= letrasLargo {
		return ""
	}
	corto := strings.Join(lineas[:min(len(lineas), lineasVisibles)], "\n")
	if r := []rune(corto); len(r) > letrasVisibles {
		corto = string(r[:letrasVisibles])
		if i := strings.LastIndexAny(corto, " \n"); i > 0 {
			corto = corto[:i]
		}
	}
	corto = strings.TrimRightFunc(corto, unicode.IsSpace)
	// Un bloque de código a medias se cierra: si no, sus marcas saldrían como texto.
	if strings.Count(corto, "```")%2 == 1 {
		return corto + "\n…\n```"
	}
	return corto + "…"
}
