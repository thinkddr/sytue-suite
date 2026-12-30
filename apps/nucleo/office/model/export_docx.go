// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Serializador OOXML WordprocessingML (docx) del modelo rico de documento. Mapea
// cada xblock a párrafos/tablas con formato REAL: rPr (b/i/u/strike/color),
// estilos de párrafo (títulos, cita), numeración (viñetas/ordenada) e hiperenlaces.
// Obra original de Sytue sobre ECMA-376.

// docxWriter acumula el cuerpo del documento y las relaciones (hiperenlaces).
type docxWriter struct {
	body       strings.Builder
	relOf      map[string]string // href -> rId
	relDefs    []string          // <Relationship .../> de hiperenlaces
	nextRel    int               // siguiente rId libre (styles=1, numbering=2)
	media      map[string][]byte
	imageTypes map[string]string
	notes      []*xnote
	noteIDs    map[*xnote]int
	nRev       int // revisiones escritas (para su w:id)
	movido     rangoMovido
	nMovidos   map[string]int // los rangos escritos de cada movimiento (movido.go)
	nGrafico   int
	overrides  string // tipos de las partes que se añaden mientras se escribe
	comments   []xcomment
	byMark     map[string][]int
	pending    string            // comentarios de punto, para el primer párrafo
	nums       []numDocx         // listas propias, por orden de aparición: numId 3, 4…
	vigentes   map[string]string // numeración -> el numId que la está contando
	cuenta     contadorListas
	marcadores map[string]string // ancla del documento -> nombre de su marcador
	nMarca     int
	seccion    seccionDocx
	finSeccion int // columnas de la sección que acaba en el próximo párrafo; 0, no acaba
	estilos    EstilosPropios
	jcEcuacion string // alineación de las ecuaciones aparte del párrafo que se escribe; "" = van en línea
	marcoCelda string // el marco de los párrafos de la tabla que se escribe, si va en un cuadro de texto
	enCuadro   bool   // lo que se escribe va dentro de un cuadro propio de Word (cuadros_word.go), no en un marco
}

// partesExtra son settings.xml y fontTable.xml, por su nombre, si hacen falta: el tabulador por
// defecto, el color de página visible y la genérica de cada fuente. Sin ellos, volver a importar
// el fichero daría otro tab-size y quitaría la genérica de cada font-family.
func partesExtra(doc xdoc, notas []*xnote) map[string]string {
	extra := map[string]string{}
	var ajustes string
	if doc.hojas[0].papel().color != "" {
		ajustes += `<w:displayBackgroundShape/>` // sin él, Word no enseña el color de la página
	}
	if tab := tabuladorDocx(doc.blocks); tab != "" {
		ajustes += `<w:defaultTabStop w:val="` + tab + `"/>`
	}
	if doc.hojas[0].papel().guiones {
		ajustes += `<w:autoHyphenation/>`
	}
	if doc.conPares() {
		ajustes += `<w:evenAndOddHeaders/>`
	}
	if ajustes != "" {
		extra["settings"] = xmlHeader + `<w:settings xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main">` + ajustes + `</w:settings>`
	}
	if fuentes := fuentesDocx(doc.blocks, notas); len(fuentes) > 0 {
		var ft strings.Builder
		ft.WriteString(xmlHeader + `<w:fonts xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main">`)
		for _, nombre := range slices.Sorted(maps.Keys(fuentes)) {
			ft.WriteString(`<w:font w:name="` + xmlEscape(nombre) + `"><w:family w:val="` + fuentes[nombre] + `"/></w:font>`)
		}
		ft.WriteString(`</w:fonts>`)
		extra["fontTable"] = ft.String()
	}
	return extra
}

func newDocxWriter() *docxWriter {
	return &docxWriter{
		relOf: map[string]string{}, nextRel: 3, media: map[string][]byte{}, imageTypes: map[string]string{}, noteIDs: map[*xnote]int{},
		vigentes: map[string]string{}, marcadores: map[string]string{},
	}
}

// hyperlinkID reserva/reutiliza un rId para un href externo.
func (w *docxWriter) hyperlinkID(href string) string {
	if id, ok := w.relOf[href]; ok {
		return id
	}
	id := "rId" + strconv.Itoa(w.nextRel)
	w.nextRel++
	w.relOf[href] = id
	w.relDefs = append(w.relDefs,
		`<Relationship Id="`+id+`" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/hyperlink" Target="`+
			xmlEscape(href)+`" TargetMode="External"/>`)
	return id
}

