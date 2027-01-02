// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rico

import (
	"image/color"
	"slices"
	"strings"
	"unicode/utf8"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
	"golang.org/x/text/language"

	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
)

// Las órdenes de tabla de `canvas/ordenes.ts`: ordenar por una columna, poner la cabecera y
// convertir texto en tabla y tabla en texto. Todas mueven los nodos que hay.

// Combinadas dice si alguna celda abarca varias: con ellas una fila no se puede mover sin
// romper la rejilla.
func (t *Tabla) Combinadas() bool {
	return slices.ContainsFunc(t.Celdas, func(c *Celda) bool { return c.Filas > 1 || c.Cols > 1 })
}

// ConCabecera dice si la primera fila es entera de cabecera.
func (t *Tabla) ConCabecera() bool {
	fs := filasDe(t.nodo)
	return len(fs) > 0 && filaDeCabecera(fs[0])
}

func filaDeCabecera(tr *html.Node) bool {
	cs := celdasDe(tr)
	return len(cs) > 0 && !slices.ContainsFunc(cs, func(c *html.Node) bool { return c.DataAtom != atom.Th })
}

// OrdenarTabla ordena las filas de la tabla de la celda por su columna. Con `cabecera`, la
// primera se queda donde está.
func (d *Documento) OrdenarTabla(c *Celda, desc bool, tipo TipoDeOrden, cabecera bool, idioma language.Tag) (Lugar, bool) {
	if c == nil || c.Tabla.Combinadas() {
		return Lugar{}, false
	}
	var filas []*html.Node
	for i, f := range filasDe(c.Tabla.nodo) {
		// Con un `<thead>` de otro editor, se ordena el cuerpo.
		if f.Parent.DataAtom != atom.Thead && (i > 0 || !cabecera) {
			filas = append(filas, f)
		}
	}
	if len(filas) < 2 || slices.ContainsFunc(filas, func(f *html.Node) bool { return f.Parent != filas[0].Parent }) {
		return Lugar{}, false // con dos cuerpos, no se mezclan
	}
	valores := make([]string, len(filas))
	for i, f := range filas {
		if cs := celdasDe(f); c.Col < len(cs) {
			valores[i] = enUnaLinea(cs[c.Col])
		}
	}
	orden := OrdenDeFilas(valores, tipo, desc, idioma)
	if slices.IsSorted(orden) {
		return Lugar{}, false
	}
	padre, ref := filas[0].Parent, filas[len(filas)-1].NextSibling
	for _, f := range filas {
		padre.RemoveChild(f)
	}
	for _, i := range orden {
		padre.InsertBefore(filas[i], ref)
	}
	repartirEstilo(c.Tabla.nodo)
	return d.primeroDesde(c.nodo)
}

// CabeceraDeTabla hace de cabecera la primera fila de la tabla: sus celdas pasan a `<th>`.
func (d *Documento) CabeceraDeTabla(c *Celda) (Lugar, bool) {
	if c == nil {
		return Lugar{}, false
	}
	fs := filasDe(c.Tabla.nodo)
	if len(fs) == 0 || len(celdasDe(fs[0])) == 0 || filaDeCabecera(fs[0]) {
		return Lugar{}, false
	}
	for _, td := range celdasDe(fs[0]) {
		td.Data, td.DataAtom = "th", atom.Th
	}
	return d.primeroDesde(celdasDe(fs[0])[0])
}

// Separadores son los de «Convertir», por su nombre en la web.
var Separadores = map[string]string{"tab": "\t", "puntoYComa": ";", "coma": ",", "barra": "|"}

// EnParrafos es el valor con el que cada celda va en su párrafo.
const EnParrafos = "parrafo"

// estiloTabulado conserva los tabuladores del párrafo: sin él no se verían.
const estiloTabulado = "white-space:pre-wrap;tab-size:48px"

