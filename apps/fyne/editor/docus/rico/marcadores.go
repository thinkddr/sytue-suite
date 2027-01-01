// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rico

import (
	"slices"
	"strconv"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"

	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
)

// Los MARCADORES, los destinos internos y los ENLACES ya puestos: el gemelo de
// `canvas/marcadores.ts` y de los comandos de enlace de `canvas/ordenes.ts`. Un marcador es
// el `id` de su párrafo o título, y un enlace a él, un `<a href="#nombre">` corriente. Los ids
// que pone el propio editor (`h-3` del índice, `cap-2` de una leyenda, las notas) no son
// marcadores de nadie.

var (
	reDelEditor = expresion.Perezosa(`^(?:h|cap|fn|fnref|en|enref)-\d+$`)
	reMarcador  = expresion.Perezosa(`^\p{L}[\p{L}\p{N}_]{0,39}$`)
)

// NombreDeMarcador es el nombre como se guarda («mi punto» → «mi_punto»), o false si no vale.
func NombreDeMarcador(v string) (string, bool) {
	n := strings.Join(strings.Fields(v), "_")
	return n, reMarcador.MatchString(n)
}

func esMarcador(id string) bool { return reMarcador.MatchString(id) && !reDelEditor.MatchString(id) }

// Destino es un punto del documento al que puede apuntar un enlace.
type Destino struct {
	ID    string // "" si el título aún no tiene: se le da al enlazarlo
	Texto string
	Nivel int // 0, un marcador; 1…6, el nivel del título
	nodo  *html.Node
}

var (
	atomosTitulo  = []atom.Atom{atom.H1, atom.H2, atom.H3, atom.H4, atom.H5, atom.H6}
	atomosMarcado = append(slices.Clone(atomosTitulo), atom.P, atom.Li, atom.Blockquote)
)

// recorrerElementos llama a `ver` con cada elemento en orden de documento; si devuelve false,
// no entra en él.
func (d *Documento) recorrerElementos(ver func(n *html.Node) bool) {
	var ir func(n *html.Node, prof int)
	ir = func(n *html.Node, prof int) {
		for h := n.FirstChild; h != nil && prof <= profundidadMax; h = h.NextSibling {
			if h.Type == html.ElementNode && ver(h) {
				ir(h, prof+1)
			}
		}
	}
	ir(d.raiz, 0)
}

// generado dice si n es de los que escribe el editor: el índice y las secciones de notas.
func generado(n *html.Node) bool {
	return n.DataAtom == atom.Nav || n.DataAtom == atom.Section &&
		(tieneAtributo(n, "data-footnotes") || esSeccionFinal(n) || esSeccionIndice(n))
}

func enUnaLinea(n *html.Node) string { return strings.Join(strings.Fields(textoDe(n)), " ") }

// Marcadores son los del documento, en orden.
func (d *Documento) Marcadores() []Destino {
	var out []Destino
	d.recorrerElementos(func(n *html.Node) bool {
		if generado(n) {
			return false
		}
		if id := atributo(n, "id"); slices.Contains(atomosMarcado, n.DataAtom) && esMarcador(id) {
			out = append(out, Destino{ID: id, Texto: enUnaLinea(n), nodo: n})
		}
		return true
	})
	return out
}

// Destinos son los marcadores y, detrás, los títulos con texto.
func (d *Documento) Destinos() []Destino {
	out := d.Marcadores()
	d.recorrerElementos(func(n *html.Node) bool {
		if generado(n) {
			return false
		}
		if slices.Contains(atomosTitulo, n.DataAtom) {
			if t := enUnaLinea(n); t != "" {
				out = append(out, Destino{ID: atributo(n, "id"), Texto: t, Nivel: int(n.Data[1] - '0'), nodo: n})
			}
		}
		return true
	})
	return out
}

// Fijar da al destino su ancla: la que tiene, o el siguiente `h-<n>` libre.
func (d *Documento) Fijar(de Destino) string {
	if id := atributo(de.nodo, "id"); id != "" {
		return id
	}
	usados := d.idsUsados()
	n := 1
	for ; usados["h-"+strconv.Itoa(n)]; n++ {
	}
	ponerAtributo(de.nodo, "id", "h-"+strconv.Itoa(n))
	return "h-" + strconv.Itoa(n)
}

