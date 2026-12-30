// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"encoding/xml"
	"slices"
	"strconv"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/office/ecuacion"
	"git.sytue.eu/sytue/one/apps/nucleo/office/numeracion"
)

// Importadores OASIS ODF (.odt/.ods/.odp) -> modelos del editor. Reverso de
// export_odt.go / export_sheet.go / export_slides.go: parsean content.xml (con
// los estilos automáticos para el formato) y reconstruyen doc:html / doc:sheet /
// doc:slides. Clean-room sobre OASIS ODF 1.3 con encoding/xml.

// --- ODT (texto) -> doc:html ---

// importOdtComments convierte los bytes de un .odt en (KindDocument, HTML) y, con comments, deja el ancla de cada comentario en el
// HTML y devuelve los comentarios (ver comments_office.go).
func importOdtComments(data []byte, comments bool, p *presupuesto) (Kind, string, []ImportedComment, error) {
	files, err := readZip(data)
	if err != nil {
		return "", "", nil, err
	}
	content := files["content.xml"]
	if len(content) == 0 {
		return "", "", nil, wrapFormat("odt: falta content.xml")
	}
	styles := parseODFStyles(content)
	blocks, raw := parseODTBody(content, styles, files, comments, p)
	htmlStr := blocksToHTML(blocks)
	if htmlStr == "" {
		htmlStr = "<p></p>"
	}
	var imported []ImportedComment
	if comments {
		imported = importedComments(raw)
	}
	return KindDocument, htmlStr, imported, nil
}

// odfStyleInfo resume el formato de un estilo automático ODF.
type odfStyleInfo struct {
	run   xrun   // formato de carácter (familia text)
	align string // alineación (familia paragraph)
	hr    bool   // párrafo-regla (border-bottom)
	quote bool   // hereda del estilo de cita de LibreOffice
	padre string // el estilo común del que cuelga
	// sinB y sinI quitan a propósito la negrita o la cursiva que daría el estilo común.
	sinB, sinI bool
	fill       string // relleno #RRGGBB (familia graphic)
	stroke     string // trazo #RRGGBB (familia graphic)
	margen     string // margen izquierdo del párrafo, como lo dice el estilo
	cols       int    // columnas (familia section)
	// maestra es la página maestra que aplica (nil si no dice nada), numero, desde dónde cuenta, y salta,
	// que empieza página.
	maestra *string
	numero  string
	salto   string // su fo:break-before
	// saltaTras dice que detrás acaba su página, y ancla, que es el de un párrafo que solo está para
	// anclar un cuadro de texto o un salto (cuadros_odf.go).
	saltaTras, ancla bool
	linea            int // el número con el que empieza la cuenta de los renglones; 0, no lo dice
}

