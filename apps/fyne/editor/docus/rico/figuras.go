// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rico

import (
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"

	"git.sytue.eu/sytue/one/apps/nucleo/office/laminas"
)

// Las formas, los gráficos y los diagramas del documento, de `office/laminas`. Como en la web, el
// HTML del folio ES el modelo: cada uno es un `<figure contenteditable="false">` con su
// configuración en `data-*` —la fuente de verdad— y el SVG HORNEADO dentro, que viaja al
// export. Aquí el SVG de dentro no se lee: la figura se pinta desde sus `data-*` y vuelve
// al árbol tal cual. Al insertarla o cambiarla se hornea el mismo SVG que la web.

// Ilustracion es lo que lleva un bloque [Figura]: una forma, un gráfico, un diagrama o
// un bloque atómico de la web (un dibujo o un informe incrustado), uno de los cuatro.
type Ilustracion struct {
	laminas.Lamina
	Atomico *Atomico
	nodo    *html.Node
}

// Clase es la de la figura, la de su `data-*`: "shape", "chart", "smartart", o la del
// bloque atómico ([ClaseDibujo], [ClaseEmbed]).
func (il *Ilustracion) Clase() string {
	switch {
	case il.Grafico != nil:
		return "chart"
	case il.Smart != nil:
		return "smartart"
	case il.Atomico != nil:
		return il.Atomico.Clase
	}
	return "shape"
}

// ClaseDe es la clase del HTML de una figura, el que dan los `HTML` de [laminas].
func ClaseDe(fragmento string) string {
	c, _, _ := strings.Cut(strings.TrimPrefix(fragmento, "<figure data-"), " ")
	return c
}

// esFigura dice si n es la figura de una forma, de un gráfico o de un diagrama, o uno de
// los bloques atómicos de la web ([esAtomico]): todos van como un bloque [Figura] cuyo
// interior vuelve tal cual y no se lee.
func esFigura(n *html.Node) bool {
	return n.Type == html.ElementNode && n.DataAtom == atom.Figure && n.Namespace == "" &&
		(tieneAtributo(n, "data-shape") || tieneAtributo(n, "data-chart") || tieneAtributo(n, "data-smartart")) ||
		esAtomico(n)
}

// entenderFigura: la figura va suelta en el folio o en unas columnas, que es donde la deja
// `insertHTML`; en una lista o una celda se pintaría de otra forma y no se entiende. El
// motivo de un bloque atómico lleva su marca para que la franja diga QUÉ es (un dibujo, un
// informe) y no «parte de su contenido».
func entenderFigura(n *html.Node, motivos map[string]bool) {
	if p := n.Parent; p == nil || p.DataAtom != atom.Body && !esColumnas(p) {
		switch {
		case tieneAtributo(n, marcaDibujo):
			motivos["figure["+marcaDibujo+"] dentro de otro"] = true
		case esAtomico(n):
			motivos["div["+marcaEmbed+"] dentro de otro"] = true
		default:
			motivos["<figure> dentro de otro"] = true
		}
	}
}

func figuraDe(n *html.Node) *Ilustracion {
	if esAtomico(n) {
		return &Ilustracion{Atomico: atomicoDe(n), nodo: n}
	}
	l, _ := laminas.De(n)
	return &Ilustracion{Lamina: l, nodo: n}
}

// PonerFigura cambia la figura por la del HTML dado (el de [laminas.Forma.HTML] o los de los otros):
// el `rebake` de la web, que reescribe sus `data-*` y el SVG.
func (d *Documento) PonerFigura(f *Ilustracion, fragmento string) bool {
	if f == nil || f.nodo == nil || f.nodo.Parent == nil {
		return false
	}
	nodos, err := html.ParseFragment(strings.NewReader(fragmento), cuerpo())
	if err != nil || len(nodos) != 1 || !esFigura(nodos[0]) {
		return false
	}
	f.nodo.Parent.InsertBefore(nodos[0], f.nodo)
	f.nodo.Parent.RemoveChild(f.nodo)
	f.nodo = nodos[0]
	return true
}
