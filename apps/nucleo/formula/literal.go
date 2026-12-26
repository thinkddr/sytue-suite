// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package formula

import "strings"

// Lo que dice el texto de una celda sin fórmula. Gemelo de packages/formula/src/values.ts.

// ValorLiteral es lo que vale una celda sin fórmula por el texto que guarda: un número si
// parsea limpio (admite «%» final), TRUE/FALSE, o el texto tal cual. El apóstrofo que fuerza
// a leerla como texto no es parte de él (ver TextoForzado).
func ValorLiteral(raw string) Value {
	v := literalSinForzar(raw)
	if s, ok := v.(string); ok {
		return TextoDeLiteral(s)
	}
	return v
}

func literalSinForzar(raw string) Value {
	t := jsTrim(raw)
	if t == "" {
		return ""
	}
	switch jsUpper(t) {
	case "TRUE":
		return true
	case "FALSE":
		return false
	}
	if n, ok := numeroLimpio(t); ok {
		return n
	}
	return raw
}

// seLeeDeOtroModo dice si, guardado sin más, un texto se leería como una fórmula, un número o
// un booleano.
func seLeeDeOtroModo(texto string) bool {
	t := strings.TrimPrefix(strings.TrimLeftFunc(texto, jsEspacio), "{")
	if strings.HasPrefix(t, "=") {
		return true
	}
	if resto, ok := strings.CutPrefix(texto, "'"); ok {
		return seLeeDeOtroModo(resto)
	}
	_, esTexto := literalSinForzar(texto).(string)
	return !esTexto
}

// TextoForzado es el texto como se guarda en una celda para que siga siendo texto: «007»,
// «1.5» o «=nota» con un apóstrofo delante, como en cualquier hoja de cálculo, y los demás tal
// cual.
func TextoForzado(texto string) string {
	if seLeeDeOtroModo(texto) {
		return "'" + texto
	}
	return texto
}

// TextoDeLiteral es el texto de una celda sin el apóstrofo que lo fuerza. Un «'90s» de verdad
// no lo lleva.
func TextoDeLiteral(raw string) string {
	if resto, ok := strings.CutPrefix(raw, "'"); ok && seLeeDeOtroModo(resto) {
		return resto
	}
	return raw
}

// EsErrorLiteral dice si un texto es el nombre de un error de hoja de cálculo («#N/A»), que
// en una fórmula se puede escribir tal cual.
func EsErrorLiteral(s string) bool {
	_, ok := erroresLiterales[strings.ToUpper(strings.TrimSpace(s))]
	return ok
}
