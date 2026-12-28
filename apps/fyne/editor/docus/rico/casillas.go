// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rico

import (
	"slices"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// Las listas y sus casillas (`canvas/casillas.ts`): una lista de casillas es una de viñetas con
// dos atributos, `data-checklist` en ella y `data-checked` en cada elemento.

// ClaseDeLista es de viñetas, numerada o de casillas.
type ClaseDeLista int

// Las tres.
const (
	Vinetas ClaseDeLista = iota
	Numerada
	Casillas
)

func (c ClaseDeLista) etiqueta() string {
	if c == Numerada {
		return "ol"
	}
	return "ul"
}

func claseDeLista(l *html.Node) ClaseDeLista {
	switch {
	case l.DataAtom == atom.Ol:
		return Numerada
	case tieneAtributo(l, "data-checklist"):
		return Casillas
	}
	return Vinetas
}

// ponerClase cambia la clase de la lista entera. Los elementos que pasan a casillas nacen sin
// hacer.
func ponerClase(l *html.Node, c ClaseDeLista) {
	l.Data = c.etiqueta()
	l.DataAtom = atom.Lookup([]byte(l.Data))
	if c == Casillas {
		ponerAtributo(l, "data-checklist", "")
	} else {
		quitarAtributo(l, "data-checklist")
	}
	for h := l.FirstChild; h != nil; h = h.NextSibling {
		switch {
		case h.DataAtom != atom.Li:
		case c != Casillas:
			quitarAtributo(h, "data-checked")
		case !tieneAtributo(h, "data-checked"):
			ponerAtributo(h, "data-checked", "0")
		}
	}
}

// ClaseDeLista es la de la lista del bloque; ok es false fuera de una.
func (e *Edicion) ClaseDeLista() (c ClaseDeLista, ok bool) {
	if e.Lista() == "" {
		return Vinetas, false
	}
	return claseDeLista(e.cont.Parent), true
}

// HacerLista mete el párrafo en una lista de esa clase: la que tiene encima, si es de la misma,
// o una nueva. En un elemento de otra lista, cambia la clase de la lista ENTERA.
// ponytail: al pedir viñetas o números un navegador cambiaría solo ese elemento, partiendo la
// lista; aquí se cambia entera, que es lo que casi siempre se quiere y no deja listas de uno solo.
func (e *Edicion) HacerLista(c ClaseDeLista) (Lugar, bool) {
	if e.EnRegion() {
		return e.Lugar, false
	}
	e.celdaAParrafo()
	if !e.cubre() || !partible[e.cont.DataAtom] {
		return e.Lugar, false
	}
	if li := e.cont; li.DataAtom == atom.Li {
		if !deLista(li.Parent) || claseDeLista(li.Parent) == c {
			return e.Lugar, false
		}
		ponerClase(li.Parent, c)
		return e.Lugar, true
	}
	viejo := e.cont
	li := elemento("li")
	heredarMarcador(viejo, li)
	moverHijos(viejo, li)
	if previa := viejo.PrevSibling; previa != nil && previa.Namespace == "" && deLista(previa) && claseDeLista(previa) == c {
		previa.AppendChild(li) // sigue la lista que tiene encima
	} else {
		lista := elemento(c.etiqueta())
		lista.AppendChild(li)
		viejo.Parent.InsertBefore(lista, viejo)
	}
	ponerClase(li.Parent, c)
	viejo.Parent.RemoveChild(viejo)
	return Lugar{cont: li, primero: li.FirstChild, ultimo: li.LastChild}, true
}

// AlternarLista mete el bloque en una lista —de viñetas, o numerada— o lo saca de ella. Las
// casillas cuentan como viñetas, igual que en un navegador.
func (e *Edicion) AlternarLista(ordenada bool) (Lugar, bool) {
	c := Vinetas
	if ordenada {
		c = Numerada
	}
	if !e.EnRegion() && e.Lista() == c.etiqueta() {
		return sacarDeLista(e.cont), true
	}
	return e.HacerLista(c)
}

// Casilla dice si el bloque es un elemento de una lista de casillas, y si está hecho.
func (l Lugar) Casilla() (es, hecha bool) {
	li := l.elementoDeLista()
	if li == nil || !esCasilla(li) {
		return false, false
	}
	return true, atributo(li, "data-checked") == "1"
}

// MarcarCasilla marca o desmarca la del bloque.
func (l Lugar) MarcarCasilla(hecha bool) {
	if es, _ := l.Casilla(); es {
		ponerAtributo(l.elementoDeLista(), "data-checked", map[bool]string{false: "0", true: "1"}[hecha])
	}
}

// EmpezarLista pone el comienzo de una numerada recién hecha, de un solo elemento.
func (l Lugar) EmpezarLista(n string) {
	if li := l.elementoDeLista(); li != nil && li.Parent.DataAtom == atom.Ol && li.PrevSibling == nil && li.NextSibling == nil {
		ponerAtributo(li.Parent, "start", n)
	}
}

// AdmiteAutoformato dice si en esa posición se atienden las marcas de Markdown. No en islas,
// campos, regiones ni tablas (`VEDADO` de autoformato.ts, menos el código, que el folio no edita).
func (e *Edicion) AdmiteAutoformato(pos int) bool {
	vedado := func(n *html.Node) bool {
		return tieneAtributo(n, "data-formfield") || atributo(n, "contenteditable") == "false"
	}
	if e.EnRegion() || slices.ContainsFunc(e.hereda(pos), vedado) {
		return false
	}
	for n := e.cont; n != nil && n.DataAtom != atom.Body; n = n.Parent {
		if vedado(n) || slices.Contains([]atom.Atom{atom.Figure, atom.Nav, atom.Table}, n.DataAtom) {
			return false
		}
	}
	return true
}

// Seguido es lo escrito hasta pos con un mismo formato, que es lo que un navegador guarda en
// un solo nodo de texto.
func (e *Edicion) Seguido(pos int) string {
	pos = min(pos, len(e.runas))
	i := pos
	for i > 0 && e.runas[i-1] != '\n' && e.objeto(i-1) == nil && slices.Equal(e.cadenas[i-1], e.cadenas[pos-1]) {
		i--
	}
	return string(e.runas[i:pos])
}
