// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"slices"
	"strconv"
	"strings"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/office/numeracion"
)

// Serializador ODF text (odt) del modelo rico de documento. Genera estilos
// automáticos (text:span para b/i/u/tachado/color, párrafos para títulos/cita/
// alineación, listas con viñeta/número) e hiperenlaces con xlink. Obra original
// de Sytue sobre OASIS ODF 1.3.

// odtWriter acumula el cuerpo ODF y su bloque <office:automatic-styles>.
type odtWriter struct {
	body      *strings.Builder // el cuerpo o, mientras se escribe, un cuadro de texto
	styles    strings.Builder
	textSty   map[string]string // firma de formato -> nombre Tn
	paraSty   map[string]string // firma de párrafo -> nombre Pn
	nT, nP    int
	lists     []listaODT // pila de listas abiertas, por nivel
	inItem    bool       // hay un <text:list-item> sin cerrar en el nivel más profundo
	media     map[string][]byte
	noteCount int
	stylesDoc string          // styles.xml: la página maestra con encabezado y pie, si los hay
	changes   strings.Builder // <text:changed-region> de las revisiones
	nChange   int
	comments  []xcomment
	byMark    map[string][]int
	pending   string // comentarios de punto, para el primer párrafo
	// numeraciones son los estilos de lista ya definidos en styles, y colsSty, los de columnas.
	numeraciones map[string]bool
	colsSty      [maxColumnas + 1]bool
	nCols        int
	nObj         int             // objetos incrustados: las ecuaciones y los gráficos
	nLamina      int             // estilos de las formas de Docus
	degradados   map[string]bool // los de esas formas
	nPieza       int             // hojas de etiquetas y sobres
	nCuadro      int             // cuadros de texto
	// hoja es la que está por empezar y vacia, que la que se escribe aún no tiene nada (hojas_odf.go);
	// defs, lo que dice cada estilo automático de párrafo.
	hoja  hojaODF
	vacia bool
	// anchoTexto es el de la hoja que se escribe, en px.
	anchoTexto float64
	lineas     lineasHojaODF
	defs       map[string]defParrafoODF
	// tablaSty son los estilos de tabla, de columna y de celda ya definidos (tablas_odf.go).
	tablaSty map[string]string
}

func newODTWriter() *odtWriter {
	return &odtWriter{body: &strings.Builder{}, textSty: map[string]string{}, paraSty: map[string]string{}, media: map[string][]byte{}, numeraciones: map[string]bool{}, defs: map[string]defParrafoODF{}, tablaSty: map[string]string{}, degradados: map[string]bool{}}
}

// odtTextBody produce el cuerpo <office:text> del modelo rico y registra sus
// estilos automáticos en w.styles.
func odtTextBody(title string, s *State, w *odtWriter, comments []Comment) string {
	w.body.WriteString(`<office:text>`)
	doc := officeDocument(s, comments)
	doc.blocks = conCapitales(doc.blocks)
	w.empezarHoja(&doc, 0)
	if titulo := tituloImpreso(title, doc.blocks); titulo != "" {
		w.heading(xpara{style: "Heading1", runs: []xrun{{text: titulo}}}, 1)
	}
	w.stylesDoc = odtMasterStyles(&doc, w)
	w.comments, w.byMark = doc.comments, doc.byMark
	for _, i := range doc.points {
		w.pending += w.annotation(i)
	}
	sigue := 0
	for i, blk := range doc.blocks {
		if i < sigue { // ya en su cuadro
			continue
		}
		switch {
		case blk.marco != nil:
			sigue = finDeMarco(doc.blocks, i)
			w.cuadro(doc.blocks[i:sigue], sigue < len(doc.blocks) && (doc.blocks[sigue].para != nil || doc.blocks[sigue].marco != nil))
		case blk.para != nil, blk.table != nil, blk.hr:
			w.contenido(blk)
		case blk.seccion != "":
			w.closeList()
			w.body.WriteString(`<text:section text:name="` + prefijoSeccion + blk.seccion + `" text:protected="true">`)
		case blk.cols == 1: // aquí empiezan las columnas que cierra la marca siguiente
			w.closeList()
			w.abrirColumnas(doc.blocks[i+1:])
		case blk.finSeccion, blk.cols > 1:
			w.closeList()
			w.body.WriteString(`</text:section>`)
		case blk.pagina:
			w.saltoDePagina()
		case blk.hoja > 0:
			w.closeList()
			w.acabarHoja()
			w.empezarHoja(&doc, blk.hoja)
		}
	}
	w.acabarSaltos()
	if len(doc.hojas) > 1 {
		w.acabarHoja()
	}
	if w.pending != "" {
		w.body.WriteString(`<text:p>` + w.pending + `</text:p>`)
	}
	if n := len(doc.blocks); n > 0 && doc.blocks[n-1].table != nil && doc.blocks[n-1].table.pieza != nil {
		w.finDePieza()
	}
	w.body.WriteString(`</office:text>`)
	body := w.body.String()
	if w.changes.Len() > 0 {
		body = strings.Replace(body, "<office:text>", "<office:text><text:tracked-changes>"+w.changes.String()+"</text:tracked-changes>", 1)
	}
	return body
}