// parseODFStyles lee <office:automatic-styles> a un mapa nombre->formato.
func parseODFStyles(content []byte) map[string]odfStyleInfo {
	out := map[string]odfStyleInfo{}
	var doc struct {
		Styles []struct {
			Name      string  `xml:"name,attr"`
			Family    string  `xml:"family,attr"`
			Parent    string  `xml:"parent-style-name,attr"`
			Maestra   *string `xml:"master-page-name,attr"`
			TextProps struct {
				FontWeight  string `xml:"font-weight,attr"`
				FontStyle   string `xml:"font-style,attr"`
				Underline   string `xml:"text-underline-style,attr"`
				LineThrough string `xml:"text-line-through-style,attr"`
				Color       string `xml:"color,attr"`
				Position    string `xml:"text-position,attr"`
				Letra       string `xml:"font-size,attr"`
			} `xml:"text-properties"`
			ParaProps struct {
				TextAlign    string `xml:"text-align,attr"`
				BorderBottom string `xml:"border-bottom,attr"`
				MarginLeft   string `xml:"margin-left,attr"`
				Renglon      string `xml:"line-height,attr"`
				Linea        string `xml:"line-number,attr"`
				empiezaODF
			} `xml:"paragraph-properties"`
			TableProps   empiezaODF `xml:"table-properties"`
			GraphicProps struct {
				Fill        string `xml:"fill-color,attr"`
				FillType    string `xml:"fill,attr"`
				StrokeColor string `xml:"stroke-color,attr"`
			} `xml:"graphic-properties"`
			SectionProps odfColumnas `xml:"section-properties"`
		} `xml:"automatic-styles>style"`
	}
	if xml.Unmarshal(content, &doc) != nil {
		return out
	}
	for _, s := range doc.Styles {
		info := odfStyleInfo{}
		info.run.b = s.TextProps.FontWeight == "bold"
		info.run.i = s.TextProps.FontStyle == "italic"
		info.run.u = s.TextProps.Underline != "" && s.TextProps.Underline != "none"
		info.run.strike = s.TextProps.LineThrough != "" && s.TextProps.LineThrough != "none"
		info.run.color = normalizeColor(s.TextProps.Color)
		switch pos := s.TextProps.Position; {
		case strings.HasPrefix(pos, "super"):
			info.run.vert = "sup"
		case strings.HasPrefix(pos, "sub"):
			info.run.vert = "sub"
		}
		info.align = odfAlignToInternal(s.ParaProps.TextAlign)
		info.margen = s.ParaProps.MarginLeft
		info.hr = strings.Contains(s.ParaProps.BorderBottom, "solid")
		info.quote, info.padre = s.Parent == odfQuoteStyle, s.Parent
		info.sinB, info.sinI = s.TextProps.FontWeight == "normal", s.TextProps.FontStyle == "normal"
		info.fill = normalizeColor(s.GraphicProps.Fill)
		info.stroke = normalizeColor(s.GraphicProps.StrokeColor)
		info.cols = s.SectionProps.n()
		info.maestra = s.Maestra
		info.ancla = s.TextProps.Letra == "1pt" && s.ParaProps.Renglon == "1pt"
		info.numero = cmpOr(s.ParaProps.Numero, s.TableProps.Numero)
		info.salto = cmpOr(s.ParaProps.Salto, s.TableProps.Salto)
		info.saltaTras = s.ParaProps.Tras == "page"
		info.linea = atoiDefault(s.ParaProps.Linea, 0)
		out[s.Name] = info
	}
	return out
}

// empiezaODF es cómo empieza un párrafo o una tabla: si salta de página y con qué número.
type empiezaODF struct {
	Numero string `xml:"page-number,attr"`
	Salto  string `xml:"break-before,attr"`
	Tras   string `xml:"break-after,attr"`
}

// odfColumnas son las columnas de una sección o de una página (style:columns, §17.12).
type odfColumnas struct {
	Columnas struct {
		N string `xml:"column-count,attr"`
	} `xml:"columns"`
}

// n son las columnas, hasta las que sabe el editor.
func (c odfColumnas) n() int { return min(maxColumnas, max(1, atoiDefault(c.Columnas.N, 1))) }

// enColumnas pone el cuerpo en las columnas de su página, si las tiene y ninguna sección dice las
// suyas.
func enColumnas(blocks []xblock, n int) []xblock {
	if n < 2 || len(blocks) == 0 || slices.ContainsFunc(blocks, func(b xblock) bool { return strings.HasPrefix(b.raw, abreColumnas) }) {
		return blocks
	}
	return append(append([]xblock{abrirColumnas(n)}, blocks...), cerrarColumnas)
}

// odfQuoteStyle es el estilo de cita de LibreOffice: su nombre interno no se traduce.
const odfQuoteStyle = "Quotations"

func odfAlignToInternal(a string) string {
	switch a {
	case "center":
		return "center"
	case "end", "right":
		return "right"
	case "justify":
		return "justify"
	}
	return ""
}

