// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"cmp"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"

	"git.sytue.eu/sytue/one/apps/nucleo/notes/model"
)

// QUÉ ES DECIR LO MISMO.
//
// `Fiel` compara la nota con lo que esta vista volvería a escribir. Comparar las cadenas es
// pedir de más: el navegador escribe lo mismo de muchas maneras —`<b>uno <i>dos</i></b>` o
// `<b>uno </b><b><i>dos</i></b>`, `<b><br></b>` o `<br>`, un `<div>` de más alrededor de
// todo—, y una nota de la web con cualquiera de ellas se abría aquí en solo lectura.
//
// Lo que se compara es lo que la nota DICE: sus líneas, dentro de qué van (cita, lista y
// nivel, panel, celda…), cómo se alinean y, letra a letra, su formato. Este lector es otro,
// aparte del de `documento.go`, para que lo que a aquel se le escape salga aquí; y lo que no
// conoce —una etiqueta, un atributo, una declaración de `style`— lo escribe tal cual, así que
// perderlo se nota.

// diceLoMismoHTML dice si dos cuerpos son la misma nota.
func diceLoMismoHTML(a, b string) bool {
	return normalizar(a) == normalizar(b) || slices.Equal(significado(a), significado(b))
}

// significado es la nota línea a línea, para comparar.
func significado(fuente string) []string {
	nodos, err := fragmento(fuente)
	if err != nil {
		return []string{fuente}
	}
	s := &lectorSignificado{}
	for _, n := range nodos {
		s.nodo(n, contextoSignificado{})
	}
	s.linea(contextoSignificado{})
	return s.out
}

// contextoSignificado es lo que un nodo hereda de los que lo envuelven.
type contextoSignificado struct {
	alinear string
	// li es el elemento de lista en que se está, por su orden en la nota (0: ninguno), nivel
	// el de su lista y lista cómo es (`ul`, `ol`, decisiones).
	li, nivel int
	lista     string
	pre       bool
	// Lo que se le pone al texto.
	marcas                      string
	color, fondo, fuente, talla string
	enlace, suelto              string
	// pieza es la etiqueta de estado o la fecha en que se está.
	pieza *html.Node
}

// trozoSignificado es un texto con su formato, o un salto de línea.
type trozoSignificado struct {
	texto, formato string
	salto          bool
}

type lectorSignificado struct {
	out    []string
	trozos []trozoSignificado
	lis    int
	// piezas son las etiquetas de estado y las fechas con texto, por su orden.
	piezas map[*html.Node]int
}

// linea remata la línea en curso: la escribe, una por cada salto. El último salto de un bloque
// no se ve, y un blanco al principio o al final tampoco.
func (s *lectorSignificado) linea(c contextoSignificado) {
	ts := s.trozos
	s.trozos = nil
	if len(ts) == 0 {
		return
	}
	if ts[len(ts)-1].salto {
		ts = ts[:len(ts)-1]
	}
	donde := "L" + strconv.Itoa(c.li) + "|" + cmp.Or(c.alinear, "left") + "|"
	var b strings.Builder
	fin := func(una []trozoSignificado) {
		b.Reset()
		if !c.pre {
			una = sinBlancoAlrededor(una)
		}
		formato := ""
		for i, t := range una {
			if i == 0 || t.formato != formato {
				formato = t.formato
				b.WriteString("{" + formato + "}")
			}
			b.WriteString(t.texto)
		}
		s.out = append(s.out, donde+b.String())
	}
	desde := 0
	for i, t := range ts {
		if t.salto {
			fin(ts[desde:i])
			desde = i + 1
		}
	}
	if len(ts) > 0 && desde == len(ts) {
		fin(nil)
		return
	}
	if una := ts[desde:]; len(una) > 0 || len(ts) == 0 {
		if len(ts) > 0 && !c.pre && desde == 0 && len(sinBlancoAlrededor(una)) == 0 {
			return // solo el blanco entre dos elementos
		}
		fin(una)
	}
}

const blancos = " \t\n\r\f"

// blancoHTML dice si un texto es el blanco entre etiquetas. Un `&nbsp;` no lo es.
func blancoHTML(s string) bool { return strings.Trim(s, blancos) == "" }

func sinBlancoAlrededor(ts []trozoSignificado) []trozoSignificado {
	ts = slices.Clone(ts)
	for len(ts) > 0 {
		if ts[0].texto = strings.TrimLeft(ts[0].texto, blancos); ts[0].texto != "" {
			break
		}
		ts = ts[1:]
	}
	for n := len(ts); n > 0; n = len(ts) {
		if ts[n-1].texto = strings.TrimRight(ts[n-1].texto, blancos); ts[n-1].texto != "" {
			break
		}
		ts = ts[:n-1]
	}
	return ts
}