// contenido escribe un párrafo, una tabla o una raya.
func (w *odtWriter) contenido(blk xblock) {
	switch {
	case blk.para != nil:
		w.block(*blk.para)
	case blk.table != nil:
		w.closeList()
		w.table(blk.table)
	case blk.hr:
		w.closeList()
		w.regla()
	}
}

// abrirColumnas abre la sección (§5.4) de las columnas que cierra la primera marca de resto, con su
// estilo: tantas columnas iguales y la separación del editor (2em de 16 px).
func (w *odtWriter) abrirColumnas(resto []xblock) {
	n := resto[slices.IndexFunc(resto, func(b xblock) bool { return b.cols > 1 })].cols
	w.nCols++
	id, cols := strconv.Itoa(w.nCols), strconv.Itoa(n)
	estilo := "Columnas" + cols
	if !w.colsSty[n] {
		w.colsSty[n] = true
		w.styles.WriteString(`<style:style style:name="` + estilo + `" style:family="section"><style:section-properties fo:margin-left="0cm" fo:margin-right="0cm" ` +
			`text:dont-balance-text-columns="false"><style:columns fo:column-count="` + cols + `" fo:column-gap="0.847cm"/></style:section-properties></style:style>`)
	}
	w.body.WriteString(`<text:section text:style-name="` + estilo + `" text:name="Columnas ` + id + `">`)
}

// regla escribe una raya horizontal: un párrafo vacío con borde.
func (w *odtWriter) regla() {
	w.body.WriteString(`<text:p text:style-name="` + w.paraStyle(xpara{style: "HR", css: w.lineas.sinContar()}) + `"/>`)
}

func (w *odtWriter) block(p xpara) {
	p = w.numerado(p)
	if p.casilla != "" {
		// ODF da una viñeta por lista, no por elemento: la casilla va escrita, sin viñeta.
		p = p.conCasillaEnTexto(marcaCasilla(p.casilla == "1"))
	}
	if p.list != "" {
		w.listItem(p)
		return
	}
	w.closeList()
	if lvl := headingLevel(p.style); lvl > 0 {
		w.heading(p, lvl)
		return
	}
	w.body.WriteString(`<text:p text:style-name="` + w.paraStyle(p) + `">` + marcadorODT(p))
	w.runs(w.body, p.runs)
	w.body.WriteString(`</text:p>`)
}

func headingLevel(style string) int {
	if strings.HasPrefix(style, "Heading") {
		if n, err := strconv.Atoi(style[len("Heading"):]); err == nil {
			return n
		}
	}
	return 0
}

func (w *odtWriter) heading(p xpara, lvl int) {
	w.body.WriteString(`<text:h text:outline-level="` + strconv.Itoa(lvl) +
		`" text:style-name="` + w.paraStyle(p) + `">` + marcadorODT(p))
	w.runs(w.body, p.runs)
	w.body.WriteString(`</text:h>`)
}

