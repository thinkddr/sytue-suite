// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// UN CORREO, QUE NO ES UNA NOTA. La web lo pinta el navegador dentro de un marco, con sus
// tablas de maquetación, sus botones de colores y sus cajas; el modelo de Notepads aplana todo
// eso en líneas y lo pinta con la letra de las notas. `LeerCorreo` da un documento que se lee,
// se elige y se copia como los demás (`Bloques`), y que lleva además el ÁRBOL de cajas del
// HTML: con él, `maquetarEn` lo maqueta con las reglas de CSS que usan los correos
// (correo_maqueta.go y correo_tabla.go) en vez de con las de una nota. Las notas no pasan
// por aquí.
//
// ponytail: es la parte de CSS que llevan los correos, no un navegador. Los flotantes van en
// fila y lo de al lado se mide por bloques. Lo que lleva `position` se queda en su sitio del
// flujo: se pintan todos los fondos y después todo lo demás, y nada puede ir encima de una imagen.

// OpcionesCorreo es lo que la web mira en el HTML para elegir los colores.
type OpcionesCorreo struct {
	// ColoresPropios: trae tablas, fondos o colores suyos, pensados para un papel blanco. De
	// noche se le da la vuelta a la luz (`inversionNocturna`), salvo con TemaOscuro: el correo
	// ya trae el suyo.
	ColoresPropios, TemaOscuro bool
}

// correoLeido es el árbol de cajas de un correo.
type correoLeido struct {
	raiz     *nodoCorreo
	opciones OpcionesCorreo
}

type claseNodo uint8

const (
	cajaBloque claseNodo = iota // lleva cajas dentro
	cajaTexto                   // lleva líneas
	cajaTabla
	cajaImagen
)

// nodoCorreo es una caja.
type nodoCorreo struct {
	clase  claseNodo
	e      estiloCorreo
	hijos  []*nodoCorreo
	partes []parteLinea
	tabla  *tablaCorreo
	// marca es la de un elemento de lista: `disc`, `circle`, `square` o su número, «3.».
	marca string
	// opaca dice que la caja guarda dentro los márgenes de lo suyo: la raíz, una celda, un
	// `inline-block`.
	opaca bool
}

// parteLinea es un pedazo de lo que va en líneas, en su orden: texto, un salto, una imagen o
// una caja entera (un `inline-block`).
type parteLinea struct {
	texto  string
	salto  bool
	img    *imagenCorreo
	nodo   *nodoCorreo
	bloque int // de Documento.Bloques, y desde qué letra
	desde  int
	e      *estiloCorreo
	cl     *cajaEnLinea
}

// cajaEnLinea es el relleno, el fondo y el borde de un elemento en línea.
type cajaEnLinea struct {
	e     *estiloCorreo
	padre *cajaEnLinea
}

type imagenCorreo struct {
	src, alt string
	sinAlt   bool
}

// LeerCorreo interpreta el HTML ya saneado de un correo. Como `Leer`, nunca falla.
func LeerCorreo(fuente string, o OpcionesCorreo) *Documento {
	d := &Documento{original: fuente}
	raiz := &nodoCorreo{e: estiloBaseCorreo(), opaca: true}
	d.correo = &correoLeido{raiz: raiz, opciones: o}
	nodos, err := fragmento(fuente)
	if err != nil {
		return d
	}
	l := lectorCorreo{d: d, contexto: Bloque{Tipo: Parrafo, Etiqueta: "p"}, contador: map[*html.Node]int{}}
	f := &flujoCorreo{cont: raiz}
	for _, n := range nodos {
		l.leer(n, &raiz.e, f, nil)
	}
	f.cerrar()
	return d
}

type lectorCorreo struct {
	d *Documento
	// contexto es el bloque que abre el texto que venga: el título, el `<li>`… en el que va, y
	// celda, la de la tabla de datos.
	contexto Bloque
	celda    Celda
	hondo    int
	// contador es el último número dado en cada lista.
	contador map[*html.Node]int
}

