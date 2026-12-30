// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package papeleria

import (
	"slices"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// La combinación de correspondencia en una pieza. En una carta, cada registro es una copia del
// documento; en una hoja de etiquetas, cada registro es la etiqueta siguiente, y en un sobre, otro
// sobre. La primera página de la tabla es la plantilla.

const atributoCampo = "data-mergefield"

func atributo(n *html.Node, clave string) string {
	for _, a := range n.Attr {
		if a.Key == clave && a.Namespace == "" {
			return a.Val
		}
	}
	return ""
}

// filasDe son las filas de la tabla, con sus celdas.
func filasDe(tabla *html.Node) (trs []*html.Node, celdas [][]*html.Node) {
	for g := range tabla.ChildNodes() {
		if g.DataAtom != atom.Tbody && g.DataAtom != atom.Thead && g.DataAtom != atom.Tfoot {
			continue
		}
		for tr := range g.ChildNodes() {
			if tr.DataAtom != atom.Tr {
				continue
			}
			var cs []*html.Node
			for td := range tr.ChildNodes() {
				if td.DataAtom == atom.Td || td.DataAtom == atom.Th {
					cs = append(cs, td)
				}
			}
			trs, celdas = append(trs, tr), append(celdas, cs)
		}
	}
	return trs, celdas
}

// DeTabla es la pieza que dibuja una tabla. false si no es ninguna, o si le han cambiado las filas, las
// columnas o ha combinado celdas: entonces es una tabla como otra cualquiera.
func DeTabla(tabla *html.Node) (Pieza, bool) {
	if tabla == nil || tabla.DataAtom != atom.Table {
		return Pieza{}, false
	}
	p, ok := Leer(atributo(tabla, Atributo))
	if !ok {
		return Pieza{}, false
	}
	_, celdas := filasDe(tabla)
	if len(celdas) == 0 || len(celdas)%p.FilasPorHoja() != 0 {
		return Pieza{}, false
	}
	cols := len(p.Anchos())
	for _, fila := range celdas {
		if len(fila) != cols || slices.ContainsFunc(fila, combinada) {
			return Pieza{}, false
		}
	}
	return p, true
}

func combinada(td *html.Node) bool {
	return atributo(td, "colspan") != "" && atributo(td, "colspan") != "1" || atributo(td, "rowspan") != "" && atributo(td, "rowspan") != "1"
}

// En es la primera pieza que cuelga de `raiz`, que es donde las pone el editor.
func En(raiz *html.Node) (*html.Node, Pieza, bool) {
	for h := range raiz.ChildNodes() {
		if p, ok := DeTabla(h); ok {
			return h, p, true
		}
	}
	return nil, Pieza{}, false
}

// Celdas son las que llevan texto propio: cada etiqueta o, en un sobre, el remite y el destinatario.
func Celdas(tabla *html.Node, p Pieza) []*html.Node {
	_, filas := filasDe(tabla)
	todas := slices.Concat(filas...)
	if !p.Sobre {
		return todas
	}
	out := make([]*html.Node, 0, len(todas)/2)
	for i, td := range todas {
		if i%4 == 0 || i%4 == 3 {
			out = append(out, td)
		}
	}
	return out
}

// Gastadas son las etiquetas en blanco con las que empieza la hoja: las que ya no están en el papel. El
// primer registro va en la que les sigue. Con toda la hoja en blanco, ninguna.
func (p Pieza) Gastadas(celdas []*html.Node) int {
	if p.Sobre {
		return 0
	}
	primeras := celdas[:min(len(celdas), p.PorHoja())]
	return max(0, slices.IndexFunc(primeras, func(td *html.Node) bool { return !EnBlanco(td) }))
}

// EnBlanco dice si la celda no lleva nada, ni un campo que ahora no diga nada.
func EnBlanco(td *html.Node) bool {
	for n := range td.Descendants() {
		if n.DataAtom == atom.Span && atributo(n, atributoCampo) != "" {
			return false
		}
	}
	return vacio(td)
}

var bloques = []atom.Atom{atom.P, atom.Div, atom.Li, atom.H1, atom.H2, atom.H3, atom.H4, atom.H5, atom.H6}

// Texto es lo que dice una celda, con una línea por párrafo: lo que [Lineas] vuelve a escribir.
func Texto(td *html.Node) string {
	var b strings.Builder
	var andar func(*html.Node)
	andar = func(n *html.Node) {
		for h := range n.ChildNodes() {
			switch {
			case h.Type == html.TextNode:
				b.WriteString(h.Data)
			case h.DataAtom == atom.Br:
				// El último de un párrafo es el que le da su alto cuando está vacío.
				if h.NextSibling != nil || !slices.Contains(bloques, n.DataAtom) {
					b.WriteByte('\n')
				}
			default:
				andar(h)
				if slices.Contains(bloques, h.DataAtom) {
					b.WriteByte('\n')
				}
			}
		}
	}
	andar(td)
	return strings.TrimRight(strings.ReplaceAll(b.String(), "\u00a0", " "), " \t\n")
}

// Combinar deja en la tabla de la pieza una etiqueta, o un sobre, por registro. Una línea que se queda
// vacía porque su campo no trae nada se quita, y las etiquetas que sobran en la última hoja van vacías,
// como las gastadas de la primera.
func Combinar(tabla *html.Node, p Pieza, registros []map[string]string) {
	trs, _ := filasDe(tabla)
	if len(registros) == 0 || len(trs) < p.FilasPorHoja() {
		return
	}
	cuerpo := trs[0].Parent
	plantilla := trs[:p.FilasPorHoja()]
	cols, porHoja := len(p.Anchos()), p.PorHoja()
	celdas := Celdas(tabla, p)
	gastadas := p.Gastadas(celdas)
	var nuevas []*html.Node
	for h := range (gastadas + len(registros) + porHoja - 1) / porHoja {
		for f, tr := range plantilla {
			nueva := copia(tr)
			col := 0
			for td := range nueva.ChildNodes() {
				if td.DataAtom != atom.Td && td.DataAtom != atom.Th {
					continue
				}
				i := h // en un sobre, las cuatro celdas son del mismo registro
				if !p.Sobre {
					i = h*porHoja + f*cols + col - gastadas
					if f*cols+col < gastadas { // en las demás hojas no falta ninguna
						contener(td, copia(celdas[gastadas]))
					}
				}
				if i >= 0 && i < len(registros) {
					rellenar(td, registros[i])
				} else {
					vaciar(td)
				}
				col++
			}
			nuevas = append(nuevas, nueva)
		}
	}
	for _, tr := range trs {
		tr.Parent.RemoveChild(tr)
	}
	for _, tr := range nuevas {
		cuerpo.AppendChild(tr)
	}
}

func copia(n *html.Node) *html.Node {
	c := &html.Node{Type: n.Type, DataAtom: n.DataAtom, Data: n.Data, Namespace: n.Namespace, Attr: slices.Clone(n.Attr)}
	for h := range n.ChildNodes() {
		c.AppendChild(copia(h))
	}
	return c
}

// contener deja en td lo que hay en otra, que se queda sin nada.
func contener(td, otra *html.Node) {
	for td.FirstChild != nil {
		td.RemoveChild(td.FirstChild)
	}
	for h := otra.FirstChild; h != nil; h = otra.FirstChild {
		otra.RemoveChild(h)
		td.AppendChild(h)
	}
}

func vaciar(n *html.Node) {
	for n.FirstChild != nil {
		n.RemoveChild(n.FirstChild)
	}
	n.AppendChild(&html.Node{Type: html.ElementNode, DataAtom: atom.Br, Data: "br"})
}

// rellenar cambia cada campo de la celda por el valor del registro.
func rellenar(td *html.Node, registro map[string]string) {
	var campos []*html.Node
	for n := range td.Descendants() {
		if n.DataAtom == atom.Span && slices.ContainsFunc(n.Attr, func(a html.Attribute) bool { return a.Key == atributoCampo }) {
			campos = append(campos, n)
		}
	}
	var lineas []*html.Node
	for _, n := range campos {
		if l := lineaDe(n, td); l != nil && !slices.Contains(lineas, l) {
			lineas = append(lineas, l)
		}
		n.Parent.InsertBefore(&html.Node{Type: html.TextNode, Data: registro[atributo(n, atributoCampo)]}, n)
		n.Parent.RemoveChild(n)
	}
	for _, l := range lineas {
		if vacio(l) {
			l.Parent.RemoveChild(l)
		}
	}
	if td.FirstChild == nil {
		vaciar(td)
	}
}

// lineaDe es el párrafo en el que está n, dentro de la celda; nil si va suelto en ella.
func lineaDe(n, td *html.Node) *html.Node {
	for a := n.Parent; a != nil && a != td; a = a.Parent {
		if a.DataAtom == atom.P || a.DataAtom == atom.Div || a.DataAtom == atom.Li {
			return a
		}
	}
	return nil
}

// vacio dice si en n no queda nada que se vea.
func vacio(n *html.Node) bool {
	for h := range n.Descendants() {
		if h.Type == html.TextNode && strings.TrimSpace(h.Data) != "" || h.DataAtom == atom.Img {
			return false
		}
	}
	return true
}