func (s *lectorSignificado) texto(t string, c contextoSignificado) {
	if c.pieza != nil && t != "" {
		if s.piezas[c.pieza] == 0 {
			if s.piezas == nil {
				s.piezas = map[*html.Node]int{}
			}
			s.piezas[c.pieza] = len(s.piezas) + 1
		}
		c.suelto += "#" + strconv.Itoa(s.piezas[c.pieza])
	}
	s.trozos = append(s.trozos, trozoSignificado{texto: t, formato: c.formato()})
}

func (c contextoSignificado) formato() string {
	ms := strings.Fields(c.marcas)
	fondo := c.fondo
	if i, j := slices.Index(ms, "mark"), slices.Index(ms, "fondo"); i >= 0 && j >= 0 {
		// Los dos pintan el fondo, y se ve el de dentro.
		if j > i {
			ms = slices.Delete(ms, i, i+1)
		} else {
			fondo = ""
		}
	}
	ms = slices.DeleteFunc(ms, func(m string) bool { return m == "fondo" })
	slices.Sort(ms)
	return strings.Join([]string{
		strings.Join(slices.Compact(ms), " "), c.color, fondo, c.fuente, c.talla, c.enlace, c.suelto,
	}, "\x00")
}

func (c *contextoSignificado) marcar(m string) {
	ms := slices.DeleteFunc(strings.Fields(c.marcas), func(x string) bool { return x == m })
	c.marcas = strings.Join(append(ms, m), " ")
}

// estilo reparte un `style`: lo que se conoce, a su sitio; lo demás vuelve tal cual.
func (c *contextoSignificado) estilo(st string, bloque bool) (resto string) {
	for decl := range strings.SplitSeq(st, ";") {
		prop, valor, ok := strings.Cut(decl, ":")
		prop, valor = strings.TrimSpace(prop), strings.TrimSpace(valor)
		switch {
		case !ok:
		case prop == "text-align":
			if bloque { // en un `<span>` no hace nada
				c.alinear = valor
			}
		case prop == "color":
			c.color = valor
		case prop == "background-color" && !bloque:
			c.fondo = valor
			c.marcar("fondo")
		case prop == "font-family" && !bloque:
			c.fuente = valor
		case prop == "font-size" && !bloque:
			c.talla = valor
		default:
			resto += prop + ":" + valor + ";"
		}
	}
	return resto
}

// otros son los atributos de un nodo que no están en `sabidos`, tal cual y por orden.
func otros(n *html.Node, sabidos ...string) string {
	var out []string
	for _, a := range n.Attr {
		if !slices.Contains(sabidos, a.Key) {
			out = append(out, a.Key+"="+a.Val)
		}
	}
	slices.Sort(out)
	return strings.Join(out, " ")
}

var mismaMarca = map[string]string{
	"b": "b", "strong": "b", "i": "i", "em": "i", "u": "u", "s": "s", "strike": "s", "del": "s",
	"mark": "mark", "code": "code", "sub": "sub", "sup": "sup",
}

func (s *lectorSignificado) hijos(n *html.Node, c contextoSignificado) {
	for h := n.FirstChild; h != nil; h = h.NextSibling {
		s.nodo(h, c)
	}
}

// nodo lee un nodo con lo que hereda.
//
//nolint:gocyclo // Es un despacho por etiqueta, como el de `recorrer`.
func (s *lectorSignificado) nodo(n *html.Node, c contextoSignificado) {
	switch n.Type {
	case html.TextNode:
		s.texto(n.Data, c)
		return
	case html.ElementNode:
	case html.CommentNode, html.ErrorNode, html.DocumentNode, html.DoctypeNode, html.RawNode:
		s.out = append(s.out, "¿"+n.Data)
		return
	}
	if m := mismaMarca[n.Data]; m != "" {
		if n.Data != "code" || !esCodigoConLenguaje(n) {
			c.marcar(m)
			c.suelto += c.estilo(atributo(n, "style"), false) + otros(n, "style")
		}
		s.hijos(n, c)
		return
	}
	switch n.Data {
	case "br":
		s.trozos = append(s.trozos, trozoSignificado{salto: true})
	case "span", "a", "time":
		s.enLinea(n, c)
	case "img", "input":
		s.texto("\x01"+n.Data+" "+otros(n), c)
	case "ul", "ol":
		s.linea(c)
		c.lista, c.nivel = n.Data+" "+atributo(n, "data-tipo"), c.nivel+1
		if resto := c.estilo(atributo(n, "style"), true) + otros(n, "style", "data-tipo"); resto != "" {
			s.out = append(s.out, "<"+n.Data+" "+resto)
		}
		num := 0
		for h := n.FirstChild; h != nil; h = h.NextSibling {
			if h.Data == "li" {
				num++
				s.elemento(h, c, num)
				continue
			}
			s.nodo(h, c)
		}
	default:
		s.bloque(n, c)
	}
}