// parseODTBody recorre <office:text> reconstruyendo bloques de documento.
func parseODTBody(content []byte, styles map[string]odfStyleInfo, files map[string][]byte, comments bool, p *presupuesto) ([]xblock, []*rawComment) {
	dec := p.decodificador(content)
	d := &odfDec{dec: dec, styles: styles, listSty: parseODFListStyles(content), files: files, doc: true, propios: leerPropiosODF(files["styles.xml"], content)}
	if comments {
		d.cm = newODFComments(content)
	}
	// Avanzar hasta <office:text>.
	for {
		tok, err := dec.Token()
		if err != nil {
			return nil, nil
		}
		if se, ok := tok.(xml.StartElement); ok && se.Name.Local == "text" {
			d.hojas = leerHojasODF(files)
			if d.propios.algunoDivide() {
				d.hojas.guiones.divide, d.hojas.idioma = map[string]bool{}, d.propios.idiomaODF()
			}
			blocks := append(d.readTextBlocks("text", "", 0), d.cuadros...) // los que se quedaran sin párrafo
			d.hojas.sinNumeros(blocks)
			d.hojas.guiones.sinGuiones(blocks)
			capa := d.hojas.capaPagina()
			if pieza := piezaDe(blocks); pieza != nil {
				capa, blocks = pieza.CapaPagina(), sinFinDePieza(blocks)
			}
			blocks = d.hojas.cuerpo(blocks, p)
			if capa != "" {
				blocks = append([]xblock{{raw: capa}}, blocks...)
			}
			if capa := CapaEstilos(d.propios.estilosPropios()); capa != "" {
				blocks = append([]xblock{{raw: capa}}, blocks...)
			}
			if sec := footnotesSection(d.notes); sec != "" {
				blocks = append(blocks, xblock{raw: sec})
			}
			return blocks, d.cm.rawList()
		}
	}
}

type odfDec struct {
	dec       *xml.Decoder
	styles    map[string]odfStyleInfo
	listSty   map[string][]string  // <text:list-style> -> tipo de lista por nivel
	files     map[string][]byte    // partes del paquete (para los medios embebidos)
	notes     []string             // notas al pie citadas, en orden de llamada
	depth     int                  // profundidad de recursión (listas/spans/tablas anidados)
	doc       bool                 // texto, no presentación: los campos de página son campos
	changes   map[string]odfChange // text:changed-region por id (control de cambios)
	cm        *odfComments         // comentarios del fichero, si se piden
	track     *xtrack              // inserción abierta entre text:change-start y text:change-end
	protegida bool                 // se está dentro de un text:section protegido
	columnas  bool                 // se está dentro de un text:section con columnas
	propios   odfPropios           // los estilos comunes del autor (estilos_propios_odf.go)
	parrafo   string               // el estilo propio del párrafo en curso, o ""
	indice    bool                 // se está dentro de un índice: sus enlaces van a marcas que no se leen
	hojas     *hojasODF            // las del cuerpo de un texto (hojas_odf.go); nil en lo demás
	enCelda   bool                 // se está dentro de una tabla o de un cuadro, donde no empieza ninguna
	cuadros   []xblock             // los cuadros de texto que ancla el párrafo que se lee (cuadros_odf.go)
	enCuadro  bool                 // se está dentro de uno
	trasSalto bool                 // lo último ha sido un salto de los que van detrás de su párrafo
	graficos  map[string]estiloGraficoODF
	numero    numeracion.Pagina // el formato y el comienzo del número de página, en un encabezado o un pie
	// paginaW y paginaH son el ancho y el alto de la diapositiva en cm: las cajas de una
	// presentación van en % de ellos.
	paginaW, paginaH float64
	odpState         // lo propio de una presentación (import_odp.go)
}

// maxODFDepth acota el anidamiento recorrido en content.xml (entrada no confiable:
// listas/spans/tablas anidados en profundidad podrían desbordar la pila).
const maxODFDepth = 500

// descend ejecuta fn incrementando el contador de profundidad; si se supera el
// tope, salta el subárbol del elemento actual en lugar de recursar.
func (d *odfDec) descend(fn func()) {
	if d.depth >= maxODFDepth {
		_ = d.dec.Skip()
		return
	}
	d.depth++
	fn()
	d.depth--
}

