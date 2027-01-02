// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"bytes"
	"cmp"
	"image"
	_ "image/gif" // imágenes GIF embebidas en Office
	"math"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"

	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/office/ecuacion"
	"git.sytue.eu/sytue/one/apps/nucleo/office/efectos"
	"git.sytue.eu/sytue/one/apps/nucleo/office/laminas"
	"git.sytue.eu/sytue/one/apps/nucleo/office/numeracion"
	"git.sytue.eu/sytue/one/apps/nucleo/office/papeleria"
	"git.sytue.eu/sytue/one/apps/nucleo/office/tablas"
)

// Modelo intermedio rico para exportar un KindDocument con FIDELIDAD. El editor
// guarda el documento como HTML (registro doc:html); aquí ese HTML se parsea a
// una lista de bloques (párrafos con estilo/alineación/listas + tablas) cuyos
// runs conservan negrita/cursiva/subrayado/tachado, color y enlaces. Los
// serializadores a OOXML (docx) y ODF (odt) —y el motor PDF— consumen este
// modelo, de modo que el mapeo del HTML se hace UNA sola vez.
//
// Clean-room: se usa el tokenizador HTML de golang.org/x/net/html (BSD, ya es
// dependencia del repo) porque el HTML del editor no es XML válido y un parser
// a mano perdería robustez. El mapeo a OOXML/ODF es obra original sobre las
// especificaciones públicas ECMA-376 y OASIS ODF.

// xrun es un tramo de texto con su formato inline.
type xrun struct {
	text   string
	b      bool    // negrita
	i      bool    // cursiva
	u      bool    // subrayado
	strike bool    // tachado
	color  string  // "RRGGBB" (sin #); "" = color por defecto
	link   string  // href del enlace; "" = sin enlace; «#ancla» es un punto del documento (xpara.id)
	brk    bool    // salto de línea duro (<br>); text se ignora
	salto  bool    // con brk, uno de página de un .docx
	field  string  // campo de página: "PAGE" o "NUMPAGES"; text lleva su valor en caché
	pagina string  // formato y comienzo del campo PAGE («lower-roman 3»); "" = el corriente
	track  *xtrack // revisión (control de cambios) a la que pertenece el tramo
	mark   string  // id del comentario (<mark data-comment-id>) cuyo texto anclado incluye el tramo
	raw    string  // HTML literal construido por el importador (imagen); text se ignora
	image  *ximage // imagen embebida del editor; nunca se descarga una URL externa
	eq     string  // LaTeX de una ecuación (ecuaciones.go); text es cómo se lee
	aparte bool    // la ecuación va en su propio renglón
	note   *xnote  // nota ligada a su llamada, no una lista ordinaria
	lang   string  // idioma BCP 47 del tramo (atributo lang del HTML); "" = el del documento
	// css son declaraciones de CSS que el importador ha calculado (tipografía, tamaño, fondo…);
	// vert, "sup" o "sub". css solo lo rellena el importador de .docx: el HTML lo lleva al editor.
	css, vert string
	// tam es el tamaño (font-size, en px) que el HTML del editor da al tramo, o a su párrafo;
	// 0 = el de su estilo. Lo lee el exportador de Diapos (export_slides.go).
	tam float64
	// Lo que la exportación a OOXML lee del CSS del editor (conCSS, export_docx_formato.go): la
	// fuente y su genérica, el fondo y el borde del tramo, el tamaño (tamPt), el espaciado entre
	// letras y el desplazamiento en puntos, y mayúsculas, versalitas, oculto y la negrita o la
	// cursiva quitadas a propósito (un título sin negrita).
	fuente, generica, fondo, borde        string
	tamPt, espaciado, posicion            float64
	mayus, versalitas, oculto, sinB, sinI bool
	// sinRaya, sinMayus, sinVersalitas y sinEspaciado son lo mismo de un tramo que quita lo que da su
	// estilo propio; propio es el identificador de ese estilo de carácter (estilos_propios.go).
	sinRaya, sinMayus, sinVersalitas, sinEspaciado bool
	propio                                         string
	// contorno y sombra son sus efectos de texto decorativo (efectos_dml.go).
	contorno efectos.Contorno
	sombra   efectos.Sombra
	// raya es cómo es la de su subrayado, y tachadoDoble, que la de su tachado son dos (rayas_office.go).
	raya         efectos.Raya
	tachadoDoble bool
	// pre es `white-space: pre-wrap` (o pre) en el bloque: los blancos y los tabuladores del texto
	// son del documento y no se juntan (los de un .docx importado).
	pre bool
	// letra es el rPr de un .docx mientras se lee su párrafo, si lleva un cambio de formato sin aceptar.
	letra *letraDeTramo
	// era es, al exportar a .docx, el tramo antes del cambio de formato de `cambio`.
	era    *xrun
	cambio *xtrack
}

// xtrack es una revisión del control de cambios: la inserción («ins») o el borrado («del»)
// de un autor, con su sello de tiempo en milisegundos (0 = sin fecha).
type xtrack struct {
	kind, author string
	ts           int64
	movido       string // el nombre del movimiento, si ha cambiado de sitio (movido.go)
}

type xnote struct {
	class string // footnote o endnote
	runs  []xrun
	// rotulo es lo que enseña su llamada.
	rotulo string
}

type ximage struct {
	src           string
	width, height int
	alt           string
	// svg es la versión vectorial de un dibujo de Docus (saneada, con su escena): DOCX y ODT la
	// llevan junto al PNG, que queda de respaldo para quien no pinte SVG.
	svg []byte
	// lamina es, en lugar de una imagen, una forma, un gráfico o un diagrama de Docus.
	lamina *laminas.Lamina
	// flota es el lado al que va con el texto alrededor: "left" o "right"; vacío, en su renglón.
	flota string
	// tono son sus correcciones y recorte, lo que se le quita; width y height son los de la entera.
	tono    string
	recorte slideCrop
}

type embeddedImage struct {
	ext           string
	data          []byte
	width, height int
}

// embedded es la imagen tal cual, con las medidas de lo que se ve de ella.
//
// La validación es común a DOCX/ODF: solo PNG/JPEG/GIF embebidos, con cabecera
// coherente con el MIME. DecodeConfig no descomprime todos los píxeles.
func (img *ximage) embedded() *embeddedImage {
	ext, data, ok := decodeDataURL(img.src)
	if !ok {
		return nil
	}
	config, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || config.Width <= 0 || config.Height <= 0 {
		return nil
	}
	if format != ext && (format != "jpeg" || ext != "jpg") {
		return nil
	}
	width, height := img.width, img.height
	if width <= 0 {
		width = config.Width
	}
	if height <= 0 {
		height = config.Height
	}
	width, height = img.recorte.aLaVista(width, height)
	return &embeddedImage{ext: ext, data: data, width: min(width, 10000), height: min(height, 10000)}
}

// hasFmt indica si el run lleva algún formato de carácter (para omitir rPr/span).
func (r xrun) hasFmt() bool {
	return r.b || r.i || r.u || r.strike || r.color != "" || r.vert != "" || r.propio != "" || r.sinB || r.sinI || r.sinRaya || r.contorno.Px > 0 || r.tipografiaODF() != ""
}