// flujoCorreo es el contenedor que se está llenando y su línea abierta.
type flujoCorreo struct {
	cont  *nodoCorreo
	linea *nodoCorreo
	// bloque es el de Documento.Bloques al que va el texto de la línea abierta, menos uno: 0,
	// ninguno. blanco dice que lo último fue un blanco, que se junta con el que venga.
	bloque int
	blanco bool
	// piezas dice que el contenedor es flexible: cada elemento de dentro es una caja.
	piezas bool
}

func (f *flujoCorreo) cerrar() {
	if f.linea != nil && f.soloBlancos() {
		// Unos blancos entre dos cajas no son una línea.
		f.cont.hijos = f.cont.hijos[:len(f.cont.hijos)-1]
	}
	f.linea, f.bloque, f.blanco = nil, 0, false
}

func (f *flujoCorreo) soloBlancos() bool {
	return !slices.ContainsFunc(f.linea.partes, func(p parteLinea) bool {
		return p.salto || p.img != nil || p.nodo != nil || !blancoHTML(p.texto) || p.cl != nil
	})
}

func (f *flujoCorreo) meter(n *nodoCorreo) {
	f.cerrar()
	f.cont.hijos = append(f.cont.hijos, n)
}

// parte mete `p` en la línea, abriéndola si no la hay.
func (f *flujoCorreo) parte(p parteLinea) {
	if f.linea == nil {
		e := estiloCorreo{heredadoCorreo: f.cont.e.heredadoCorreo, display: "block"}
		f.linea = &nodoCorreo{clase: cajaTexto, e: e}
		f.cont.hijos = append(f.cont.hijos, f.linea)
		f.blanco = true // el blanco que abre una línea no se pinta
	}
	f.linea.partes = append(f.linea.partes, p)
}

// maxHondoCorreo es lo hondo que se baja: el HTML viene de fuera.
const maxHondoCorreo = 200

func (l *lectorCorreo) leer(n *html.Node, p *estiloCorreo, f *flujoCorreo, cl *cajaEnLinea) {
	if n.Type == html.TextNode {
		l.texto(n.Data, p, f, cl)
		return
	}
	if n.Type != html.ElementNode || l.hondo > maxHondoCorreo {
		return
	}
	l.hondo++
	defer func() { l.hondo-- }()
	e := p.hijo(n)
	if f.piezas {
		e.aPieza()
	}
	switch n.Data {
	case "br":
		l.apuntar(f, Tramo{Salto: true}, parteLinea{salto: true, e: p, cl: cl})
		f.blanco = true
		return
	case "img":
		l.imagen(n, &e, f, cl)
		return
	case "col", "colgroup", "caption", "input":
		return
	}
	switch {
	case e.display == "none":
	case n.Data == "table":
		if t := l.tablaDe(n, e); t != nil {
			l.colocar(t, f, cl)
		}
	case e.flota != "", e.display == "block", e.display == "list-item", e.display == "table", e.display == "flex", e.display == "grid":
		l.colocar(l.caja(n, e), f, cl)
	case e.display == "inline-block", e.display == "inline-table", e.display == "inline-flex", e.display == "inline-grid":
		e.subrayado, e.tachado = e.subrayado && !p.subrayado, e.tachado && !p.tachado
		l.colocar(l.caja(n, e), f, cl)
	default:
		if e.tieneCaja() {
			cl = &cajaEnLinea{e: &e, padre: cl}
		}
		for h := n.FirstChild; h != nil; h = h.NextSibling {
			l.leer(h, &e, f, cl)
		}
	}
}

// tieneCaja dice si un elemento en línea pinta u ocupa algo además de su texto.
func (e *estiloCorreo) tieneCaja() bool {
	if e.fondo.A > 0 || e.fondos.hay() || slices.ContainsFunc(e.borde[:], bordeCorreo.visible) {
		return true
	}
	return e.relleno[ladoDerecha].v+e.relleno[ladoIzquierda].v+e.margen[ladoDerecha].v+e.margen[ladoIzquierda].v != 0
}