// readTextBlocks lee bloques de texto ODF hasta el cierre de `until`. `list` es
// el tipo de lista activo ("bullet"/"number"/"") heredado del <text:list> padre y
// `depth` cuántos <text:list> hay abiertos (0 = fuera de lista): el nivel de
// anidamiento del ítem es depth-1. En ODF las sublistas son un <text:list> DENTRO
// de un <text:list-item>, así que la recursión ya marca el nivel.
func (d *odfDec) readTextBlocks(until, list string, depth int) []xblock {
	var blocks []xblock
	for {
		tok, err := d.dec.Token()
		if err != nil {
			return blocks
		}
		switch t := tok.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "h":
				blocks = append(blocks, d.empiezaHoja(t)...)
				lvl := atoiDefault(attrLocal(t, "outline-level"), 1)
				if lvl < 1 || lvl > 6 {
					lvl = 1
				}
				p := xpara{style: "Heading" + strconv.Itoa(lvl), align: d.paraAlign(t)}
				p.runs = d.conPropio(t, &p, "h")
				d.darFormato(t, &p)
				pp := p
				blocks = d.conCuadros(blocks, xblock{para: &pp}, "")
			case "p":
				blocks = append(blocks, d.empiezaHoja(t)...)
				blocks = d.conCuadros(blocks, d.readODFPara(t, list, depth), attrLocal(t, "style-name"))
			case "list":
				kind := d.listKind(attrLocal(t, "style-name"), depth+1, list)
				d.descend(func() { blocks = append(blocks, d.readTextBlocks("list", kind, depth+1)...) })
			case "list-item":
				d.descend(func() { blocks = append(blocks, d.readTextBlocks("list-item", list, depth)...) })
			case "table":
				blocks = append(blocks, d.empiezaHoja(t)...)
				d.descend(func() {
					if tbl := d.readODFTable(t); tbl != nil {
						blocks = append(blocks, xblock{table: tbl})
					}
				})
			case "tracked-changes":
				d.readChanges()
			case "frame": // anclado a la página: su cuadro va con el párrafo siguiente
				if pieza, aparte := d.readODFImage(t); pieza != "" {
					blocks = append(blocks, xblock{para: &xpara{runs: []xrun{{raw: pieza, aparte: aparte}}}})
				}
			case "section":
				d.descend(func() { blocks = append(blocks, d.readODFSection(t, list, depth)...) })
			case "table-of-content", "illustration-index", "table-index", "object-index", "user-index", "alphabetical-index", "bibliography",
				"index-body", "index-title":
				// Un índice de Writer: su texto es del documento, como el de Word.
				fuera := d.indice
				d.indice = true
				d.descend(func() { blocks = append(blocks, d.readTextBlocks(t.Name.Local, list, depth)...) })
				d.indice = fuera
			default:
				_ = d.dec.Skip()
			}
		case xml.EndElement:
			if t.Name.Local == until {
				return blocks
			}
		}
	}
}

// readODFSection lee los bloques de un <text:section>. Una protegida del cuerpo es una sección
// protegida del editor (secciones_texto.go), y una con columnas, sus columnas.
func (d *odfDec) readODFSection(t xml.StartElement, list string, depth int) []xblock {
	protegidaFuera, columnasFuera := d.protegida, d.columnas
	protegida := depth == 0 && !d.protegida && attrLocal(t, "protected") == "true"
	cols := d.styles[attrLocal(t, "style-name")].cols
	conColumnas := depth == 0 && !d.columnas && cols > 1
	d.protegida, d.columnas = d.protegida || protegida, d.columnas || conColumnas
	blocks := d.readTextBlocks("section", list, depth)
	d.protegida, d.columnas = protegidaFuera, columnasFuera
	if conColumnas && len(blocks) > 0 {
		blocks = append(append([]xblock{abrirColumnas(cols)}, blocks...), cerrarColumnas)
	}
	if protegida {
		blocks = append(append([]xblock{{seccion: idDeSeccion(attrLocal(t, "name"))}}, blocks...), xblock{finSeccion: true})
	}
	return blocks
}

// readODFPara lee un <text:p>: de una lista, una regla horizontal, una cita o un párrafo.
func (d *odfDec) readODFPara(t xml.StartElement, list string, depth int) xblock {
	info := d.styles[attrLocal(t, "style-name")]
	p := xpara{align: info.align}
	if list != "" {
		p.list, p.level = list, depth-1
	}
	p.runs = d.conPropio(t, &p, "p")
	ecuacionesEnLinea(p.runs)
	switch {
	case list != "":
		p.style = ""
		d.darFormato(t, &p)
		return xblock{para: &p}
	case info.hr && len(p.runs) == 0:
		return xblock{hr: true}
	}
	if m := d.pxODP(info.margen); m > 0 { // solo en una presentación (d.paginaW)
		p.css = conDeclaracion(p.css, "margin-left", numeroXML(redondeo(m, 1))+"px")
	}
	if info.quote || attrLocal(t, "style-name") == odfQuoteStyle {
		p.style = "Quote"
	}
	d.darFormato(t, &p)
	return xblock{para: &p}
}