// listItem agrupa items contiguos del mismo tipo y ANIDA por nivel: en ODF una
// sublista es un <text:list> dentro del <text:list-item> padre, así que el item
// vigente se deja abierto para alojarla. Sin esto un procedimiento con subpasos
// salía plano y la numeración de los pasos principales se corría.
func (w *odtWriter) listItem(p xpara) {
	lvl := min(max(p.level, 0),
		// sin saltos: cada nivel cuelga del item anterior
		len(w.lists))
	for len(w.lists) > lvl+1 {
		w.popList()
	}
	style := w.estiloDeLista(p)
	if len(w.lists) == lvl+1 && w.lists[lvl].estilo != style {
		w.popList()
	}
	if len(w.lists) == lvl {
		w.body.WriteString(`<text:list text:style-name="` + style + `">`)
		w.lists = append(w.lists, listaODT{estilo: style})
		w.inItem = false
	}
	if w.inItem {
		w.body.WriteString(`</text:list-item>`)
	}
	valor := ""
	if l := &w.lists[lvl]; p.list == "number" {
		l.n++
		if p.numero > 0 && p.numero != l.n {
			l.n = p.numero
			valor = ` text:start-value="` + strconv.Itoa(l.n) + `"`
		}
	}
	w.body.WriteString(`<text:list-item` + valor + `><text:p text:style-name="` + w.paraStyle(xpara{align: p.align, propio: p.propio, css: p.css, list: p.list}) + `">` + marcadorODT(p))
	w.runs(w.body, p.runs)
	w.body.WriteString(`</text:p>`)
	w.inItem = true
}

// listaODT es una lista abierta: su estilo y el número de su último elemento.
type listaODT struct {
	estilo string
	n      int
}

// formatosODF es el style:num-format de cada numeración.
var formatosODF = map[string]string{"decimal": "1", "lower-alpha": "a", "upper-alpha": "A", "lower-roman": "i", "upper-roman": "I"}

// estiloDeLista es el text:list-style de la lista de un elemento, que se define la primera vez.
func (w *odtWriter) estiloDeLista(p xpara) string {
	name, formato, sufijo := "Lbullet", "", ""
	if p.list == "number" {
		base, par := strings.CutSuffix(cmpOr(p.numeracion, "decimal"), "-par")
		name, formato, sufijo = "Lnumber", formatosODF[base], "."
		if par {
			sufijo = ")"
		}
		if p.numeracion != "" {
			name += "-" + p.numeracion
		}
	}
	if !w.numeraciones[name] {
		w.numeraciones[name] = true
		w.styles.WriteString(odpListStyle(name, formato, sufijo, ""))
	}
	return name
}

// marcadorODT es la marca de un bloque con ancla: a ella lleva un enlace «#ancla».
func marcadorODT(p xpara) string {
	if p.id == "" {
		return ""
	}
	return `<text:bookmark text:name="` + xmlEscape(p.id) + `"/>`
}

// popList cierra el nivel de lista más profundo (y su item, si sigue abierto).
func (w *odtWriter) popList() {
	if w.inItem {
		w.body.WriteString(`</text:list-item>`)
	}
	w.body.WriteString(`</text:list>`)
	w.lists = w.lists[:len(w.lists)-1]
	w.inItem = len(w.lists) > 0 // el item padre seguía abierto alojando la sublista
}

func (w *odtWriter) closeList() {
	for len(w.lists) > 0 {
		w.popList()
	}
}

// runs escribe los tramos en dst (reutilizable por odt y odp), agrupando enlaces.
func (w *odtWriter) runs(dst *strings.Builder, runs []xrun) {
	dst.WriteString(w.pending)
	w.pending = ""
	i := 0
	for i < len(runs) {
		r := runs[i]
		if r.mark != "" {
			// El ancla de un comentario: la anotación va delante y su fin detrás del texto.
			j := i
			for j+1 < len(runs) && runs[j+1].mark == r.mark {
				j++
			}
			inner := slices.Clone(runs[i : j+1])
			for k := range inner {
				inner[k].mark = ""
			}
			ids := w.byMark[r.mark]
			for _, c := range ids {
				dst.WriteString(w.annotation(c))
			}
			w.runs(dst, inner)
			for _, c := range ids {
				dst.WriteString(`<office:annotation-end office:name="` + annotationName(c) + `"/>`)
			}
			i = j + 1
			continue
		}
		if r.link != "" {
			href := r.link
			dst.WriteString(`<text:a xlink:type="simple" xlink:href="` + xmlEscape(href) + `">`)
			for i < len(runs) && runs[i].link == href {
				w.run(dst, runs[i])
				i++
			}
			dst.WriteString(`</text:a>`)
			continue
		}
		w.run(dst, r)
		i++
	}
}