// buildDocx genera un .docx con fidelidad de formato a partir del modelo rico.
func buildDocx(title string, s *State, comments []Comment) ([]byte, error) {
	w := newDocxWriter()
	doc := officeDocument(s, comments)
	regions, regionTypes := w.hojasDocx(&doc)
	w.comments, w.byMark, w.estilos = doc.comments, doc.byMark, doc.estilos
	w.pending = w.commentRefs(doc.points)
	w.body.WriteString(xmlHeader)
	w.body.WriteString(`<w:document ` +
		`xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main" ` +
		`xmlns:wp="http://schemas.openxmlformats.org/drawingml/2006/wordprocessingDrawing" ` +
		`xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main" ` +
		`xmlns:pic="http://schemas.openxmlformats.org/drawingml/2006/picture" ` +
		`xmlns:mc="http://schemas.openxmlformats.org/markup-compatibility/2006" ` +
		`xmlns:wps="` + nsWps + `" ` +
		`xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships">`)
	if doc.hojas[0].papel().color != "" {
		w.body.WriteString(`<w:background w:color="` + doc.hojas[0].papel().color + `"/>`)
	}
	w.body.WriteString(`<w:body>`)

	cuerpo, cols := ultimaSeccion(doc.blocks)
	w.bloquesCuerpo(tituloImpreso(title, cuerpo), cuerpo)
	w.body.WriteString(w.seccion.xml(cols) + `</w:body></w:document>`)
	document := w.body.String()
	noteParts, overrides := w.noteParts()
	maps.Copy(noteParts, regions)
	overrides += regionTypes
	commentParts, commentTypes := w.commentParts()
	overrides += commentTypes
	extra := partesExtra(doc, w.notes)
	for _, nombre := range slices.Sorted(maps.Keys(extra)) {
		id := "rId" + strconv.Itoa(w.nextRel)
		w.nextRel++
		w.relDefs = append(w.relDefs, `<Relationship Id="`+id+`" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/`+
			nombre+`" Target="`+nombre+`.xml"/>`)
		overrides += `<Override PartName="/word/` + nombre + `.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.` +
			nombre + `+xml"/>`
	}

	rels := xmlHeader +
		`<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` +
		`<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/styles" Target="styles.xml"/>` +
		`<Relationship Id="rId2" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/numbering" Target="numbering.xml"/>` +
		strings.Join(w.relDefs, "") +
		`</Relationships>`

	var defaults strings.Builder
	for _, ext := range []string{"png", "jpg", "gif", "svg", "xlsx"} {
		if mime := w.imageTypes[ext]; mime != "" {
			defaults.WriteString(`<Default Extension="` + ext + `" ContentType="` + mime + `"/>`)
		}
	}
	parts := map[string]string{
		"[Content_Types].xml":          strings.Replace(contentTypesDocx, "</Types>", defaults.String()+w.overrides+overrides+"</Types>", 1),
		"_rels/.rels":                  relsRoot,
		"word/document.xml":            document,
		"word/_rels/document.xml.rels": rels,
		"word/styles.xml":              conIdiomaDocx(hojaDeEstilosDocx(doc.estilos), doc.hojas[0].papel().idioma),
		"word/numbering.xml":           numeracionDocx(w.nums),
	}
	maps.Copy(parts, commentParts)
	for nombre, xml := range extra {
		parts["word/"+nombre+".xml"] = xml
	}
	for name, content := range noteParts {
		parts[name] = content
		var mediaRels strings.Builder
		for _, definition := range w.relDefs {
			if strings.Contains(definition, `/hyperlink"`) || strings.Contains(definition, `/image"`) {
				mediaRels.WriteString(definition)
			}
		}
		parts["word/_rels/"+strings.TrimPrefix(name, "word/")+".rels"] = xmlHeader + `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` + mediaRels.String() + `</Relationships>`
	}
	parts["word/styles.xml"] = conEstilosDeTabla(parts["word/styles.xml"], parts)
	files := make(map[string][]byte, len(parts)+len(w.media))
	for name, content := range parts {
		files[name] = []byte(conW14(content))
	}
	maps.Copy(files, w.media)
	return zipPackageBytes(files)
}

