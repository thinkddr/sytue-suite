// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rico

import (
	"slices"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// Las SECCIONES PROTEGIDAS (`canvas/seccionesProtegidas.ts`): un `<section data-sytue-seccion>`
// alrededor de unos bloques que solo cambian su propietario y quienes figuran en él. La regla la
// cumple el servidor (`nucleo/office/model/proteccion_secciones.go`); aquí se leen, se ponen y
// se quitan con el mismo marcado.
const (
	atrProtegida = "data-sytue-seccion"
	atrPuede     = "data-sytue-puede"
	atrGrupos    = "data-sytue-grupos"
)

// Protegida es una de esas secciones: quiénes pueden cambiarla, por su `sub`, y qué grupos.
type Protegida struct {
	ID               string
	Personas, Grupos []string
	nodo             *html.Node
}

func esProtegida(n *html.Node) bool {
	return n != nil && n.DataAtom == atom.Section && n.Namespace == "" && tieneAtributo(n, atrProtegida)
}

func protegidaDe(n *html.Node) *Protegida {
	return &Protegida{
		ID: atributo(n, atrProtegida), Personas: strings.Fields(atributo(n, atrPuede)), Grupos: strings.Fields(atributo(n, atrGrupos)),
		nodo: n,
	}
}

// HTML es la sección entera, con su marcado.
func (p *Protegida) HTML() string {
	var b strings.Builder
	escribir(&b, p.nodo)
	return b.String()
}

// entenderProtegida: va en el folio o en unas columnas, nunca dentro de otra.
func entenderProtegida(n *html.Node, motivos map[string]bool) {
	if n.Parent == nil || n.Parent.DataAtom != atom.Body && !esColumnas(n.Parent) {
		motivos["<section> dentro de otro"] = true
	}
	for _, a := range n.Attr {
		if atributoDeMarca(n, a, motivos) {
			continue
		}
		if a.Namespace != "" || a.Key != atrProtegida && a.Key != atrPuede && a.Key != atrGrupos {
			motivos["section["+a.Key+"]"] = true
		}
	}
}

// Protegidas son las del documento, en orden.
func (d *Documento) Protegidas() []*Protegida {
	var out []*Protegida
	d.recorrerElementos(func(n *html.Node) bool {
		if esProtegida(n) {
			out = append(out, protegidaDe(n))
		}
		return !esProtegida(n)
	})
	return out
}

// Proteger envuelve en una sección los bloques [i, j], subiendo a los hijos del folio que tocan.
// No puede ser si incluyen otra, unas notas, un índice, o el encabezado o el pie.
func (d *Documento) Proteger(bloques []Bloque, i, j int, p Protegida) (Lugar, bool) {
	a, z := d.hijosDelFolio(bloques, i, j)
	if a == nil {
		return Lugar{}, false
	}
	fin := z.NextSibling
	for h := a; h != fin; h = h.NextSibling {
		if h.DataAtom == atom.Section || h.DataAtom == atom.Nav || h.DataAtom == atom.Script || regionDe(h) != "" || tieneMarcaDeHoja(h) || capaDecorativa(h) || contieneProtegida(h) {
			return Lugar{}, false
		}
	}
	s := elemento("section", html.Attribute{Key: atrProtegida, Val: p.ID})
	d.raiz.InsertBefore(s, a)
	for h := a; h != fin; {
		sig := h.NextSibling
		d.raiz.RemoveChild(h)
		s.AppendChild(h)
		h = sig
	}
	d.Permitir(&Protegida{nodo: s}, p.Personas, p.Grupos)
	return d.primeroDesde(s)
}

func contieneProtegida(n *html.Node) bool {
	for h := n.FirstChild; h != nil; h = h.NextSibling {
		if esProtegida(h) || contieneProtegida(h) {
			return true
		}
	}
	return false
}

// Permitir cambia quiénes pueden editar una sección.
func (d *Documento) Permitir(p *Protegida, personas, grupos []string) {
	for clave, ids := range map[string][]string{atrPuede: personas, atrGrupos: grupos} {
		if len(ids) == 0 {
			quitarAtributo(p.nodo, clave)
		} else {
			ponerAtributo(p.nodo, clave, strings.Join(ids, " "))
		}
	}
	// El orden de la web: primero la sección, luego las personas y luego los grupos.
	orden := []string{atrProtegida, atrPuede, atrGrupos}
	slices.SortStableFunc(p.nodo.Attr, func(a, b html.Attribute) int {
		return slices.Index(orden, a.Key) - slices.Index(orden, b.Key)
	})
}

// Desproteger quita la sección y deja sus bloques donde están.
func (d *Documento) Desproteger(p *Protegida) (Lugar, bool) {
	padre, primero := p.nodo.Parent, p.nodo.FirstChild
	if padre == nil {
		return Lugar{}, false
	}
	for h := primero; h != nil; h = p.nodo.FirstChild {
		p.nodo.RemoveChild(h)
		padre.InsertBefore(h, p.nodo)
	}
	padre.RemoveChild(p.nodo)
	if primero == nil {
		return Lugar{}, true
	}
	l, _ := d.primeroDesde(primero)
	return l, true
}