// pintaCaja dice si una imagen tiene algo alrededor, sin contar sus márgenes.
func (e *estiloCorreo) pintaCaja() bool {
	return e.fondo.A > 0 || e.fondos.hay() || slices.ContainsFunc(e.borde[:], bordeCorreo.visible) ||
		slices.ContainsFunc(e.relleno[:], func(m medidaCSS) bool { return m.v > 0 })
}

// colocar mete una caja donde va: en la línea si es en línea, o partiendo la que haya.
func (l *lectorCorreo) colocar(n *nodoCorreo, f *flujoCorreo, cl *cajaEnLinea) {
	if n.e.flota != "" || !strings.HasPrefix(n.e.display, "inline") {
		f.meter(n)
		return
	}
	n.opaca = true
	f.parte(parteLinea{nodo: n, e: &n.e, cl: cl})
	f.bloque, f.blanco = 0, false // lo que siga es otro bloque
}

// caja lee un elemento con caja propia y lo de dentro.
func (l *lectorCorreo) caja(n *html.Node, e estiloCorreo) *nodoCorreo {
	c := &nodoCorreo{e: e, opaca: e.flota != ""}
	antes := l.contexto
	defer func() { l.contexto = antes }()
	switch n.Data {
	case "h1", "h2", "h3", "h4", "h5", "h6":
		l.contexto = Bloque{Tipo: Titulo, Nivel: int(n.Data[1] - '0'), Etiqueta: n.Data}
	case "blockquote":
		l.contexto = Bloque{Tipo: Cita, Etiqueta: n.Data}
	case "pre":
		l.contexto = Bloque{Tipo: Codigo, Etiqueta: n.Data}
	case "li":
		if e.display == "block" || e.display == "list-item" {
			c.marca = l.marcaDe(n, e.lista)
		}
		l.contexto = elementoDeLista(n, hondoLista(n))
		l.contexto.Alineacion = ""
	}
	f := &flujoCorreo{cont: c, piezas: c.flexible()}
	for h := n.FirstChild; h != nil; h = h.NextSibling {
		l.leer(h, &c.e, f, nil)
	}
	f.cerrar()
	c.ordenarPiezas()
	return c
}

// marcaDe es lo que lleva delante un `<li>`.
func (l *lectorCorreo) marcaDe(n *html.Node, tipo string) string {
	num, sigue := l.contador[n.Parent]
	num++
	if !sigue && n.Parent != nil {
		if v, err := strconv.Atoi(atributo(n.Parent, "start")); err == nil {
			num = v
		}
	}
	if v, err := strconv.Atoi(atributo(n, "value")); err == nil {
		num = v
	}
	l.contador[n.Parent] = num
	switch tipo {
	case "", "none":
		return ""
	case "disc", "circle", "square":
		return tipo
	}
	return numeroDeLista(num, tipo) + "."
}

func numeroDeLista(n int, tipo string) string {
	if n < 1 || n > 3999 {
		return strconv.Itoa(n)
	}
	alto := strings.HasPrefix(tipo, "upper")
	s := strconv.Itoa(n)
	switch {
	case strings.HasSuffix(tipo, "alpha"), strings.HasSuffix(tipo, "latin"):
		s = ""
		for ; n > 0; n = (n - 1) / 26 {
			s = string(rune('a'+(n-1)%26)) + s
		}
	case strings.HasSuffix(tipo, "roman"):
		s = ""
		for _, r := range []struct {
			v int
			l string
		}{{1000, "m"}, {900, "cm"}, {500, "d"}, {400, "cd"}, {100, "c"}, {90, "xc"}, {50, "l"}, {40, "xl"}, {10, "x"}, {9, "ix"}, {5, "v"}, {4, "iv"}, {1, "i"}} {
			for ; n >= r.v; n -= r.v {
				s += r.l
			}
		}
	}
	if alto {
		return strings.ToUpper(s)
	}
	return s
}

// invisibles son los que los boletines meten para ocupar la vista previa: en pantalla no
// ocupan, y una letra que no los tiene pinta un cuadro por cada uno.
var invisibles = strings.NewReplacer("\u200b", "", "\u200c", "", "\u200e", "", "\u200f", "", "\u00ad", "",
	"\u034f", "", "\u2060", "", "\u061c", "", "\ufeff", "", "\u180e", "")