func (w *docxWriter) bloquesCuerpo(title string, blocks []xblock) {
	if title != "" {
		w.finSeccion = vecino(blocks, -1, 1).cierreDocx()
		w.para(xpara{style: "Title", runs: []xrun{{text: title}}})
	}
	w.bloques(blocks)    // un corte de columnas que va el primero es el del título, o el de nada
	if w.pending != "" { // un documento sin párrafos: los comentarios de punto van en uno propio
		w.body.WriteString(`<w:p>` + w.pending + `</w:p>`)
	} else if ultima := vecino(blocks, len(blocks), -1).table; ultima != nil && ultima.pieza != nil {
		w.body.WriteString(finDePiezaDocx)
	} else if ultima != nil && !strings.HasSuffix(w.body.String(), `</w:p>`) {
		// Word exige un párrafo tras una tabla al final del cuerpo; entre tablas no hace falta, y
		// uno vacío sin framePr partiría un marco con dos tablas seguidas. La de un cuadro propio ya
		// va en uno.
		w.body.WriteString(`<w:p/>`)
	} else if w.seccion.recien { // y otro en la última sección, si no tiene nada
		w.body.WriteString(`<w:p/>`)
	}
}

// bloques escribe los del cuerpo o los de una celda.
func (w *docxWriter) bloques(blocks []xblock) {
	if slices.ContainsFunc(blocks, func(b xblock) bool { return b.portada }) {
		w.body.WriteString(abrirPortadaDocx)
	}
	escrito := 0 // hasta dónde llega el último cuadro propio de Word
	for i, blk := range blocks {
		if i < escrito {
			continue
		}
		if fin, ok := w.cuadroPropio(blocks, i); ok {
			w.cuadro(blocks[i:fin])
			escrito = fin
			continue
		}
		if i > 0 && seFunden(blocks[i-1].marco, blk.marco) {
			w.body.WriteString(separaDocx)
		}
		switch {
		case blk.para != nil:
			w.finSeccion = vecino(blocks, i, 1).cierreDocx()
			w.para(*blk.para)
		case blk.table != nil:
			fuera := w.marcoCelda
			if blk.marco != nil {
				w.marcoCelda = marcoDeCeldas(blocks, i)
			}
			w.table(blk.table)
			w.marcoCelda = fuera
			w.seccion.recien = false
		case blk.hr:
			if vecino(blocks, i, 1).hoja > 0 {
				w.finSeccion = 1
			}
			w.horizontalRule(blk)
		case blk.pagina:
			w.finSeccion = vecino(blocks, i, 1).cierreDocx()
			w.para(xpara{runs: []xrun{{brk: true, salto: true}}})
			if blk.portada {
				w.body.WriteString(cerrarProteccionDocx)
			}
		case blk.hoja > 0:
			w.cerrarHoja()
		case blk.seccion != "":
			w.body.WriteString(abrirProteccionDocx(blk.seccion))
		case blk.finSeccion:
			w.body.WriteString(cerrarProteccionDocx)
		case blk.cols > 0:
			// Tras una tabla o una raya no hay párrafo del editor que la cierre.
			if antes := vecino(blocks, i, -1); antes.table != nil || antes.hr {
				w.finSeccion = blk.cols
				w.para(xpara{})
			}
		}
	}
}

func (w *docxWriter) para(p xpara) {
	p.bajarCapital()
	w.body.WriteString(`<w:p>`)
	w.seccion.recien = false
	w.paraProps(p)
	w.enMovido(p.track)
	w.body.WriteString(w.pending)
	w.pending = ""
	fin := ""
	if p.id != "" {
		w.nMarca++
		id := strconv.Itoa(w.nMarca)
		w.body.WriteString(`<w:bookmarkStart w:id="` + id + `" w:name="` + xmlEscape(w.marcador(p.id)) + `"/>`)
		fin = `<w:bookmarkEnd w:id="` + id + `"/>`
	}
	runs := w.conAlternados(p)
	if p.era != nil {
		runs = conLetraDeAntes(runs, w.conAlternados(*p.era), p.cambio)
	}
	w.tramosConEcuaciones(p, runs)
	if p.track == nil { // si no, su marca también va: el rango acaba detrás del párrafo
		w.enMovido(nil)
	}
	w.body.WriteString(fin + `</w:p>`)
	w.enMovido(nil)
}

