// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package nombres limpia el nombre de un fichero que viene de fuera (el adjunto de
// un correo, el de un canal de Rooms) antes de enseñarlo o de guardarlo en disco.
package nombres

import (
	"strings"
	"unicode"
)

// Limpio quita los caracteres de control y los de dirección del texto (U+202E y los
// demás de Bidi_Control). Con ellos, «factura<U+202E>fdp.exe» se veía como «factura-exe.pdf»
// y se guardaba así en Descargas (FYC-04).
func Limpio(nombre string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.Is(unicode.Bidi_Control, r) {
			return -1
		}
		return r
	}, nombre)
}

// EnWindows cambia por «_» lo que Windows no admite en un nombre: `\ / : * ? " < > |`, los
// de control y el punto o el espacio del final. Sin ello, «Acta 10:30.txt» no se puede
// guardar allí.
func EnWindows(nombre string) string {
	nombre = strings.Map(func(r rune) rune {
		if r < 32 || strings.ContainsRune(`\/:*?"<>|`, r) {
			return '_'
		}
		return r
	}, nombre)
	if t := strings.TrimRight(nombre, ". "); t != "" && t != nombre {
		return t + strings.Repeat("_", len(nombre)-len(t))
	}
	return nombre
}

// ReservadoEnWindows dice si el nombre es un dispositivo de Windows (`CON`, `NUL`,
// `COM1.pdf`…): con extensión o sin ella, y sin distinguir mayúsculas, Windows no lo trata
// como un fichero.
func ReservadoEnWindows(nombre string) bool {
	base, _, _ := strings.Cut(strings.ToUpper(strings.TrimRight(nombre, ". ")), ".")
	switch base {
	case "CON", "PRN", "AUX", "NUL", "CONIN$", "CONOUT$":
		return true
	}
	if len(base) == 4 && (strings.HasPrefix(base, "COM") || strings.HasPrefix(base, "LPT")) {
		return base[3] >= '0' && base[3] <= '9'
	}
	return false
}
