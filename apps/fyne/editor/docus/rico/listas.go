// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rico

import (
	"slices"
	"strconv"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"

	"git.sytue.eu/sytue/one/apps/nucleo/office/numeracion"
)

// Los estilos de numeración de una lista y el número de cada elemento: el gemelo de
// `canvas/listas.ts`, con los mismos vectores. El estilo es el `list-style-type` de la
// lista (apps/nucleo/office/numeracion, que también usan los exportadores). El comienzo es el
// `value` del elemento, que entiende cualquier versión del editor.

// EstilosDeLista son los nueve, en el orden del menú.
func EstilosDeLista() []string {
	out := make([]string, len(numeracion.Estilos))
	for i, e := range numeracion.Estilos {
		out[i] = e[0]
	}
	return out
}

// numeracionCSS es el estilo de numeración que declara un `style`, o "" si no es de los
// nuestros.
func numeracionCSS(estilo string) string {
	for _, d := range declaraciones(estilo) {
		if strings.EqualFold(d[0], "list-style-type") {
			if e := numeracion.DeCSS(d[1]); e != "" {
				return e
			}
		}
	}
	return ""
}

// RotuloDeLista es el rótulo de un número en un estilo: «3.», «c)», «III.».
func RotuloDeLista(n int, estilo string) string { return numeracion.Rotulo(n, estilo) }

// subirA es el ancestro de n —él incluido— con una de esas etiquetas, o nil.
func subirA(n *html.Node, etiquetas ...atom.Atom) *html.Node {
	for ; n != nil && n.DataAtom != atom.Body; n = n.Parent {
		if n.Namespace == "" && slices.Contains(etiquetas, n.DataAtom) {
			return n
		}
	}
	return nil
}

// elementoDeLista es el `<li>` de una lista en el que está el bloque, o nil.
func (l Lugar) elementoDeLista() *html.Node {
	if li := subirA(l.cont, atom.Li); li != nil && deLista(li.Parent) {
		return li
	}
	return nil
}

// Numeracion es el estilo de la lista numerada del bloque y el número de su elemento; ok es
// false fuera de una lista numerada.
func (l Lugar) Numeracion() (estilo string, numero int, ok bool) {
	li := l.elementoDeLista()
	if li == nil || li.Parent.DataAtom != atom.Ol {
		return "", 0, false
	}
	if estilo = numeracionCSS(atributo(li.Parent, "style")); estilo == "" {
		estilo = "decimal"
	}
	return estilo, numeroDeElemento(li), true
}

// numeroDeElemento es el de su `value`, o el que toca desde el último que lo lleva.
func numeroDeElemento(li *html.Node) int {
	n := 0
	if v, err := strconv.Atoi(atributo(li.Parent, "start")); err == nil {
		n = v - 1
	}
	for h := li.Parent.FirstChild; h != nil; h = h.NextSibling {
		if h.DataAtom != atom.Li {
			continue
		}
		n++
		if v, err := strconv.Atoi(atributo(h, "value")); err == nil {
			n = v
		}
		if h == li {
			break
		}
	}
	return n
}

// EstiloDeLista es `estiloLista`: pone la numeración a la lista del bloque `desde`, o hace una
// lista numerada con los párrafos [desde, hasta]. Los bloques siguen siendo los mismos y en el
// mismo orden. Dice si ha hecho algo.
func (d *Documento) EstiloDeLista(bloques []Bloque, desde, hasta int, estilo string) bool {
	if !slices.Contains(EstilosDeLista(), estilo) {
		return false
	}
	ol := d.listaElegida(bloques, desde, hasta)
	if ol == nil {
		return false
	}
	ponerDeclaracion(ol, "list-style-type", numeracion.CSS(estilo))
	return true
}

func (d *Documento) listaElegida(bloques []Bloque, desde, hasta int) *html.Node {
	if desde < 0 || hasta >= len(bloques) || desde > hasta {
		return nil
	}
	if li := bloques[desde].elementoDeLista(); li != nil {
		l := li.Parent
		if tieneAtributo(l, "data-checklist") {
			quitarAtributo(l, "data-checklist")
			for h := l.FirstChild; h != nil; h = h.NextSibling {
				quitarAtributo(h, "data-checked")
			}
		}
		l.Data, l.DataAtom = "ol", atom.Ol
		return l
	}
	var ps []*html.Node
	for i := desde; i <= hasta; i++ {
		e := bloques[i].Editar()
		if bloques[i].Tipo.EsTexto() {
			e.celdaAParrafo()
		}
		p := e.cont
		if bloques[i].Region != "" || !e.cubre() || !llevaCaja[p.DataAtom] || p.DataAtom == atom.Li || subirA(p, atom.Nav, atom.Section) != nil {
			continue
		}
		if len(ps) == 0 || p.Parent == ps[0].Parent {
			ps = append(ps, p)
		}
	}
	if len(ps) == 0 {
		return nil
	}
	ol := elemento("ol")
	ps[0].Parent.InsertBefore(ol, ps[0])
	for _, p := range ps {
		li := elemento("li")
		if id := atributo(p, "id"); id != "" {
			ponerAtributo(li, "id", id)
		}
		moverHijos(p, li)
		ol.AppendChild(li)
		p.Parent.RemoveChild(p)
	}
	return ol
}

// moverHijos pasa todo lo que hay dentro de `de` al final de `a`.
func moverHijos(de, a *html.Node) {
	for h := de.FirstChild; h != nil; h = de.FirstChild {
		de.RemoveChild(h)
		a.AppendChild(h)
	}
}

func quitarAtributo(n *html.Node, clave string) {
	n.Attr = slices.DeleteFunc(n.Attr, func(a html.Attribute) bool { return a.Namespace == "" && a.Key == clave })
}

// ComenzarLista es `comienzoLista`: el elemento del bloque pasa a llevar el número n, o con 0
// sigue la cuenta: la suya si no es el primero, y si lo es, la de la lista numerada anterior.
func (d *Documento) ComenzarLista(b Bloque, n int) bool {
	li := b.elementoDeLista()
	if li == nil || li.Parent.DataAtom != atom.Ol || n < 0 || n > 9999 {
		return false
	}
	if n > 0 {
		if numeroDeElemento(li) == n {
			return false
		}
		ponerAtributo(li, "value", strconv.Itoa(n))
		return true
	}
	if anteriorElemento(li) != nil {
		if !tieneAtributo(li, "value") {
			return false
		}
		quitarAtributo(li, "value")
		return true
	}
	previa := anteriorElemento(li.Parent)
	for previa != nil && previa.DataAtom != atom.Ol {
		previa = anteriorElemento(previa)
	}
	var ultimo *html.Node
	if previa != nil {
		for h := previa.FirstChild; h != nil; h = h.NextSibling {
			if h.DataAtom == atom.Li {
				ultimo = h
			}
		}
	}
	if ultimo == nil {
		return false
	}
	quitarAtributo(li.Parent, "start")
	ponerAtributo(li, "value", strconv.Itoa(numeroDeElemento(ultimo)+1))
	return true
}