// xpara es un párrafo con estilo de bloque, alineación y (si aplica) lista.
type xpara struct {
	style string // "" | "Heading1".."Heading6" | "Quote" | "Title" | "Subtitle"
	// propio es el identificador de su estilo propio (estilos_propios.go), o "": entonces css y align
	// son, en una exportación, solo lo que el párrafo dice aparte de él.
	propio string
	id     string // ancla del bloque: a la que apunta un enlace «#id»
	align  string // "" | "center" | "right" | "justify"
	// sangria es el margen izquierdo del párrafo, en px; solo en una caja de Diapos (rtBuilder.caja).
	sangria float64
	// margen es que lleva debajo el blanco de un <p> o del final de una lista; solo con rtBuilder.vista.
	margen bool
	list   string // "" | "bullet" | "number"
	level  int    // nivel de anidamiento de lista (0-based)
	runs   []xrun
	track  *xtrack // el párrafo entero entra o sale (data-track-nodo)
	css    string  // style del bloque calculado por el importador (espaciado, sangrías, fondo…)
	// vineta es la viñeta propia de un elemento de lista importado («-»); "" es la del editor.
	vineta string
	// numeracion es el estilo de una lista numerada (apps/nucleo/office/numeracion); "" son cifras.
	// numero es el que enseña el elemento, contado como CSS; 0 es que no se sabe.
	numeracion string
	numero     int
	// casilla es el estado de un elemento de una lista de casillas del editor
	// (ul[data-checklist] > li[data-checked]): "0" sin hacer, "1" hecha, "" no es casilla.
	casilla string
	// marco es el CSS del marco de texto en el que va el párrafo (div[data-marco]); "" si no va en
	// ninguno. Lo pone el importador de .docx (framePr) y lo lee la exportación (framePrDocx).
	marco string
	// recuadro y separa son del importador de .docx (cuadros_texto.go).
	recuadro recuadroDocx
	separa   bool
	// era es el párrafo antes del cambio de formato sin aceptar de `cambio` (data-track-antes).
	era    *xpara
	cambio *xtrack
}

// text devuelve el texto plano concatenado del párrafo.
func (p xpara) plain() string {
	var b strings.Builder
	for _, r := range p.runs {
		if r.brk {
			b.WriteByte('\n')
			continue
		}
		b.WriteString(r.text)
	}
	return b.String()
}

// xcell es una celda de tabla: uno o más párrafos. colspan/rowspan (0 = 1) la combinan
// con las vecinas; tras normalize las que quedan debajo de otra combinada llevan
// covered y las coordenadas de su celda de origen.
type xcell struct {
	paras []xpara
	// bloques es el contenido, en orden, de una celda que lleva algo más que párrafos (una tabla
	// dentro, una regla); entonces paras va vacío. Solo en una exportación a DOCX, a ODT o al PDF
	// de Docus: en las demás, el texto de la tabla interior está en paras (rtBuilder.sinTablas).
	bloques          []xblock
	colspan, rowspan int
	covered          bool
	orow, ocol       int
	track            *xtrack // la fila entera entra o sale: lo llevan todas sus celdas
	header           bool    // <th>
	css              string  // style de la celda calculado por el importador (bordes, fondo…)
}

// xtable es una tabla rectangular de celdas.
type xtable struct {
	rows [][]xcell
	cols int
	css  string // style de la tabla calculado por el importador (ancho, sangría)
	// pieza es la hoja de etiquetas o el sobre que dibuja la tabla, o nil (papeleria.go).
	pieza *papeleria.Pieza
	// estilo es el de tabla que lleva, o el valor cero (estilos_tabla.go).
	estilo tablas.Estilo
	// anchos son los de sus columnas, en px, cuando no los dicen sus celdas: los de una tabla de Impress.
	anchos []float64
}

// xblock es un bloque de nivel documento: párrafo, tabla o regla horizontal.
type xblock struct {
	para  *xpara
	table *xtable
	hr    bool
	track *xtrack // la de una regla
	cols  int     // cierra una sección de esas columnas (docx_columnas.go)
	// seccion abre la sección protegida con ese identificador y finSeccion la cierra
	// (secciones_texto.go).
	seccion    string
	finSeccion bool
	hoja       int     // empieza esa sección con papel propio (hojas.go)
	pagina     bool    // un salto de página (saltos_pagina.go)
	portada    bool    // y el de la portada
	raw        string  // HTML literal construido por el importador (sección de notas)
	marco      *xmarco // el cuadro de texto en el que va o, en el importador, el que abre
}

// xdoc es un documento listo para exportar: el cuerpo y lo que en OOXML/ODF no va en él, sus hojas,
// con el papel, los encabezados y los pies (cada uno, un único párrafo en línea, que es lo que el
// editor sabe editar).
type xdoc struct {
	blocks  []xblock
	hojas   []xhoja // siempre hay una
	estilos EstilosPropios
	marca   *marcaDeAgua
	borde   *bordeDePagina
	marks   map[string]bool // ids de los <mark data-comment-id> del cuerpo
	// Comentarios, ya repartidos por exportComments.
	comments []xcomment
	byMark   map[string][]int
	points   []int
}

// documentBlocks construye el modelo rico de un documento: del HTML del editor
// (registro doc:html) si existe; si no, de los párrafos de texto plano (RGA).
func documentBlocks(s *State) []xblock {
	if h := strings.TrimSpace(s.DocumentHTML()); h != "" {
		if blk := parseHTMLBlocks(h); len(blk) > 0 {
			return blk
		}
	}
	var out []xblock
	for _, p := range splitParagraphs(s.PlainText()) {
		para := xpara{}
		if p != "" {
			para.runs = []xrun{{text: p}}
		}
		out = append(out, xblock{para: &para})
	}
	return out
}

// parseHTMLBlocks parsea un fragmento HTML del editor a bloques de documento.
func parseHTMLBlocks(fragment string) []xblock {
	return parseHTMLDoc(fragment, false).blocks
}

// parseHTMLDoc parsea el HTML del editor. Con office, el de una exportación a OOXML/ODF,
// las notas viajan con su llamada, el encabezado y el pie salen del cuerpo y el número de
// página se vuelve campo; PDF y texto plano siguen viéndolo todo en el folio.
func parseHTMLDoc(fragment string, office bool) xdoc {
	return parseHTMLDocDe(fragment, &rtBuilder{office: office})
}

// parseHTMLDocDe es parseHTMLDoc con un constructor ya preparado.
func parseHTMLDocDe(fragment string, b *rtBuilder) xdoc {
	ctx := &html.Node{Type: html.ElementNode, Data: "body", DataAtom: atom.Body}
	nodes, err := html.ParseFragment(strings.NewReader(fragment), ctx)
	if err != nil {
		return xdoc{}
	}
	office := b.office
	if office {
		b.marks = map[string]bool{}
		b.notes, b.noteBodies = collectHTMLNotes(nodes)
		soltarMovidos(nodes)
	}
	if !office {
		nodes, _ = paraLeer(nodes)
	}
	for _, n := range nodes {
		b.walk(n, xrun{})
	}
	b.flush()
	b.hoja()
	return xdoc{blocks: b.blocks, hojas: b.hojas, estilos: b.estilos, marca: b.marca, borde: b.borde, marks: b.marks}
}

