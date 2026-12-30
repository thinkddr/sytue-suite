// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rico

import (
	"slices"
	"strconv"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"

	"git.sytue.eu/sytue/one/apps/nucleo/office/efectos"
)

// # El estilo del texto entero de una caja
//
// Es `slides/formato.ts` de la web, el texto de «Copiar formato» entre objetos de Diapos: se
// lleva el estilo de la primera letra —fuente, tamaño, color, resaltado, negrita, cursiva,
// subrayado, tachado, alineación, interlineado y estilo de párrafo— y se pone en todo el
// texto de la otra caja. Sus enlaces, sus listas y sus tablas se quedan. La brocha de dentro
// de un texto es otra (`docus/brocha.go`): pinta lo que se seleccione.

// EstiloTexto es el estilo que viaja: las propiedades de CSS de la letra y del bloque, y la
// etiqueta del párrafo («h1», «blockquote»…; vacía, la que tenga el destino).
type EstiloTexto struct {
	Letra, Bloque [][2]string
	Etiqueta      string
}

var (
	propsDeLetra  = []string{"color", "background-color", "font-family", "font-size", "font-weight", "font-style"}
	propsDeBloque = []string{"text-align", "line-height"}
	// marcasDeEstilo son las etiquetas que solo dan estilo, y lo que quieren decir.
	marcasDeEstilo = map[atom.Atom][2]string{
		atom.B: {"font-weight", "bold"}, atom.Strong: {"font-weight", "bold"},
		atom.I: {"font-style", "italic"}, atom.Em: {"font-style", "italic"},
		atom.U: {decoracion, "underline"},
		atom.S: {decoracion, "line-through"}, atom.Strike: {decoracion, "line-through"}, atom.Del: {decoracion, "line-through"},
	}
	tallasFont      = []string{"x-small", "small", "medium", "large", "x-large", "xx-large", "xxx-large"}
	deParrafo       = []atom.Atom{atom.P, atom.H1, atom.H2, atom.H3, atom.H4, atom.H5, atom.H6, atom.Blockquote}
	conEstiloPropio = append(slices.Clone(deParrafo), atom.Div, atom.Li, atom.Td, atom.Th)
)

const decoracion = "text-decoration-line"

// lineaDe es la de cada etiqueta que, en un [EstiloTexto], va aparte con su raya.
var lineaDe = map[string]string{"u": "underline", "s": "line-through"}

// nodosDe son los elementos y los textos con algo escrito, en el orden del documento.
func nodosDe(raiz *html.Node) (elementos, textos []*html.Node) {
	for n := range raiz.Descendants() {
		switch {
		case n.Type == html.ElementNode:
			elementos = append(elementos, n)
		case n.Type == html.TextNode && strings.TrimSpace(n.Data) != "":
			textos = append(textos, n)
		}
	}
	return elementos, textos
}

func ponerSiFalta(lista *[][2]string, prop, valor string) {
	if valor != "" && !slices.ContainsFunc(*lista, func(d [2]string) bool { return d[0] == prop }) {
		*lista = append(*lista, [2]string{prop, valor})
	}
}

// estiloDeFont son los atributos de un `<font>` como declaraciones; nada en otro elemento.
func estiloDeFont(e *html.Node) [][2]string {
	if e.DataAtom != atom.Font {
		return nil
	}
	out := [][2]string{{"color", atributo(e, "color")}, {"font-family", atributo(e, "face")}}
	if t, err := strconv.Atoi(atributo(e, "size")); err == nil && t >= 1 && t <= len(tallasFont) {
		out = append([][2]string{{"font-size", tallasFont[t-1]}}, out...)
	}
	return out
}