func (w *odtWriter) run(dst *strings.Builder, r xrun) {
	if r.field != "" {
		if r.field == "PAGE" {
			formato := ""
			if r.pagina != "" { // ponytail: el comienzo no viaja; en ODF es un salto de página con número
				formato = ` style:num-format="` + formatosODF[numeracion.LeerPagina(r.pagina).Formato] + `"`
			}
			dst.WriteString(`<text:page-number` + formato + ` text:select-page="current">` + xmlEscape(r.text) + `</text:page-number>`)
		} else {
			dst.WriteString(`<text:page-count>` + xmlEscape(r.text) + `</text:page-count>`)
		}
		return
	}
	if r.note != nil {
		w.noteCount++
		id := strconv.Itoa(w.noteCount)
		dst.WriteString(`<text:note text:id="fn-` + id + `" text:note-class="` + r.note.class + `"><text:note-citation>` + id + `</text:note-citation><text:note-body><text:p>`)
		w.runs(dst, r.note.runs)
		dst.WriteString(`</text:p></text:note-body></text:note>`)
		return
	}
	if r.track != nil && !r.brk {
		w.revisado(dst, r)
		return
	}
	if r.image != nil && r.image.lamina != nil {
		w.lamina(dst, r.image)
		return
	}
	if r.image != nil {
		img := r.image.embedded()
		if img == nil {
			return
		}
		name := "Pictures/inline" + strconv.Itoa(len(w.media)+1) + "." + img.ext
		w.media[name] = img.data
		// Un dibujo lleva primero su SVG y después el PNG: ODF pinta la primera imagen del marco
		// que entienda, así que el PNG queda de respaldo.
		vectorial := ""
		if len(r.image.svg) > 0 {
			svgName := "Pictures/inline" + strconv.Itoa(len(w.media)+1) + ".svg"
			w.media[svgName] = r.image.svg
			vectorial = `<draw:image xlink:href="` + svgName + `" xlink:type="simple" xlink:show="embed" xlink:actuate="onLoad" draw:mime-type="image/svg+xml"/>`
		}
		width := strconv.FormatFloat(float64(img.width)/96, 'f', 8, 64) + "in"
		height := strconv.FormatFloat(float64(img.height)/96, 'f', 8, 64) + "in"
		estilo := ""
		if propio := aspectoODP(slideBox{Kind: "image", Src: r.image.src, Tone: r.image.tono, Crop: &r.image.recorte}); propio != "" {
			w.nLamina++
			nombre := "gr" + strconv.Itoa(w.nLamina)
			w.styles.WriteString(`<style:style style:name="` + nombre + `" style:family="graphic"><style:graphic-properties style:vertical-pos="top" style:vertical-rel="baseline" ` +
				strings.TrimSpace(propio) + `/></style:style>`)
			estilo = ` draw:style-name="` + nombre + `"`
		}
		dst.WriteString(`<draw:frame` + estilo + ` text:anchor-type="as-char" svg:width="` + width + `" svg:height="` + height + `">` + vectorial + `<draw:image xlink:href="` + name + `" xlink:type="simple" xlink:show="embed" xlink:actuate="onLoad"/><svg:title>` + xmlEscape(r.image.alt) + `</svg:title></draw:frame>`)
		return
	}
	if r.brk {
		dst.WriteString(`<text:line-break/>`)
		return
	}
	if r.eq != "" {
		w.ecuacion(dst, r)
		return
	}
	texto := xmlEscape(r.text)
	if r.pre { // sus blancos y sus tabuladores son del documento
		texto = espaciosODF(r.text)
	}
	if !r.hasFmt() {
		dst.WriteString(texto)
		return
	}
	dst.WriteString(`<text:span text:style-name="` + w.textStyle(r) + `">` + texto + `</text:span>`)
}

