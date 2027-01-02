// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rico

import (
	"strconv"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"

	"git.sytue.eu/sytue/one/apps/nucleo/office/model"
)

// La LETRA CAPITAL de un párrafo (`canvas/capital.ts`): la primera, a la altura de varios renglones,
// dentro del texto o en el margen. Va como en Word, en un marco que flota delante del párrafo: un cuadro
// de texto que lo dice en `--sytue-capital: drop 3`. Los vectores son los de la web:
// `packages/office/test/vectores/docus-capital.json`.
func leerCapital(n *html.Node) model.Capital {
	if !esMarco(n) {
		return model.Capital{}
	}
	return model.ComoCapital(declaracion(n, model.PropCapital))
}

// elementoAnterior y elementoSiguiente saltan lo que no es un elemento.
func elementoAnterior(n *html.Node) *html.Node {
	for n = n.PrevSibling; n != nil && n.Type != html.ElementNode; n = n.PrevSibling {
	}
	return n
}

func elementoSiguiente(n *html.Node) *html.Node {
	for n = n.NextSibling; n != nil && n.Type != html.ElementNode; n = n.NextSibling {
	}
	return n
}

// parrafoDeCapital es el párrafo al que se le pone, o que ya la lleva: el del bloque o, si es el de la
// propia letra, el que le sigue. nil si ahí no cabe.
func (d *Documento) parrafoDeCapital(b *Bloque) *html.Node {
	n := b.cont
	if b.EnCapital() {
		n = elementoSiguiente(b.Marco.nodo)
	}
	if n == nil || n.DataAtom != atom.P || n.Parent != d.raiz {
		return nil
	}
	return n
}

// Capital es la del párrafo del bloque, y si se le puede poner.
func (d *Documento) Capital(b *Bloque) (c model.Capital, cabe bool) {
	p := d.parrafoDeCapital(b)
	if p == nil {
		return model.Capital{}, false
	}
	return leerCapital(elementoAnterior(p)), true
}

func primerTextoDe(p *html.Node) *html.Node {
	n := p
	for n != nil && (n.Type != html.TextNode || n.Data == "") {
		if n.Type != html.ElementNode {
			n = n.NextSibling
			continue
		}
		// Lo primero no es una letra: una imagen, un campo, un salto.
		if n != p && (n.FirstChild == nil || atributo(n, "contenteditable") == "false") {
			return nil
		}
		n = n.FirstChild
	}
	return n
}

// quitarCapital devuelve al párrafo su letra, con su formato.
func quitarCapital(p *html.Node) bool {
	marco := elementoAnterior(p)
	if marco == nil || leerCapital(marco) == (model.Capital{}) {
		return false
	}
	letra, t := primerTextoDe(marco), primerTextoDe(p)
	marco.Parent.RemoveChild(marco)
	if br := p.FirstChild; t == nil && br != nil && br.NextSibling == nil && br.DataAtom == atom.Br {
		p.RemoveChild(br)
	}
	if letra == nil {
		return true
	}
	suyo := letra
	for suyo.Parent.DataAtom != atom.P && suyo.Parent != marco {
		suyo = suyo.Parent
	}
	if t != nil && suyo.NextSibling == nil && formaDe(letra) == formaDe(t) {
		t.Data = letra.Data + t.Data
		return true
	}
	antes := p.FirstChild
	for suyo != nil {
		sigue := suyo.NextSibling
		suyo.Parent.RemoveChild(suyo)
		p.InsertBefore(suyo, antes)
		suyo = sigue
	}
	return true
}

// formaDe es el formato de un texto dentro de su párrafo, menos su tamaño.
func formaDe(t *html.Node) string {
	var s strings.Builder
	for n := t.Parent; n != nil && n.DataAtom != atom.P; n = n.Parent {
		_ = html.Render(&s, sinTamano(n))
	}
	return s.String()
}