// enLinea son los elementos de línea que no son una marca.
func (s *lectorSignificado) enLinea(n *html.Node, c contextoSignificado) {
	c.suelto += c.estilo(atributo(n, "style"), false)
	switch {
	case n.Data == "a":
		c.enlace = atributo(n, "href")
		c.suelto += otros(n, "href", "style")
	case n.Data == "time" || tiene(n, "data-estado"):
		// Cada etiqueta de estado y cada fecha es una pieza: dos seguidas no son una.
		c.pieza, c.suelto = n, c.suelto+n.Data+otros(n, "style")
	default:
		c.suelto += otros(n, "style")
	}
	s.hijos(n, c)
}

// elemento es un `<li>`. Lleva su nivel, su lista y, en una numerada, su número: así dos
// listas seguidas que al reescribirse se juntaran no dicen lo mismo.
func (s *lectorSignificado) elemento(n *html.Node, c contextoSignificado, num int) {
	s.linea(c)
	s.lis++
	c.li = s.lis
	que := "<li " + strconv.Itoa(c.nivel) + " " + c.lista + " " + c.estilo(atributo(n, "style"), true) + otros(n, "style")
	if strings.HasPrefix(c.lista, "ol") {
		que += " " + strconv.Itoa(num)
	}
	s.out = append(s.out, que)
	s.hijos(n, c)
	s.linea(c)
}

// bloque es lo que empieza y acaba línea.
func (s *lectorSignificado) bloque(n *html.Node, c contextoSignificado) {
	s.linea(c)
	c.suelto += c.estilo(atributo(n, "style"), true)
	abre, esTarea := s.apertura(n)
	if abre != "" {
		abre = strconv.Itoa(c.li) + abre // una línea horizontal dentro de una lista no es la misma fuera
	}
	if n.Data == "pre" {
		c.pre = true
	}
	if !dentroDeLista(n) {
		c.li, c.nivel, c.lista = 0, 0, ""
	}
	antes := len(s.out)
	if abre != "" {
		s.out = append(s.out, "<"+abre)
	}
	for h := n.FirstChild; h != nil; h = h.NextSibling {
		if esTarea && h.Data == "input" || n.Data == "details" && h.Data == "summary" {
			continue
		}
		s.nodo(h, c)
	}
	s.linea(c)
	switch {
	case abre == "":
	case len(s.out) == antes+1 && slices.Contains([]string{"p", "h1", "h2", "h3", "h4", "h5", "h6", "pre", "blockquote"}, n.Data):
		s.out = s.out[:antes] // sin nada dentro no ocupa
	case n.Data != "hr":
		s.out = append(s.out, ">"+n.Data)
	}
}

// dentroDeLista dice si un bloque sigue siendo de su `<li>`: los de texto sí, y una tabla o un
// panel son lo suyo.
func dentroDeLista(n *html.Node) bool {
	switch n.Data {
	case "table", "thead", "tbody", "tfoot", "tr", "td", "th", "details":
		return false
	}
	return n.Data != "div" || !tiene(n, "data-panel") && !tiene(n, "data-columnas") && !tiene(n, "data-columna")
}