func (w *docxWriter) paraProps(p xpara) {
	var pr strings.Builder
	num := ""
	if p.list != "" {
		num = `<w:numPr><w:ilvl w:val="` + strconv.Itoa(p.level) + `"/><w:numId w:val="` + w.numLista(p) + `"/></w:numPr>`
	}
	propias := w.propiedadesDe(p, num)
	pr.WriteString(propias)
	// La marca del párrafo (§17.3.1.29): si entra o sale con él (§17.13.5.20) y, sin texto, la letra
	// del bloque, que es lo que mide.
	marca := ""
	if p.track != nil {
		marca = w.revisionSola(p.track)
	}
	if p.css != "" && !tramosConTexto(p.runs) {
		marca += rPrDocx(xrun{}.conCSS(p.css, true), false)
	}
	if marca != "" {
		pr.WriteString(`<w:rPr>` + marca + `</w:rPr>`)
	}
	pr.WriteString(w.sectPr())
	if p.era != nil {
		pr.WriteString(w.cambioDocx("pPr", p.cambio, w.propiedadesDe(*p.era, num), propias))
	}
	if pr.Len() > 0 {
		w.body.WriteString(`<w:pPr>` + pr.String() + `</w:pPr>`)
	}
}

// propiedadesDe son las del párrafo (CT_PPrBase), con `num`, su lista.
func (w *docxWriter) propiedadesDe(p xpara, num string) string {
	var pr strings.Builder
	if w.enCuadro {
		p.marco = ""
	}
	switch {
	case p.propio != "":
		pr.WriteString(`<w:pStyle w:val="` + w.estilos.idWord(p.propio) + `"/>`)
	case p.style != "":
		pr.WriteString(`<w:pStyle w:val="` + p.style + `"/>`)
	case p.list != "":
		pr.WriteString(`<w:pStyle w:val="ListParagraph"/>`) // sin espacio entre elementos, como en el editor
	}
	delante, detras := leerReparto(estiloCSS(p.css)).docx()
	pr.WriteString(delante)
	pr.WriteString(framePrDocx(p.marco, w.seccion.anchoTexto()))
	pr.WriteString(detras + num + sinLineasDocx(p.css))
	css := p.css
	if p.list != "" && p.propio != "" {
		_, lo := valorCSS(leerCSS(css), "margin-bottom")
		if _, suyo := valorCSS(w.estilos.Declaraciones(p.propio), "margin-bottom"); !lo && !suyo {
			css += ";margin-bottom:0" // como ListParagraph: un elemento de lista no deja espacio detrás
		}
	}
	medio, sangria := pPrDocx(css, p.marco, p.list != "")
	pr.WriteString(medio + sangria)
	if jc := docxAlign(p.align); jc != "" {
		pr.WriteString(`<w:jc w:val="` + jc + `"/>`)
	}
	return pr.String()
}

// tramosConTexto dice si el párrafo tiene algún tramo de texto corriente. Uno sin ninguno (vacío,
// o solo con una imagen, un campo o una llamada a nota) lleva la letra del bloque en su marca, que
// es de donde la saca el importador (tramosConLetra).
func tramosConTexto(runs []xrun) bool {
	for _, r := range runs {
		if r.text != "" && r.image == nil && r.field == "" && r.eq == "" {
			return true
		}
	}
	return false
}

func docxAlign(a string) string {
	switch a {
	case "center":
		return "center"
	case "right":
		return "right"
	case "justify":
		return "both"
	case "left":
		return "left"
	}
	return ""
}