func plegable(n *html.Node) bool {
	return n.DataAtom == atom.P || n.DataAtom == atom.Div && len(n.Attr) == 0 || n.DataAtom == atom.Blockquote || nivelDe(n) > 0
}

// cabeEnLinea dice si la celda cabe en una línea: textos, y párrafos de una sola línea.
func cabeEnLinea(td *html.Node) bool {
	for h := td.FirstChild; h != nil; h = h.NextSibling {
		if enLinea(h, 0) {
			continue
		}
		if !plegable(h) || !plegadoEnLinea(h) {
			return false
		}
	}
	return true
}

func plegadoEnLinea(n *html.Node) bool {
	for h := n.FirstChild; h != nil; h = h.NextSibling {
		if !enLinea(h, 0) {
			return false
		}
	}
	return true
}

// lineaDeCelda saca los nodos de la celda en una línea: los párrafos se unen con un espacio.
func lineaDeCelda(td *html.Node) []*html.Node {
	var out []*html.Node
	for h := td.FirstChild; h != nil; h = td.FirstChild {
		td.RemoveChild(h)
		if enLinea(h, 0) {
			out = append(out, h)
			continue
		}
		if len(out) > 0 {
			out = append(out, &html.Node{Type: html.TextNode, Data: " "})
		}
		for k := h.FirstChild; k != nil; k = h.FirstChild {
			h.RemoveChild(k)
			out = append(out, k)
		}
	}
	if n := len(out); n > 0 && out[n-1].DataAtom == atom.Br {
		out = out[:n-1]
	}
	return out
}

func parrafoCon(nodos []*html.Node) *html.Node {
	p := elemento("p")
	for _, n := range nodos {
		p.AppendChild(n)
	}
	if p.FirstChild == nil {
		p.AppendChild(elemento("br"))
	}
	return p
}

// TablaATexto deja la tabla de la celda en párrafos: uno por fila, con `sep` entre celdas, o
// con [EnParrafos] uno por celda. Lo que no cabe en una línea —una lista, una figura— va
// siempre por celdas.
func (d *Documento) TablaATexto(c *Celda, sep string) (Lugar, bool) {
	if c == nil || c.Tabla.nodo.Parent == nil {
		return Lugar{}, false
	}
	porCeldas := sep == EnParrafos || slices.ContainsFunc(c.Tabla.Celdas, func(c *Celda) bool { return !cabeEnLinea(c.nodo) })
	if !slices.Contains([]string{"\t", ";", ",", "|"}, sep) {
		sep = "\t"
	}
	var nuevos []*html.Node
	for _, tr := range filasDe(c.Tabla.nodo) {
		if porCeldas {
			for _, td := range celdasDe(tr) {
				nuevos = append(nuevos, bloquesDeCelda(td)...)
			}
			continue
		}
		var nodos []*html.Node
		for i, td := range celdasDe(tr) {
			if i > 0 {
				nodos = append(nodos, &html.Node{Type: html.TextNode, Data: sep})
			}
			linea := lineaDeCelda(td)
			if sep == "\t" {
				juntarBlancos(linea)
			}
			nodos = append(nodos, linea...)
		}
		p := parrafoCon(nodos)
		if sep == "\t" {
			p.Attr = append(p.Attr, html.Attribute{Key: "style", Val: estiloTabulado})
		}
		nuevos = append(nuevos, p)
	}
	if len(nuevos) == 0 {
		nuevos = append(nuevos, parrafoCon(nil))
	}
	tabla := c.Tabla.nodo
	padre := tabla.Parent
	for _, n := range nuevos {
		padre.InsertBefore(n, tabla)
		fundirTextos(n)
	}
	padre.RemoveChild(tabla)
	return d.primeroDesde(nuevos[0])
}

// reBlancos es el blanco que HTML junta al pintar; el espacio duro no es de esos.
var reBlancos = expresion.Perezosa(`[ \t\n\f\r]+`)