// paraAlign lee la alineación del estilo de un elemento (por style-name).
func (d *odfDec) paraAlign(se xml.StartElement) string {
	return d.styles[attrLocal(se, "style-name")].align
}

// readRuns recopila los tramos con formato de un párrafo/título ODF hasta el
// cierre de `until`, aplicando el formato heredado f (spans anidados) y enlaces.
func (d *odfDec) readRuns(until string, f xrun) []xrun {
	d.cm.paraStart(until)
	var out []xrun
	for {
		tok, err := d.dec.Token()
		if err != nil {
			return out
		}
		switch t := tok.(type) {
		case xml.CharData:
			if s := reWS.ReplaceAllString(string(t), " "); s != "" { // los del texto son text:s y text:tab
				r := f
				r.text, r.track, r.mark = s, d.track, d.cm.current()
				d.cm.quote(r.mark, s)
				out = append(out, r)
			}
		case xml.StartElement:
			switch t.Name.Local {
			case "change-start", "change-end", "change", "page-number", "page-count", "annotation", "annotation-end":
				if r, ok := d.marker(t, f); ok {
					out = append(out, r)
				}
			case "span":
				nf := d.tramoPropio(t, f)
				d.descend(func() { out = append(out, d.readRuns("span", nf)...) })
			case "a":
				nf := d.enlaceODF(t, f)
				d.descend(func() { out = append(out, d.readRuns("a", nf)...) })
			case "note": // <text:note>: nota al pie/final, con su texto dentro
				if txt := d.readODFNote(); txt != "" {
					d.notes = append(d.notes, txt)
					r := f
					r.raw = footnoteMarkerClass(len(d.notes), attrLocal(t, "note-class"))
					out = append(out, r)
				}
			case "custom-shape", "rect", "ellipse", "circle", "line", "g":
				out = append(out, d.figuraODF(t, f)...)
			case "frame": // <draw:frame> anclado al párrafo: imagen embebida
				if pieza, aparte := d.readODFImage(t); pieza != "" {
					r := f
					r.raw, r.aparte, r.track = pieza, aparte, d.track
					out = append(out, r)
				}
			case "line-break":
				out = append(out, xrun{brk: true})
				_ = d.dec.Skip()
			case "s": // espacios múltiples
				r := f
				r.text = strings.Repeat(" ", atoiDefault(attrLocal(t, "c"), 1))
				out = append(out, r)
				_ = d.dec.Skip()
			case "tab":
				r := f
				r.text = "\t"
				out = append(out, r)
				_ = d.dec.Skip()
			default:
				_ = d.dec.Skip()
			}
		case xml.EndElement:
			if t.Name.Local == until {
				return out
			}
		}
	}
}

// enlaceODF es el formato de lo que hay dentro de un <text:a>.
func (d *odfDec) enlaceODF(t xml.StartElement, f xrun) xrun {
	if href := attrLocal(t, "href"); !d.indice || !strings.HasPrefix(href, "#") {
		f.link = href
	}
	return f
}

// marker resuelve los elementos que no son texto: las marcas de revisión, los campos de
// número y total de páginas y los comentarios. Consume el elemento entero.
func (d *odfDec) marker(t xml.StartElement, f xrun) (xrun, bool) {
	switch {
	case t.Name.Local == "annotation":
		d.readAnnotation(t)
	case t.Name.Local == "annotation-end":
		d.cm.end(attrLocal(t, "name"))
		_ = d.dec.Skip()
	case strings.HasPrefix(t.Name.Local, "change"):
		defer func() { _ = d.dec.Skip() }()
		return d.changeRun(t, f)
	default:
		defer func() { _ = d.dec.Skip() }()
		return d.pageField(t, f)
	}
	return f, false
}

// odfChange es una región de cambios de ODF: quién, cuándo, de qué tipo y, si es un
// borrado, qué texto se quitó.
type odfChange struct {
	track xtrack
	text  string
	pieza string // la imagen o la ecuación que es todo lo borrado
}