// apertura es cómo se dice que empieza un bloque, vacío si es una línea sin más: un `<div>`, o
// el último `<p>` de una cita o de un elemento de lista, que no lleva margen (`last:mb-0`).
func (s *lectorSignificado) apertura(n *html.Node) (abre string, esTarea bool) {
	switch n.Data {
	case "div":
		if casilla := casillaDe(n); casilla != nil {
			return "tarea " + otros(casilla, "type", "class") + " " + otros(n, "class", "style"), true
		}
		if otro := otros(n, "style"); otro != "" && otro != "class=task-row" {
			return "div " + otro, false
		}
		return "", false
	case "p":
		otro := otros(n, "style")
		if p := n.Parent; otro == "" && p != nil && (p.Data == "li" || p.Data == "blockquote") && ultimoElemento(p) == n {
			return "", false
		}
		return "p " + otro, false
	case "hr":
		return "hr " + otros(n, "style"), false
	case "pre":
		return "pre " + lenguajeDe(n) + " " + otros(n, "style"), false
	case "details":
		titulo := ""
		for h := n.FirstChild; h != nil; h = h.NextSibling {
			if h.Data == "summary" {
				titulo += textoDeTitulo(h)
			}
		}
		return "details " + otros(n, "style") + " " + titulo, false
	case "td", "th", "table":
		return n.Data + " " + otros(n), false // la celda conserva sus atributos enteros
	}
	return n.Data + " " + otros(n, "style"), false
}

// textoDeTitulo es el título de un desplegable. Si lleva formato, tal cual: aquí es texto.
func textoDeTitulo(n *html.Node) string {
	if n.FirstChild == nil || n.FirstChild == n.LastChild && n.FirstChild.Type == html.TextNode {
		return textoPlano(n)
	}
	if n.FirstChild == n.LastChild && n.FirstChild.Data == "br" {
		return ""
	}
	return interior(n)
}

// casillaDe es la casilla de una tarea, si el nodo es una.
func casillaDe(n *html.Node) *html.Node {
	if n.DataAtom != atom.Div || atributo(n, "class") != "task-row" {
		return nil
	}
	for h := n.FirstChild; h != nil; h = h.NextSibling {
		if h.DataAtom == atom.Input {
			return h
		}
	}
	return nil
}

func ultimoElemento(n *html.Node) *html.Node {
	for h := n.LastChild; h != nil; h = h.PrevSibling {
		if h.Type == html.ElementNode || !blancoHTML(h.Data) {
			return h
		}
	}
	return nil
}

// ---- Lo que no se entiende, entero ----

// opacoSuelto es la `Etiqueta` del bloque opaco que guarda un bloque que esta vista no sabe
// volver a escribir. Como opacoColumnas, no es una etiqueta HTML.
const opacoSuelto = "suelto"

// LeerNota es `Leer` para una nota del cuaderno: si algo no volvería a escribirse igual, se
// guarda ENTERO ese bloque y se edita el resto, en vez de abrir toda la nota en solo lectura.
//
// Solo con lo que el servicio deja pasar: lo demás (un comentario, una etiqueta que no es de
// una nota) sigue dejando la nota en solo lectura.
func LeerNota(fuente string) *Documento {
	d := Leer(fuente)
	if d.fiel {
		return d
	}
	nodos, err := fragmento(fuente)
	if err != nil {
		return d
	}
	nodos = envolverSueltas(separarCasillas(nodos))
	var b strings.Builder
	for _, n := range nodos {
		b.WriteString(serializar(n))
	}
	texto := b.String()
	e := &Documento{original: fuente, tolerante: true}
	for _, n := range nodos {
		e.tolerante = !delServicio(n) || vuelve(n)
		if !e.tolerante && n.Type == html.ElementNode && (!esDeLinea(n) || tieneBloques(n)) {
			e.abrirOpaco(n, opacoSuelto)
			continue
		}
		e.recorrer(n, Tramo{}, 0)
	}
	e.cerrarSuelto(Celda{}, nil)
	if e.fiel = diceLoMismoHTML(texto, e.HTML()); !e.fiel {
		return d
	}
	return e
}

// envolverSueltas mete en un `<div>` cada línea suelta de la raíz que no volvería igual, para
// poder guardarla entera.
func envolverSueltas(nodos []*html.Node) []*html.Node {
	var out []*html.Node
	for i := 0; i < len(nodos); i++ {
		if nodos[i].Type == html.ElementNode && !esDeLinea(nodos[i]) {
			out = append(out, nodos[i])
			continue
		}
		linea := &html.Node{Type: html.ElementNode, Data: "div", DataAtom: atom.Div}
		j := i
		for ; j < len(nodos) && (nodos[j].Type == html.TextNode || esDeLinea(nodos[j])); j++ {
			linea.AppendChild(nodos[j])
		}
		if j == i { // ni una cosa ni otra: un comentario
			out = append(out, nodos[i])
			continue
		}
		if i = j - 1; !vuelve(linea) {
			out = append(out, linea)
			continue
		}
		for h := linea.FirstChild; h != nil; h = linea.FirstChild {
			linea.RemoveChild(h)
			out = append(out, h)
		}
	}
	return out
}