// juntarBlancos deja cada racha de blancos del marcado en un espacio: el párrafo tabulado los
// conserva y se verían.
func juntarBlancos(nodos []*html.Node) {
	var ir func(n *html.Node, prof int)
	ir = func(n *html.Node, prof int) {
		if n.Type == html.TextNode {
			n.Data = reBlancos.ReplaceAllString(n.Data, " ")
		}
		for h := n.FirstChild; h != nil && prof <= profundidadMax; h = h.NextSibling {
			ir(h, prof+1)
		}
	}
	for _, n := range nodos {
		ir(n, 0)
	}
}

// bloquesDeCelda saca los bloques de la celda; el texto suelto, en un párrafo.
func bloquesDeCelda(td *html.Node) []*html.Node {
	var out, sueltos []*html.Node
	solo := td.FirstChild == td.LastChild
	volcar := func() {
		if len(sueltos) > 0 {
			out = append(out, parrafoCon(sueltos))
		}
		sueltos = nil
	}
	for h := td.FirstChild; h != nil; h = td.FirstChild {
		td.RemoveChild(h)
		switch {
		case !enLinea(h, 0):
			volcar()
			out = append(out, h)
		case h.DataAtom == atom.Br && solo: // la celda vacía
		case h.Type == html.TextNode && strings.TrimSpace(h.Data) == "" && len(sueltos) == 0:
		default:
			sueltos = append(sueltos, h)
		}
	}
	volcar()
	return out
}

// SeparadorDe es el separador que llevan más líneas: tabulador, punto y coma, barra y coma,
// por ese orden.
func SeparadorDe(lineas []string) string {
	mejor, cuantas := "\t", 0
	for _, s := range []string{"\t", ";", "|", ","} {
		n := 0
		for _, l := range lineas {
			if strings.Contains(l, s) {
				n++
			}
		}
		if n > cuantas {
			mejor, cuantas = s, n
		}
	}
	return mejor
}

// TextoATabla deja los párrafos [desde, hasta] en una tabla: una fila por párrafo y una celda
// por separador ("" es el que más líneas lleven).
func (d *Documento) TextoATabla(bloques []Bloque, desde, hasta int, sep string) (Lugar, bool) {
	es := parrafosHermanos(bloques, desde, hasta)
	if len(es) == 0 {
		return Lugar{}, false
	}
	padre, delante := es[0].cont.Parent, es[0].cont
	switch {
	case padre.DataAtom == atom.Li, deLista(padre) && !esListaEntera(padre, len(es)):
		return Lugar{}, false // una tabla no puede ir entre dos elementos
	case deLista(padre):
		delante = padre
	}
	if !slices.Contains([]string{"\t", ";", ",", "|"}, sep) {
		lineas := make([]string, len(es))
		for i, e := range es {
			lineas[i] = e.Texto()
		}
		sep = SeparadorDe(lineas)
	}
	corte, _ := utf8.DecodeRuneInString(sep)
	filas := make([][][]*html.Node, len(es))
	cols := 0
	for i, e := range es {
		filas[i] = e.partirPor(corte)
		cols = max(cols, len(filas[i]))
	}
	tabla := tablaDe(filas, cols)
	delante.Parent.InsertBefore(tabla, delante)
	if delante == padre {
		padre.Parent.RemoveChild(padre)
	} else {
		for _, e := range es {
			padre.RemoveChild(e.cont)
		}
	}
	if siguienteElemento(tabla) == nil {
		tabla.Parent.InsertBefore(parrafoCon(nil), tabla.NextSibling) // siempre un sitio donde seguir
	}
	return d.primeroDesde(tabla)
}

// parrafosHermanos son los párrafos sueltos de [desde, hasta] que comparten padre.
func parrafosHermanos(bloques []Bloque, desde, hasta int) (es []*Edicion) {
	for i := max(desde, 0); i <= min(hasta, len(bloques)-1); i++ {
		b := bloques[i]
		if b.Celda != nil || b.Recuadro != nil || b.Region != "" || !b.Tipo.EsTexto() || !b.cubre() {
			continue
		}
		if len(es) == 0 || b.cont.Parent == es[0].cont.Parent {
			es = append(es, b.Editar())
		}
	}
	return es
}