// readChanges lee <text:tracked-changes> (recién abierto) a d.changes. // ponytail: del
// borrado solo se guarda el texto plano de sus párrafos, unidos por espacios.
func (d *odfDec) readChanges() {
	d.changes = map[string]odfChange{}
	var id string
	var cur odfChange
	var para strings.Builder
	paras := make([]string, 0, 1)
	for {
		tok, err := d.dec.Token()
		if err != nil {
			return
		}
		switch t := tok.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "changed-region":
				id, cur, paras = attrLocal(t, "id"), odfChange{}, paras[:0]
			case "insertion":
				cur.track.kind = "ins"
			case "deletion":
				cur.track.kind = "del"
			case "creator":
				cur.track.author = d.readTextOf("creator")
			case "date":
				cur.track.ts = parseTrackTime(strings.TrimSpace(d.readTextOf("date")))
			case "p":
				para.Reset()
				for _, r := range d.readRuns("p", xrun{}) {
					para.WriteString(r.text)
					cur.pieza = r.raw
				}
				paras = append(paras, para.String())
			}
		case xml.EndElement:
			switch t.Name.Local {
			case "changed-region":
				if cur.text = strings.Join(paras, " "); cur.text != "" {
					cur.pieza = ""
				}
				d.changes[id] = cur
			case "tracked-changes":
				return
			}
		}
	}
}

// readTextOf lee el texto de un elemento hasta su cierre.
func (d *odfDec) readTextOf(local string) string {
	var b strings.Builder
	for {
		tok, err := d.dec.Token()
		if err != nil {
			return b.String()
		}
		switch t := tok.(type) {
		case xml.CharData:
			b.Write(t)
		case xml.EndElement:
			if t.Name.Local == local {
				return b.String()
			}
		}
	}
}

// changeRun entiende las marcas de revisión del cuerpo: change-start y change-end abren y
// cierran una inserción (que afecta al texto de en medio) y change es el punto de un
// borrado, cuyo texto se trae de su región.
func (d *odfDec) changeRun(t xml.StartElement, f xrun) (xrun, bool) {
	c, known := d.changes[attrLocal(t, "change-id")]
	switch {
	case t.Name.Local == "change-end" || !known:
		d.track = nil
	case t.Name.Local == "change-start" && c.track.kind == "ins":
		tr := c.track
		d.track = &tr
	case t.Name.Local == "change" && c.track.kind == "del" && c.text+c.pieza != "":
		tr := c.track
		f.text, f.raw, f.track = c.text, c.pieza, &tr
		return f, true
	}
	return f, false
}

// pageField es el campo de número o total de páginas: de patrón en una presentación, de
// documento en un texto; en el cuerpo de una diapositiva no es nada.
func (d *odfDec) pageField(t xml.StartElement, f xrun) (xrun, bool) {
	name := t.Name.Local
	switch {
	case d.master:
		f.text = map[string]string{"page-number": "{n}", "page-count": "{total}"}[name]
	case !d.doc:
		return f, false
	case name == "page-number":
		n := d.numero
		if v := attrLocal(t, "num-format"); v != "" || n.Formato == "" {
			n.Formato, n.Desde = formatoDeODF(v), max(1, n.Desde)
		}
		f.field, f.text = "PAGE", "1"
		if n.Valor() != "" { // con su formato es solo el número: «iii»
			f.pagina, f.text = n.Valor(), n.Escrito(1)
		}
	default:
		f.field, f.text = "NUMPAGES", "1"
	}
	return f, true
}

// readODFNote lee un <text:note> y devuelve el texto de su cuerpo en HTML. La
// cita (el número original) se descarta: la numeración se rehace por orden de
// llamada, que es lo que hace el editor.
func (d *odfDec) readODFNote() string {
	var paras []string
	for {
		tok, err := d.dec.Token()
		if err != nil {
			return strings.Join(paras, "<br>")
		}
		switch t := tok.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "p":
				if h := runsToHTML(d.readRuns("p", xrun{})); h != "" {
					paras = append(paras, h)
				}
			case "note-citation":
				_ = d.dec.Skip()
			}
		case xml.EndElement:
			if t.Name.Local == "note" {
				return strings.Join(paras, "<br>")
			}
		}
	}
}