// revisado escribe un tramo insertado o borrado: el borrado deja lo suyo en la región y un punto en el
// cuerpo; la inserción lo envuelve entre dos marcas.
func (w *odtWriter) revisado(dst *strings.Builder, r xrun) {
	t := r.track
	r.track = nil
	w.nChange++
	id := "ct" + strconv.Itoa(w.nChange)
	info := `<office:change-info><dc:creator>` + xmlEscape(t.author) + `</dc:creator>`
	if t.ts != 0 {
		info += `<dc:date>` + time.UnixMilli(t.ts).UTC().Format("2006-01-02T15:04:05") + `</dc:date>`
	}
	info += `</office:change-info>`
	if t.kind == "del" {
		fuera := xmlEscape(r.text)
		if r.eq != "" || r.image != nil {
			var b strings.Builder
			w.run(&b, r)
			fuera = b.String()
		}
		w.changes.WriteString(`<text:changed-region text:id="` + id + `"><text:deletion>` + info + `<text:p>` + fuera + `</text:p></text:deletion></text:changed-region>`)
		dst.WriteString(`<text:change text:change-id="` + id + `"/>`)
		return
	}
	w.changes.WriteString(`<text:changed-region text:id="` + id + `"><text:insertion>` + info + `</text:insertion></text:changed-region>`)
	dst.WriteString(`<text:change-start text:change-id="` + id + `"/>`)
	w.run(dst, r)
	dst.WriteString(`<text:change-end text:change-id="` + id + `"/>`)
}

func (w *odtWriter) table(t *xtable) {
	if t.pieza != nil {
		w.pieza(t)
		return
	}
	w.tabla(t)
}

// contenidoDeCelda escribe los párrafos de una celda o, si lleva algo más, sus bloques: ODF admite
// una tabla dentro de otra (table:table es contenido de texto de la celda).
func (w *odtWriter) contenidoDeCelda(c xcell) {
	if len(c.paras)+len(c.bloques) == 0 {
		w.body.WriteString(`<text:p/>`)
	}
	for _, p := range c.paras {
		w.parrafoDeCelda(p)
	}
	for _, blk := range c.bloques {
		switch {
		case blk.para != nil:
			w.parrafoDeCelda(*blk.para)
		case blk.table != nil:
			w.table(blk.table)
		case blk.hr:
			w.regla()
		}
	}
}

func (w *odtWriter) parrafoDeCelda(p xpara) {
	if p.casilla != "" { // en una celda tampoco hay lista: la casilla, escrita
		p = p.conCasillaEnTexto(marcaCasilla(p.casilla == "1"))
	}
	w.body.WriteString(`<text:p text:style-name="` + w.paraStyle(xpara{align: p.align, propio: p.propio, css: p.css}) + `">`)
	w.runs(w.body, p.runs)
	w.body.WriteString(`</text:p>`)
}

// --- registro de estilos automáticos ---

func (w *odtWriter) textStyle(r xrun) string {
	solo, letra := r, r.tipografiaODF()
	if r.esHueca() {
		r.color = r.colorDeContorno()
	}
	if solo.propio = ""; r.propio != "" && !solo.hasFmt() {
		return nombreODF(r.propio) // solo su estilo de carácter
	}
	sig := boolc(r.b) + boolc(r.i) + boolc(r.u) + boolc(r.strike) + r.color + r.vert + "|" + boolc(r.sinB) + boolc(r.sinI) + boolc(r.sinRaya) + r.propio + "|" + r.rayasODF() + letra
	if name, ok := w.textSty[sig]; ok {
		return name
	}
	w.nT++
	name := "T" + strconv.Itoa(w.nT)
	w.textSty[sig] = name
	var props strings.Builder
	switch {
	case r.b:
		props.WriteString(`fo:font-weight="bold" `)
	case r.sinB:
		props.WriteString(`fo:font-weight="normal" `)
	}
	switch {
	case r.i:
		props.WriteString(`fo:font-style="italic" `)
	case r.sinI:
		props.WriteString(`fo:font-style="normal" `)
	}
	if r.sinRaya && !r.u && !r.strike {
		props.WriteString(`style:text-underline-style="none" style:text-line-through-style="none" `)
	}
	props.WriteString(r.rayasODF())
	if r.color != "" {
		props.WriteString(`fo:color="#` + r.color + `" `)
	}
	if r.vert == "sup" || r.vert == "sub" {
		props.WriteString(`style:text-position="` + map[string]string{"sup": "super", "sub": "sub"}[r.vert] + ` 58%" `)
	}
	props.WriteString(letra)
	w.styles.WriteString(`<style:style style:name="` + name + `" style:family="text"` + padreAutomatico(r.propio) + `><style:text-properties ` +
		strings.TrimSpace(props.String()) + `/></style:style>`)
	return name
}