func (w *docxWriter) runs(runs []xrun) {
	i := 0
	for i < len(runs) {
		r := runs[i]
		if r.mark != "" {
			// Una racha de tramos con el mismo ancla va entre commentRangeStart y End; el
			// ancla de un comentario que ya no existe se queda en texto corriente.
			j := i
			for j+1 < len(runs) && runs[j+1].mark == r.mark {
				j++
			}
			inner := slices.Clone(runs[i : j+1])
			for k := range inner {
				inner[k].mark = ""
			}
			ids := w.byMark[r.mark]
			w.body.WriteString(w.commentStarts(ids))
			w.runs(inner)
			w.body.WriteString(w.commentEnds(ids))
			i = j + 1
			continue
		}
		if r.link != "" {
			// Agrupar runs contiguos del mismo enlace dentro de un <w:hyperlink>.
			href := r.link
			if ancla := strings.TrimPrefix(href, "#"); ancla != href && ancla != "" {
				w.body.WriteString(`<w:hyperlink w:anchor="` + xmlEscape(w.marcador(anclaDeHref(ancla))) + `">`)
			} else {
				w.body.WriteString(`<w:hyperlink r:id="` + w.hyperlinkID(href) + `">`)
			}
			for i < len(runs) && runs[i].link == href {
				w.run(runs[i], true)
				i++
			}
			w.body.WriteString(`</w:hyperlink>`)
			continue
		}
		w.run(r, false)
		i++
	}
}

func (w *docxWriter) run(r xrun, isLink bool) {
	w.enMovido(r.track)
	if r.field != "" {
		w.body.WriteString(`<w:fldSimple w:instr=" ` + r.field + ` "><w:r><w:t>` + xmlEscape(r.text) + `</w:t></w:r></w:fldSimple>`)
		return
	}
	if r.note != nil {
		id, exists := w.noteIDs[r.note]
		if !exists {
			id = len(w.notes) + 1
			w.notes = append(w.notes, r.note)
			w.noteIDs[r.note] = id
		}
		ref := `<w:r><w:` + r.note.class + `Reference w:id="` + strconv.Itoa(id) + `"/></w:r>`
		if r.track != nil {
			ref = w.revisionOpen(r.track) + ref + revisionCierra(r.track)
		}
		w.body.WriteString(ref)
		return
	}
	if r.eq != "" {
		w.ecuacion(r)
		return
	}
	if r.image != nil {
		if r.track == nil {
			w.picture(r.image)
			return
		}
		w.body.WriteString(w.revisionOpen(r.track))
		w.picture(r.image)
		w.body.WriteString(revisionCierra(r.track))
		return
	}
	if r.brk {
		if r.track != nil {
			w.body.WriteString(w.revisionOpen(r.track) + `<w:r><w:br/></w:r>` + revisionCierra(r.track))
			return
		}
		w.body.WriteString(`<w:r><w:br` + r.tipoDeSalto() + `/></w:r>`)
		return
	}
	if r.track != nil {
		w.body.WriteString(w.revisionOpen(r.track))
	}
	w.body.WriteString(`<w:r>`)
	if rpr := w.letraDocx(r, isLink); rpr != "" {
		w.body.WriteString(`<w:rPr>` + rpr + `</w:rPr>`)
	}
	tag := "t"
	if r.track != nil && r.track.elementoDocx() == "del" {
		tag = "delText"
	}
	w.body.WriteString(textoDocx(tag, r.text) + `</w:r>`)
	if r.track != nil {
		w.body.WriteString(revisionCierra(r.track))
	}
}

// revisionOpen abre un <w:ins>/<w:del> con su autor y su fecha. // ponytail: una marca por
// tramo (Word las junta al abrir); el formato dentro de una revisión viaja.
func (w *docxWriter) revisionOpen(t *xtrack) string {
	w.nRev++
	date := ""
	if t.ts != 0 {
		date = ` w:date="` + time.UnixMilli(t.ts).UTC().Format("2006-01-02T15:04:05Z") + `"`
	}
	return `<w:` + t.elementoDocx() + ` w:id="` + strconv.Itoa(1000+w.nRev) + `" w:author="` + xmlEscape(t.author) + `"` + date + `>`
}

func revisionCierra(t *xtrack) string { return `</w:` + t.elementoDocx() + `>` }

// revisionSola es la de un párrafo o una fila enteros: un elemento vacío en sus propiedades.
func (w *docxWriter) revisionSola(t *xtrack) string {
	return strings.TrimSuffix(w.revisionOpen(t), ">") + "/>"
}

// revisionDeFila es la de una fila de tabla entera; nil si no la lleva.
func revisionDeFila(row []xcell) *xtrack {
	for _, c := range row {
		if !c.covered {
			return c.track
		}
	}
	return nil
}

