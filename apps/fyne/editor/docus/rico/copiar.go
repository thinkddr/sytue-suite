// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rico

import (
	"math"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// # Copiar con formato
//
// Lo contrario de [ReducirPegado], y acaba pasando por él: lo que sale es lo que el folio
// aceptaría si se lo pegaran. Así no se van a otra aplicación las marcas de dentro —el ancla
// de un comentario, quién hizo un cambio y cuándo—, que Word no entiende y no son suyas.

// Fragmento es el HTML de lo que va de la runa `p` del bloque `a` a la `q` del bloque `b`,
// los dos incluidos; vacío si no hay nada que copiar. Dentro de un solo bloque es el texto
// con sus marcas y sin su párrafo: pegarlo en mitad de una frase no la parte.
func (d *Documento) Fragmento(bloques []Bloque, a, p, b, q int) string {
	if a < 0 || b >= len(bloques) || a > b {
		return ""
	}
	c := copiador{primeros: map[*html.Node]trozo{}, vacios: map[*html.Node]bool{}, camino: map[*html.Node]bool{}}
	var comun *html.Node
	for i := a; i <= b; i++ {
		x := bloques[i]
		if x.Region != bloques[a].Region || x.cont == nil {
			continue // el encabezado y el pie no son de la corriente
		}
		desde, hasta := 0, math.MaxInt
		if i == a {
			desde = p
		}
		if i == b {
			hasta = q
		}
		nodos := x.copiado(desde, hasta)
		if a == b {
			f := cuerpo()
			colgar(f, nodos)
			return strings.TrimSuffix(strings.TrimPrefix(reducido(f), "<p>"), "</p>")
		}
		if x.Tipo.EsTexto() && x.Texto() == "" {
			c.vacios[x.cont] = true // el renglón en blanco, que también se copia
		}
		if x.primero != nil {
			c.primeros[x.primero] = trozo{nodos, x.ultimo}
		}
		for n := x.cont; n != nil; n = n.Parent {
			c.camino[n] = true
		}
		comun = ancestroComun(comun, x.cont)
	}
	if comun == nil {
		return ""
	}
	f := cuerpo()
	switch comun = conSuContenedor(comun); comun.DataAtom {
	case atom.Ul, atom.Ol, atom.Table, atom.Blockquote:
		f.AppendChild(c.copia(comun))
	default:
		c.hijos(comun, f)
	}
	return reducido(f)
}

// copiado son los nodos nuevos con las runas [desde, hasta) del bloque, o el bloque entero si
// no es de texto.
func (b Bloque) copiado(desde, hasta int) (nodos []*html.Node) {
	if b.Tipo.EsTexto() {
		e := b.Editar()
		hasta = max(0, min(hasta, e.Largo()))
		desde = max(0, min(desde, hasta))
		return construir(duros(e.runas[desde:hasta]), e.cadenas[desde:hasta])
	}
	for n := b.primero; n != nil; n = n.NextSibling {
		nodos = append(nodos, clonar(n))
		if n == b.ultimo {
			break
		}
	}
	return nodos
}

func reducido(f *html.Node) string { return ReducirPegado((&Documento{raiz: f}).cuerpoHTML()).HTML }

// trozo es lo que se copia de un bloque, en lugar de sus nodos hasta `ultimo`.
type trozo struct {
	nodos  []*html.Node
	ultimo *html.Node
}

type copiador struct {
	primeros map[*html.Node]trozo // por el primer nodo de cada bloque
	vacios   map[*html.Node]bool  // los contenedores de los bloques vacíos
	camino   map[*html.Node]bool  // lo que tiene dentro algo de lo que se copia
}

func (c *copiador) copia(n *html.Node) *html.Node {
	x := elemento(n.Data, n.Attr...)
	x.Namespace = n.Namespace
	c.hijos(n, x)
	return x
}

func (c *copiador) hijos(n, destino *html.Node) {
	for h := n.FirstChild; h != nil; h = h.NextSibling {
		if t, ok := c.primeros[h]; ok {
			colgar(destino, t.nodos)
			for h != t.ultimo && h.NextSibling != nil {
				h = h.NextSibling
			}
			continue
		}
		switch {
		case c.camino[h]:
			destino.AppendChild(c.copia(h))
		case h.DataAtom == atom.Td || h.DataAtom == atom.Th:
			// La celda que se queda fuera va vacía: sin ella, las demás cambiarían de columna.
			destino.AppendChild(elemento(h.Data, h.Attr...))
		}
	}
	if c.vacios[n] && destino.FirstChild == nil {
		destino.AppendChild(elemento("br"))
	}
}

func colgar(destino *html.Node, nodos []*html.Node) {
	for _, n := range nodos {
		destino.AppendChild(n)
	}
}

// conSuContenedor sube de un elemento de lista o de una fila a su lista o su tabla: sueltos no
// se entienden.
func conSuContenedor(n *html.Node) *html.Node {
	for n.Parent != nil && (n.DataAtom == atom.Li || n.DataAtom == atom.Tr ||
		n.DataAtom == atom.Tbody || n.DataAtom == atom.Thead || n.DataAtom == atom.Tfoot) {
		n = n.Parent
	}
	return n
}

// ancestroComun es el elemento más hondo que contiene a los dos; con `a` nil, `b`.
func ancestroComun(a, b *html.Node) *html.Node {
	if a == nil {
		return b
	}
	de := map[*html.Node]bool{}
	for n := a; n != nil; n = n.Parent {
		de[n] = true
	}
	for n := b; n != nil; n = n.Parent {
		if de[n] {
			return n
		}
	}
	return nil
}
