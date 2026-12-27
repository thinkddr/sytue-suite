// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package formula

import (
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
)

// PartesCelda es `CellParts` de `sheets/format.ts`: lo que envuelve el HTML de una celda
// —alineación, negrita y cursiva, en ese orden— y lo de dentro, que es HTML escapado.
// La comparten el lienzo de Calcus y las descargas del servicio de Docs.
type PartesCelda struct {
	Alinear          string // "", "center" o "right"
	Negrita, Cursiva bool
	Dentro           string
}

var (
	reAlinear = expresion.Perezosa(`(?is)^<div style="text-align:\s*(center|right);?">(.*)</div>$`)
	reNegrita = expresion.Perezosa(`(?is)^<b>(.*)</b>$`)
	reCursiva = expresion.Perezosa(`(?is)^<i>(.*)</i>$`)

	reEtiqueta = expresion.Perezosa(`<[^>]*>`)
	reSalto    = expresion.Perezosa(`(?i)<br\s*/?>`)

	escapador = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;")
	// El orden es el de `stripHtml` y da igual que sea de una pasada: `&amp;` va el
	// último allí, así que lo que decodifica nunca se vuelve a mirar.
	desescapador = strings.NewReplacer("&nbsp;", " ", "&lt;", "<", "&gt;", ">", "&quot;", `"`, "&amp;", "&")
)

// EscaparHTML es `escapeHtml` de `sheets/format.ts`.
func EscaparHTML(s string) string { return escapador.Replace(s) }

// TextoCelda es `stripHtml` (y `rawText`): quita las etiquetas —un `<br>` es un salto de
// línea— y decodifica las cinco entidades que escribe un `contenteditable`. Es el texto crudo
// de la celda: el literal o la fórmula.
func TextoCelda(html string) string {
	if strings.Contains(html, "<") {
		html = reSalto.ReplaceAllString(html, "\n")
	}
	return desescapador.Replace(reEtiqueta.ReplaceAllString(html, ""))
}

// HTML es `renderCellHtml`: lo inverso de LeerCelda. Una celda sin texto es "", con
// formato o sin él, que es como la web decide que una celda está vacía.
func (p PartesCelda) HTML() string {
	out := strings.TrimSpace(p.Dentro)
	if out == "" || out == "<br>" {
		return ""
	}
	if p.Cursiva {
		out = "<i>" + out + "</i>"
	}
	if p.Negrita {
		out = "<b>" + out + "</b>"
	}
	if p.Alinear != "" {
		out = `<div style="text-align: ` + p.Alinear + `;">` + out + "</div>"
	}
	return out
}

// ReescribirCeldaEn es `reescribirCelda` de `sheets/refshift.ts` para una celda que vive
// en la hoja `base`: su fórmula con las referencias movidas, conservando el envoltorio.
// Un literal, o una fórmula que no cambia, sale tal cual. La comparten el lienzo de
// Calcus y la protección del servidor, que comprueba que una celda bloqueada reescrita
// es exactamente esto (office/model/proteccion_ajenas.go).
func (d Desplazamiento) ReescribirCeldaEn(html, base string) string {
	return ReescribirCelda(html, func(f string) string { return d.ReescribirFormulaEn(f, base) })
}

// RenombrarHojaEnCelda es RenombrarHoja en el HTML de una celda.
func RenombrarHojaEnCelda(html, viejo, nuevo string) string {
	return ReescribirCelda(html, func(f string) string { return RenombrarHoja(f, viejo, nuevo) })
}

// ReescribirCelda cambia la fórmula de una celda con `f`, conservando el envoltorio.
func ReescribirCelda(html string, f func(formula string) string) string {
	if html == "" {
		return html
	}
	raw := TextoCelda(html)
	if !strings.HasPrefix(raw, "=") {
		return html
	}
	nuevo := f(raw)
	if nuevo == raw {
		return html
	}
	p := LeerCelda(html)
	p.Dentro = EscaparHTML(nuevo)
	return p.HTML()
}

// MoverConSuFila es `shiftCellHtml` con su `hoja`: la celda de una fila de `hoja` que pasa a
// estar `dr` filas más abajo (ordenar, quitar duplicados). Su fórmula se ajusta como si se
// copiara allí, salvo lo de OTRA hoja, que se queda quieto: allí no se ha movido nada, y
// moverlo le daría a la fila el dato de otra. La comparten el lienzo de Calcus y la
// protección del servidor, que comprueba que lo bloqueado que cambia de sitio es esto.
func MoverConSuFila(html string, dr int, hoja string) string {
	raw := TextoCelda(html)
	if dr == 0 || !strings.HasPrefix(raw, "=") {
		return html
	}
	p := LeerCelda(html)
	p.Dentro = EscaparHTML(desplazarRefs(raw, 0, dr, func(r CellRef) bool {
		return r.Sheet != "" && !strings.EqualFold(r.Sheet, hoja)
	}))
	return p.HTML()
}

// LeerCelda es `parseCell`.
func LeerCelda(html string) PartesCelda {
	p := PartesCelda{Dentro: strings.TrimSpace(html)}
	if m := reAlinear.FindStringSubmatch(p.Dentro); m != nil {
		p.Alinear = "center"
		if strings.EqualFold(m[1], "right") {
			p.Alinear = "right"
		}
		p.Dentro = strings.TrimSpace(m[2])
	}
	if m := reNegrita.FindStringSubmatch(p.Dentro); m != nil {
		p.Negrita, p.Dentro = true, strings.TrimSpace(m[1])
	}
	if m := reCursiva.FindStringSubmatch(p.Dentro); m != nil {
		p.Cursiva, p.Dentro = true, strings.TrimSpace(m[1])
	}
	return p
}