// readODFImage lee un <draw:frame> de un párrafo y devuelve su imagen embebida
// como <img> con data:URL, o "" si el marco no lleva imagen (formas, objetos
// OLE). Consume el marco entero.
//
// Un marco con una fórmula es una ecuación, y no se mira más.
func (d *odfDec) readODFImage(se xml.StartElement) (pieza string, aparte bool) {
	w := cmToPx(parseLenCm(attrLocal(se, "width")))
	h := cmToPx(parseLenCm(attrLocal(se, "height")))
	src, alt := "", ""
	var svg []byte
	latex, grafico := "", ""
	fin := func() (string, bool) {
		if grafico != "" {
			return grafico, false
		}
		if latex != "" {
			return ecuacion.HTML(latex, aparte, ""), aparte
		}
		// Un dibujo exportado por Sytue (SVG con su escena + PNG de respaldo) vuelve como dibujo.
		if fig := dibujoDesdeSVG(svg, src, w, h, alt); fig != "" {
			return fig, false
		}
		m := d.graficoODF(attrLocal(se, "style-name"))
		var recorte *slideCrop
		if c := recorteDeDatos(strings.ReplaceAll(m["crop"], " ", ",")); c != (slideCrop{}) {
			recorte = &c
		}
		return imagenDocus(src, w, h, alt, tonoDeODF(func(a string) string { return m[a] }), recorte), false
	}
	for {
		tok, err := d.dec.Token()
		if err != nil {
			return fin()
		}
		switch t := tok.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "image":
				href := strings.TrimPrefix(attrLocal(t, "href"), "./")
				if strings.HasSuffix(strings.ToLower(href), ".svg") && svg == nil {
					svg = d.files[href]
				} else if src == "" {
					src = dataURLFromZip(href, d.files)
				}
				_ = d.dec.Skip()
			case "object":
				grafico, latex, aparte = d.objetoODF(t)
			case "text-box":
				if d.hojas == nil { // un encabezado, una nota
					_ = d.dec.Skip()
					continue
				}
				d.leerCuadro(se)
			case "title":
				alt = d.readTextOf("title")
			default:
				_ = d.dec.Skip()
			}
		case xml.EndElement:
			if t.Name.Local == "frame" {
				return fin()
			}
		}
	}
}

// cmToPx convierte centímetros a píxeles CSS (1 in = 2.54 cm = 96 px).
func cmToPx(cm float64) int { return int(cm/2.54*96 + 0.5) }

// readODFTable lee una <table:table> a un xtable (celdas = sus párrafos).
func (d *odfDec) readODFTable(se xml.StartElement) *xtable {
	t := &xtable{css: d.propios.cssTablaODF(attrLocal(se, "style-name"))}
	var anchos []float64
read:
	for {
		tok, err := d.dec.Token()
		if err != nil {
			break
		}
		switch e := tok.(type) {
		case xml.StartElement:
			switch {
			case e.Name.Local == "table-row":
				if row := d.readODFRow(anchos); len(row) > 0 {
					t.rows = append(t.rows, row)
				}
			case e.Name.Local == "table-column" && len(anchos) < maxColumnasODF:
				anchos = append(anchos, d.propios.anchosODF(e)...)
				_ = d.dec.Skip()
			case esContenedorODS[e.Name.Local]:
				// La fila de títulos que Writer repite en cada página y los grupos: sus filas son de la tabla.
			default:
				_ = d.dec.Skip()
			}
		case xml.EndElement:
			if e.Name.Local == "table" {
				break read
			}
		}
	}
	if len(t.rows) == 0 {
		return nil
	}
	t.normalize()
	t.anchos = anchos
	t.vestir(estiloDeTablaODF(se))
	t.deImportada(piezaDeNombre(attrLocal(se, "name")))
	return t
}

