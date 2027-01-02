// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"slices"
	"strconv"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"

	"git.sytue.eu/sytue/one/apps/nucleo/tokens"
)

// Las MARCAS del control de cambios en el HTML de un documento. Hay tres, y las listan y resuelven
// igual este fichero (la app nativa y el servicio) y `trackchanges.ts` (la web), con los mismos
// vectores (`docus-comparar.json`):
//
//   - `<ins|del data-track …>texto</ins|del>`: texto insertado o borrado, la de siempre;
//   - `data-track-nodo="ins|del"` en un elemento: insertado o borrado ENTERO (un párrafo, una fila
//     de una tabla, una imagen), que un `<ins>` no puede envolver;
//   - `data-track-antes="<p …>…</p>"` en un bloque: le ha cambiado el formato, y así era.
//
// Las dos primeras pueden llevar además `data-track-movido` (movido.go).
//
// Las dos últimas las escribe la comparación de documentos (comparar.go), y la segunda también las
// ecuaciones que se ponen, se cambian o se quitan con el control de cambios encendido.
const (
	AtributoTrack      = "data-track"
	AtributoTrackNodo  = "data-track-nodo"
	AtributoTrackAntes = "data-track-antes"
	AtributoTrackColor = "data-track-color"
)

// atributosDeMarca son los que una marca de elemento añade al suyo, y se van con ella.
var atributosDeMarca = []string{AtributoTrackNodo, AtributoTrackAntes, AtributoTrackColor, AtributoTrackMovido, "data-author", "data-author-id", "data-ts"}

// ClaseMarca es qué cuenta una marca.
type ClaseMarca string

// Las tres clases, con el nombre de la web (`TrackedChange.type`).
const (
	MarcaInsercion ClaseMarca = "insert"
	MarcaBorrado   ClaseMarca = "delete"
	MarcaFormato   ClaseMarca = "format"
)

// ClaseDeMarca dice qué marca es n; "" si no es ninguna.
func ClaseDeMarca(n *html.Node) ClaseMarca {
	if n == nil || n.Type != html.ElementNode {
		return ""
	}
	switch {
	case esInsertado(n):
		return MarcaInsercion
	case esBorrado(n):
		return MarcaBorrado
	case attr(n, AtributoTrackAntes) != "":
		return MarcaFormato
	}
	return ""
}

// Marcas son las de un árbol, en orden de documento: el ordinal de cada una es su sitio en la
// lista, el mismo que en la web.
func Marcas(raiz *html.Node) []*html.Node {
	var out []*html.Node
	var ir func(n *html.Node, prof int)
	ir = func(n *html.Node, prof int) {
		for c := n.FirstChild; c != nil && prof <= maxWalkDepth; c = c.NextSibling {
			if ClaseDeMarca(c) != "" {
				out = append(out, c)
			}
			ir(c, prof+1)
		}
	}
	ir(raiz, 0)
	return out
}

// ResolverMarca acepta o rechaza una. Aceptar deja lo insertado y lo de ahora, y quita lo borrado;
// rechazar, lo contrario. Una marca que ya no está en el árbol (iba dentro de otra) no hace nada, y las de
// algo que se ha movido se resuelven juntas (movido.go).
func ResolverMarca(n *html.Node, aceptar bool) {
	for _, m := range mitadesDe(n) {
		resolverMarca(m, aceptar)
	}
}

func resolverMarca(n *html.Node, aceptar bool) {
	if n.Parent == nil {
		return
	}
	switch clase := ClaseDeMarca(n); {
	case clase == "":
	case clase == MarcaFormato:
		antes := attr(n, AtributoTrackAntes)
		quitarAtributos(n, atributosDeMarca)
		if !aceptar {
			reponerFormato(n, antes)
		}
	case aceptar != (clase == MarcaInsercion):
		padre := n.Parent
		padre.RemoveChild(n)
		podar(padre)
	case hasAttr(n, AtributoTrackNodo):
		quitarAtributos(n, atributosDeMarca)
	default:
		desenvolver(n)
	}
}

// podar quita los elementos de formato que se quedan vacíos al irse lo que envolvían, y la lista o
// la tabla que se queda sin su último elemento.
func podar(n *html.Node) {
	for n.Parent != nil && n.Type == html.ElementNode && vacio(n) {
		padre := n.Parent
		padre.RemoveChild(n)
		n = padre
	}
}

// contenedores son los elementos que no son nada sin los suyos.
var contenedores = map[atom.Atom]bool{atom.Ul: true, atom.Ol: true, atom.Table: true, atom.Thead: true, atom.Tbody: true, atom.Tfoot: true}

func vacio(n *html.Node) bool {
	if !contenedores[n.DataAtom] {
		return n.FirstChild == nil && !esBloqueHTML(n)
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if c.Type != html.TextNode || strings.TrimSpace(c.Data) != "" {
			return false
		}
	}
	return true
}