// EstiloDelTexto es el estilo del texto de una caja: el de su primera letra. False si no
// tiene ninguna.
func EstiloDelTexto(fuente string) (EstiloTexto, bool) {
	raiz, err := leer(fuente)
	if err != nil {
		return EstiloTexto{}, false
	}
	_, textos := nodosDe(raiz)
	if len(textos) == 0 {
		return EstiloTexto{}, false
	}
	var est EstiloTexto
	var lineas lineasDeTexto
	poner := ponerSiFalta // gana lo más cercano a la letra
	for e := textos[0].Parent; e != nil && e != raiz; e = e.Parent {
		propio := map[string]string{}
		for _, d := range declaraciones(atributo(e, "style")) {
			propio[strings.ToLower(d[0])] = d[1]
		}
		marca, esMarca := marcasDeEstilo[e.DataAtom]
		deco := propio[decoracion] + " " + propio["text-decoration"]
		if esMarca && marca[0] == decoracion {
			deco += marca[1]
		}
		lineas.leer(deco, efectos.LeerRaya(atributo(e, "style")).CSS())
		for _, k := range propsDeLetra {
			poner(&est.Letra, k, propio[k])
		}
		if esMarca && marca[0] != decoracion {
			poner(&est.Letra, marca[0], marca[1])
		}
		for _, d := range estiloDeFont(e) {
			poner(&est.Letra, d[0], d[1])
		}
		if slices.Contains(conEstiloPropio, e.DataAtom) {
			for _, k := range propsDeBloque {
				poner(&est.Bloque, k, propio[k])
			}
			if est.Etiqueta == "" && slices.Contains(deParrafo, e.DataAtom) {
				est.Etiqueta = e.Data
			}
		}
	}
	poner(&est.Letra, decoracion, strings.TrimSpace(map[bool]string{true: "underline "}[lineas.subrayado]+map[bool]string{true: "line-through"}[lineas.tachado]))
	poner(&est.Letra, "u", lineas.rayaU)
	poner(&est.Letra, "s", lineas.rayaS)
	return est, true
}

// lineasDeTexto son el subrayado y el tachado que se van encontrando, cada uno con su raya.
type lineasDeTexto struct {
	subrayado, tachado bool
	rayaU, rayaS       string
}

// leer añade lo que dice un elemento de más afuera; lo ya puesto manda.
func (l *lineasDeTexto) leer(deco, raya string) {
	if !l.subrayado && strings.Contains(deco, "underline") {
		l.subrayado, l.rayaU = true, raya
	}
	if !l.tachado && strings.Contains(deco, "line-through") {
		l.tachado, l.rayaS = true, raya
	}
}

// ConEstiloDelTexto pone `est` en todo el texto de `fuente`; lo que no lleva el origen se
// quita. Un HTML que aquí no se entiende entero no se toca, y se dice con false.
func ConEstiloDelTexto(fuente string, est EstiloTexto) (string, bool) {
	d := Parse(fuente)
	if !d.Editable() {
		return fuente, false
	}
	elementos, _ := nodosDe(d.raiz)
	for _, e := range elementos {
		quitarEstiloDeLetra(e)
	}
	for _, e := range elementos {
		if e.Parent == nil || !slices.Contains(conEstiloPropio, e.DataAtom) {
			continue
		}
		if est.Etiqueta != "" && slices.Contains(deParrafo, e.DataAtom) {
			e.Data, e.DataAtom = est.Etiqueta, atom.Lookup([]byte(est.Etiqueta))
		}
		for _, k := range propsDeBloque {
			v := ""
			for _, b := range est.Bloque {
				if b[0] == k {
					v = b[1]
				}
			}
			ponerDeclaracion(e, k, v)
		}
	}
	if len(est.Letra) > 0 {
		_, textos := nodosDe(d.raiz)
		for _, t := range textos {
			span := elemento("span")
			t.Parent.InsertBefore(span, t)
			t.Parent.RemoveChild(t)
			dentro := span
			for _, l := range est.Letra {
				if linea, ok := lineaDe[l[0]]; ok { // su raya solo manda en un elemento suyo
					ponerDeclaracion(span, decoracion, strings.TrimSpace(strings.Replace(declaracion(span, decoracion), linea, "", 1)))
					suyo := elemento(l[0], html.Attribute{Key: "style", Val: l[1]})
					dentro.AppendChild(suyo)
					dentro = suyo
					continue
				}
				ponerDeclaracion(span, l[0], l[1])
			}
			dentro.AppendChild(t)
		}
	}
	if nuevo := d.cuerpoHTML(); Parse(nuevo).Guardable() {
		return nuevo, true
	}
	return fuente, false
}

func quitarEstiloDeLetra(e *html.Node) {
	if atributo(e, "style") != "" {
		for _, k := range append([]string{decoracion, "text-decoration", "text-decoration-style", "text-decoration-color", "text-decoration-thickness"}, propsDeLetra...) {
			ponerDeclaracion(e, k, "")
		}
	}
	_, esMarca := marcasDeEstilo[e.DataAtom]
	if esMarca || e.DataAtom == atom.Font || (e.DataAtom == atom.Span && len(e.Attr) == 0) {
		desenvolver(e)
	}
}

// desenvolver quita un elemento y deja en su sitio lo que llevaba dentro.
func desenvolver(n *html.Node) {
	for n.FirstChild != nil {
		h := n.FirstChild
		n.RemoveChild(h)
		n.Parent.InsertBefore(h, n)
	}
	n.Parent.RemoveChild(n)
}