// rtBuilder acumula bloques mientras recorre el árbol HTML.
type rtBuilder struct {
	blocks []xblock
	cur    *xpara // párrafo abierto (nil = ninguno)
	lists  []bool // pila de listas activas: true = ordenada (ol)
	// vinetas es, en paralelo a lists, la viñeta propia de cada lista (list-style-type con una
	// cadena, la de un .docx importado); "" es la del editor. Se hereda, como en CSS.
	vinetas []string
	// listas es, también en paralelo, la numeración y la cuenta de cada lista ordenada.
	listas []listaNumerada
	// marco es el CSS del div[data-marco] en el que se está: sus párrafos van en ese marco.
	marco      string
	depth      int // profundidad de recursión (tope anti-desbordamiento de pila)
	notes      map[string]*xnote
	noteBodies map[*html.Node]bool
	office     bool // exportación a OOXML/ODF (ver parseHTMLDoc)
	// imagenes es la exportación a PDF accesible: las imágenes (y la de respaldo de un bloque Dibujo)
	// viajan con su texto alternativo, y no como un marcador de texto, y los saltos de página también.
	imagenes bool
	// sinTablas es estar donde no cabe una tabla: en una celda de un formato que no lleva una dentro
	// de otra (el PDF de Calcus, Diapos) o en el encabezado o el pie (region). Su texto sale como párrafos, en
	// orden de lectura.
	sinTablas bool
	// caja es el texto de una caja de diapositiva (bloquesDeCaja): sus índices, el estilo de sus
	// tablas y la sangría de sus párrafos viajan también. sangria es la de los bloques en los que
	// se está: el navegador sangra metiendo el párrafo en un <blockquote> con margen.
	caja    bool
	sangria float64
	// enCita es estar en un <blockquote> con sus propios párrafos.
	enCita bool
	// vista es, además, el texto de una caja para pintarlo como se ve (pdf_diapos.go): sus tramos y
	// sus párrafos llevan todo su CSS.
	vista   bool
	hojas   []xhoja
	estilos EstilosPropios
	marca   *marcaDeAgua
	borde   *bordeDePagina
	marks   map[string]bool
	track   *xtrack // la marca de elemento entero en la que se está
}

// listaNumerada es una lista ordenada abierta: su estilo y el número de su último elemento.
type listaNumerada struct {
	estilo string
	n      int
}

// xpagina es la página de un documento, en px: la capa div[data-sytue-page] que guardan el
// editor y rico.
type xpagina struct {
	ancho, alto float64
	margenes    [4]float64 // top, right, bottom, left
	color       string     // RRGGBB; "" es el blanco
	lineas      numeracion.Lineas
	idioma      string // el del documento, uno de los 26 de la suite; "", no lo dice
	guiones     bool   // las palabras se dividen al final del renglón
}

// leerPagina lee la capa de la página; lo que no se entiende vale lo del editor (A4, 96 px).
func leerPagina(n *html.Node) *xpagina {
	num := func(v string, defecto, minimo, maximo float64) float64 {
		f, err := strconv.ParseFloat(strings.TrimSpace(v), 64)
		if err != nil || f < minimo || f > maximo {
			return defecto
		}
		return f
	}
	p := &xpagina{ancho: num(attr(n, "data-width"), 794, 96, 4000), alto: num(attr(n, "data-height"), 1123, 96, 4000)}
	m := strings.Fields(attr(n, "data-margins"))
	for i := range p.margenes {
		p.margenes[i] = 96
		if i < len(m) {
			p.margenes[i] = num(m[i], 96, 0, 2000)
		}
	}
	if c := strings.TrimPrefix(attr(n, "data-color"), "#"); len(c) == 6 && isHex(c) {
		p.color = strings.ToUpper(c)
	}
	p.lineas = numeracion.LeerLineas(attr(n, atrLineas))
	if l := attr(n, atrIdioma); i18n.IsLocale(l) {
		p.idioma = l
	}
	p.guiones = attr(n, atrGuiones) == "auto"
	return p
}

// maxWalkDepth acota el anidamiento HTML recorrido. El blob del editor está
// capado (~1 MiB) pero podría contener miles de <div> anidados: sin tope, la
// recursión desbordaría la pila y tumbaría el proceso (entrada no confiable).
const maxWalkDepth = 600

func (b *rtBuilder) flush() {
	if b.cur != nil {
		// Un <br> al final de un bloque no abre otra línea en el navegador: es el que pone el
		// editor en un párrafo vacío (<p><br></p>). Sin quitarlo, cada línea en blanco salía al
		// .docx con un salto dentro y medía el doble. Un salto con control de cambios (<del><br></del>)
		// sí es contenido del documento y se conserva.
		if n := len(b.cur.runs); n > 0 && b.cur.runs[n-1].brk && b.cur.runs[n-1].track == nil {
			b.cur.runs = b.cur.runs[:n-1]
		}
		b.blocks = append(b.blocks, xblock{para: b.cur})
		b.cur = nil
	}
}

// para garantiza un párrafo abierto (uno plano si no hay ninguno).
func (b *rtBuilder) para() *xpara {
	if b.cur == nil {
		b.open(xpara{})
	}
	return b.cur
}

// open cierra el párrafo actual y abre uno nuevo con el estilo dado.
func (b *rtBuilder) open(p xpara) {
	b.flush()
	if p.marco == "" {
		p.marco = b.marco
	}
	if b.caja {
		p.sangria += b.sangria
	} else if b.office {
		p.css = conMargenIzquierdo(p.css, b.sangria)
	}
	if b.enCita && p.style == "" && p.list == "" {
		p.style = "Quote"
	}
	p.track = b.track
	b.cur = &p
}

var reWS = expresion.Perezosa(`[ \t\r\n\f]+`)

func (b *rtBuilder) addText(s string, f xrun) {
	if s == "" {
		return
	}
	if f.pre {
		f.text = s
		b.para().runs = append(b.para().runs, f)
		return
	}
	collapsed := reWS.ReplaceAllString(s, " ")
	if collapsed == " " {
		// Solo espacios ASCII: preservar UN espacio si ya hay contenido o si es un tramo en
		// línea del documento al exportar a Office (no un salto de indentación entre etiquetas).
		if b.cur != nil && (len(b.cur.runs) > 0 || b.office && !strings.ContainsAny(s, "\r\n")) {
			f.text = " "
			b.cur.runs = append(b.cur.runs, f)
		}
		return
	}
	f.text = collapsed
	p := b.para()
	p.runs = append(p.runs, f)
}

func (b *rtBuilder) walk(n *html.Node, f xrun) {
	if b.noteBodies[n] {
		return // su contenido viaja con la llamada; no duplicarlo en el cuerpo
	}
	switch n.Type {
	case html.TextNode:
		b.addText(n.Data, f)
	case html.ElementNode:
		b.element(n, f)
	default:
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			b.walk(c, f)
		}
	}
}