// texto mete un texto, con los blancos juntos como manda su `white-space`.
func (l *lectorCorreo) texto(s string, e *estiloCorreo, f *flujoCorreo, cl *cajaEnLinea) {
	s = invisibles.Replace(s)
	switch e.blancos {
	case "pre", "pre-wrap", "pre-line", "break-spaces":
		for k, renglon := range strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n") {
			if k > 0 {
				l.apuntar(f, Tramo{Salto: true}, parteLinea{salto: true, e: e, cl: cl})
			}
			if renglon = strings.ReplaceAll(renglon, "\t", "        "); renglon != "" {
				l.apuntar(f, l.tramo(renglon, e), parteLinea{texto: renglon, e: e, cl: cl})
			}
		}
		return
	}
	if f.linea == nil && blancoHTML(s) {
		return
	}
	var b strings.Builder
	blanco := f.linea == nil || f.blanco
	for _, r := range s {
		if r == ' ' || r == '\n' || r == '\t' || r == '\r' || r == '\f' {
			if !blanco {
				b.WriteByte(' ')
			}
			blanco = true
			continue
		}
		b.WriteRune(r)
		blanco = false
	}
	if t := mayusculas(b.String(), e.mayus); t != "" {
		l.apuntar(f, l.tramo(t, e), parteLinea{texto: t, e: e, cl: cl})
	}
	f.blanco = blanco
}

func mayusculas(s, como string) string {
	switch como {
	case "uppercase":
		return strings.ToUpper(s)
	case "lowercase":
		return strings.ToLower(s)
	case "capitalize":
		blanco := true
		return strings.Map(func(r rune) rune {
			antes := blanco
			blanco = r == ' ' || r == '\u00a0'
			if antes {
				r, _ = utf8.DecodeRuneInString(strings.ToUpper(string(r)))
			}
			return r
		}, s)
	}
	return s
}

// tramo es el texto como se copia: con su formato y su enlace, sin los colores del correo.
func (l *lectorCorreo) tramo(s string, e *estiloCorreo) Tramo {
	t := Tramo{Texto: s, Enlace: e.href}
	if e.peso >= ui.SemiNegrita && l.contexto.Tipo != Titulo {
		t.Marcas = append(t.Marcas, "b")
	}
	if e.cursiva {
		t.Marcas = append(t.Marcas, "i")
	}
	if e.subrayado && e.href == "" {
		t.Marcas = append(t.Marcas, "u")
	}
	if e.tachado {
		t.Marcas = append(t.Marcas, "s")
	}
	return t
}

// apuntar mete la parte en la línea y su tramo en el bloque de esa línea.
func (l *lectorCorreo) apuntar(f *flujoCorreo, t Tramo, p parteLinea) {
	if f.linea == nil {
		f.bloque = 0
	}
	if f.bloque == 0 {
		b := l.contexto
		b.Tramos, b.Celda = nil, l.celda
		l.d.Bloques = append(l.d.Bloques, b)
		f.bloque = len(l.d.Bloques)
		if l.contexto.Tipo == Vineta || l.contexto.Tipo == Numerada {
			l.contexto = Bloque{Tipo: Parrafo, Etiqueta: "div"} // lo demás del `<li>` no es otro
		}
	}
	b := &l.d.Bloques[f.bloque-1]
	p.bloque, p.desde = f.bloque-1, largo(*b)
	b.Tramos = append(b.Tramos, t)
	f.parte(p)
}

func (l *lectorCorreo) imagen(n *html.Node, e *estiloCorreo, f *flujoCorreo, cl *cajaEnLinea) {
	im := &imagenCorreo{src: atributo(n, "src"), alt: strings.TrimSpace(atributo(n, "alt")), sinAlt: !tiene(n, "alt")}
	t := Tramo{Imagen: slices.Clone(n.Attr), Enlace: e.href}
	// La que lleva borde, relleno o fondo va en la línea con su caja, como un `inline-block`.
	enLinea := e.flota == "" && e.display != "block"
	if enLinea && !e.pintaCaja() {
		l.apuntar(f, t, parteLinea{img: im, e: e, cl: cl})
		f.blanco = false
		return
	}
	// Una imagen en su propio renglón: una caja con una sola parte.
	c := &nodoCorreo{clase: cajaImagen, e: *e}
	dentro := &flujoCorreo{cont: c}
	l.apuntar(dentro, t, parteLinea{img: im, e: e})
	c.partes, c.hijos = c.hijos[0].partes, nil
	if enLinea {
		c.e.display = "inline-block"
	}
	l.colocar(c, f, cl)
}

