// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"slices"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// Los cambios de FORMATO con el control de cambios encendido: el bloque guarda cómo era en
// `data-track-antes`, la misma marca que deja la comparación. Gemelo de `canvas/formatoRastreado.ts`,
// con los mismos vectores (`docus-formato-rastreado.json`).

// bloquesDeFormato son los que se marcan, los de `BLOCK_SELECTOR`.
var bloquesDeFormato = map[atom.Atom]bool{
	atom.P: true, atom.H1: true, atom.H2: true, atom.H3: true, atom.H4: true, atom.H5: true, atom.H6: true,
	atom.Blockquote: true, atom.Li: true, atom.Td: true, atom.Th: true,
}

// claseDeBloque junta los bloques que pueden ocupar el sitio de otro: un elemento de una lista, solo el
// de otro, y una celda, el de otra; 0 si no es de los que se marcan.
func claseDeBloque(n *html.Node) atom.Atom {
	switch {
	case !bloquesDeFormato[n.DataAtom]:
		return 0
	case n.DataAtom == atom.Li:
		return atom.Li
	case n.DataAtom == atom.Td || n.DataAtom == atom.Th:
		return atom.Td
	}
	return atom.P
}

// RastrearFormato marca en `despues`, que es `antes` con otro formato, cada bloque al que le ha
// cambiado. El que vuelve a estar como antes de la primera marca se queda sin ella. Lo que además ha
// cambiado de texto no se marca: rechazarlo no lo devolvería.
func RastrearFormato(antes, despues *html.Node, a AutorDeMarcas) {
	if attr(despues, AtributoTrackNodo) != "" {
		return // entra o sale entero: su formato va con él
	}
	if clase := claseDeBloque(antes); clase != 0 && clase == claseDeBloque(despues) && nodeText(antes) == nodeText(despues) &&
		formaPropia(antes) != formaPropia(despues) {
		marcarFormato(antes, despues, a)
	}
	if hijosDe(antes) != hijosDe(despues) {
		return
	}
	for h, k := antes.FirstChild, despues.FirstChild; h != nil; h, k = h.NextSibling, k.NextSibling {
		if h.Type == html.ElementNode && k.Type == html.ElementNode {
			RastrearFormato(h, k, a)
		}
	}
}

func hijosDe(n *html.Node) int {
	total := 0
	for h := n.FirstChild; h != nil; h = h.NextSibling {
		total++
	}
	return total
}

func pintarNodo(n *html.Node) string {
	var b strings.Builder
	_ = html.Render(&b, n) // un strings.Builder no falla
	return b.String()
}

// sinMarca es una copia del bloque sin la suya.
func sinMarca(n *html.Node) *html.Node {
	c := clonar(n)
	quitarAtributos(c, atributosDeMarca)
	return c
}

// formaPropia es el bloque sin lo que no cuenta como un cambio de su formato: los bloques de dentro,
// que llevan su marca, y el texto insertado y sin aceptar, que ya es un cambio.
func formaPropia(n *html.Node) string {
	c := sinMarca(n)
	var fuera []*html.Node
	var mirar func(n *html.Node)
	mirar = func(n *html.Node) {
		for h := n.FirstChild; h != nil; h = h.NextSibling {
			if bloquesDeFormato[h.DataAtom] || esInsertado(h) {
				fuera = append(fuera, h)
			} else {
				mirar(h)
			}
		}
	}
	mirar(c)
	for _, h := range fuera {
		padre := h.Parent
		if bloquesDeFormato[h.DataAtom] {
			padre.InsertBefore(&html.Node{Type: html.CommentNode}, h)
		}
		padre.RemoveChild(h)
		if padre != c {
			podar(padre)
		}
	}
	return pintarNodo(c)
}

func marcarFormato(antes, despues *html.Node, a AutorDeMarcas) {
	era := attr(antes, AtributoTrackAntes)
	igual := false
	if era != "" {
		viejo := BloqueDe(era, despues.Parent)
		igual = viejo != nil && pintarNodo(viejo) == pintarNodo(sinMarca(despues))
	} else {
		c := sinMarca(antes)
		if tamanoHTML(c) > maxAntes {
			c = sinHijos(c) // vuelve solo lo del párrafo
		}
		era = pintarNodo(c)
	}
	quitarAtributos(despues, atributosDeMarca)
	if !igual {
		despues.Attr = append(despues.Attr, a.enNodo(AtributoTrackAntes, era)...)
	}
}

// esInsertado y esBorrado dicen si n es una marca, de texto o de elemento, de algo que entra o sale.
func esInsertado(n *html.Node) bool {
	return n.DataAtom == atom.Ins && hasAttr(n, AtributoTrack) || attr(n, AtributoTrackNodo) == "ins"
}

func esBorrado(n *html.Node) bool {
	return n.DataAtom == atom.Del && hasAttr(n, AtributoTrack) || attr(n, AtributoTrackNodo) == "del"
}