func (b *rtBuilder) children(n *html.Node, f xrun) {
	if b.depth >= maxWalkDepth {
		return
	}
	b.depth++
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		b.walk(c, f)
	}
	b.depth--
}

// element recorre un elemento. Uno marcado entero (data-track-nodo) marca todo lo que lleva.
func (b *rtBuilder) element(n *html.Node, f xrun) {
	t := revisionDeNodo(n)
	if t == nil {
		b.elemento(n, f)
		return
	}
	f = b.revisado(f, t)
	antes := b.track
	if b.office && n.DataAtom != atom.Img { // la imagen va en el párrafo de otros
		b.track = t
	}
	b.elemento(n, f)
	b.track = antes
}

// revisado es el tramo con esa revisión: la de Office o, en los demás formatos, la raya con la que
// la pinta el editor.
func (b *rtBuilder) revisado(f xrun, t *xtrack) xrun {
	switch {
	case b.office:
		f.track = t
	case t.kind == "ins":
		f.u = true
	default:
		f.strike = true
	}
	return f
}

//nolint:gocyclo // dispatch de elementos HTML por etiqueta: ramificación inherente al mapeo
func (b *rtBuilder) elemento(n *html.Node, f xrun) {
	if n.Data == "math" {
		b.deMath(n, f)
		return
	}
	if l := strings.TrimSpace(attr(n, "lang")); l != "" {
		f.lang = l
	}
	f.tam = tamanoDeCSS(cssDeFont(n)+attr(n, "style"), f.tam)
	switch n.DataAtom {
	case atom.B, atom.Strong:
		f.b = true
		b.children(n, f)
	case atom.I, atom.Em:
		f.i = true
		b.children(n, f)
	case atom.U, atom.Ins:
		if t := b.trackOf(n); t != nil {
			f.track = t // Word y LibreOffice ya pintan la inserción: no se subraya además
		} else {
			f.u, f.raya = true, efectos.LeerRaya(attr(n, "style"))
		}
		b.children(n, f)
	case atom.S, atom.Strike, atom.Del:
		if t := b.trackOf(n); t != nil {
			f.track = t
		} else {
			f.strike, f.tachadoDoble = true, esDoble(attr(n, "style"))
		}
		b.children(n, f)
	case atom.A:
		b.enlace(n, f)
	case atom.Span, atom.Font:
		b.tramo(n, f)
	case atom.Mark:
		b.children(n, b.markOf(n, f))
	case atom.Br:
		b.para().runs = append(b.para().runs, xrun{brk: true, track: f.track})
	case atom.Sup, atom.Sub:
		b.indice(n, f)
	case atom.Img:
		width := atoiDefault(attr(n, "data-w"), atoiDefault(attr(n, "width"), 0))
		height := atoiDefault(attr(n, "data-h"), atoiDefault(attr(n, "height"), 0))
		f.image = &ximage{src: attr(n, "src"), width: width, height: height, alt: attr(n, "alt"), flota: ladoDeImagen(n), tono: attr(n, "data-tone"), recorte: recorteDeDatos(attr(n, "data-crop"))}
		b.para().runs = append(b.para().runs, f)
	case atom.P, atom.Div, atom.Section, atom.Article:
		b.contenedor(n, f)
	case atom.H1, atom.H2, atom.H3, atom.H4, atom.H5, atom.H6:
		lvl := int(n.Data[1] - '0')
		b.open(b.bloque(n, xpara{style: "Heading" + strconv.Itoa(lvl), sangria: b.sangriaPropia(n)}, f))
		b.children(n, b.heredado(n, f))
		b.flush()
	case atom.Blockquote:
		b.cita(n, f)
	case atom.Ul, atom.Ol:
		b.lista(n, f)
	case atom.Li:
		b.elementoLista(n, f)
	case atom.Hr:
		if b.office && n.Parent != nil && hasAttr(n.Parent, "data-footnotes") {
			break // la raya de la sección de notas es del editor: las notas viajan con su llamada
		}
		b.flush()
		b.blocks = append(b.blocks, xblock{hr: true, track: b.track})
	case atom.Table:
		b.tabla(n, f)
	case atom.Caption, atom.Td, atom.Th: // las celdas, solo con sinTablas: si no, las lee parseTable
		b.flush()
		b.children(n, b.heredado(n, f))
		b.flush()
	case atom.Figure:
		if hasAttr(n, "data-dibujo") {
			b.dibujo(n, f)
			break
		}
		if l, ok := laminas.De(n); ok {
			b.lamina(n, l, f)
			break
		}
		b.children(n, f)
	case atom.Head, atom.Script, atom.Style:
		// Metadatos y contenido ejecutable nunca forman parte del documento.
	default:
		b.children(n, f)
	}
}

// cita recorre un <blockquote>: una cita, los párrafos de una cita o, si lo ha puesto el navegador, la
// sangría de los suyos.
func (b *rtBuilder) cita(n *html.Node, f xrun) {
	m := b.sangriaPropia(n)
	if m == 0 && !llevaBloques(n) {
		b.open(b.bloque(n, xpara{style: "Quote"}, f))
		b.children(n, b.heredado(n, f))
		b.flush()
		return
	}
	b.flush()
	era, cambio := b.comoEra(n, f)
	desde, enCita := len(b.blocks), b.enCita
	b.sangria += m
	b.enCita = enCita || m == 0 && !b.caja
	b.children(n, f)
	b.flush()
	b.sangria -= m
	b.enCita = enCita
	if era != nil && len(b.blocks) == desde+1 && b.blocks[desde].para != nil {
		p := b.blocks[desde].para
		p.era, p.cambio = era, cambio
	}
}

// contenedor es un párrafo o un <div>: las capas del editor no son texto, y las secciones y las columnas
// se marcan alrededor de lo suyo.
func (b *rtBuilder) contenedor(n *html.Node, f xrun) {
	if esCapaEstilos(n) {
		b.estilos = LeerEstilos(attr(n, AtributoEstilos))
		return
	}
	if b.abrirHoja(n) || b.office && n.DataAtom == atom.Div && b.region(n, f) {
		return
	}
	if n.FirstChild == nil && (hasAttr(n, "data-bibliography") || hasAttr(n, "data-sytue-mailmerge")) {
		return // solo guarda las fuentes de las citas o el origen de la combinación: no es un párrafo
	}
	if (b.imagenes || b.office && b.depth == 0) && hasAttr(n, "data-page-break") {
		if b.marco != "" { // un cuadro de texto no se parte
			return
		}
		b.flush()
		b.blocks = append(b.blocks, xblock{pagina: true, portada: saltoDePortada(n, b.blocks)})
		return
	}
	if id := seccionDeNodo(n); b.office && id != "" {
		b.flush()
		b.blocks = append(b.blocks, xblock{seccion: id})
		b.children(n, f)
		b.flush()
		b.blocks = append(b.blocks, xblock{finSeccion: true})
		return
	}
	if cols := columnasDe(n); b.office && cols > 0 {
		b.flush()
		b.blocks = append(b.blocks, xblock{cols: 1})
		b.children(n, f)
		b.flush()
		b.blocks = append(b.blocks, xblock{cols: cols})
		return
	}
	b.parrafo(n, f)
}