// separarCasillas pone en su fila una casilla que ha quedado en medio de un párrafo. Es lo que
// deja el botón «Tarea» de la web con el cursor detrás de un texto —el navegador mete la
// casilla en esa línea y le quita la fila—: `<p>pan<input type="checkbox"> leche</p>` es el
// párrafo «pan» y la tarea «leche».
func separarCasillas(nodos []*html.Node) []*html.Node {
	// Las sueltas de la raíz: con lo que las sigue en su línea.
	raiz := &html.Node{Type: html.ElementNode, Data: "div", DataAtom: atom.Div}
	for _, n := range nodos {
		raiz.AppendChild(n)
	}
	var out []*html.Node
	for n := raiz.FirstChild; n != nil; n = raiz.FirstChild {
		if esCasilla(n) {
			out = append(out, filaDeTarea(raiz, n, nil))
			continue
		}
		raiz.RemoveChild(n)
		if contieneBloques(n) {
			separarDentro(n)
			out = append(out, n)
			continue
		}
		if (n.DataAtom != atom.P && n.DataAtom != atom.Div) || otros(n, "style") != "" || tieneBloques(n) || casillaSuelta(n) == nil {
			out = append(out, n)
			continue
		}
		antes := &html.Node{Type: n.Type, Data: n.Data, DataAtom: n.DataAtom, Attr: n.Attr}
		for casilla := casillaSuelta(n); n.FirstChild != casilla; {
			h := n.FirstChild
			n.RemoveChild(h)
			antes.AppendChild(h)
		}
		if antes.FirstChild != nil {
			out = append(out, antes)
		}
		for n.FirstChild != nil {
			out = append(out, filaDeTarea(n, n.FirstChild, n.Attr))
		}
	}
	return out
}

// separarDentro hace lo mismo con lo de dentro de `n`.
func separarDentro(n *html.Node) {
	var hijos []*html.Node
	for h := n.FirstChild; h != nil; h = n.FirstChild {
		n.RemoveChild(h)
		hijos = append(hijos, h)
	}
	for _, h := range separarCasillas(hijos) {
		n.AppendChild(h)
	}
}

// contieneBloques dice si `n` es un sitio con bloques dentro: un envoltorio, un panel, una
// columna o una celda.
func contieneBloques(n *html.Node) bool {
	switch n.DataAtom {
	case atom.Table, atom.Thead, atom.Tbody, atom.Tr, atom.Td, atom.Th, atom.Details:
		return true
	case atom.Div:
		return casillaDe(n) == nil && (tieneBloques(n) || cajaDe(n) != nil || tiene(n, "data-columna"))
	default:
		return false
	}
}

// filaDeTarea saca de `padre` una casilla y lo que la sigue en su línea, y los pone en su fila.
func filaDeTarea(padre, casilla *html.Node, attr []html.Attribute) *html.Node {
	fila := &html.Node{
		Type: html.ElementNode, Data: "div", DataAtom: atom.Div,
		Attr: append(slices.Clone(attr), html.Attribute{Key: "class", Val: "task-row"}),
	}
	padre.RemoveChild(casilla)
	fila.AppendChild(casilla)
	fila.AppendChild(&html.Node{Type: html.TextNode, Data: " "})
	span := &html.Node{Type: html.ElementNode, Data: "span", DataAtom: atom.Span}
	for h := padre.FirstChild; h != nil && !esCasilla(h) && (h.Type == html.TextNode || esDeLinea(h) && !tieneBloques(h)); h = padre.FirstChild {
		padre.RemoveChild(h)
		span.AppendChild(h)
	}
	fila.AppendChild(span)
	return fila
}

func esCasilla(n *html.Node) bool {
	return n.DataAtom == atom.Input && atributo(n, "type") == "checkbox"
}

// casillaSuelta es la primera casilla hija de `n`.
func casillaSuelta(n *html.Node) *html.Node {
	for h := n.FirstChild; h != nil; h = h.NextSibling {
		if esCasilla(h) {
			return h
		}
	}
	return nil
}

// vuelve dice si un bloque de la nota vuelve igual guardando entero lo de dentro que no.
func vuelve(n *html.Node) bool {
	d := &Documento{tolerante: true}
	d.recorrer(n, Tramo{}, 0)
	d.cerrarSuelto(Celda{}, nil)
	return diceLoMismoHTML(serializar(n), d.HTML())
}

// delServicio dice si el servicio dejaría un nodo como está. Lo que no, no se guarda entero.
func delServicio(n *html.Node) bool {
	crudo := serializar(n)
	return diceLoMismoHTML(crudo, model.SanitizeHTMLConFicheros(crudo))
}