// picture guarda únicamente bytes embebidos en el documento. No hace red ni
// acepta SVG activo; reutiliza el decodificador compartido con Diapos.
func (w *docxWriter) picture(img *ximage) {
	if img.lamina != nil {
		w.lamina(img)
		return
	}
	embedded := img.embedded()
	if embedded == nil {
		return
	}
	ext, data, width, height := embedded.ext, embedded.data, embedded.width, embedded.height
	id := strconv.Itoa(w.nextRel)
	rid := "rId" + id
	w.nextRel++
	name := "image" + id + "." + ext
	w.media["word/media/"+name] = data
	w.imageTypes[ext] = mediaTypeOf(name)
	w.relDefs = append(w.relDefs, `<Relationship Id="`+rid+`" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/image" Target="media/`+name+`"/>`)
	// Un dibujo lleva además su SVG: Word 2016+ y LibreOffice pintan el vectorial (extensión
	// svgBlip de Office) y los demás, el PNG del blip.
	svgExt := ""
	if len(img.svg) > 0 {
		sid := strconv.Itoa(w.nextRel)
		w.nextRel++
		w.media["word/media/image"+sid+".svg"] = img.svg
		w.imageTypes["svg"] = "image/svg+xml"
		w.relDefs = append(w.relDefs, `<Relationship Id="rId`+sid+`" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/image" Target="media/image`+sid+`.svg"/>`)
		svgExt = `<a:extLst><a:ext uri="{96DAC541-7B7A-43D3-8B79-37D633B846F1}"><asvg:svgBlip xmlns:asvg="http://schemas.microsoft.com/office/drawing/2016/SVG/main" r:embed="rId` + sid + `"/></a:ext></a:extLst>`
	}
	cx, cy := strconv.Itoa(width*9525), strconv.Itoa(height*9525)
	w.body.WriteString(`<w:r><w:drawing><wp:inline><wp:extent cx="` + cx + `" cy="` + cy + `"/><wp:docPr id="` + id + `" name="` + name + `" descr="` + xmlEscape(img.alt) + `"/>` +
		`<a:graphic><a:graphicData uri="http://schemas.openxmlformats.org/drawingml/2006/picture"><pic:pic><pic:nvPicPr><pic:cNvPr id="0" name="` + name + `"/><pic:cNvPicPr/></pic:nvPicPr>` +
		`<pic:blipFill><a:blip r:embed="` + rid + `">` + tonoDML(img.tono) + svgExt + `</a:blip>` + recorteDML(slideBox{Crop: &img.recorte}) + `<a:stretch><a:fillRect/></a:stretch></pic:blipFill><pic:spPr><a:xfrm><a:off x="0" y="0"/><a:ext cx="` + cx + `" cy="` + cy + `"/></a:xfrm>` +
		`<a:prstGeom prst="rect"><a:avLst/></a:prstGeom></pic:spPr></pic:pic></a:graphicData></a:graphic></wp:inline></w:drawing></w:r>`)
}

func (w *docxWriter) table(t *xtable) {
	if t.pieza != nil {
		w.pieza(t)
		return
	}
	ancho, jc, sangria := tblPrDocx(t.css)
	estilo, look := "", ""
	if t.estilo.Hay() {
		estilo, look = `<w:tblStyle w:val="`+prefijoEstiloTabla+t.estilo.ID()+`"/>`, lookDocx(t.estilo)
		t = t.sinLoDelEstilo()
	}
	if ancho == "" {
		ancho = `<w:tblW w:w="0" w:type="auto"/>`
	}
	w.body.WriteString(`<w:tbl><w:tblPr>` + estilo + ancho + jc + sangria + bordesDeTabla(t) + look + `</w:tblPr>`)
	w.body.WriteString(`<w:tblGrid>`)
	for i := 0; i < t.cols; i++ {
		w.body.WriteString(`<w:gridCol/>`)
	}
	w.body.WriteString(`</w:tblGrid>`)
	for r, row := range t.rows {
		w.body.WriteString(`<w:tr>`)
		if t := revisionDeFila(row); t != nil {
			w.body.WriteString(`<w:trPr>` + w.revisionSola(t) + `</w:trPr>`)
		}
		for c, cell := range row {
			span, vm := cell.colspan, ""
			if cell.covered {
				// Word no escribe la celda cubierta por la de su izquierda; la de arriba se
				// marca vMerge (sin valor = continúa) con el ancho de la combinada.
				if cell.orow == r || cell.ocol != c {
					continue
				}
				span, vm = t.rows[cell.orow][cell.ocol].colspan, `<w:vMerge/>`
			} else if cell.rowspan > 1 {
				vm = `<w:vMerge w:val="restart"/>`
			}
			celda := cell
			if cell.covered {
				celda = t.rows[cell.orow][cell.ocol]
			}
			w.celda(cell, celda.css, span, vm)
		}
		w.body.WriteString(`</w:tr>`)
	}
	w.body.WriteString(`</w:tbl>`)
}