// parrafo recorre un <p>. Uno con la letra de Título o de Subtítulo es ese estilo, y esa letra ya
// no va aparte en él ni en sus tramos.
func (b *rtBuilder) parrafo(n *html.Node, f xrun) {
	p := b.bloque(n, xpara{sangria: b.sangriaPropia(n), margen: b.vista && n.DataAtom == atom.P}, f)
	if raiz := b.estilos.Raiz(p.propio); raiz == "title" || raiz == "subtitle" {
		p.style = estiloWord(raiz)
	}
	if n.DataAtom == atom.P && p.propio == "" && !b.vista {
		p.style, p.css = estiloDeFirma(attr(n, "style"))
	}
	if b.office || b.vista {
		f = f.conCSS(p.css, true)
	} else {
		f, p.css = b.heredado(n, f), ""
	}
	b.open(p)
	b.children(n, f)
	b.flush()
}

// firmas son Título y Subtítulo: en el editor, párrafos con esta letra (`canvas/ordenes.ts` y
// `rico/estilo.go`), que cualquier versión conserva y pinta. En Word son sus estilos.
var firmas = []struct{ estilo, css string }{
	{"Title", "font-size:28pt;font-weight:700"},
	{"Subtitle", "font-size:14pt;color:#475569"},
}

// estiloDeFirma es el estilo de un párrafo con una de esas letras y lo que queda de su CSS sin
// ella; "" y el mismo CSS si no la lleva entera.
func estiloDeFirma(css string) (estilo, resto string) {
	ds := declaracionesCSS(css)
	igual := func(d [2]string, prop, val string) bool {
		if d[0] != prop {
			return false
		}
		if prop == "color" {
			return strings.EqualFold("#"+normalizeColor(d[1]), val)
		}
		return strings.EqualFold(d[1], val) || prop == "font-weight" && strings.EqualFold(d[1], "bold")
	}
	for _, firma := range firmas {
		quedan := slices.Clone(ds)
		for _, q := range declaracionesCSS(firma.css) {
			quedan = slices.DeleteFunc(quedan, func(d [2]string) bool { return igual(d, q[0], q[1]) })
		}
		if len(ds)-len(quedan) != 2 {
			continue
		}
		var out docxCSS
		for _, d := range quedan {
			out.add(d[0], d[1])
		}
		return firma.estilo, out.String()
	}
	return "", css
}

// enlace recorre un <a>. En una exportación a OOXML no hereda el color del párrafo: el editor lo
// pinta con el suyo, y en Word va con el azul de los enlaces salvo que su texto traiga otro.
func (b *rtBuilder) enlace(n *html.Node, f xrun) {
	if href := attr(n, "href"); href != "" {
		f.link = href
		if b.office {
			f.color = ""
		}
	}
	b.children(n, f)
}

// tramo recorre un <span> o un <font>: su color y, en una exportación a OOXML, el resto de su
// formato. El campo de página es el suyo.
func (b *rtBuilder) tramo(n *html.Node, f xrun) {
	if latex := attr(n, ecuacion.Atributo); latex != "" {
		if b.office {
			f = f.conCSS(attr(n, "style"), false)
		} else if c := styleColor(n); c != "" {
			f.color = c
		}
		b.tramoEcuacion(latex, attr(n, ecuacion.AtributoAparte) == ecuacion.AparteSi, f)
		return
	}
	if b.office && hasAttr(n, "data-page-field") {
		if v := numeracion.LeerPagina(attr(n, "data-page-field")).Valor(); v != "" {
			f.field, f.pagina, f.text = "PAGE", v, nodeText(n) // con su formato es solo el número: «iii»
			b.para().runs = append(b.para().runs, f)
			return
		}
		b.para().runs = append(b.para().runs, pageFieldRuns(nodeText(n), f)...)
		return
	}
	css := cssDeFont(n) + attr(n, "style")
	if id := attr(n, AtributoEstilo); b.office && !b.vista && b.estilos.deCaracter(id) {
		css, f = b.estilos.resto(id, css), f.conEstilo(b.estilos, id)
	} else if c := styleColor(n); c != "" {
		f.color = c
	}
	if b.office || b.vista {
		f = f.conCSS(css, false)
	}
	b.children(n, f)
}

// indice recorre un <sup> o un <sub>: la llamada a una nota, o un superíndice o subíndice, que
// la exportación a OOXML marca como tal.
func (b *rtBuilder) indice(n *html.Node, f xrun) {
	if n.DataAtom == atom.Sup {
		if note := b.notes[attr(n, "data-footnote-ref")]; note != nil {
			note.rotulo = cmp.Or(note.rotulo, strings.TrimSpace(nodeText(n)))
			b.para().runs = append(b.para().runs, xrun{note: note, track: f.track, mark: f.mark})
			return
		}
	}
	if b.office || b.caja {
		f.vert = map[atom.Atom]string{atom.Sup: "sup", atom.Sub: "sub"}[n.DataAtom]
	}
	b.children(n, f)
}

// lista recorre un <ul> o un <ol>: su tipo y su viñeta propia van a la pila para sus elementos.
func (b *rtBuilder) lista(n *html.Node, f xrun) {
	vineta := ""
	if d := len(b.vinetas); d > 0 {
		vineta = b.vinetas[d-1]
	}
	if v, ok := vinetaDeCSS(attr(n, "style")); ok && b.office {
		vineta = v
	}
	num := listaNumerada{n: atoiDefault(attr(n, "start"), 1) - 1}
	for _, d := range declaracionesCSS(attr(n, "style")) {
		if d[0] == "list-style-type" {
			num.estilo = numeracion.DeCSS(d[1])
			if num.estilo == "decimal" { // la de siempre
				num.estilo = ""
			}
		}
	}
	b.lists = append(b.lists, n.DataAtom == atom.Ol)
	b.vinetas = append(b.vinetas, vineta)
	b.listas = append(b.listas, num)
	b.children(n, f)
	b.lists = b.lists[:len(b.lists)-1]
	b.vinetas = b.vinetas[:len(b.vinetas)-1]
	b.listas = b.listas[:len(b.listas)-1]
	b.flush()
	if k := len(b.blocks) - 1; b.vista && k >= 0 && b.blocks[k].para != nil {
		b.blocks[k].para.margen = true
	}
}

// elementoLista abre el párrafo de un <li> con el tipo, el nivel y la viñeta de su lista.
func (b *rtBuilder) elementoLista(n *html.Node, f xrun) {
	kind, level, vineta := "bullet", 0, ""
	var num listaNumerada
	if d := len(b.lists); d > 0 {
		if b.lists[d-1] {
			kind = "number"
			l := &b.listas[d-1]
			l.n = atoiDefault(attr(n, "value"), l.n+1)
			num = *l
			if num.n > math.MaxInt16 { // lo que admite Word
				num.n = 0
			}
		} else {
			vineta = b.vinetas[d-1]
		}
		level = d - 1
	}
	casilla := ""
	if kind == "bullet" && n.Parent != nil && n.Parent.DataAtom == atom.Ul && hasAttr(n.Parent, "data-checklist") {
		casilla = map[bool]string{false: "0", true: "1"}[attr(n, "data-checked") == "1"]
		vineta = marcaCasilla(casilla == "1") // en Word, la casilla es la viñeta
	}
	b.open(b.bloque(n, xpara{
		list: kind, level: level, vineta: vineta, casilla: casilla, numeracion: num.estilo, numero: max(num.n, 0),
	}, f))
	b.children(n, b.heredado(n, f))
	b.flush()
}