// paraStyle es el estilo de un párrafo, que si es el primero de una hoja también la empieza.
func (w *odtWriter) paraStyle(p xpara) string { return w.estiloQueEmpieza(w.estiloParrafo(p)) }

// estiloParrafo registra un estilo de párrafo para (estilo de bloque, alineación).
func (w *odtWriter) estiloParrafo(p xpara) string {
	sig := p.style + "|" + p.align
	if p.sangria > 0 {
		sig += "|" + cmPx(p.sangria)
	}
	if p.propio != "" {
		return w.paraStylePropio(p)
	}
	directo, paradas := formatoDirectoODF(p), paradasODF(p.css)+capitalODF(p.css)
	enteras := enterasODF(p.css)
	sig += "|" + directo + paradas + enteras
	if name, ok := w.paraSty[sig]; ok {
		return name
	}
	w.nP++
	name := "P" + strconv.Itoa(w.nP)
	w.paraSty[sig] = name

	var paraProps, textProps strings.Builder
	textProps.WriteString(enteras)
	if a := odfAlign(p.align); a != "" {
		paraProps.WriteString(`fo:text-align="` + a + `" `)
	}
	if p.sangria > 0 {
		paraProps.WriteString(`fo:margin-left="` + cmPx(p.sangria) + `" `)
	}
	if lvl := headingLevel(p.style); lvl > 0 {
		textProps.WriteString(`fo:font-weight="bold" fo:font-size="` + headingPt(lvl) + `pt" `)
	}
	switch p.style { // la letra de `firmas`
	case "Title":
		textProps.WriteString(`fo:font-weight="bold" fo:font-size="28pt" `)
	case "Subtitle":
		textProps.WriteString(`fo:color="#475569" fo:font-size="14pt" `)
	}
	if p.style == "Quote" {
		if !strings.Contains(directo, "fo:margin-left=") {
			paraProps.WriteString(`fo:margin-left="1cm" `)
		}
		textProps.WriteString(`fo:font-style="italic" `)
	}
	if p.style == "HR" {
		paraProps.WriteString(`fo:border-bottom="0.5pt solid #000000" `)
	}
	paraProps.WriteString(directo)
	parent := ""
	if p.style == "Quote" {
		// El estilo de cita de LibreOffice: así lo reconoce al abrir y así lo recuperamos.
		parent = ` style:parent-style-name="` + odfQuoteStyle + `"`
	}
	d := defParrafoODF{parent, strings.TrimSpace(paraProps.String()), paradas, `<style:text-properties ` + strings.TrimSpace(textProps.String()) + `/>`}
	w.defs[name] = d
	w.styles.WriteString(`<style:style style:name="` + name + `" style:family="paragraph"` + parent + `>` + d.propiedades("") + d.texto + `</style:style>`)
	return name
}

// paraStylePropio registra el estilo automático de un párrafo que lleva uno propio: cuelga de él y
// solo dice lo que cambia.
func (w *odtWriter) paraStylePropio(p xpara) string {
	ds := leerCSS(p.css)
	if p.align != "" {
		ds = ponerCSS(ds, "text-align", p.align)
	}
	props, _ := propsODF(ds) // la letra la dicen sus tramos
	paradas, enteras := paradasODF(p.css)+capitalODF(p.css), enterasODF(p.css)
	if props+paradas+enteras == "" {
		return nombreODF(p.propio)
	}
	sig := "propio|" + p.propio + props + paradas + enteras
	if name, ok := w.paraSty[sig]; ok {
		return name
	}
	w.nP++
	name := "P" + strconv.Itoa(w.nP)
	w.paraSty[sig] = name
	d := defParrafoODF{padre: padreAutomatico(p.propio), parrafo: strings.TrimSpace(props), paradas: paradas}
	if enteras != "" {
		d.texto = `<style:text-properties ` + strings.TrimSpace(enteras) + `/>`
	}
	w.defs[name] = d
	w.styles.WriteString(`<style:style style:name="` + name + `" style:family="paragraph"` + d.padre + `>` + d.propiedades("") + d.texto + `</style:style>`)
	return name
}

