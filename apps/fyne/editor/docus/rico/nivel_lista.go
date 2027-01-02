// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rico

import (
	"slices"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// nivelesDeLista son los de Word.
const nivelesDeLista = 9

// EnLista dice si el bloque es un elemento de una lista, o va dentro de uno.
func (l Lugar) EnLista() bool {
	li := l.elementoDeLista()
	return li != nil && deLista(li.Parent)
}

// CambiarNivel mete el elemento de lista un nivel más adentro, o lo saca uno; dice si ha podido. Como en
// Word, solo se mueve él: lo que lleva debajo se queda en su nivel, y el de fuera del todo no sale de la
// lista. Gemelo de `canvas/nivelDeLista.ts`, con los vectores de `docus-sangria.json`.
func (l Lugar) CambiarNivel(mas bool) bool {
	li := l.elementoDeLista()
	if li == nil || !deLista(li.Parent) {
		return false
	}
	if mas {
		return meterNivel(li)
	}
	return sacarNivel(li)
}

func meterNivel(li *html.Node) bool {
	lista := li.Parent
	niveles := 0
	for n := lista; n != nil && (deLista(n) || n.DataAtom == atom.Li); n = n.Parent {
		if deLista(n) {
			niveles++
		}
	}
	if niveles >= nivelesDeLista {
		return false
	}
	previo, siguiente := vecino(li.PrevSibling, atras), vecino(li.NextSibling, adelante)
	var destino *html.Node
	switch {
	case previo == nil:
		destino = listaComo(lista)
		lista.InsertBefore(destino, li)
	case deLista(previo):
		destino = previo
	default:
		if destino = vecino(previo.LastChild, atras); !deLista(destino) {
			destino = listaComo(lista)
			previo.AppendChild(destino)
		}
	}
	lista.RemoveChild(li)
	destino.AppendChild(li)
	alNivel(li)
	tras := destino
	for _, s := range sublistas(li) { // lo que llevaba debajo sigue detrás de él
		li.RemoveChild(s)
		tras = seguir(tras, s)
	}
	if deLista(siguiente) {
		lista.RemoveChild(siguiente)
		seguir(tras, siguiente)
	}
	return true
}

func sacarNivel(li *html.Node) bool {
	lista := li.Parent
	padre := lista.Parent
	tras := lista // detrás de qué va
	if padre != nil && padre.DataAtom == atom.Li {
		tras, padre = padre, padre.Parent
	}
	if !deLista(padre) {
		return false
	}
	debajo := listaComo(lista)
	debajo.Attr = slices.Clone(lista.Attr)
	quitarAtributo(debajo, "start") // el comienzo es de la primera parte
	for _, s := range sublistas(li) {
		li.RemoveChild(s)
		debajo.AppendChild(s)
	}
	for h := li.NextSibling; h != nil; h = li.NextSibling {
		lista.RemoveChild(h)
		debajo.AppendChild(h)
	}
	if vecino(debajo.FirstChild, adelante) != nil {
		li.AppendChild(debajo)
	}
	for h := vecino(lista.NextSibling, adelante); tras != lista && deLista(h); h = vecino(lista.NextSibling, adelante) {
		tras.RemoveChild(h)
		li.AppendChild(h)
	}
	lista.RemoveChild(li)
	padre.InsertBefore(li, tras.NextSibling)
	alNivel(li)
	if vecino(lista.FirstChild, adelante) == nil {
		lista.Parent.RemoveChild(lista)
	}
	return true
}

// ConservaBlancos dice si el bloque guarda sus espacios y tabuladores tal cual.
func (e *Edicion) ConservaBlancos() bool {
	return e.cubre() && strings.HasPrefix(declaracion(e.cont, "white-space"), "pre")
}

func atras(n *html.Node) *html.Node    { return n.PrevSibling }
func adelante(n *html.Node) *html.Node { return n.NextSibling }

// vecino es n o el primero desde él que no son los blancos de entre dos etiquetas.
func vecino(n *html.Node, seguir func(*html.Node) *html.Node) *html.Node {
	for n != nil && n.Type == html.TextNode && strings.TrimSpace(n.Data) == "" {
		n = seguir(n)
	}
	return n
}

// numeracionDebajo es la del nivel de debajo: 1. → a. → i. → 1.
var numeracionDebajo = map[string]string{"": "lower-alpha", "lower-alpha": "lower-roman", "lower-roman": ""}

// listaComo es una lista vacía de la clase de otra, para el nivel de debajo.
func listaComo(lista *html.Node) *html.Node {
	nueva := elemento(lista.Data)
	ponerClase(nueva, claseDeLista(lista))
	if lista.DataAtom == atom.Ol {
		num, ok := numeracionDebajo[declaracion(lista, "list-style-type")]
		if !ok {
			num = numeracionDebajo[""]
		}
		ponerDeclaracion(nueva, "list-style-type", num)
	}
	return nueva
}

// alNivel deja el elemento como los de la lista en la que ha entrado.
func alNivel(li *html.Node) {
	quitarAtributo(li, "value")
	if claseDeLista(li.Parent) != Casillas {
		quitarAtributo(li, "data-checked")
	} else if !tieneAtributo(li, "data-checked") {
		ponerAtributo(li, "data-checked", "0")
	}
}

func sublistas(li *html.Node) []*html.Node {
	var out []*html.Node
	for h := li.FirstChild; h != nil; h = h.NextSibling {
		if deLista(h) {
			out = append(out, h)
		}
	}
	return out
}

// seguir pone la lista s, ya suelta, detrás de tras: en ella, si es de la misma clase. Devuelve la última.
func seguir(tras, s *html.Node) *html.Node {
	if claseDeLista(tras) == claseDeLista(s) {
		moverHijos(s, tras)
		return tras
	}
	tras.Parent.InsertBefore(s, tras.NextSibling)
	return s
}