// marcaCasilla es la marca de una casilla del editor en los formatos que tienen los símbolos
// (Word, LibreOffice, HTML, Markdown): ☐ sin hacer, ☑ hecha.
func marcaCasilla(hecha bool) string {
	if hecha {
		return "☑"
	}
	return "☐"
}

// conCasillaEnTexto es el párrafo de una casilla con su marca escrita delante del texto y sin
// lista, para los formatos que no tienen una viñeta propia por elemento (ODT, PDF): la marca
// es la que pueden pintar sus fuentes.
func (p xpara) conCasillaEnTexto(marca string) xpara {
	p.list, p.vineta = "", ""
	p.runs = append([]xrun{{text: marca + " "}}, p.runs...)
	return p
}

// bloque es p con lo que dice el elemento n: su ancla, su estilo propio, su alineación y, en una
// exportación a OOXML u ODF o con vista, el CSS que lee pPrDocx. En las demás (PDF, texto) no se usa.
func (b *rtBuilder) bloque(n *html.Node, p xpara, f xrun) xpara {
	p.era, p.cambio = b.comoEra(n, f)
	p.id, p.align = attr(n, "id"), styleAlign(n)
	if id := attr(n, AtributoEstilo); b.estilos.deParrafo(id) {
		p.propio = id
	}
	if !b.office && !b.vista {
		return p
	}
	p.css = attr(n, "style")
	if p.propio != "" && !b.vista {
		p.css, p.align = b.estilos.resto(p.propio, p.css), ""
		if m := reTextAlign.FindStringSubmatch(p.css); m != nil {
			p.align = m[1]
		}
	}
	return p
}

// cssTabla es el `style` de una tabla o de una celda: lo leen la exportación a OOXML y la de una
// tabla de Diapos (slides_tabla.go).
func (b *rtBuilder) cssTabla(n *html.Node) string {
	if !b.office && !b.caja {
		return ""
	}
	return attr(n, "style")
}

// sangriaPropia es el margen izquierdo, en px, de un bloque de una caja de Diapos o de lo que mete Chromium
// para sangrar. El de los demás bloques va en su CSS.
func (b *rtBuilder) sangriaPropia(n *html.Node) float64 {
	if !b.caja {
		return SangriaDeCita(n)
	}
	return margenIzquierdo(n)
}

// heredado es el formato que un bloque da a su texto: lo heredable de su `style` (tipografía,
// tamaño, color, negrita…), como en CSS. En la exportación a OOXML, lo que su estilo propio no da
// ya; en las demás, solo la letra de un estilo propio, que si no se perdería (el PDF).
func (b *rtBuilder) heredado(n *html.Node, f xrun) xrun {
	id := attr(n, AtributoEstilo)
	switch propio := b.estilos.deParrafo(id); {
	case b.office && propio && !b.vista:
		return f.conCSS(b.estilos.resto(id, attr(n, "style")), true)
	case b.office || b.vista:
		return f.conCSS(attr(n, "style"), true)
	case propio:
		g := xrun{}.conCSS(attr(n, "style"), true)
		f.b, f.i, f.u, f.strike, f.color = f.b || g.b, f.i || g.i, f.u || g.u, f.strike || g.strike, cmpOr(g.color, f.color)
	}
	return f
}

// dibujo vuelca un bloque «Dibujo» de Docus (<figure data-dibujo>): su imagen de respaldo PNG
// (<img data-dibujo-respaldo>, la pinta el navegador al guardar) en un párrafo propio y centrado.
// Ni el <svg> vecino ni el JSON de la escena se recorren: los rótulos del dibujo saldrían como
// texto suelto en el párrafo. Sin respaldo (el navegador no pudo rasterizar) o en los formatos
// de solo texto (PDF, texto plano) queda un marcador con el texto alternativo, que es lo único
// que un lector sin imagen puede conservar.
func (b *rtBuilder) dibujo(n *html.Node, f xrun) {
	img, alt := dibujoPartes(n)
	b.open(xpara{align: "center"})
	if img != nil && (b.office || b.imagenes) {
		if attr(img, "alt") == "" && alt != "" {
			img.Attr = append(img.Attr, html.Attribute{Key: "alt", Val: alt})
		}
		b.element(img, f)
		if runs := b.para().runs; b.office && len(runs) > 0 && runs[len(runs)-1].image != nil {
			if svg := buscarSVG(n); svg != nil {
				runs[len(runs)-1].image.svg = svgDeDibujo(svg, attr(n, "data-escena"))
			}
		}
	} else {
		marca := "[dibujo]"
		if alt != "" {
			marca = "[dibujo: " + alt + "]"
		}
		f.i = true
		f.text = marca
		b.para().runs = append(b.para().runs, f)
	}
	b.flush()
}

// dibujoPartes busca en un <figure data-dibujo> su imagen de respaldo y su texto alternativo:
// el del propio <img> y, si no lo tiene, la descripción o el título del <svg> vecino.
func dibujoPartes(n *html.Node) (img *html.Node, alt string) {
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		switch {
		case c.Type != html.ElementNode:
		case c.DataAtom == atom.Img && hasAttr(c, "data-dibujo-respaldo"):
			if img == nil {
				img = c
			}
		case c.Data == "svg" && alt == "":
			alt = svgTextoAlternativo(c)
		}
	}
	if img != nil && attr(img, "alt") != "" {
		alt = attr(img, "alt")
	}
	return img, alt
}

// svgTextoAlternativo es el <desc> de un <svg> o, sin él, su <title>.
func svgTextoAlternativo(svg *html.Node) string {
	titulo := ""
	for d := svg.FirstChild; d != nil; d = d.NextSibling {
		if d.Type != html.ElementNode {
			continue
		}
		switch d.Data {
		case "desc":
			if txt := strings.TrimSpace(nodeText(d)); txt != "" {
				return txt
			}
		case "title":
			if titulo == "" {
				titulo = strings.TrimSpace(nodeText(d))
			}
		}
	}
	return titulo
}

// tabla recorre una <table>. Su título (<caption>) sale delante como un párrafo, igual que al pegar
// en Docus (rico/pegar.go).
//
// ponytail: en una caja de Diapos el título no sale: con otro párrafo, la tabla dejaría de ser una
// tabla de PowerPoint (tablaDeCaja).
func (b *rtBuilder) tabla(n *html.Node, f xrun) {
	b.flush()
	if b.sinTablas {
		b.children(n, f)
		b.flush()
		return
	}
	for c := n.FirstChild; c != nil && !b.caja; c = c.NextSibling {
		if c.DataAtom == atom.Caption {
			b.element(c, f)
		}
	}
	if t := parseTable(n, b.depth, b); t != nil {
		b.blocks = append(b.blocks, xblock{table: t})
	}
}