// sinTamano es el elemento vacío, sin su tamaño de letra.
func sinTamano(n *html.Node) *html.Node {
	copia := &html.Node{Type: n.Type, Data: n.Data, DataAtom: n.DataAtom}
	for _, a := range n.Attr {
		if a.Key == "style" {
			if a.Val = conCSS(n, func(prop string) bool { return prop != "font-size" }); a.Val == "" {
				continue
			}
		}
		copia.Attr = append(copia.Attr, a)
	}
	return copia
}

// conCSS son las declaraciones de su `style` que valen, como las escriben las dos aplicaciones.
func conCSS(n *html.Node, vale func(prop string) bool) string {
	var s strings.Builder
	for d := range strings.SplitSeq(atributo(n, "style"), ";") {
		prop, _, hay := strings.Cut(d, ":")
		if hay && vale(strings.ToLower(strings.TrimSpace(prop))) {
			s.WriteString(strings.TrimSpace(d) + ";")
		}
	}
	return s.String()
}

func ponerCapital(p *html.Node, base Estilo, c model.Capital) bool {
	t := primerTextoDe(p)
	if t == nil {
		return false
	}
	inicial, resto, ok := model.InicialCapital(t.Data)
	if !ok {
		return false
	}
	letra, caja := c.Medidas(float64(base.Tamano), float64(base.Interlineado*base.Tamano))
	num := func(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }
	css := conCSS(p, func(prop string) bool {
		return prop == "font-family" || prop == "font-weight" || prop == "font-style" || prop == "color"
	})
	if c.Modo == model.CapitalEnMargen {
		css += "text-align:right;"
	}
	suyo := elemento("p", html.Attribute{Key: "style", Val: css + "font-size:" + num(letra) + "pt;line-height:" + num(caja) + "pt;"})
	// La letra se lleva el formato del tramo en el que estaba, menos su tamaño.
	dentro := &html.Node{Type: html.TextNode, Data: inicial}
	for n := t.Parent; n != p; n = n.Parent {
		copia := sinTamano(n)
		copia.AppendChild(dentro)
		dentro = copia
	}
	suyo.AppendChild(dentro)
	marco := elemento("div", html.Attribute{Key: atrMarco},
		html.Attribute{Key: "style", Val: c.CSS(letra, inicial)})
	marco.AppendChild(suyo)
	t.Data = resto
	for n := t; n != p && t.Data == "" && textoDe(n) == "" && len(elementosDe(n, atom.Img)) == 0 && len(elementosDe(n, atom.Br)) == 0; {
		padre := n.Parent
		padre.RemoveChild(n)
		n = padre
	}
	if p.FirstChild == nil {
		p.AppendChild(elemento("br"))
	}
	p.Parent.InsertBefore(marco, p)
	return true
}

// PonerCapital pone, cambia o quita la letra capital del párrafo del bloque: «none», «drop 3» o
// «margin 3». Devuelve dónde queda el párrafo y las letras que gana su texto: negativas si las pierde.
func (d *Documento) PonerCapital(b *Bloque, valor string) (l Lugar, corre int, hecho bool) {
	p := d.parrafoDeCapital(b)
	c := model.ComoCapital(valor)
	if p == nil || valor != "none" && (c.Renglones < model.RenglonesMinCapital || c.Renglones > model.RenglonesMaxCapital) {
		return Lugar{}, 0, false
	}
	antes := len([]rune(textoDe(p)))
	hecho = quitarCapital(p)
	if c != (model.Capital{}) {
		hecho = ponerCapital(p, aplicar(estiloBase, p), c) || hecho
	}
	if !hecho {
		return Lugar{}, 0, false
	}
	l, _ = d.primeroDesde(p)
	return l, len([]rune(textoDe(p))) - antes, true
}

// EnCapital dice si el bloque es el de una letra capital, y no el de su párrafo.
func (b *Bloque) EnCapital() bool {
	return b.Marco != nil && leerCapital(b.Marco.nodo) != (model.Capital{})
}
