// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"encoding/xml"
	"strconv"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/office/numeracion"
)

// Cómo se reparte un párrafo entre dos páginas: lo que Word llama «Líneas y saltos de página» (§17.3.1.14,
// .15, .23 y .44) y ODF, fo:keep-with-next, fo:keep-together, fo:break-before, fo:orphans y fo:widows. En el
// editor son las propiedades de CSS que ya lo dicen:
//
//	break-after: avoid     no se separa del siguiente
//	break-inside: avoid    no se parte
//	break-before: page     empieza página
//	orphans, widows: 1     puede dejar un renglón suelto
//
// Un título ya va con lo que le sigue y no se parte: `auto` es que ese no.

// repartoCSS son esas propiedades en un `style`; "" es que no lo dice.
type repartoCSS struct{ siguiente, juntas, antes, sueltas string }

func leerReparto(css map[string]string) repartoCSS {
	r := repartoCSS{siguiente: css["break-after"], juntas: css["break-inside"], antes: css["break-before"]}
	if r.antes == "" && css["page-break-before"] == "always" {
		r.antes = "page"
	}
	if r.siguiente == "" {
		r.siguiente = css["page-break-after"]
	}
	if r.juntas == "" {
		r.juntas = css["page-break-inside"]
	}
	if css["orphans"] == css["widows"] {
		r.sueltas = css["orphans"]
	}
	return r
}

// docx son sus propiedades en Word: las que van delante del marco y la de detrás (CT_PPrBase es una
// secuencia). En un título, `titulo`, las dos primeras se dan por dichas.
func (r repartoCSS) docx() (delante, detras string) {
	si := func(nombre, v, encendido, apagado string) string {
		switch v {
		case encendido:
			return `<w:` + nombre + `/>`
		case apagado:
			return `<w:` + nombre + ` w:val="0"/>`
		}
		return ""
	}
	return si("keepNext", r.siguiente, "avoid", "auto") + si("keepLines", r.juntas, "avoid", "auto") +
		si("pageBreakBefore", r.antes, "page", "auto"), si("widowControl", r.sueltas, "2", "1")
}

// leerRepartoDocx lee una de esas propiedades de un pPr.
func (p *docxPPr) leerRepartoDocx(t xml.StartElement) {
	v := boolAttr(t)
	switch t.Name.Local {
	case "keepNext":
		p.siguiente = &v
	case "keepLines":
		p.juntas = &v
	case "widowControl":
		p.sinSueltas = &v
	case "pageBreakBefore":
		p.antesPag = &v
	case "suppressLineNumbers":
		p.sinLineas = &v
	case "suppressAutoHyphens":
		p.enteras = &v
	}
}

// ponerReparto escribe en css lo que dice el párrafo y no es lo de siempre: un título va con lo que le
// sigue y no se parte. Que sus palabras van enteras, si el documento las divide, `guiones`.
func (p docxPPr) ponerReparto(css *docxCSS, titulo, guiones bool) {
	si := func(prop string, v *bool, siempre bool) {
		if v != nil && *v != siempre {
			css.add(prop, map[bool]string{true: "avoid", false: "auto"}[*v])
		}
	}
	si("break-after", p.siguiente, titulo)
	si("break-inside", p.juntas, titulo)
	if p.antesPag != nil && *p.antesPag {
		css.add("break-before", "page")
	}
	if p.sinSueltas != nil && !*p.sinSueltas {
		css.add("orphans", "1")
		css.add("widows", "1")
	}
	if p.sinLineas != nil && *p.sinLineas {
		css.add(numeracion.PropSinLineas, "no")
	}
	if guiones && p.enteras != nil && *p.enteras {
		css.add(propGuiones, "manual")
	}
}

// repartoODF es el atributo de ODF de una de esas propiedades; "" si no es una.
func repartoODF(prop, v string) (atributo, valor string) {
	siempre := map[string]string{"avoid": "always", "auto": "auto", "page": "page"}
	switch prop {
	case "break-after":
		return "fo:keep-with-next", siempre[v]
	case "break-inside":
		return "fo:keep-together", siempre[v]
	case "break-before":
		return "fo:break-before", siempre[v]
	case "orphans", "widows":
		return "fo:" + prop, v
	case numeracion.PropSinLineas:
		return "text:number-lines", strconv.FormatBool(v != "no")
	}
	return "", ""
}

// repartoDeODF es lo inverso. El salto de delante no: es un salto de página del documento (hojas_odf.go).
func repartoDeODF(atributo, v string) (prop, valor string) {
	switch atributo {
	case "keep-with-next", "keep-together":
		prop = map[string]string{"keep-with-next": "break-after", "keep-together": "break-inside"}[atributo]
		return prop, map[string]string{"always": "avoid", "auto": "auto"}[v]
	case "orphans", "widows":
		if v == "0" || v == "1" {
			return atributo, "1"
		}
		return atributo, "2"
	case "number-lines":
		return numeracion.PropSinLineas, map[string]string{"true": "si", "false": "no"}[v]
	}
	return "", ""
}

// repartoDeSiempre dice si esa declaración es lo que ya hace un párrafo de ese estilo.
func repartoDeSiempre(q DeclaracionCSS, raiz string) bool {
	switch q[0] {
	case "break-after", "break-inside":
		return (q[1] == "avoid") == (strings.HasPrefix(raiz, "h") && len(raiz) == 2)
	case "break-before":
		return q[1] == "auto"
	case "orphans", "widows":
		return q[1] == "2"
	}
	return false
}