// guardaEntero mete `n` en un bloque opaco si es un bloque de texto, una lista o un código que
// no volvería a escribirse igual, y dice si lo ha hecho. En lo que contiene bloques (un panel,
// unas columnas, una tabla) se mira dentro.
func (d *Documento) guardaEntero(n *html.Node) bool {
	if !d.tolerante {
		return false
	}
	switch n.DataAtom {
	case atom.P, atom.H1, atom.H2, atom.H3, atom.H4, atom.H5, atom.H6, atom.Blockquote, atom.Pre, atom.Ul, atom.Ol:
	case atom.Div:
		if casillaDe(n) == nil && tieneBloques(n) {
			return false
		}
	default:
		return false
	}
	if esColumnas(n) || cajaDe(n) != nil || Leer(serializar(n)).fiel || !delServicio(n) {
		return false
	}
	d.abrirOpaco(n, opacoSuelto)
	return true
}

// leidos son los bloques de la nota con los de dentro de cada bloque opaco en su sitio: lo que
// se cuenta de una nota (sus enlaces, sus #hashtags, sus palabras) es de toda ella.
func (d *Documento) leidos() []Bloque {
	if !slices.ContainsFunc(d.Bloques, func(b Bloque) bool { return b.Tipo == BloqueOpaco }) {
		return d.Bloques
	}
	var out []Bloque
	for _, b := range d.Bloques {
		if b.Tipo == BloqueOpaco {
			out = append(out, Leer(b.Crudo).leidos()...)
			continue
		}
		out = append(out, b)
	}
	return out
}

func tieneBloques(n *html.Node) bool {
	for h := n.FirstChild; h != nil; h = h.NextSibling {
		if h.Type == html.ElementNode && !esDeLinea(h) {
			return true
		}
	}
	return false
}

// esDeLinea dice si un elemento va dentro de una línea.
func esDeLinea(n *html.Node) bool {
	switch n.Data {
	case "br", "span", "a", "time", "img", "input":
		return true
	}
	return mismaMarca[n.Data] != ""
}

// EN LÍNEAS. Una cita o un elemento de lista del navegador trae a veces sus líneas en `<div>`
// (`<blockquote><div>a</div><div>b</div></blockquote>`): aquí es un bloque con sus saltos, que
// se ve igual.

// enLineas dice si dentro de `n` no hay más que líneas; en un `<li>`, sin contar las listas de
// dentro.
func enLineas(n *html.Node) bool {
	for h := n.FirstChild; h != nil; h = h.NextSibling {
		switch {
		case h.Type == html.TextNode:
		case h.Type != html.ElementNode:
			return false
		case esDeLinea(h):
			if tieneBloques(h) {
				return false
			}
		case n.DataAtom == atom.Li && (h.DataAtom == atom.Ul || h.DataAtom == atom.Ol):
		case len(h.Attr) == 0 && (h.DataAtom == atom.Div || h.DataAtom == atom.P && h.Parent.DataAtom != atom.Div && ultimoElemento(n) == h):
			if !enLineas(h) {
				return false
			}
		default:
			return false
		}
	}
	return true
}

// recorrerLineas lee lo de dentro de un bloque de líneas (enLineas), con un salto entre ellas.
func (d *Documento) recorrerLineas(n *html.Node, e Tramo, nivel int) {
	// falta dice que lo que venga empieza línea. El salto que ya cierra la de antes vale.
	falta := false
	for h := n.FirstChild; h != nil; h = h.NextSibling {
		bloque := h.DataAtom == atom.Div || h.DataAtom == atom.P
		switch {
		case h.DataAtom == atom.Ul || h.DataAtom == atom.Ol:
			d.recorrer(h, e, nivel)
			continue
		case h.Type == html.TextNode && blancoHTML(h.Data) && (falta || d.lineaVacia()):
			continue
		}
		if (falta || bloque) && !d.lineaVacia() {
			d.añadirSalto(e)
		}
		falta = bloque
		if bloque {
			d.recorrerLineas(h, e, nivel)
			continue
		}
		d.recorrer(h, e, nivel)
	}
}

// lineaVacia dice si el bloque abierto está al principio de una línea.
func (d *Documento) lineaVacia() bool {
	if len(d.Bloques) == 0 {
		return true
	}
	ts := d.Bloques[len(d.Bloques)-1].Tramos
	return len(ts) == 0 || ts[len(ts)-1].Salto
}