// PosicionDe es el bloque y la posición donde está lo que lleva ese id —un título, un párrafo,
// una nota o un elemento en línea como la llamada de una nota (`fnref-1`)—.
func (d *Documento) PosicionDe(id string) (Lugar, int, bool) {
	n := d.porID(id)
	if n == nil {
		return Lugar{}, 0, false
	}
	bloques := d.Bloques()
	for _, b := range bloques {
		pos := 0
		for _, t := range b.Tramos {
			if t.nodo == n || slices.Contains(t.cadena, n) {
				return b.Lugar, pos, true
			}
			if pos += len([]rune(t.Texto)); t.Salto || t.Objeto != "" {
				pos++
			}
		}
	}
	// Elemento vacío dentro de un bloque de texto (como `<a id="x"></a>` en un `<p>`): su bloque.
	ancla := make(map[*html.Node]int, len(bloques))
	for k, b := range slices.Backward(bloques) {
		a := b.cont
		if a == nil || a.DataAtom == atom.Body || (!b.cubre() && b.primero != nil) {
			a = b.primero
		}
		ancla[a] = k
	}
	if _, ok := ancla[n]; !ok {
		for p := n.Parent; p != nil && p != d.raiz; p = p.Parent {
			if k, ok := ancla[p]; ok && bloques[k].Tipo.EsTexto() {
				return bloques[k].Lugar, 0, true
			}
		}
	}
	l, ok := d.primeroDesde(n)
	return l, 0, ok
}

// LugarDe es dónde está lo que lleva ese id, para llevar allí el cursor.
func (d *Documento) LugarDe(id string) (Lugar, bool) {
	l, _, ok := d.PosicionDe(id)
	return l, ok
}

func (d *Documento) porID(id string) *html.Node {
	var hallado *html.Node
	d.recorrerElementos(func(n *html.Node) bool {
		if hallado == nil && id != "" && atributo(n, "id") == id {
			hallado = n
		}
		return hallado == nil
	})
	return hallado
}

// PonerMarcador es `ponerMarcador`: el nombre, ya saneado, pasa a ser el id del párrafo del
// bloque. Falla si no vale o ya está en uso.
func (d *Documento) PonerMarcador(b Bloque, nombre string) bool {
	n := subirA(b.cont, atomosMarcado...)
	if n == nil || !esMarcador(nombre) || d.porID(nombre) != nil || b.Region != "" || enGenerado(n) {
		return false
	}
	// Ya tenía un id (el del índice, otro marcador): quien apuntaba a él sigue llegando.
	if viejo := atributo(n, "id"); viejo != "" {
		for _, a := range d.apuntanA(viejo) {
			ponerAtributo(a, "href", "#"+nombre)
		}
	}
	ponerAtributo(n, "id", nombre)
	return true
}

func enGenerado(n *html.Node) bool {
	for ; n != nil; n = n.Parent {
		if generado(n) {
			return true
		}
	}
	return false
}

func (d *Documento) apuntanA(id string) []*html.Node {
	return slices.DeleteFunc(elementosDe(d.raiz, atom.A), func(a *html.Node) bool { return atributo(a, "href") != "#"+id })
}

// QuitarMarcador es `quitarMarcador`: quita el marcador y desenlaza lo que apuntaba a él. Un
// título que además está en el índice vuelve a tener un id del editor.
func (d *Documento) QuitarMarcador(nombre string) bool {
	n := d.porID(nombre)
	if n == nil || !esMarcador(nombre) {
		return false
	}
	quien := d.apuntanA(nombre)
	enNav := func(a *html.Node) bool { return subirA(a, atom.Nav) != nil }
	quitarAtributo(n, "id")
	if slices.Contains(atomosTitulo, n.DataAtom) && slices.ContainsFunc(quien, enNav) {
		id := d.Fijar(Destino{nodo: n})
		for _, a := range quien {
			if enNav(a) {
				ponerAtributo(a, "href", "#"+id)
			}
		}
	}
	for _, a := range quien {
		if enNav(a) {
			continue
		}
		padre := a.Parent
		for h := a.FirstChild; h != nil; h = a.FirstChild {
			a.RemoveChild(h)
			padre.InsertBefore(h, a)
		}
		padre.RemoveChild(a)
		fundirTextos(padre)
	}
	return true
}

