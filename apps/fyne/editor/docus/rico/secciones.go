// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rico

import (
	"slices"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// Las SECCIONES del esquema (`moverSeccion` de `canvas/ordenes.ts`): un título y lo que cuelga
// de él hasta el siguiente de su nivel o más alto, entre sus hermanos. Mover una es cambiarla
// por la de al lado, y siempre se MUEVEN los nodos que ya hay: un título dentro de una tabla o
// de unas columnas solo se mueve dentro de su celda o de su columna.

// titulosDe son los títulos del autor, en orden: los del índice y del esquema.
func (d *Documento) titulosDe() []*html.Node {
	var out []*html.Node
	d.recorrerElementos(func(n *html.Node) bool {
		if n.DataAtom == atom.Nav || esSeccionIndice(n) || esSeccionBib(n) {
			return false
		}
		if slices.Contains(atomosTitulo, n.DataAtom) {
			out = append(out, n)
		}
		return true
	})
	return out
}

// Seccion es un título del esquema: su nivel, su texto, dónde está y si se puede cambiar por
// la de arriba o la de abajo.
type Seccion struct {
	Nivel      int
	Texto      string
	Lugar      Lugar
	Sube, Baja bool
}

// Clave la distingue de las demás mientras el documento no se vuelva a leer: sigue siendo la
// misma aunque se edite su texto o se mueva.
func (s Seccion) Clave() any { return s.Lugar.cont }

// Secciones son las del documento. El índice de cada una es el `n` de [Documento.MoverSeccion].
func (d *Documento) Secciones() []Seccion {
	ts := d.titulosDe()
	out := make([]Seccion, len(ts))
	for i, t := range ts {
		out[i] = Seccion{
			Nivel: nivelDe(t), Texto: enUnaLinea(t), Lugar: Lugar{cont: t, primero: t.FirstChild, ultimo: t.LastChild},
			Sube: vecinaDe(t, true) != nil, Baja: vecinaDe(t, false) != nil,
		}
	}
	return out
}

func nivelDe(n *html.Node) int {
	if n != nil && slices.Contains(atomosTitulo, n.DataAtom) {
		return int(n.Data[1] - '0')
	}
	return 0
}

// cierra dice si n acaba una sección de ese nivel: otro título de su nivel o más alto, o lo
// que cierra el documento y no es de ninguna sección (el pie, las notas, los índices).
func cierra(n *html.Node, nivel int) bool {
	v := nivelDe(n)
	return v > 0 && v <= nivel || regionDe(n) != "" || capaDecorativa(n) || n.DataAtom == atom.Script ||
		n.DataAtom == atom.Section && (tieneAtributo(n, "data-footnotes") || esSeccionFinal(n) || esSeccionIndice(n) || esSeccionBib(n))
}

// finDeSeccion es lo primero que ya no es de la sección de `titulo`; nil, el final.
func finDeSeccion(titulo *html.Node) *html.Node {
	nivel := nivelDe(titulo)
	n := titulo.NextSibling
	for n != nil && !cierra(n, nivel) {
		n = n.NextSibling
	}
	return n
}

// vecinaDe es la sección de al lado con la que se puede cambiar: la hermana del mismo nivel.
func vecinaDe(titulo *html.Node, arriba bool) *html.Node {
	nivel := nivelDe(titulo)
	if !arriba {
		if fin := finDeSeccion(titulo); nivelDe(fin) == nivel {
			return fin
		}
		return nil
	}
	for n := titulo.PrevSibling; n != nil; n = n.PrevSibling {
		if cierra(n, nivel) {
			if nivelDe(n) == nivel {
				return n
			}
			return nil
		}
	}
	return nil
}

// MoverSeccion cambia la sección n-ésima por la de arriba o la de abajo y devuelve el lugar de
// su título.
func (d *Documento) MoverSeccion(n int, arriba bool) (Lugar, bool) {
	ts := d.titulosDe()
	if n < 0 || n >= len(ts) {
		return Lugar{}, false
	}
	titulo := ts[n]
	vecina := vecinaDe(titulo, arriba)
	if vecina == nil {
		return Lugar{}, false
	}
	// Subir es bajar la de arriba: siempre se mueve la primera detrás de la segunda.
	primera, segunda := titulo, vecina
	if arriba {
		primera, segunda = vecina, titulo
	}
	donde, padre := finDeSeccion(segunda), primera.Parent
	for h := primera; h != segunda; {
		sig := h.NextSibling
		padre.RemoveChild(h)
		padre.InsertBefore(h, donde)
		h = sig
	}
	return Lugar{cont: titulo, primero: titulo.FirstChild, ultimo: titulo.LastChild}, true
}