// esListaEntera dice si la lista tiene justo n elementos, sin otras dentro.
func esListaEntera(l *html.Node, n int) bool {
	hijos := 0
	for h := l.FirstChild; h != nil; h = h.NextSibling {
		if h.Type == html.ElementNode {
			hijos++
		}
	}
	return hijos == n && len(elementosDe(l, atom.Li)) == n
}

// tablaDe monta la tabla; las filas cortas se completan con celdas vacías.
func tablaDe(filas [][][]*html.Node, cols int) *html.Node {
	tabla, cuerpo := elemento("table"), elemento("tbody")
	tabla.AppendChild(cuerpo)
	for _, f := range filas {
		tr := elemento("tr")
		for c := range cols {
			td := elemento("td")
			if c < len(f) {
				for _, n := range f[c] {
					td.AppendChild(n)
				}
			}
			if td.FirstChild == nil {
				td.AppendChild(elemento("br"))
			}
			tr.AppendChild(td)
		}
		cuerpo.AppendChild(tr)
	}
	return tabla
}

// partirPor parte el bloque por una runa, conservando el formato de cada trozo y sin los
// blancos que había junto al separador.
func (e *Edicion) partirPor(sep rune) [][]*html.Node {
	var out [][]*html.Node
	blanco := func(r rune) bool { return r == ' ' || r == '\t' || r == '\n' }
	ini := 0
	for i := 0; i <= len(e.runas); i++ {
		if i < len(e.runas) && e.runas[i] != sep {
			continue
		}
		a, b := ini, i
		for a < b && blanco(e.runas[a]) {
			a++
		}
		for b > a && blanco(e.runas[b-1]) {
			b--
		}
		out = append(out, construir(duros(e.runas[a:b]), e.cadenas[a:b]))
		ini = i + 1
	}
	return out
}

// # La tabla que trae su propio estilo
//
// Las que salen de un .pptx o un .odp importado (`office/model`) dicen su CSS en cada celda:
// el fondo con `background:#rrggbb`, sus bordes y su relleno. En una caja de Diapos se pinta
// lo que traen; en el folio de Docus manda `editor.css`, como en la web.

// deTablaImportada dice si la propiedad es de las que el importador escribe en el <table> y no
// cambian lo que se edita.
func deTablaImportada(n *html.Node, prop string) bool {
	return prop == "border-collapse" || prop == "font" && declaracion(n, "font") == "inherit"
}

// fondoAbreviado es el fondo de una celda dicho con `background: <color>` y nada más. Si
// también lleva `background-color`, manda el que va después, como en CSS.
func fondoAbreviado(n *html.Node) (color.NRGBA, bool) {
	var fondo color.NRGBA
	vale := false
	for _, d := range declaraciones(atributo(n, "style")) {
		switch strings.ToLower(d[0]) {
		case "background":
			c, ok := colorCSS(d[1])
			if !ok {
				return color.NRGBA{}, false
			}
			fondo, vale = c, true
		case "background-color":
			vale = false
		}
	}
	return fondo, vale
}

// ConSusBordes dice si la tabla trae los suyos (su `border-collapse`): entonces solo se pinta
// lo que diga cada celda.
func (t *Tabla) ConSusBordes() bool { return t != nil && declaracion(t.nodo, "border-collapse") != "" }

// Propia es la caja que dice el `style` de la celda: sus bordes y su relleno. `rellena` dice
// si lleva relleno propio.
func (c *Celda) Propia() (caja Caja, rellena bool) {
	return c.caja(), declaracion(c.nodo, "padding") != ""
}

func (c *Celda) caja() (out Caja) {
	out.leer(atributo(c.nodo, "style"), estiloBase.Tamano)
	return out
}