// ---- los enlaces ----

// enlaceDe es el `<a href>` que envuelve a la runa i, si se puede editar: una referencia
// cruzada se rehace sola y el enlace de vuelta de una nota no es de nadie.
func (e *Edicion) enlaceDe(i int) *html.Node {
	if i < 0 || i >= len(e.cadenas) {
		return nil
	}
	for _, n := range e.cadenas[i] {
		if n.DataAtom == atom.A && atributo(n, "href") != "" && !tieneAtributo(n, "data-xref") && !esVuelta(n) {
			return n
		}
	}
	return nil
}

// Enlace es el enlace del cursor: el tramo que ocupa y su destino. Un mismo enlace partido por
// el formato son varios `<a>` seguidos con el mismo destino: cuentan como uno.
func (e *Edicion) Enlace(pos int) (desde, hasta int, href string, ok bool) {
	i := pos
	if e.enlaceDe(i) == nil {
		i = pos - 1 // justo detrás de la última letra también es el enlace
	}
	a := e.enlaceDe(i)
	if a == nil {
		return 0, 0, "", false
	}
	href = atributo(a, "href")
	igual := func(k int) bool { b := e.enlaceDe(k); return b != nil && atributo(b, "href") == href }
	for desde = i; igual(desde - 1); desde-- {
	}
	for hasta = i + 1; igual(hasta); hasta++ {
	}
	return desde, hasta, href, true
}

// EditarEnlace es `editarEnlace`: cambia el destino del enlace de [desde, hasta). Si enseñaba
// su propia dirección, enseña la nueva. Devuelve dónde acaba.
func (e *Edicion) EditarEnlace(desde, hasta int, href string) int {
	viejo := ""
	if a := e.enlaceDe(desde); a != nil {
		viejo = atributo(a, "href")
	}
	nuevos := map[*html.Node]*html.Node{}
	for i := desde; i < hasta && i < len(e.cadenas); i++ {
		a := e.enlaceDe(i)
		if a == nil {
			continue
		}
		if nuevos[a] == nil {
			b := elemento("a", slices.Clone(a.Attr)...)
			ponerAtributo(b, "href", href)
			nuevos[a] = b
		}
		c := slices.Clone(e.cadenas[i])
		c[slices.Index(c, a)] = nuevos[a]
		e.cadenas[i] = c
	}
	if string(e.runas[desde:hasta]) == viejo && !strings.ContainsRune(viejo, ObjetoRuna) {
		e.Sustituir(desde, hasta, href)
		return desde + len([]rune(href))
	}
	e.reescribir()
	return hasta
}

// QuitarEnlaces es `quitarEnlaces`: desenlaza los enlaces que toca [desde, hasta), enteros, o
// el del cursor. Dice si había alguno.
func (e *Edicion) QuitarEnlaces(desde, hasta int) bool {
	if desde >= hasta {
		var ok bool
		if desde, hasta, _, ok = e.Enlace(desde); !ok {
			return false
		}
	}
	if d, _, _, ok := e.Enlace(desde); ok && e.enlaceDe(desde) != nil {
		desde = d
	}
	if _, h, _, ok := e.Enlace(hasta - 1); ok && e.enlaceDe(hasta-1) != nil {
		hasta = h
	}
	hay := false
	for i := desde; i < hasta && i < len(e.cadenas); i++ {
		if a := e.enlaceDe(i); a != nil {
			e.cadenas[i] = slices.DeleteFunc(slices.Clone(e.cadenas[i]), func(n *html.Node) bool { return n == a })
			hay = true
		}
	}
	if hay {
		e.hayPendiente = false
		e.reescribir()
	}
	return hay
}