// celda escribe un w:tc: su tcPr (con el formato de css, el de la celda que la abarca si está
// cubierta) y sus párrafos o, si lleva algo más, sus bloques.
func (w *docxWriter) celda(cell xcell, css string, span int, vm string) {
	tcW, resto := tcPrDocx(css)
	if tcW == "" {
		tcW = `<w:tcW w:w="0" w:type="auto"/>`
	}
	w.body.WriteString(`<w:tc><w:tcPr>` + tcW)
	if span > 1 {
		w.body.WriteString(`<w:gridSpan w:val="` + strconv.Itoa(span) + `"/>`)
	}
	w.body.WriteString(vm + resto + `</w:tcPr>`)
	if len(cell.paras)+len(cell.bloques) == 0 {
		w.body.WriteString(`<w:p/>`)
	}
	for _, p := range cell.paras {
		w.parrafoDeCelda(p)
	}
	w.bloques(cell.bloques)
	if n := len(cell.bloques); n > 0 && cell.bloques[n-1].table != nil {
		// Word exige que una celda acabe en párrafo, como el cuerpo; aquí, en el marco de la tabla.
		w.parrafoDeCelda(xpara{marco: marcoDeTabla(cell.bloques[n-1].table)})
	}
	w.body.WriteString(`</w:tc>`)
}

// parrafoDeCelda escribe el de una celda, con el marco de su tabla si va en uno.
func (w *docxWriter) parrafoDeCelda(p xpara) {
	if p.marco != "" {
		p.marco = cmp.Or(w.marcoCelda, p.marco)
	}
	w.para(p)
}

// bordesDeTabla es el tblBorders de una tabla. Una del editor lleva los que pinta editor.css. Una
// cuyas celdas dicen los suyos (la de un .docx importado) no lleva ninguno: el lado que su celda no
// dice tampoco tenía borde en el original, y con los de la tabla volvería con uno que no era. Los de una
// con estilo son los de él.
func bordesDeTabla(t *xtable) string {
	if t.estilo.Hay() || t.conBorde() {
		return ""
	}
	return `<w:tblBorders>` +
		`<w:top w:val="single" w:sz="4" w:space="0" w:color="auto"/>` +
		`<w:left w:val="single" w:sz="4" w:space="0" w:color="auto"/>` +
		`<w:bottom w:val="single" w:sz="4" w:space="0" w:color="auto"/>` +
		`<w:right w:val="single" w:sz="4" w:space="0" w:color="auto"/>` +
		`<w:insideH w:val="single" w:sz="4" w:space="0" w:color="auto"/>` +
		`<w:insideV w:val="single" w:sz="4" w:space="0" w:color="auto"/>` +
		`</w:tblBorders>`
}

func (w *docxWriter) horizontalRule(b xblock) {
	rpr, marco, lados, fondo := "", "", [4]string{}, ""
	if b.track != nil {
		rpr = `<w:rPr>` + w.revisionSola(b.track) + `</w:rPr>`
	}
	if b.marco != nil && !w.enCuadro { // de su cuadro, los lados
		marco = framePrDocx(b.marco.css, w.seccion.anchoTexto())
		lados, fondo = leerMarco(b.marco.css).bordesDocx()
	}
	w.seccion.recien = false
	w.enMovido(b.track)
	defer w.enMovido(nil)
	w.body.WriteString(`<w:p><w:pPr>` + marco + `<w:suppressLineNumbers/><w:pBdr>` + lados[3] +
		`<w:bottom w:val="single" w:sz="6" w:space="1" w:color="auto"/>` + lados[1] +
		`</w:pBdr>` + fondo + rpr + w.sectPr() + `</w:pPr></w:p>`)
}

