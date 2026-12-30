// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"strconv"
	"strings"
)

// Lo que comparten las importaciones de las hojas (hojas.go): escribir la marca y repartir los
// encabezados y los pies. En un fichero cada sección dice, por sus referencias o por su página
// maestra, qué sale en su primera página, en las impares y en las pares; en el editor solo se escribe
// lo que cambia de una sección a la siguiente, y lo demás se hereda.

const estiloHoja = "page-break-before:always;break-before:page;border-top:2px dashed #cbd5e1;margin:1.5em 0"

// marcaHoja es la que abre una hoja, con las medidas que dice su papel.
func marcaHoja(salto, medidas string, desde int) string {
	if desde >= 0 {
		medidas += ` ` + atrDesde + `="` + strconv.Itoa(desde) + `"`
	}
	return `<div ` + atrHoja + `="` + salto + `"` + medidas + ` contenteditable="false" style="` + estiloHoja + `"></div>`
}

// medidas son los atributos del papel, en px, de la capa de la página y de las marcas, con los números de
// línea.
func (p *xpagina) medidas() string {
	m := make([]string, len(p.margenes))
	for i, v := range p.margenes {
		m[i] = docxNum(v)
	}
	lineas := p.lineas.Valor()
	if lineas != "" {
		lineas = ` ` + atrLineas + `="` + lineas + `"`
	}
	return ` data-width="` + docxNum(p.ancho) + `" data-height="` + docxNum(p.alto) + `" data-margins="` + strings.Join(m, " ") + `"` + lineas
}

// hojaLeida es una hoja de un fichero.
type hojaLeida struct {
	salto   string
	medidas string // las de su papel
	desde   int    // -1, sigue la cuenta de la anterior; en la primera, dónde empieza
	titulo  bool   // su primera página lleva lo de varPrimera
	pares   bool   // y las pares, lo de varPares
	// propia dice qué regiones no están vinculadas a las de la sección anterior.
	propia [2][3]bool
	// texto es el HTML de una región, propia o heredada, con el comienzo que se diga en su número de
	// página; "" si no hay o si está vacía, que es lo mismo: no sale nada.
	texto func(clase, variante, desde int) string
}

// repartoRegiones lleva las regiones que el documento ya tiene escritas, por clase y variante, para no
// repetir en cada hoja las que hereda.
type repartoRegiones [2][3]*string

// deHoja son las regiones que hay que escribir en la hoja h, y las da por escritas.
func (r *repartoRegiones) deHoja(h *hojaLeida, primera bool) (encabezados, pies string) {
	return r.deClase(h, clEncabezado, primera), r.deClase(h, clPie, primera)
}

func (r *repartoRegiones) deClase(h *hojaLeida, clase int, primera bool) string {
	var texto [3]string
	var sale [3]bool
	for v := range texto {
		texto[v] = h.texto(clase, v, 1)
		sale[v] = texto[v] != r.valor(clase, v) || h.propia[clase][v] && texto[v] != ""
	}
	propiaPrimera := h.propia[clase][varPrimera] && texto[varPrimera] != ""
	corriente := texto[varNormal]
	if !h.pares {
		sale[varPares] = false
	} else {
		if r[clase][varPares] == nil { // sin una para las pares, sale la normal
			sale[varPares] = texto[varPares] != texto[varNormal]
		}
		if primeraPar(h.salto, h.desde) {
			corriente = texto[varPares]
		}
	}
	distinta := h.titulo && texto[varPrimera] != corriente
	switch {
	case distinta:
		sale[varNormal] = true // el atributo va en ella
	case h.titulo:
		sale[varPrimera] = false // es la corriente, que ya sale
	default:
		sale[varPrimera] = propiaPrimera
	}
	var b strings.Builder
	for v, s := range sale {
		if !s {
			continue
		}
		r[clase][v] = &texto[v]
		contenido := texto[v]
		if primera && h.desde >= 0 && h.desde != 1 {
			contenido = h.texto(clase, v, h.desde)
		}
		b.WriteString(regionHTML(clase, v, distinta && v == varNormal, contenido))
	}
	return b.String()
}

// valor es la región escrita que hereda la hoja siguiente; "" si no hay.
func (r *repartoRegiones) valor(clase, variante int) string {
	if s := r[clase][variante]; s != nil {
		return *s
	}
	return ""
}

// primeraPar dice si la primera página de una hoja es una página par: por su salto o por el número con
// el que empieza. Sin ninguno de los dos no se sabe, y se toma por impar.
func primeraPar(salto string, desde int) bool {
	return salto == saltoPar || salto != saltoImpar && desde >= 0 && desde%2 == 0
}

// regionHTML es una región como la escribe el editor.
func regionHTML(clase, variante int, distinta bool, contenido string) string {
	atributo, estilo := atrEncabezado, docHeaderStyle
	if clase == clPie {
		atributo, estilo = atrPie, docFooterStyle
	}
	if v := valorVariante[variante]; v != "" {
		atributo += `="` + v + `"`
	}
	if distinta {
		atributo += " " + atrDistinta
	}
	return `<div ` + atributo + ` style="` + estilo + `">` + contenido + `</div>`
}

// ponerHojas cambia las marcas del cuerpo por las suyas, cada una con sus regiones detrás. El pie de un
// documento de una sola hoja va al final.
func ponerHojas(blocks []xblock, hojas []hojaLeida, p *presupuesto) []xblock {
	var r repartoRegiones
	encabezados, pies := r.deHoja(&hojas[0], true)
	delante, detras := encabezados, pies
	if len(hojas) > 1 {
		delante, detras = delante+detras, ""
	}
	out := make([]xblock, 0, len(blocks)+2)
	if delante != "" {
		out = append(out, xblock{raw: delante})
	}
	for _, b := range blocks {
		if b.hoja > 0 && b.hoja < len(hojas) && !p.agotado() {
			h := &hojas[b.hoja]
			e, f := r.deHoja(h, false)
			b = xblock{raw: marcaHoja(h.salto, h.medidas, h.desde) + e + f}
			p.gastar(len(b.raw)) // una región heredada en el fichero puede ir aquí repetida
		}
		out = append(out, b)
	}
	if detras != "" {
		out = append(out, xblock{raw: detras})
	}
	return out
}
