// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rico

import (
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"

	"git.sytue.eu/sytue/one/apps/nucleo/office/papeleria"
)

// Los SOBRES y las HOJAS DE ETIQUETAS (`editor/papeleria.ts` y `canvas/combinacion.ts`): el
// documento es una tabla que dice sus medidas. Lo que mide y lo que hace con ella la combinación es
// de `nucleo/office/papeleria`; aquí, en qué documento está.

// Pieza es el sobre o la hoja de etiquetas que dibuja la tabla; false si es una tabla corriente.
func (t *Tabla) Pieza() (papeleria.Pieza, bool) {
	if t == nil {
		return papeleria.Pieza{}, false
	}
	return papeleria.DeTabla(t.nodo)
}

// Pieza es la del documento, con lo que dice cada etiqueta (o el remite y el destinatario de cada
// sobre): su HTML y su texto, una línea por párrafo.
type Pieza struct {
	papeleria.Pieza
	HTML, Textos []string
	// Gastadas son las etiquetas en blanco con las que empieza la hoja.
	Gastadas int
	tabla    *html.Node
	celdas   []*html.Node
}

// PiezaDe es el sobre o la hoja de etiquetas que es el documento, o nil si no es ninguna.
func (d *Documento) PiezaDe() *Pieza {
	tabla, p, ok := papeleria.En(d.raiz)
	if !ok {
		return nil
	}
	out := &Pieza{Pieza: p, tabla: tabla, celdas: papeleria.Celdas(tabla, p)}
	out.Gastadas = p.Gastadas(out.celdas)
	for _, td := range out.celdas {
		var b strings.Builder
		for h := range td.ChildNodes() {
			escribir(&b, h)
		}
		out.HTML, out.Textos = append(out.HTML, b.String()), append(out.Textos, papeleria.Texto(td))
	}
	return out
}

// Registro es cuál de los del origen le toca a esa celda, contando desde el de la primera: el de su
// etiqueta, sin contar las gastadas, o el de su sobre. 0 si no es de la pieza.
func (p *Pieza) Registro(c *Celda) int {
	switch {
	case p == nil || c == nil || c.Tabla.nodo != p.tabla:
		return 0
	case p.Sobre:
		return c.Fila / 2
	default:
		return max(0, c.Fila*c.Tabla.Cols+c.Col-p.Gastadas)
	}
}

// PonerPieza hace del documento esa pieza, con el HTML de cada celda y en su papel. Se quedan los
// estilos propios, el origen de la combinación y el idioma.
func (d *Documento) PonerPieza(p papeleria.Pieza, celdas []string) {
	idioma := ""
	if pagina := d.PaginaDe(); pagina != nil {
		idioma = pagina.Idioma
	}
	for h := d.raiz.FirstChild; h != nil; {
		sig := h.NextSibling
		if !esOrigen(h) && !esEstilos(h) {
			d.raiz.RemoveChild(h)
		}
		h = sig
	}
	tabla, err := leer(p.Tabla(celdas))
	if err != nil { // no pasa: lo acaba de escribir `Tabla`
		return
	}
	for h := tabla.FirstChild; h != nil; h = tabla.FirstChild {
		tabla.RemoveChild(h)
		d.raiz.AppendChild(h)
	}
	m := p.Margenes()
	pagina := &PaginaDoc{Ancho: px32(p.PapelAncho), Alto: px32(p.PapelAlto), Idioma: idioma}
	for i, v := range m {
		pagina.Margenes[i] = px32(v)
	}
	d.PonerPaginaDoc(pagina)
}

// EnBlanco dice si esa etiqueta no lleva nada.
func (p *Pieza) EnBlanco(i int) bool { return papeleria.EnBlanco(p.celdas[i]) }

func px32(mm float64) float32 { return float32(papeleria.PX(mm)) }

// atributoDePieza dice si a es la marca de una pieza que se sabe dibujar. Con otra, el documento se
// lee: puede ser de una versión más nueva.
func atributoDePieza(n *html.Node, a html.Attribute) bool {
	if n.DataAtom != atom.Table || a.Key != papeleria.Atributo {
		return false
	}
	_, ok := papeleria.Leer(a.Val)
	return ok
}

// dePieza dice si la propiedad es de las que llevan las filas y las celdas de una pieza: salen de sus
// medidas y no se leen de aquí.
func dePieza(n *html.Node, prop string) bool {
	if (n.DataAtom != atom.Tr || prop != "height") && (!esCelda(n) || prop != "box-sizing") {
		return false
	}
	for a := n.Parent; a != nil; a = a.Parent {
		if a.DataAtom == atom.Table {
			return tieneAtributo(a, papeleria.Atributo)
		}
	}
	return false
}