// parseTable extrae una tabla rectangular.
// `depth` propaga la profundidad de recursión (tablas anidadas cuentan hacia el
// tope maxWalkDepth para no desbordar la pila con entrada no confiable).
func parseTable(n *html.Node, depth int, p *rtBuilder) *xtable {
	if depth >= maxWalkDepth {
		return nil
	}
	t := &xtable{estilo: tablas.Leer(attr(n, tablas.Atributo))}
	var walkRows func(node *html.Node)
	walkRows = func(node *html.Node) {
		for c := node.FirstChild; c != nil; c = c.NextSibling {
			if c.Type != html.ElementNode {
				continue
			}
			switch c.DataAtom {
			case atom.Thead, atom.Tbody, atom.Tfoot:
				walkRows(c)
			case atom.Tr:
				if row := parseTableRow(c, depth, p); len(row) > 0 {
					t.rows = append(t.rows, row)
					if len(row) > t.cols {
						t.cols = len(row)
					}
				}
			default:
				// colgroup/col y demás no aportan celdas; el caption lo pone rtBuilder.tabla.
			}
		}
	}
	walkRows(n)
	if len(t.rows) == 0 {
		return nil
	}
	t.css = p.cssTabla(n)
	t.normalize()
	if pieza, ok := papeleria.DeTabla(n); ok && n.Parent == nil && !p.caja {
		t.pieza = &pieza
	}
	return t
}

// parseTableRow extrae las celdas (<td>/<th>) de una fila <tr>.
func parseTableRow(tr *html.Node, depth int, p *rtBuilder) []xcell {
	var row []xcell
	t := cmp.Or(revisionDeNodo(tr), p.track)
	if t != nil && t.movido != "" { // una fila entra o sale: Word no la tiene movida
		sin := *t
		sin.movido, t = "", &sin
	}
	for cell := tr.FirstChild; cell != nil; cell = cell.NextSibling {
		if cell.Type != html.ElementNode {
			continue
		}
		if cell.DataAtom == atom.Td || cell.DataAtom == atom.Th {
			xc := parseTableCell(cell, depth, p, t)
			if t == nil {
				p.celdaDeAntes(cell, &xc, depth)
			}
			xc.track = t
			xc.header = cell.DataAtom == atom.Th
			xc.css = p.cssTabla(cell)
			xc.colspan = atoiDefault(attr(cell, "colspan"), 1)
			xc.rowspan = atoiDefault(attr(cell, "rowspan"), 1)
			row = append(row, xc)
		}
	}
	return row
}

// parseTableCell lee una celda de tabla: sus párrafos (al menos uno) o, si en DOCX, en ODT o en el
// PDF de Docus lleva algo más, sus bloques. Una regla dentro de una celda no tiene texto y en los demás formatos no sale.
// La celda hereda del cuerpo lo que cambia el mapeo (notas, exportación a OOXML/ODF, anclas de
// comentario): una revisión o un comentario dentro de una tabla es igual de real.
func parseTableCell(cell *html.Node, depth int, p *rtBuilder, t *xtrack) xcell {
	cb := &rtBuilder{depth: depth + 1, notes: p.notes, office: p.office, marks: p.marks, imagenes: p.imagenes, marco: p.marco, caja: p.caja, vista: p.vista, estilos: p.estilos, sinTablas: !p.office}
	var f xrun
	if t != nil {
		f = cb.revisado(f, t)
	}
	cb.children(cell, cb.heredado(cell, f))
	cb.flush()
	if p.office && slices.ContainsFunc(cb.blocks, func(b xblock) bool { return b.para == nil || p.imagenes && b.marco != nil }) {
		return xcell{bloques: cb.blocks}
	}
	xc := xcell{}
	for _, blk := range cb.blocks {
		if blk.para != nil {
			xc.paras = append(xc.paras, *blk.para)
		}
	}
	if len(xc.paras) == 0 {
		xc.paras = []xpara{{marco: p.marco}}
	}
	return xc
}

// --- helpers de atributos/estilo HTML ---

func hasAttr(n *html.Node, key string) bool {
	return slices.ContainsFunc(n.Attr, func(a html.Attribute) bool { return a.Key == key })
}

func nodeText(n *html.Node) string {
	if n.Type == html.TextNode {
		return n.Data
	}
	var b strings.Builder
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		b.WriteString(nodeText(c))
	}
	return b.String()
}

// pageFieldRuns reparte el texto de un campo de página («Página 1 de 5») en literales y
// campos: la primera cifra es PAGE y la segunda NUMPAGES. // ponytail: el texto lo pone la
// vista en su idioma y solo trae dos números; un campo con más cifras las deja literales.
func pageFieldRuns(text string, f xrun) []xrun {
	var out []xrun
	n := 0
	for text != "" {
		i := strings.IndexAny(text, "0123456789")
		if i < 0 {
			i = len(text)
		}
		if i > 0 {
			r := f
			r.text = text[:i]
			out = append(out, r)
			text = text[i:]
			continue
		}
		j := 0
		for j < len(text) && text[j] >= '0' && text[j] <= '9' {
			j++
		}
		r := f
		r.text = text[:j]
		if n < 2 {
			r.field = []string{"PAGE", "NUMPAGES"}[n]
		}
		n++
		out = append(out, r)
		text = text[j:]
	}
	return out
}

// markOf marca los tramos de un <mark data-comment-id> con el id de su comentario (solo en
// una exportación a OOXML/ODF) y apunta el ancla.
func (b *rtBuilder) markOf(n *html.Node, f xrun) xrun {
	if id := attr(n, "data-comment-id"); b.office && id != "" {
		if b.marks == nil {
			b.marks = map[string]bool{}
		}
		b.marks[id] = true
		f.mark = id
	}
	return f
}

// trackOf es la revisión de un <ins>/<del data-track> en una exportación a OOXML/ODF; en
// las demás (PDF) sigue siendo subrayado y tachado.
func (b *rtBuilder) trackOf(n *html.Node) *xtrack {
	if !b.office || !hasAttr(n, "data-track") {
		return nil
	}
	ts, _ := strconv.ParseInt(attr(n, "data-ts"), 10, 64)
	return &xtrack{kind: n.Data, author: attr(n, "data-author"), ts: ts, movido: attr(n, AtributoTrackMovido)}
}