// ---- Las tablas ----

// tablaCorreo es una tabla con sus celdas ya puestas en la rejilla.
type tablaCorreo struct {
	filas  []filaCorreo
	celdas []*celdaCorreo
	cols   []medidaCSS // lo que dicen sus `<col>`
	ncol   int
	titulo *nodoCorreo
	// rejilla son sus bordes juntos, si los lleva: se calculan una vez.
	rejilla *rejillaCorreo
}

type filaCorreo struct{ e estiloCorreo }

type celdaCorreo struct {
	fila, col, filas, cols int
	n                      *nodoCorreo
}

// maxRanuras es el `colspan` y el `rowspan` más grande que se admite: vienen de fuera.
const maxRanuras = 1000

// tablaDe lee una `<table>`; nil si no tiene ninguna celda.
func (l *lectorCorreo) tablaDe(n *html.Node, e estiloCorreo) *nodoCorreo {
	t := &tablaCorreo{}
	c := &nodoCorreo{clase: cajaTabla, e: e, tabla: t}
	datos := l.tablaDeDatos(n)
	antes, celda := l.contexto, l.celda
	l.contexto = Bloque{Tipo: Parrafo}
	defer func() { l.contexto, l.celda = antes, celda }()
	for sec := n.FirstChild; sec != nil; sec = sec.NextSibling {
		switch sec.Data {
		case "caption":
			es := e.hijo(sec)
			es.display, es.alinear = "block", "center"
			t.titulo = l.caja(sec, es)
		case "colgroup":
			t.columnas(sec, e)
		case "thead", "tbody", "tfoot":
			es, antes := e.hijo(sec), len(t.celdas)
			var bajan []ranura
			for tr := sec.FirstChild; tr != nil; tr = tr.NextSibling {
				if tr.DataAtom == atom.Tr {
					bajan = l.fila(tr, es, t, bajan, datos, sec)
				}
			}
			for _, x := range t.celdas[antes:] {
				x.filas = min(x.filas, len(t.filas)-x.fila) // un `rowspan` no sale de su sección
			}
		}
	}
	if len(t.celdas) == 0 {
		return nil
	}
	for _, x := range t.celdas {
		t.ncol = max(t.ncol, x.col+x.cols)
	}
	return c
}

func (t *tablaCorreo) columnas(n *html.Node, e estiloCorreo) {
	poner := func(x *html.Node) {
		s, _ := strconv.Atoi(atributo(x, "span"))
		es := e.hijo(x)
		for range min(max(s, 1), maxRanuras) {
			t.cols = append(t.cols, es.ancho)
		}
	}
	hay := false
	for h := n.FirstChild; h != nil; h = h.NextSibling {
		if h.DataAtom == atom.Col {
			poner(h)
			hay = true
		}
	}
	if !hay {
		poner(n)
	}
}

// ranura es el sitio que una celda con `rowspan` quita a las filas de debajo. Se guarda el
// tramo y no casilla a casilla: unas pocas celdas de 1000 × 1000 en un correo hostil eran
// millones de casillas, y el lector se quedaba parado.
type ranura struct{ desde, hasta, fin int } // columnas [desde, hasta), hasta la fila fin sin ella