// readODFRow lee una fila; anchos son los de las columnas de la tabla.
func (d *odfDec) readODFRow(anchos []float64) []xcell {
	var row []xcell
	col := 0
	defer func(fuera bool) { d.enCelda = fuera }(d.enCelda)
	d.enCelda = true
	for {
		tok, err := d.dec.Token()
		if err != nil {
			return row
		}
		switch e := tok.(type) {
		case xml.StartElement:
			desde := min(col, len(anchos))
			switch e.Name.Local {
			case "table-cell", "covered-table-cell":
				col += min(max(atoiDefault(attrLocal(e, "number-columns-repeated"), 1), 1), maxColumnasODF)
			}
			if e.Name.Local == "table-cell" {
				c := xcell{
					colspan: atoiDefault(attrLocal(e, "number-columns-spanned"), 1),
					rowspan: atoiDefault(attrLocal(e, "number-rows-spanned"), 1),
				}
				c.css = d.propios.cssCeldaODF(attrLocal(e, "style-name"), anchos[desde:min(desde+max(c.colspan, 1), len(anchos))])
				for _, blk := range d.readTextBlocks("table-cell", "", 0) {
					if blk.para != nil {
						c.paras = append(c.paras, *blk.para)
					}
					c.paras = append(c.paras, parrafosDeTabla(blk.table)...) // como en .docx (readCell)
				}
				if len(c.paras) == 0 {
					c.paras = []xpara{{}}
				}
				row = append(row, c)
			} else {
				// «covered-table-cell» no se lee: las posiciones cubiertas las rehace normalize.
				_ = d.dec.Skip()
			}
		case xml.EndElement:
			if e.Name.Local == "table-row" {
				return row
			}
		}
	}
}

// applyODFStyle combina el formato heredado con el de un estilo de texto.
func applyODFStyle(f xrun, info odfStyleInfo) xrun {
	if info.run.b {
		f.b = true
	}
	if info.run.i {
		f.i = true
	}
	if info.run.u {
		f.u = true
	}
	if info.run.strike {
		f.strike = true
	}
	if info.run.color != "" {
		f.color = info.run.color
	}
	if info.run.vert != "" {
		f.vert = info.run.vert
	}
	return f
}

// listKind decide si un <text:list> es de viñeta o numerada: primero su
// declaración <text:list-style> PARA ESE NIVEL (lo que escriben Word y
// LibreOffice), luego la heurística por nombre de estilo (Lbullet/Lnumber, que es
// lo único que escribe nuestro exportador), luego el tipo heredado del padre
// (sublistas que no declaran estilo) y, en último término, viñeta.
//
// Sin la primera regla, una lista numerada de LibreOffice (estilos "L1", "L2"…)
// se importaba SIEMPRE como viñetas: un procedimiento perdía la numeración de sus
// pasos, que es justo lo que hace legible un procedimiento.
func (d *odfDec) listKind(styleName string, level int, parent string) string {
	if lv := d.listSty[styleName]; level >= 1 && level <= len(lv) && lv[level-1] != "" {
		return lv[level-1]
	}
	if k := odfListKind(styleName); k != "" {
		return k
	}
	if parent != "" {
		return parent
	}
	return "bullet"
}

// odfListKind deduce el tipo por el nombre de estilo (Lnumber/Lbullet del
// exportador); "" si el nombre no lo dice.
func odfListKind(styleName string) string {
	s := strings.ToLower(styleName)
	switch {
	case strings.Contains(s, "number"):
		return "number"
	case strings.Contains(s, "bullet"):
		return "bullet"
	}
	return ""
}

// parseODFListStyles lee las <text:list-style> de content.xml a
// nombre -> tipo por nivel (índice 0 = text:level="1").
func parseODFListStyles(content []byte) map[string][]string {
	out := map[string][]string{}
	var doc struct {
		Lists []struct {
			Name   string `xml:"name,attr"`
			Number []struct {
				Level string `xml:"level,attr"`
			} `xml:"list-level-style-number"`
			Bullet []struct {
				Level string `xml:"level,attr"`
			} `xml:"list-level-style-bullet"`
		} `xml:"automatic-styles>list-style"`
	}
	if xml.Unmarshal(content, &doc) != nil {
		return out
	}
	for _, ls := range doc.Lists {
		var levels []string
		set := func(lvl, kind string) {
			n := atoiDefault(lvl, 1)
			if n < 1 || n > 10 {
				return
			}
			for len(levels) < n {
				levels = append(levels, "")
			}
			levels[n-1] = kind
		}
		for _, n := range ls.Number {
			set(n.Level, "number")
		}
		for _, b := range ls.Bullet {
			set(b.Level, "bullet")
		}
		if len(levels) > 0 {
			out[ls.Name] = levels
		}
	}
	return out
}
