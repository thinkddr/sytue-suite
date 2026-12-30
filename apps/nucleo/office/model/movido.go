// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"encoding/xml"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// Lo MOVIDO: lo que sale de un sitio y entra en otro. Son las dos marcas de siempre, el borrado donde
// estaba y la inserción donde está, con el mismo `data-track-movido`: así se listan, se pintan y viajan
// como tales, y aceptar o rechazar una resuelve las dos. Varias marcas seguidas que se han movido juntas
// llevan el mismo. En Word es un w:moveFrom y un w:moveTo con el mismo nombre; en ODF no hay nada
// parecido, y salen como un borrado y una inserción.

// AtributoTrackMovido enlaza las marcas de algo que ha cambiado de sitio.
const AtributoTrackMovido = "data-track-movido"

// mitadesDe son todas las marcas del árbol de n que se han movido con ella, ella incluida.
func mitadesDe(n *html.Node) []*html.Node {
	id := attr(n, AtributoTrackMovido)
	if id == "" {
		return []*html.Node{n}
	}
	raiz := n
	for raiz.Parent != nil {
		raiz = raiz.Parent
	}
	return slices.DeleteFunc(Marcas(raiz), func(m *html.Node) bool { return attr(m, AtributoTrackMovido) != id })
}

// soltarMovidos quita el enlace a lo movido que ya no tiene su otra mitad: es solo lo que ha salido o lo
// que ha entrado.
func soltarMovidos(nodos []*html.Node) {
	hay := map[string]map[ClaseMarca]bool{}
	var marcas []*html.Node
	for _, n := range nodos {
		if hasAttr(n, AtributoTrackMovido) {
			marcas = append(marcas, n)
		}
		marcas = append(marcas, conAtributo(n, AtributoTrackMovido)...)
	}
	for _, m := range marcas {
		id := attr(m, AtributoTrackMovido)
		if hay[id] == nil {
			hay[id] = map[ClaseMarca]bool{}
		}
		hay[id][ClaseDeMarca(m)] = true
	}
	for _, m := range marcas {
		if id := attr(m, AtributoTrackMovido); id == "" || !hay[id][MarcaInsercion] || !hay[id][MarcaBorrado] {
			quitarAtributos(m, []string{AtributoTrackMovido})
		}
	}
}

// movibles son los bloques que se reconocen movidos. Una fila o una celda suelta no: lo que se repite en
// una tabla son sus datos.
var movibles = map[atom.Atom]bool{
	atom.P: true, atom.H1: true, atom.H2: true, atom.H3: true, atom.H4: true, atom.H5: true, atom.H6: true,
	atom.Li: true, atom.Ul: true, atom.Ol: true, atom.Blockquote: true, atom.Pre: true, atom.Table: true,
}

// palabrasMovidas es lo menos que ha de decir un bloque para darlo por movido: dos «Firma» en sitios
// distintos son dos firmas.
const palabrasMovidas = 3

// enlazarMovidos reconoce, entre los bloques que la comparación ha dado por borrados y por insertados, los
// que son el mismo en otro sitio.
func enlazarMovidos(raiz *html.Node) {
	var salen []*html.Node
	entran := map[string][]*html.Node{}
	for _, m := range Marcas(raiz) {
		palabras := strings.Fields(nodeText(m))
		if !hasAttr(m, AtributoTrackNodo) || !movibles[m.DataAtom] || len(palabras) < palabrasMovidas {
			continue
		}
		if ClaseDeMarca(m) == MarcaBorrado {
			salen = append(salen, m)
		} else {
			clave := strings.Join(palabras, " ")
			entran[clave] = append(entran[clave], m)
		}
	}
	var antesSale, antesEntra *html.Node
	grupo := 0
	for _, sale := range salen {
		clave := strings.Join(strings.Fields(nodeText(sale)), " ")
		if len(entran[clave]) == 0 {
			continue
		}
		entra := entran[clave][0]
		entran[clave] = entran[clave][1:]
		if antesSale == nil || hermanoAntes(sale) != antesSale || hermanoAntes(entra) != antesEntra {
			grupo++
		}
		id := html.Attribute{Key: AtributoTrackMovido, Val: "m" + strconv.Itoa(grupo)}
		sale.Attr, entra.Attr = append(sale.Attr, id), append(entra.Attr, id)
		antesSale, antesEntra = sale, entra
	}
}