func (w *docxWriter) commentStarts(ids []int) string {
	var b strings.Builder
	for _, i := range ids {
		b.WriteString(`<w:commentRangeStart w:id="` + strconv.Itoa(i) + `"/>`)
	}
	return b.String()
}

func (w *docxWriter) commentEnds(ids []int) string {
	var b strings.Builder
	for _, i := range ids {
		n := strconv.Itoa(i)
		b.WriteString(`<w:commentRangeEnd w:id="` + n + `"/><w:r><w:commentReference w:id="` + n + `"/></w:r>`)
	}
	return b.String()
}

// commentRefs son los comentarios sin ancla en el texto, como rango vacío (que Word y
// LibreOffice enseñan como comentario del punto).
func (w *docxWriter) commentRefs(ids []int) string {
	return w.commentStarts(ids) + w.commentEnds(ids)
}

// paraID es el w14:paraId de un párrafo de comentario: 8 cifras hex por debajo de 0x80000000.
func paraID(comment, para int) string {
	return fmt.Sprintf("%08X", 0x10000000+comment*0x100+para)
}

// commentParts escribe comments.xml y commentsExtended.xml (hilos y resuelto), con sus
// relaciones y tipos de contenido. Nada si no hay comentarios.
func (w *docxWriter) commentParts() (parts map[string]string, types string) {
	if len(w.comments) == 0 {
		return nil, ""
	}
	const ns = `xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main" ` +
		`xmlns:mc="http://schemas.openxmlformats.org/markup-compatibility/2006" ` +
		`xmlns:w14="http://schemas.microsoft.com/office/word/2010/wordml" ` +
		`xmlns:w15="http://schemas.microsoft.com/office/word/2012/wordml" mc:Ignorable="w14 w15"`
	var cm, ex strings.Builder
	for i, c := range w.comments {
		date := ""
		if !c.date.IsZero() {
			date = ` w:date="` + c.date.UTC().Format("2006-01-02T15:04:05Z") + `"`
		}
		cm.WriteString(`<w:comment w:id="` + strconv.Itoa(i) + `" w:author="` + xmlEscape(c.author) + `"` + date +
			` w:initials="` + xmlEscape(initials(c.author)) + `">`)
		for k, p := range c.paras {
			cm.WriteString(`<w:p w14:paraId="` + paraID(i, k) + `">`)
			if k == 0 {
				cm.WriteString(`<w:r><w:annotationRef/></w:r>`)
			}
			cm.WriteString(`<w:r><w:t xml:space="preserve">` + xmlEscape(p) + `</w:t></w:r></w:p>`)
		}
		cm.WriteString(`</w:comment>`)
		last := paraID(i, len(c.paras)-1)
		parent := ""
		if c.parent >= 0 {
			parent = ` w15:paraIdParent="` + paraID(c.parent, len(w.comments[c.parent].paras)-1) + `"`
		}
		ex.WriteString(`<w15:commentEx w15:paraId="` + last + `"` + parent + ` w15:done="` + boolc1(c.resolved) + `"/>`)
	}
	parts = map[string]string{
		"word/comments.xml":         xmlHeader + `<w:comments ` + ns + `>` + cm.String() + `</w:comments>`,
		"word/commentsExtended.xml": xmlHeader + `<w15:commentsEx ` + ns + `>` + ex.String() + `</w15:commentsEx>`,
	}
	for _, d := range []struct{ rel, name string }{
		{"http://schemas.openxmlformats.org/officeDocument/2006/relationships/comments", "comments.xml"},
		{"http://schemas.microsoft.com/office/2011/relationships/commentsExtended", "commentsExtended.xml"},
	} {
		id := "rId" + strconv.Itoa(w.nextRel)
		w.nextRel++
		w.relDefs = append(w.relDefs, `<Relationship Id="`+id+`" Type="`+d.rel+`" Target="`+d.name+`"/>`)
	}
	types = `<Override PartName="/word/comments.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.comments+xml"/>` +
		`<Override PartName="/word/commentsExtended.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.commentsExtended+xml"/>`
	return parts, types
}

func boolc1(b bool) string {
	if b {
		return "1"
	}
	return "0"
}