// padreAutomatico es el estilo propio del que cuelga uno automático.
func padreAutomatico(propio string) string {
	if propio == "" {
		return ""
	}
	return ` style:parent-style-name="` + nombreODF(propio) + `"`
}

func odfAlign(a string) string {
	switch a {
	case "center":
		return "center"
	case "right":
		return "end"
	case "justify":
		return "justify"
	case "left":
		return "start"
	}
	return ""
}

func headingPt(lvl int) string {
	switch lvl {
	case 1:
		return "24"
	case 2:
		return "18"
	case 3:
		return "14"
	case 4:
		return "13"
	case 5:
		return "12"
	default:
		return "11"
	}
}

func boolc(b bool) string {
	if b {
		return "1"
	}
	return "0"
}

// odtMasterStyles es el styles.xml de un documento: sus estilos propios y las páginas maestras de sus
// hojas (hojas_odf.go), con sus encabezados y sus pies. Sus imágenes van con las del cuerpo, `w`.
func odtMasterStyles(doc *xdoc, w *odtWriter) string {
	comunes := porDefectoODF(doc) + estilosODF(doc.estilos) + doc.configuracionLineasODF()
	if comunes != "" {
		comunes = `<office:styles>` + comunes + `</office:styles>`
	}
	rw := newODTWriter()
	rw.media, rw.degradados = w.media, w.degradados
	disposiciones, maestras := paginasMaestrasODF(doc, rw)
	return xmlHeader + `<office:document-styles ` +
		`xmlns:office="urn:oasis:names:tc:opendocument:xmlns:office:1.0" ` +
		`xmlns:style="urn:oasis:names:tc:opendocument:xmlns:style:1.0" ` +
		`xmlns:text="urn:oasis:names:tc:opendocument:xmlns:text:1.0" ` +
		`xmlns:fo="urn:oasis:names:tc:opendocument:xmlns:xsl-fo-compatible:1.0" ` +
		`xmlns:xlink="http://www.w3.org/1999/xlink" ` +
		`xmlns:svg="urn:oasis:names:tc:opendocument:xmlns:svg-compatible:1.0" ` +
		`xmlns:draw="urn:oasis:names:tc:opendocument:xmlns:drawing:1.0" office:version="1.3">` +
		comunes + `<office:automatic-styles>` + rw.styles.String() + disposiciones + `</office:automatic-styles>` +
		`<office:master-styles>` + maestras + `</office:master-styles></office:document-styles>`
}

func annotationName(i int) string { return "__Annotation__" + strconv.Itoa(i) }

// annotation es el <office:annotation> del comentario i. Lleva el id de su padre en
// loext:parent-name (LibreOffice lo usa para el hilo) y loext:resolved.
func (w *odtWriter) annotation(i int) string {
	return anotacionODF("office:annotation", "", i, w.comments[i])
}

// anotacionODF es la anotación i del documento, con esa etiqueta y sus atributos de más.
func anotacionODF(etiqueta, atributos string, i int, c xcomment) string {
	var b strings.Builder
	b.WriteString(`<` + etiqueta + atributos + ` office:name="` + annotationName(i) + `"`)
	if c.parent >= 0 {
		b.WriteString(` loext:parent-name="` + annotationName(c.parent) + `"`)
	}
	if c.resolved {
		b.WriteString(` loext:resolved="true"`)
	}
	b.WriteString(`><dc:creator>` + xmlEscape(c.author) + `</dc:creator>`)
	if !c.date.IsZero() {
		b.WriteString(`<dc:date>` + c.date.UTC().Format("2006-01-02T15:04:05") + `</dc:date>`)
	}
	for _, p := range c.paras {
		b.WriteString(`<text:p>` + xmlEscape(p) + `</text:p>`)
	}
	b.WriteString(`</` + etiqueta + `>`)
	return b.String()
}
