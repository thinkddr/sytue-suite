// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"slices"
	"strconv"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// La sangría de un párrafo es su `margin-left`, como la de Word. Los documentos escritos antes en la web
// llevan además la de Chromium, que mete los párrafos en
// <blockquote style="margin: 0 0 0 40px; border: none; padding: 0px;">: eso no es una cita. Se lee como
// el margen que es, y al cambiar la sangría de uno se deshace. Gemelo de `canvas/sangria.ts`.

// SangriaDeCita es el margen izquierdo, en px, de un <blockquote> de los que mete Chromium para sangrar;
// 0 si no lo es.
func SangriaDeCita(n *html.Node) float64 {
	if n.DataAtom != atom.Blockquote || !slices.Contains(declaracionesCSS(attr(n, "style")), [2]string{"border", "none"}) {
		return 0
	}
	return margenIzquierdo(n)
}

// margenIzquierdo es el de `margin-left` o el del `margin` entero, en px.
func margenIzquierdo(n *html.Node) float64 {
	out := 0.0
	for _, d := range declaracionesCSS(attr(n, "style")) {
		v := d[1]
		switch d[0] {
		case "margin-left":
		case "margin":
			f := strings.Fields(v)
			v = f[min(len(f)-1, 1)]
			if len(f) == 4 {
				v = f[3]
			}
		default:
			continue
		}
		num, _ := strings.CutSuffix(strings.TrimSpace(v), "px")
		px, _ := strconv.ParseFloat(num, 64)
		out = min(max(px, 0), 2000)
	}
	return out
}

// conMargenIzquierdo es el CSS de un bloque con px más de margen izquierdo.
func conMargenIzquierdo(css string, px float64) string {
	if px <= 0 {
		return css
	}
	ds := leerCSS(css)
	if i := slices.IndexFunc(ds, func(d DeclaracionCSS) bool { return d[0] == "margin-left" }); i >= 0 {
		v, _ := pxDeCSS(ds[i][1], 0)
		px += v
	}
	return escribirCSS(ponerCSS(ds, "margin-left", strconv.FormatFloat(px, 'f', -1, 64)+"px"))
}

// DesarmarSangria deshace las sangrías de Chromium en las que está el bloque n, o que es él: cada bloque
// de dentro pasa a llevar su margen. n sigue siendo el mismo nodo.
func DesarmarSangria(n *html.Node) {
	for c := n; c != nil; {
		padre := c.Parent
		if m := SangriaDeCita(c); m > 0 {
			desarmarCita(c, m)
		}
		c = padre
	}
}

func desarmarCita(cita *html.Node, m float64) {
	marca := slices.DeleteFunc(slices.Clone(cita.Attr), func(a html.Attribute) bool { return !slices.Contains(atributosDeMarca, a.Key) })
	if !llevaBloques(cita) { // un texto suelto: pasa a ser su párrafo
		cita.Data, cita.DataAtom = "p", atom.P
		cita.Attr = append([]html.Attribute{{Key: "style", Val: conMargenIzquierdo("", m)}}, marca...)
		return
	}
	solo := cita.FirstChild == cita.LastChild
	var suelto *html.Node // el párrafo de lo que va sin bloque
	for h := cita.FirstChild; h != nil; h = cita.FirstChild {
		cita.RemoveChild(h)
		if !esDeBloque(h) {
			if suelto == nil {
				if h.Type == html.TextNode && strings.TrimSpace(h.Data) == "" {
					continue
				}
				suelto = &html.Node{Type: html.ElementNode, Data: "p", DataAtom: atom.P, Attr: []html.Attribute{{Key: "style", Val: conMargenIzquierdo("", m)}}}
				cita.Parent.InsertBefore(suelto, cita)
			}
			suelto.AppendChild(h)
			continue
		}
		suelto = nil
		css := conMargenIzquierdo(attr(h, "style"), m)
		quitarAtributos(h, []string{"style"})
		h.Attr = append(h.Attr, html.Attribute{Key: "style", Val: css})
		if solo && len(marca) > 0 {
			quitarAtributos(h, atributosDeMarca)
			h.Attr = append(h.Attr, marca...)
		}
		cita.Parent.InsertBefore(h, cita)
	}
	cita.Parent.RemoveChild(cita)
}

func esDeBloque(n *html.Node) bool {
	return bloquesDeFormato[n.DataAtom] || slices.Contains([]atom.Atom{atom.Ul, atom.Ol, atom.Table, atom.Div, atom.Hr}, n.DataAtom)
}

func llevaBloques(n *html.Node) bool {
	for h := n.FirstChild; h != nil; h = h.NextSibling {
		if esDeBloque(h) {
			return true
		}
	}
	return false
}