// ---- rechazar ----

// hojaDeBloque es un trozo de texto o una pieza de una runa —una imagen, un salto, una ecuación— con
// los elementos en que va, de fuera adentro.
type hojaDeBloque struct {
	n        *html.Node
	cadena   []*html.Node
	entra    bool
	borrados []*html.Node
}

// objetoDeHoja es la runa de una pieza.
const objetoDeHoja = "\uFFFC"

func (h hojaDeBloque) texto() string {
	if h.n.Type == html.TextNode {
		return h.n.Data
	}
	return objetoDeHoja
}

func hojasDe(bloque *html.Node) []hojaDeBloque {
	var out []hojaDeBloque
	var ir func(n *html.Node, h hojaDeBloque)
	ir = func(n *html.Node, h hojaDeBloque) {
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			if c.Type != html.TextNode && c.Type != html.ElementNode {
				continue
			}
			k := h
			k.n = c
			k.entra = h.entra || esInsertado(c)
			if esBorrado(c) {
				k.borrados = append(slices.Clip(h.borrados), c)
			}
			if c.FirstChild != nil && attr(c, "contenteditable") != "false" {
				if !esBorrado(c) {
					k.cadena = append(slices.Clip(h.cadena), c)
				}
				ir(c, k)
				continue
			}
			out = append(out, k)
		}
	}
	ir(bloque, hojaDeBloque{})
	return out
}

// textoDeSiempre es el del bloque sin lo insertado y sin aceptar.
func textoDeSiempre(hojas []hojaDeBloque) string {
	var b strings.Builder
	for _, h := range hojas {
		if !h.entra {
			b.WriteString(h.texto())
		}
	}
	return b.String()
}

// conFormatoDe deja en `viejo` lo que hay en n con el formato que tenía: lo insertado y lo borrado
// desde entonces siguen marcados, y lo insertado conserva el suyo. false si el texto ya es otro.
func conFormatoDe(viejo, n *html.Node) bool {
	eran, son := hojasDe(viejo), hojasDe(n)
	if textoDeSiempre(eran) != textoDeSiempre(son) {
		return false
	}
	eran = slices.DeleteFunc(eran, func(h hojaDeBloque) bool { return h.entra })
	var out []hojaDeBloque
	i, usado := 0, 0 // la hoja vieja por la que se va, y cuánto de ella
	for _, h := range son {
		if h.entra {
			h.cadena = append(slices.Clip(h.cadena), h.borrados...)
			out = append(out, h)
			continue
		}
		for resto := h.texto(); resto != ""; {
			vieja := eran[i]
			trozo := vieja.texto()[usado:]
			if len(trozo) > len(resto) {
				trozo = resto
			}
			resto = resto[len(trozo):]
			if usado += len(trozo); usado == len(vieja.texto()) {
				i, usado = i+1, 0
			}
			out = append(out, deAntes(vieja, h, trozo))
		}
	}
	for viejo.FirstChild != nil {
		viejo.RemoveChild(viejo.FirstChild)
	}
	tejerHojas(viejo, out)
	return true
}

// deAntes es un trozo de la hoja vieja con el borrado que tenga ahora.
func deAntes(vieja, ahora hojaDeBloque, trozo string) hojaDeBloque {
	out := hojaDeBloque{cadena: slices.Clip(vieja.cadena)}
	if vieja.n.Type == html.TextNode {
		out.n = &html.Node{Type: html.TextNode, Data: trozo}
		out.cadena = append(out.cadena, ahora.borrados...)
		return out
	}
	out.n = clonar(vieja.n)
	quitarAtributos(out.n, atributosDeMarca)
	for _, a := range ahora.n.Attr {
		if slices.Contains(atributosDeMarca, a.Key) {
			out.n.Attr = append(out.n.Attr, a)
		}
	}
	return out
}

// tejerHojas mete las hojas en `dst` con sus elementos, que se comparten entre las seguidas.
func tejerHojas(dst *html.Node, hojas []hojaDeBloque) {
	var abiertos []*html.Node
	copias := []*html.Node{dst} // la de abiertos[i] es copias[i+1]
	for _, h := range hojas {
		comun := 0
		for comun < len(abiertos) && comun < len(h.cadena) && abiertos[comun] == h.cadena[comun] {
			comun++
		}
		abiertos, copias = abiertos[:comun], copias[:comun+1]
		for _, e := range h.cadena[comun:] {
			c := sinHijos(e)
			copias[len(copias)-1].AppendChild(c)
			abiertos, copias = append(abiertos, e), append(copias, c)
		}
		sitio := copias[len(copias)-1]
		if u := sitio.LastChild; h.n.Type == html.TextNode && u != nil && u.Type == html.TextNode {
			u.Data += h.n.Data
			continue
		}
		sitio.AppendChild(clonar(h.n))
	}
}
