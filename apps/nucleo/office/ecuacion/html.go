// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ecuacion

import "strings"

// Cómo va una ecuación en el HTML de un documento: un `<span>` de una pieza con su LaTeX en Atributo y,
// dentro, cómo se lee en una línea. Eso es lo que ve quien no la pinta: una búsqueda, un lector de
// pantalla, una app que aún no sepa de ecuaciones.
const (
	Atributo = "data-sytue-eq"
	// AtributoAparte vale AparteSi en la que va en su propio renglón.
	AtributoAparte = "data-display"
	AparteSi       = "block"
)

// HTML es la ecuación como la guarda el documento, con su `style` si lleva color o cuerpo propios.
func HTML(latex string, aparte bool, css string) string {
	n, _ := Leer(latex)
	var b strings.Builder
	b.WriteString("<span " + Atributo + `="` + escaparXML(latex) + `"`)
	if aparte {
		b.WriteString(" " + AtributoAparte + `="` + AparteSi + `"`)
	}
	if css != "" {
		b.WriteString(` style="` + escaparXML(css) + `"`)
	}
	b.WriteString(` contenteditable="false">` + escaparXML(n.Lineal()) + "</span>")
	return b.String()
}

// Limpiar deja un LaTeX en condiciones de guardarse: en una línea, sin blancos por fuera y dentro del tope.
func Limpiar(latex string) string {
	latex = strings.Join(strings.Fields(strings.ToValidUTF8(latex, "")), " ")
	if r := []rune(latex); len(r) > MaxLatex {
		latex = string(r[:MaxLatex])
	}
	return latex
}