// fila lee un `<tr>` y devuelve las celdas que bajan a la siguiente.
func (l *lectorCorreo) fila(tr *html.Node, sec estiloCorreo, t *tablaCorreo, bajan []ranura, datos *Tabla, seccion *html.Node) []ranura {
	er := sec.hijo(tr)
	if er.display == "none" {
		return bajan
	}
	if er.fondo.A == 0 {
		er.fondo = sec.fondo
	}
	f := len(t.filas)
	t.filas = append(t.filas, filaCorreo{er})
	if datos != nil {
		datos.Filas = append(datos.Filas, FilaTabla{Seccion: seccion.Data, Nueva: tr.PrevSibling == nil})
	}
	bajan = slices.DeleteFunc(bajan, func(r ranura) bool { return r.fin <= f })
	slices.SortFunc(bajan, func(a, b ranura) int { return a.desde - b.desde })
	arriba := bajan // las de las filas de encima; las de esta no estorban a sus vecinas
	col := 0
	poner := func(x *celdaCorreo) {
		x.n.opaca = true
		t.celdas = append(t.celdas, x)
		col += x.cols
	}
	// Las celdas que un `@media` pasa a bloque para apilarlas en el teléfono van una debajo de
	// otra dentro de una sola, la anónima de CSS.
	var apiladas *flujoCorreo
	for c := tr.FirstChild; c != nil; c = c.NextSibling {
		if c.DataAtom != atom.Td && c.DataAtom != atom.Th {
			continue
		}
		e := er.hijo(c)
		if e.display == "none" {
			continue
		}
		for ; len(arriba) > 0 && arriba[0].desde <= col; arriba = arriba[1:] {
			col = max(col, arriba[0].hasta)
		}
		if datos != nil {
			fila := &datos.Filas[f]
			l.celda = Celda{Tabla: datos, Fila: f, Col: len(fila.Celdas)}
			fila.Celdas = append(fila.Celdas, CeldaTabla{Cabecera: c.DataAtom == atom.Th, Atributos: soloRanuras(c.Attr)})
		}
		if e.display != "table-cell" {
			if apiladas == nil {
				apiladas = &flujoCorreo{cont: &nodoCorreo{e: estiloCorreo{heredadoCorreo: er.heredadoCorreo, display: "table-cell"}}}
				poner(&celdaCorreo{fila: f, col: col, cols: 1, filas: 1, n: apiladas.cont})
			}
			l.colocar(l.caja(c, e), apiladas, nil)
			continue
		}
		apiladas = nil
		x := &celdaCorreo{fila: f, col: col, cols: ranurasDe(c, "colspan"), filas: ranurasDe(c, "rowspan"), n: l.caja(c, e)}
		if x.filas > 1 {
			bajan = append(bajan, ranura{col, col + x.cols, f + x.filas})
		}
		poner(x)
	}
	return bajan
}

func ranurasDe(n *html.Node, k string) int {
	v, err := strconv.Atoi(strings.TrimSpace(atributo(n, k)))
	if err != nil {
		return 1
	}
	return min(max(v, 1), maxRanuras)
}

func soloRanuras(as []html.Attribute) []html.Attribute {
	return slices.DeleteFunc(slices.Clone(as), func(a html.Attribute) bool { return a.Key != "colspan" && a.Key != "rowspan" })
}

// tablaDeDatos es la de `Celda` de una tabla de datos, para que copiarla sea copiar una tabla.
// Las que solo maquetan —con otra tabla dentro, de una fila o de una columna— se copian como
// texto corrido.
func (l *lectorCorreo) tablaDeDatos(n *html.Node) *Tabla {
	filas, columnas, otra := 0, 0, l.celda.EnTabla()
	var mirar func(*html.Node, int)
	mirar = func(x *html.Node, hondo int) {
		for h := x.FirstChild; h != nil && hondo < maxHondoCorreo; h = h.NextSibling {
			switch h.Data {
			case "table":
				otra = true
			case "tr":
				filas++
				celdas := 0
				for c := h.FirstChild; c != nil; c = c.NextSibling {
					if c.DataAtom == atom.Td || c.DataAtom == atom.Th {
						celdas++
					}
				}
				columnas = max(columnas, celdas)
			}
			mirar(h, hondo+1)
		}
	}
	mirar(n, 0)
	if otra || filas < 2 || columnas < 2 {
		return nil
	}
	return &Tabla{}
}

func letras(s string) int { return utf8.RuneCountInString(s) }