// region saca del cuerpo lo que en OOXML/ODF no va en él: el encabezado o el pie, que se queda en su hoja
// como UN párrafo en línea (las líneas de más, y las celdas de una tabla, se unen con saltos), la capa de
// la página y el marco de texto.
func (b *rtBuilder) region(n *html.Node, f xrun) bool {
	if clase, variante, ok := regionDeNodo(n); ok {
		b.flush()
		h := b.hoja()
		if h.regiones[clase][variante] == nil { // de dos iguales vale la primera
			h.regiones[clase][variante] = b.textoDeRegion(n, f)
			if variante == varNormal {
				h.distinta[clase] = hasAttr(n, atrDistinta)
			}
		}
		return true
	}
	switch {
	case hasAttr(n, "data-sytue-page"):
		b.hoja()
		b.hojas[0].pagina = leerPagina(n)
	case hasAttr(n, "data-sytue-watermark"):
		b.marca = leerMarcaDeAgua(n)
	case hasAttr(n, "data-sytue-page-border"):
		b.borde = leerBordeDePagina(n)
	case hasAttr(n, "data-marco"):
		// Un marco de texto: sus párrafos llevan su framePr (framePrDocx); el div no es un párrafo.
		b.flush()
		fuera, desde := b.marco, len(b.blocks)
		b.marco = attr(n, "style")
		b.children(n, f)
		b.flush()
		suyo := &xmarco{css: b.marco}
		for i := desde; i < len(b.blocks); i++ {
			b.blocks[i].marco = cmp.Or(b.blocks[i].marco, suyo)
		}
		b.marco = fuera
	default:
		return false
	}
	return true
}

func (b *rtBuilder) textoDeRegion(n *html.Node, f xrun) *xpara {
	sub := &rtBuilder{office: true, vista: b.vista, imagenes: b.imagenes, depth: b.depth, sinTablas: true, estilos: b.estilos}
	sub.open(xpara{})
	sub.children(n, f)
	sub.flush()
	p := &xpara{align: styleAlign(n)}
	for _, blk := range sub.blocks {
		if blk.para == nil {
			continue
		}
		p.align = cmp.Or(p.align, blk.para.align)
		if len(p.runs) > 0 {
			p.runs = append(p.runs, xrun{brk: true})
		}
		p.runs = append(p.runs, blk.para.runs...)
	}
	return p
}

func attr(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val
		}
	}
	return ""
}

// cssDeFont es, como CSS, la letra y el tamaño de un <font>: lo que escriben otros programas y escribía el
// navegador. Su color lo lee styleColor.
func cssDeFont(n *html.Node) (css string) {
	if n.DataAtom != atom.Font {
		return ""
	}
	if f := attr(n, "face"); f != "" && !strings.ContainsAny(f, ";{}") {
		css = "font-family:" + f + ";"
	}
	if t := tallasDeFont[attr(n, "size")]; t != "" {
		css += "font-size:" + t + ";"
	}
	return css
}

var tallasDeFont = map[string]string{
	"1": "x-small", "2": "small", "3": "medium", "4": "large", "5": "x-large", "6": "xx-large", "7": "xxx-large",
}

// tamanoDeCSS es el tamaño en px que el editor de Diapos pone a un tramo o a su párrafo, que
// heredan sus tramos como en CSS; `heredado` si el elemento no dice uno.
func tamanoDeCSS(css string, heredado float64) float64 {
	m := reCSSFontSize.FindStringSubmatch(css)
	if m == nil {
		return heredado
	}
	if px, ok := pxDePeldano[strings.ToLower(m[3])]; ok {
		return px
	}
	v, err := strconv.ParseFloat(m[1], 64)
	if err != nil {
		return heredado
	}
	if strings.EqualFold(m[2], "pt") {
		v *= 4.0 / 3
	}
	if v <= 0 || v >= 1000 {
		return heredado
	}
	return v
}

// pxDePeldano son los peldaños de `execCommand('fontSize')`, lo que escribía la cinta de
// Diapos hasta 2026-12-28, con lo que miden en el escenario.
var pxDePeldano = map[string]float64{
	"x-small": 10, "small": 13, "medium": 16, "large": 18, "x-large": 24, "xx-large": 32, "xxx-large": 48,
}

// styleAlign lee text-align del atributo style (o del atributo align).
func styleAlign(n *html.Node) string {
	css := attr(n, "style")
	if m := reTextAlign.FindStringSubmatch(css); m != nil {
		switch strings.ToLower(strings.TrimSpace(m[1])) {
		case "center", "right", "justify", "left":
			return strings.ToLower(strings.TrimSpace(m[1]))
		}
	}
	switch strings.ToLower(attr(n, "align")) {
	case "center", "right", "justify":
		return strings.ToLower(attr(n, "align"))
	}
	return ""
}

var (
	reTextAlign = expresion.Perezosa(`(?i)text-align\s*:\s*([a-z]+)`)
	reCSSColor  = expresion.Perezosa(`(?i)(?:^|;)\s*color\s*:\s*([^;]+)`)
	// reCSSFontSize es el font-size que escribe el editor de Diapos en un tramo: px, pt o un
	// peldaño con nombre (Chrome escribe el mayor como `-webkit-xxx-large`).
	reCSSFontSize = expresion.Perezosa(`(?i)(?:^|;)\s*font-size\s*:\s*(?:(\d+(?:\.\d+)?)(px|pt)|(?:-webkit-)?((?:x{1,3}-)?(?:small|large)|medium))\b`)
)

// styleColor lee un color de texto (#hex, rgb() o atributo color de <font>).
func styleColor(n *html.Node) string {
	if m := reCSSColor.FindStringSubmatch(attr(n, "style")); m != nil {
		if c := normalizeColor(strings.TrimSpace(m[1])); c != "" {
			return c
		}
	}
	if c := normalizeColor(attr(n, "color")); c != "" {
		return c
	}
	return ""
}

var reRGB = expresion.Perezosa(`(?i)rgba?\(\s*(\d+)\s*,\s*(\d+)\s*,\s*(\d+)`)

// normalizeColor convierte "#abc", "#aabbcc" o "rgb(r,g,b)" a "RRGGBB" en mayúsculas.
func normalizeColor(s string) string {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, "#") {
		hex := s[1:]
		if len(hex) == 3 {
			hex = string([]byte{hex[0], hex[0], hex[1], hex[1], hex[2], hex[2]})
		}
		if len(hex) == 6 && isHex(hex) {
			return strings.ToUpper(hex)
		}
		return ""
	}
	if m := reRGB.FindStringSubmatch(s); m != nil {
		r, _ := strconv.Atoi(m[1])
		g, _ := strconv.Atoi(m[2])
		bl, _ := strconv.Atoi(m[3])
		if r <= 255 && g <= 255 && bl <= 255 {
			return strings.ToUpper(hexByte(r) + hexByte(g) + hexByte(bl))
		}
	}
	return ""
}

func isHex(s string) bool {
	for i := 0; i < len(s); i++ {
		c := s[i]
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') && (c < 'A' || c > 'F') {
			return false
		}
	}
	return true
}

func hexByte(v int) string {
	const digits = "0123456789ABCDEF"
	return string([]byte{digits[(v>>4)&0xF], digits[v&0xF]})
}

// ladoDeImagen es el lado al que flota una imagen: «cuadrado» y «estrecho» llevan el texto alrededor.
func ladoDeImagen(n *html.Node) string {
	switch lado := attr(n, "data-align"); attr(n, "data-wrap") {
	case "square", "tight":
		if lado != "right" {
			lado = "left"
		}
		return lado
	case "":
		if lado = estiloCSS(attr(n, "style"))["float"]; lado == "left" || lado == "right" {
			return lado
		}
	}
	return ""
}