// reponerFormato deja el bloque como dice `antes`, con el formato de cada tramo y con lo que se haya
// insertado o borrado desde entonces, que sigue marcado. Si el texto ya es otro sin marcas que lo
// digan, vuelve solo el formato del bloque.
func reponerFormato(n *html.Node, antes string) {
	viejo := BloqueDe(antes, n.Parent)
	if viejo == nil {
		return
	}
	if viejo.FirstChild == nil || !conFormatoDe(viejo, n) {
		for viejo.FirstChild != nil {
			viejo.RemoveChild(viejo.FirstChild)
		}
		for c := n.FirstChild; c != nil; c = n.FirstChild {
			n.RemoveChild(c)
			viejo.AppendChild(c)
		}
	}
	n.Parent.InsertBefore(viejo, n)
	n.Parent.RemoveChild(n)
}

// BloqueDe es el único elemento de ese HTML, ya saneado: sale de un atributo de un documento
// compartido. `padre` es donde va: un `<li>` o un `<tr>` sueltos solo se leen dentro del suyo.
func BloqueDe(s string, padre *html.Node) *html.Node {
	contexto := &html.Node{Type: html.ElementNode, DataAtom: atom.Body, Data: "body"}
	if padre != nil && padre.Type == html.ElementNode && padre.DataAtom != 0 {
		contexto = &html.Node{Type: html.ElementNode, DataAtom: padre.DataAtom, Data: padre.Data}
	}
	nodos, err := html.ParseFragment(strings.NewReader(SanearHTML(s)), contexto)
	if err != nil || len(nodos) != 1 || nodos[0].Type != html.ElementNode {
		return nil
	}
	quitarAtributos(nodos[0], atributosDeMarca) // una marca no trae otra dentro
	return nodos[0]
}

func quitarAtributos(n *html.Node, claves []string) {
	n.Attr = slices.DeleteFunc(slices.Clone(n.Attr), func(a html.Attribute) bool {
		return a.Namespace == "" && slices.Contains(claves, a.Key)
	})
}

// desenvolver deja los hijos de n en su sitio.
func desenvolver(n *html.Node) {
	for c := n.FirstChild; c != nil; c = n.FirstChild {
		n.RemoveChild(c)
		n.Parent.InsertBefore(c, n)
	}
	n.Parent.RemoveChild(n)
}

// AutorDeMarcas es de quién son las marcas que se escriben, y cuándo.
type AutorDeMarcas struct {
	Nombre, ID string
	TS         int64 // milisegundos
}

// enTexto son los atributos de `trackAttrs`, los de un `<ins>` o un `<del>`.
func (a AutorDeMarcas) enTexto() []html.Attribute {
	return append(append([]html.Attribute{{Key: AtributoTrack}}, a.autoria()...),
		html.Attribute{Key: "style", Val: "--sytue-track:var(--sytue-" + tokens.Persona(a.ID) + ")"})
}

// MarcarNodo marca n como insertado («ins») o borrado («del») entero (`marcarNodo` de trackchanges.ts).
func (a AutorDeMarcas) MarcarNodo(n *html.Node, tipo string) {
	quitarAtributos(n, atributosDeMarca)
	n.Attr = append(n.Attr, a.enNodo(AtributoTrackNodo, tipo)...)
}

// enNodo son los de una marca de elemento, cuyo `style` es suyo: el color va en su atributo.
func (a AutorDeMarcas) enNodo(clave, valor string) []html.Attribute {
	return append(append([]html.Attribute{{Key: clave, Val: valor}}, a.autoria()...),
		html.Attribute{Key: AtributoTrackColor, Val: strings.TrimPrefix(tokens.Persona(a.ID), "avatar-")})
}

// revisionDeNodo es la marca de elemento entero de n, para exportarlo; nil si no lleva ninguna.
func revisionDeNodo(n *html.Node) *xtrack {
	kind := attr(n, AtributoTrackNodo)
	if kind != "ins" && kind != "del" {
		return nil
	}
	ts, _ := strconv.ParseInt(attr(n, "data-ts"), 10, 64)
	return &xtrack{kind: kind, author: attr(n, "data-author"), ts: ts, movido: attr(n, AtributoTrackMovido)}
}

// atributosDeRevision son los de un elemento que un fichero importado trae insertado o borrado
// entero, con el autor y el color de [trackOpen]; "" si no lo trae.
func atributosDeRevision(t *xtrack) string {
	if t == nil {
		return ""
	}
	return " " + AtributoTrackNodo + `="` + t.kind + `"` + autoriaDeRevision(t) +
		" " + AtributoTrackColor + `="` + strconv.Itoa(colorDeAutor(t.author)) + `"`
}

func (a AutorDeMarcas) autoria() []html.Attribute {
	return []html.Attribute{
		{Key: "data-author", Val: a.Nombre},
		{Key: "data-author-id", Val: a.ID},
		{Key: "data-ts", Val: strconv.FormatInt(a.TS, 10)},
	}
}