// hermanoAntes es el elemento de justo antes, si no hay texto por medio.
func hermanoAntes(n *html.Node) *html.Node {
	p := n.PrevSibling
	for p != nil && p.Type == html.TextNode && strings.TrimSpace(p.Data) == "" {
		p = p.PrevSibling
	}
	return p
}

// ---- .docx ----

// movidoSinNombre es el de una revisión movida mientras no se sabe cuál: el w:moveFrom de la marca de un
// párrafo va antes que el tramo que lo nombra.
const movidoSinNombre = "?"

// nombresMovidos es el nombre de lo que se está leyendo movido: el de lo que sale («del») y el de lo que
// entra («ins»), según el último w:moveFromRangeStart y el último w:moveToRangeStart.
type nombresMovidos map[string]string

// leer apunta el principio o el final de un rango movido; false si el elemento es otro.
func (r *nombresMovidos) leer(t xml.StartElement) bool {
	var kind, nombre string
	switch t.Name.Local {
	case "moveFromRangeStart":
		kind, nombre = "del", attrLocal(t, "name")
	case "moveToRangeStart":
		kind, nombre = "ins", attrLocal(t, "name")
	case "moveFromRangeEnd":
		kind = "del"
	case "moveToRangeEnd":
		kind = "ins"
	default:
		return false
	}
	if *r == nil {
		*r = nombresMovidos{}
	}
	if i := strings.LastIndexByte(nombre, '_'); i > 0 { // el trozo de un mismo movimiento (rangoMovido)
		if _, err := strconv.Atoi(nombre[i+1:]); err == nil {
			nombre = nombre[:i]
		}
	}
	(*r)[kind] = nombre
	return true
}

// nombrar pone a una revisión movida el nombre de su movimiento. Fuera de un rango no tiene, y es una
// inserción o un borrado.
func (r nombresMovidos) nombrar(t *xtrack) *xtrack {
	if t != nil && t.movido == movidoSinNombre {
		t.movido = r[t.kind]
	}
	return t
}

// elementoDocx es el nombre del elemento de Word de una revisión, sin prefijo.
func (t *xtrack) elementoDocx() string {
	if t.movido != "" {
		return map[string]string{"ins": "moveTo", "del": "moveFrom"}[t.kind]
	}
	return t.kind
}

// rangoMovido es el movimiento abierto mientras se escriben los tramos de un párrafo.
type rangoMovido struct{ elemento, nombre, id string }

// enMovido abre el rango del movimiento de t y cierra el que hubiera; con nil, solo cierra. Word los
// empareja por el nombre, que no se puede repetir: los trozos de uno que va en varios párrafos se
// numeran, y salen los mismos y en el mismo orden de un lado y del otro.
func (w *docxWriter) enMovido(t *xtrack) {
	elemento, nombre := "", ""
	if t != nil && t.movido != "" {
		elemento, nombre = t.elementoDocx(), t.movido
	}
	if w.movido.elemento == elemento && w.movido.nombre == nombre {
		return
	}
	if w.movido.elemento != "" {
		w.body.WriteString(`<w:` + w.movido.elemento + `RangeEnd w:id="` + w.movido.id + `"/>`)
	}
	w.movido = rangoMovido{elemento: elemento, nombre: nombre}
	if elemento == "" {
		return
	}
	if w.nMovidos == nil {
		w.nMovidos = map[string]int{}
	}
	w.nMovidos[elemento+nombre]++
	if k := w.nMovidos[elemento+nombre]; k > 1 {
		nombre += "_" + strconv.Itoa(k)
	}
	abre := w.revisionOpen(&xtrack{kind: elemento + "RangeStart", author: t.author, ts: t.ts})
	w.movido.id = strconv.Itoa(1000 + w.nRev)
	w.body.WriteString(strings.TrimSuffix(abre, ">") + ` w:name="` + xmlEscape(nombre) + `"/>`)
}
