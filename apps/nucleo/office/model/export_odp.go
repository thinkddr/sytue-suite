// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"cmp"
	"fmt"
	"maps"
	"math"
	"strconv"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/office/escena"
)

// Exportador .odp (OASIS ODF 1.3) del modelo doc:slides: la misma fidelidad que el
// .pptx de export_slides.go, escrita contra ODF y no traducida de OOXML.
//
//   - Tema: el fondo, la tinta y la fuente viven en el estilo «standard» y en el estilo
//     de página de la maestra (ODF no tiene objeto «tema»); al importar se deducen de
//     ahí (themeIDFor).
//   - Patrón: las cajas del patrón del editor son los objetos de la página maestra, con
//     el número de diapositiva y el total como campos (`text:page-number`/`text:page-count`).
//   - Fondo propio, ocultar el patrón y transición: el estilo `drawing-page` de cada
//     diapositiva. El morph no existe en ODF: sale como fundido y se anota con un
//     atributo propio (`sytue:transition`), que cualquier otro lector ignora.
//   - Animaciones: el árbol `anim:par` de ODF, con los mismos pasos y grupos que
//     animSteps y los presets `ooo-*` que LibreOffice reconoce.
//   - Medios: `draw:plugin` con su póster, enlazado o incrustado en `Media/`. ODF no sabe
//     recortarlos: lo que se quita de cada punta va en dos `draw:param` propios.
//   - Conectores: `draw:connector`, anclados a la forma por su punto de unión.
//
// El lienzo mide lo mismo que el del .pptx (13,333 in de ancho): 1 px del escenario del
// editor es 1 pt y los tamaños de letra no dependen de la proporción.

// Espacio de nombres propio para lo que ODF no sabe expresar.
const odpNSSytue = "urn:sytue:names:odf:1.0"

// odpPuntoUnion es el punto de unión por defecto de un objeto ODF en cada lado
// (arriba, derecha, abajo, izquierda).
var odpPuntoUnion = map[string]string{"top": "0", "right": "1", "bottom": "2", "left": "3"}

// odpShapeTypes son las geometrías ODF de las formas que no son ni rectángulo, ni
// elipse ni línea.
var odpShapeTypes = map[string]string{
	"triangle": "isosceles-triangle", "diamond": "diamond",
	"pentagon": "pentagon", "hexagon": "hexagon", "star": "star5",
	"callout": "rectangular-callout",
}

// odpCylinder es el cilindro con su trazado propio (LibreOffice no trae uno por nombre):
// el cuerpo con la tapa y el borde delantero de la tapa, sobre un lienzo de 21600.
const odpCylinder = `draw:type="non-primitive" draw:text-areas="0 7200 21600 18000" draw:enhanced-path="` +
	`M 0 3600 C 0 -1200 21600 -1200 21600 3600 L 21600 18000 C 21600 22800 0 22800 0 18000 Z N ` +
	`F M 0 3600 C 0 8400 21600 8400 21600 3600 N"`

type odpFx struct{ class, id, sub string }

// odpFxOf son los presets de ODF de cada efecto del editor (los de animFxOf).
var odpFxOf = map[string]odpFx{
	"appear":      {"entrance", "ooo-entrance-appear", ""},
	"fade":        {"entrance", "ooo-entrance-fade-in", ""},
	"fly":         {"entrance", "ooo-entrance-fly-in", "from-bottom"},
	"zoom":        {"entrance", "ooo-entrance-fade-in-and-zoom", "in"},
	"pulse":       {"emphasis", "ooo-emphasis-flash-bulb", ""},
	"spin":        {"emphasis", "ooo-emphasis-spin", ""},
	"grow-shrink": {"emphasis", "ooo-emphasis-grow-and-shrink", ""},
	"disappear":   {"exit", "ooo-exit-disappear", ""},
	"fade-out":    {"exit", "ooo-exit-fade-out", ""},
	"fly-out":     {"exit", "ooo-exit-fly-out", "from-bottom"},
	"zoom-out":    {"exit", "ooo-exit-fade-out-and-zoom", "in"},
}

// odpBuild lleva el estado de una exportación: lienzo, medios y numeración.
type odpBuild struct {
	model         slidesModel
	th            slideTheme
	font          string
	pw, ph        float64 // página, en cm
	media         map[string][]byte
	imgs          map[string]string // src → ruta en Pictures/, para no duplicar entre diseños y diapositivas
	imgN, medN    int
	idN, nG, nH   int
	nD            int
	subN          int // subtítulos (.vtt) escritos
	layouts       []slideLayout
	maestras      map[string]string // id de diseño → su página maestra, si tiene formas propias
	total         int
	posterWritten bool
	headSty       map[string]string // firma de título → estilo, por fichero
	fondos        map[string]string // imagen de fondo → sus atributos en la página (slides_odf.go)
	defs          string            // los trazos y las imágenes de fondo que usa la presentación
	degradados    map[string]bool   // los de sus formas
	nObj          int               // gráficos incrustados
	nC            int               // comentarios escritos
	// invertida dice si la diapositiva que se escribe lleva la tinta invertida
	// (TintaSobreFondoPropio); alguna, si la lleva cualquiera de la presentación.
	invertida, alguna bool
}

// odpTintaInvertida es el estilo común con la tinta del texto invertida: el fondo del tema.
// Cuelgan de él, en vez de «standard», los estilos de las cajas y los conectores de una
// diapositiva cuyo fondo propio no deja leer la tinta del tema.
const odpTintaInvertida = "Sytue_20_tinta_20_invertida"

// padre es el estilo del que cuelgan los gráficos de la diapositiva que se escribe.
func (b *odpBuild) padre() string {
	if b.invertida {
		return odpTintaInvertida
	}
	return "standard"
}

// tinta es el color del texto y de los conectores de la diapositiva que se escribe.
func (b *odpBuild) tinta() string {
	if b.invertida {
		return b.th.Bg
	}
	return b.th.Ink
}

func cmStr(v float64) string {
	return strconv.FormatFloat(math.Round(v*1000)/1000, 'f', -1, 64) + "cm"
}

func (b *odpBuild) pos(box slideBox) string {
	if tr := transformODP(box, b.pw, b.ph); tr != "" {
		// Girada, el sitio lo dice el transform (ODF 1.3 §19.228): sin svg:x/svg:y.
		return `svg:width="` + cmStr(box.W/100*b.pw) + `" svg:height="` + cmStr(box.H/100*b.ph) + `" ` + tr
	}
	return `svg:x="` + cmStr(box.X/100*b.pw) + `" svg:y="` + cmStr(box.Y/100*b.ph) +
		`" svg:width="` + cmStr(box.W/100*b.pw) + `" svg:height="` + cmStr(box.H/100*b.ph) + `"`
}

func odpID(n int) string { return "id" + strconv.Itoa(n) }

func odpIDAttrs(n int) string { return `xml:id="` + odpID(n) + `" draw:id="` + odpID(n) + `"` }

// odpPackage devuelve los estilos automáticos y el cuerpo de content.xml, el styles.xml
// completo y los binarios incrustados.
func odpPackage(title string, s *State, comments []Comment) (styles, body, stylesDoc string, media map[string][]byte) {
	m := slidesModelOf(title, s)
	b := &odpBuild{model: m, th: m.theme(), media: map[string][]byte{}, total: len(m.Slides)}
	b.font = b.th.Font
	if b.font == "" {
		b.font = pptxFontDefault
	}
	wEMU, hEMU := m.slideEMU()
	b.pw, b.ph = float64(wEMU)/360000, float64(hEMU)/360000
	if m.Master != nil {
		b.layouts = disenosValidos(m.Master.Layouts)
	}

	b.defs = b.definicionesODP()
	for _, sl := range m.Slides {
		b.alguna = b.alguna || m.tintaInvertida(sl)
	}

	// Maestra: patrón del editor. Sus estilos van en styles.xml.
	mw := newODTWriter()
	b.headSty = map[string]string{}
	var mst strings.Builder
	var masterBoxes []slideBox
	if m.Master != nil {
		masterBoxes = m.Master.Boxes
	}
	masterShapes, _ := b.boxes(masterBoxes, mw, &mst, true)
	// Un diseño con formas propias (o que oculta el patrón) es en ODF otra página maestra: las
	// cajas del patrón y, encima, las suyas, en un grupo marcado que la importación devuelve
	// al diseño. ODF no tiene diseños con formas: sus `presentation-page-layout` solo llevan
	// marcadores.
	var maestras strings.Builder
	b.maestras = map[string]string{}
	for _, l := range b.layouts {
		if len(l.Decor) == 0 && len(l.Connectors) == 0 && !l.HideMaster {
			continue
		}
		deco, ids := b.boxes(l.Decor, mw, &mst, true)
		deco += b.connectors(slideT{Boxes: l.Decor, Connectors: l.Connectors}, ids, &mst)
		base := masterShapes
		oculta := ""
		if l.HideMaster {
			base, oculta = "", ` sytue:hideMaster="true"`
		}
		nombre := "M_" + l.ID
		b.maestras[l.ID] = nombre
		maestras.WriteString(`<style:master-page style:name="` + nombre + `" style:page-layout-name="PL1" draw:style-name="Mdp1" sytue:layout="` +
			xmlEscape(l.ID) + `"` + oculta + `>` + base + `<draw:g sytue:decor="true">` + deco + `</draw:g></style:master-page>`)
	}
	stylesDoc = b.stylesXML(mw.styles.String()+mst.String(), masterShapes, maestras.String())

	// Cuerpo: una página por diapositiva.
	w := newODTWriter()
	b.headSty = map[string]string{}
	var st strings.Builder
	st.WriteString(odpFrameStyle + odpListStyles(b.font))
	if b.alguna {
		st.WriteString(strings.Replace(strings.Replace(odpFrameStyle, `"Sytue_20_marco"`, `"`+odpMarcoInvertido+`"`, 1),
			`parent-style-name="standard"`, `parent-style-name="`+odpTintaInvertida+`"`, 1))
	}
	var out strings.Builder
	out.WriteString(`<office:presentation>`)
	hilos := m.comentariosDe(comments, true)
	for i, sl := range m.Slides {
		b.invertida = m.tintaInvertida(sl)
		dp := b.pageStyle(&st, sl)
		maestra := cmp.Or(b.maestras[sl.Layout], "Default")
		out.WriteString(`<draw:page draw:name="` + paginaODP + strconv.Itoa(i+1) + `" draw:master-page-name="` + xmlEscape(maestra) + `"` + b.layoutAttr(sl.Layout))
		if dp != "" {
			out.WriteString(` draw:style-name="` + dp + `"`)
		}
		if sl.Section != "" {
			out.WriteString(` sytue:section="` + xmlEscape(sl.Section) + `"`)
		}
		out.WriteString(`>`)
		cajas := sl.conNarracion(s.medios)
		shapes, ids := b.boxes(cajas, w, &st, false)
		out.WriteString(shapes)
		out.WriteString(b.connectors(sl, ids, &st))
		out.WriteString(odpTiming(cajas, ids))
		if strings.TrimSpace(sl.Notes) != "" {
			out.WriteString(`<presentation:notes><draw:frame presentation:class="notes" svg:x="2.1cm" svg:y="14.107cm" ` +
				`svg:width="16.799cm" svg:height="13.364cm"><draw:text-box>`)
			for _, line := range splitParagraphs(sl.Notes) {
				out.WriteString(`<text:p>` + xmlEscape(line) + `</text:p>`)
			}
			out.WriteString(`</draw:text-box></draw:frame></presentation:notes>`)
		}
		out.WriteString(b.comentariosODP(hilos[i]) + `</draw:page>`)
	}
	b.invertida = false
	out.WriteString(m.pasesODP() + `</office:presentation>`)
	maps.Copy(b.media, w.media)
	maps.Copy(b.media, mw.media)
	return w.styles.String() + st.String(), out.String(), conDegradadosODF(stylesDoc, b.degradados), b.media
}

// --- Cajas ---

// boxes escribe las cajas como objetos de una página (o de la maestra) y devuelve, por
// caja, el número de id que recibió (0 si no salió: una imagen o un medio sin origen
// válido). Los estilos gráficos nuevos van a st.
func (b *odpBuild) boxes(boxes []slideBox, w *odtWriter, st *strings.Builder, fields bool) (string, []int) {
	var out strings.Builder
	ids := make([]int, len(boxes))
	for i, box := range boxes {
		var x string
		n := b.idN + 1
		switch box.Kind {
		case "image":
			name, ok := b.imagen(box.Src)
			if !ok {
				continue
			}
			x = `<draw:frame draw:style-name="` + b.marcoODP(box, st) + `" ` + odpIDAttrs(n) + adornoODP(box) + ` ` + b.pos(box) + `>` +
				`<draw:image xlink:href="` + name + `" xlink:type="simple" xlink:show="embed" xlink:actuate="onLoad"/>` +
				odpAlt(box) + `</draw:frame>`
		case "media":
			x = b.mediaFrame(n, box, st)
		case "chart":
			x = b.graficoODP(n, box, st)
		case "shape":
			x = b.shape(n, box, w, st, fields)
		default: // texto
			if x = b.tablaODP(n, box, w, st); x != "" {
				break
			}
			x = `<draw:frame draw:style-name="` + b.marcoODP(box, st) + `" ` + odpIDAttrs(n) + ` ` + b.pos(box) + `><draw:text-box>` +
				b.paras(w, box.HTML, fields) + `</draw:text-box></draw:frame>`
		}
		if x == "" {
			continue
		}
		b.idN = n
		ids[i] = n
		out.WriteString(enlazarODP(box, x))
	}
	return out.String(), ids
}

// imagen guarda una imagen en el paquete, una vez aunque se repita, y da su ruta.
func (b *odpBuild) imagen(src string) (string, bool) {
	if name, ok := b.imgs[src]; ok {
		return name, true
	}
	ext, data, ok := imagenParaOffice(src)
	if !ok {
		return "", false
	}
	b.imgN++
	name := "Pictures/img" + strconv.Itoa(b.imgN) + "." + ext
	b.media[name] = data
	if b.imgs == nil {
		b.imgs = map[string]string{}
	}
	b.imgs[src] = name
	return name, true
}

// shape es una forma con su relleno, su trazo y su texto.
func (b *odpBuild) shape(n int, box slideBox, w *odtWriter, st *strings.Builder, fields bool) string {
	if box.esLinea() {
		return b.linea(n, box, w, st, fields)
	}
	cab := ` draw:style-name="` + b.estiloForma(box, st, "middle", "0.127cm", "0.254cm", "") + `" ` + odpIDAttrs(n) + adornoODP(box) + ` `
	return b.geometria(box, cab, odpAlt(box)+b.parrafos(w, bloquesDeForma(box, b.tinta()), fields))
}

// estiloForma escribe el estilo gráfico de una forma —su relleno, su trazo, cómo va su texto y, en
// `extra`, lo que haga falta de más— y da su nombre.
func (b *odpBuild) estiloForma(box slideBox, st *strings.Builder, valign, arriba, lado, extra string) string {
	b.nG++
	sty := "gr" + strconv.Itoa(b.nG)
	var gp strings.Builder
	if box.Shape == "line" {
		box.Fill = "transparent"
	}
	if b.degradados == nil {
		b.degradados = map[string]bool{}
	}
	gp.WriteString(rellenoFormaODF(box.Fill, b.degradados))
	if c := shapeColor(box.Stroke, shapeStrokeDefault); c != "" {
		gp.WriteString(b.trazoODP(c, box.StrokeWidth, box.Dash))
	} else {
		gp.WriteString(`draw:stroke="none" `)
	}
	gp.WriteString(aspectoODP(box) + extra)
	st.WriteString(`<style:style style:name="` + sty + `" style:family="graphic" style:parent-style-name="` + b.padre() + `">` +
		`<style:graphic-properties ` + gp.String() + `draw:textarea-vertical-align="` + valign + `" draw:auto-grow-height="false" ` +
		`fo:padding-top="` + arriba + `" fo:padding-bottom="` + arriba + `" fo:padding-left="` + lado + `" fo:padding-right="` + lado + `" fo:wrap-option="wrap"/></style:style>`)
	return sty
}

// geometria es el elemento de una forma: los atributos `head` y, dentro, su texto ya escrito.
func (b *odpBuild) geometria(box slideBox, head, texto string) string {
	if box.Shape == "ellipse" {
		return `<draw:ellipse` + head + b.pos(box) + `>` + texto + `</draw:ellipse>`
	}
	geom, lienzo := "", "21600 21600"
	if typ := odpShapeTypes[box.Shape]; typ != "" {
		geom = `draw:type="` + typ + `"`
	} else if box.Shape == "cylinder" {
		geom = odpCylinder
	} else if escena.ConTrazado(box.Shape) {
		geom, lienzo = b.geometriaCatalogo(box)
	}
	if geom != "" {
		return `<draw:custom-shape` + head + b.pos(box) + `>` + texto +
			`<draw:enhanced-geometry svg:viewBox="0 0 ` + lienzo + `" ` + geom + `/></draw:custom-shape>`
	}
	return `<draw:rect` + head + b.pos(box) + `>` + texto + `</draw:rect>`
}

// geometriaCatalogo es la de una forma del catálogo —el nombre con el que LibreOffice guarda las de Office,
// que es con el que la devuelve a un `.pptx`, y su trazado, en milésimas de centímetro— o la de una libre.
func (b *odpBuild) geometriaCatalogo(box slideBox) (geom, lienzo string) {
	w, h, tipo, ajustes := math.Round(box.W*b.pw*10), math.Round(box.H*b.ph*10), "ooxml-"+escena.SinAjustes(box.Shape), ""
	if escena.EsAjustada(box.Shape) {
		ajustes = ` draw:modifiers="` + strings.Trim(fmt.Sprint(escena.AjustesDe(box.Shape)), "[]") + `"`
	}
	if escena.EsLibre(box.Shape) {
		w, h, tipo = ladoLibre, ladoLibre, "non-primitive"
	}
	cuerpo, lineas, _ := escena.TrazadoJusto(box.Shape, w, h)
	var tramos []string
	if cuerpo != "" {
		tramos = append(tramos, cuerpo+" N")
	}
	if lineas != "" {
		tramos = append(tramos, "F "+lineas+" N")
	}
	return `draw:type="` + tipo + `"` + ajustes + ` draw:enhanced-path="` + strings.Join(tramos, " ") + `"`,
		strconv.Itoa(int(w)) + " " + strconv.Itoa(int(h))
}

// mediaFrame es un vídeo o un audio: el objeto multimedia de ODF con su póster. "" si
// el origen no vale (ni data:URL de audio/vídeo ni URL http/https).
func (b *odpBuild) mediaFrame(n int, box slideBox, st *strings.Builder) string {
	var href string
	if ext, _, data, ok := box.medioIncrustado(); ok {
		b.medN++
		href = "Media/media" + strconv.Itoa(b.medN) + "." + ext
		b.media[href] = data
	} else if u := strings.TrimSpace(box.Src); strings.HasPrefix(u, "https://") || strings.HasPrefix(u, "http://") {
		href = u
	} else {
		return ""
	}
	var poster string
	if ext, data, ok := decodeDataURL(box.Poster); ok {
		b.imgN++
		poster = "Pictures/img" + strconv.Itoa(b.imgN) + "." + ext
		b.media[poster] = data
	} else {
		poster = "Pictures/poster.png"
		if !b.posterWritten {
			b.posterWritten = true
			b.media[poster] = posterPNG()
		}
	}
	return `<draw:frame draw:style-name="` + b.marcoODP(box, st) + `" ` + odpIDAttrs(n) + ` ` + b.pos(box) + `>` +
		`<draw:plugin xlink:href="` + xmlEscape(href) + `" xlink:type="simple" xlink:show="embed" xlink:actuate="onLoad" ` +
		`draw:mime-type="application/vnd.sun.star.media"><draw:param draw:name="Loop" draw:value="` + strconv.FormatBool(box.Loop) + `"/>` +
		`<draw:param draw:name="Mute" draw:value="false"/><draw:param draw:name="VolumeDB" draw:value="0"/>` +
		paramRecorte(paramRecorteIni, box.TrimStart) + paramRecorte(paramRecorteFin, box.TrimEnd) +
		paramNarracionODP(box) + b.trackElems(box) + `</draw:plugin>` +
		`<draw:image xlink:href="` + poster + `" xlink:type="simple" xlink:show="embed" xlink:actuate="onLoad"/></draw:frame>`
}

// Los `draw:param` con los segundos que no se reproducen de cada punta.
const (
	paramRecorteIni = "SytueTrimStart"
	paramRecorteFin = "SytueTrimEnd"
)

// paramNarracion es el `draw:param` de la narración, con sus milisegundos. ODF no la distingue de
// otro audio: en LibreOffice es uno que empieza con la diapositiva y se ve al presentar.
const paramNarracion = "SytueNarration"

func paramNarracionODP(box slideBox) string {
	if box.narracion == nil {
		return ""
	}
	return `<draw:param draw:name="` + paramNarracion + `" draw:value="` + strconv.Itoa(box.narracion.duracion()) + `"/>`
}

func paramRecorte(nombre string, s float64) string {
	if s = SegundosDeRecorte(s); s == 0 {
		return ""
	}
	return `<draw:param draw:name="` + nombre + `" draw:value="` + strconv.FormatFloat(s, 'f', -1, 64) + `"/>`
}

// trackElems son los subtítulos de un medio: ODF no tiene pistas de texto, así que cada
// una va como un elemento propio (`sytue:track`) dentro del `draw:plugin`, con su .vtt en
// `Media/`. Cualquier otro lector ignora lo que no conoce; LibreOffice lo descarta al
// guardar.
func (b *odpBuild) trackElems(box slideBox) string {
	var out strings.Builder
	for _, t := range pistasValidas(box.Tracks) {
		b.subN++
		href := "Media/subtitles" + strconv.Itoa(b.subN) + ".vtt"
		b.media[href] = []byte(t.VTT)
		out.WriteString(`<sytue:track xlink:href="` + href + `" sytue:lang="` + xmlEscape(t.Lang) + `"`)
		if t.Label != "" {
			out.WriteString(` sytue:label="` + xmlEscape(t.Label) + `"`)
		}
		if t.Default {
			out.WriteString(` sytue:default="true"`)
		}
		out.WriteString(`/>`)
	}
	return out.String()
}

// --- Texto ---

// paras escribe el HTML de una caja como párrafos ODF. Los títulos llevan el tamaño del
// editor (44/30/24 pt); el resto hereda los 20 pt del estilo «standard». Con `fields`
// (la maestra), {n} y {total} salen como campos.
func (b *odpBuild) paras(w *odtWriter, htmlStr string, fields bool) string {
	return b.parrafos(w, bloquesDeCaja(htmlStr), fields)
}

// parrafos son los párrafos ODF de unos bloques ya leídos.
func (b *odpBuild) parrafos(w *odtWriter, blocks []xblock, fields bool) string {
	w.body.Reset()
	w.lists, w.inItem = nil, false
	n := 0
	for _, blk := range blocks {
		if blk.para == nil {
			continue
		}
		n++
		p := paraODP(*blk.para)
		switch {
		case p.list == "" && headingLevel(p.style) > 0:
			w.closeList()
			w.body.WriteString(`<text:h text:outline-level="` + strconv.Itoa(headingLevel(p.style)) + `" text:style-name="` + b.headStyle(w, p) + `">`)
			b.runs(w, p.runs, fields)
			w.body.WriteString(`</text:h>`)
		case p.list == "" && fields && paraHasField(p):
			w.closeList()
			w.body.WriteString(`<text:p text:style-name="` + w.paraStyle(p) + `">`)
			b.runs(w, p.runs, true)
			w.body.WriteString(`</text:p>`)
		case p.list != "":
			// ponytail: dentro de una viñeta del patrón {n} no es un campo.
			b.listItem(w, p)
		default:
			w.closeList()
			w.block(p)
		}
	}
	w.closeList()
	if n == 0 {
		return `<text:p/>`
	}
	return w.body.String()
}

func paraHasField(p xpara) bool {
	for _, r := range p.runs {
		if reMasterField.MatchString(r.text) {
			return true
		}
	}
	return false
}

// listItem escribe un elemento de lista anidando por nivel (una sublista es un
// `text:list` dentro del elemento padre). La sangría la da el estilo de lista.
func (b *odpBuild) listItem(w *odtWriter, p xpara) {
	lvl := max(p.level, 0)
	lvl = min(lvl, len(w.lists)) // sin saltos: cada nivel cuelga del elemento anterior
	for len(w.lists) > lvl+1 {
		w.popList()
	}
	style := "Lbullet"
	if p.list == "number" {
		style = "Lnumber"
	}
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
	w.body.WriteString(`<text:list-item><text:p text:style-name="` + b.listParaStyle(w, p) + `">`)
	w.runs(w.body, p.runs)
	w.body.WriteString(`</text:p>`)
	w.inItem = true
}

func (b *odpBuild) listParaStyle(w *odtWriter, p xpara) string {
	return w.paraStyle(xpara{align: p.align, css: p.css, list: p.list})
}

// headStyle es el estilo de un título: tamaño del editor, negrita y alineación.
func (b *odpBuild) headStyle(w *odtWriter, p xpara) string {
	directo := formatoDirectoODF(p)
	sig := p.style + "|" + p.align + "|" + directo
	if name, ok := b.headSty[sig]; ok {
		return name
	}
	b.nH++
	name := "SH" + strconv.Itoa(b.nH)
	b.headSty[sig] = name
	if a := odfAlign(p.align); a != "" {
		directo = strings.TrimSpace(`fo:text-align="` + a + `" ` + directo)
	}
	para := ""
	if directo != "" {
		para = `<style:paragraph-properties ` + directo + `/>`
	}
	w.styles.WriteString(`<style:style style:name="` + name + `" style:family="paragraph">` + para +
		`<style:text-properties fo:font-size="` + strconv.Itoa(slideRunSize(p.style)/100) + `pt" fo:font-weight="bold"/></style:style>`)
	return name
}

// runs escribe los tramos de un párrafo; con `fields`, {n} y {total} salen como campos
// (que heredan el formato del tramo).
func (b *odpBuild) runs(w *odtWriter, runs []xrun, fields bool) {
	dst := w.body
	if !fields {
		w.runs(dst, runs)
		return
	}
	for _, r := range runs {
		if r.brk || r.image != nil || !reMasterField.MatchString(r.text) {
			w.runs(dst, []xrun{r})
			continue
		}
		emit := func(s string) {
			if s != "" {
				c := r
				c.text = s
				w.runs(dst, []xrun{c})
			}
		}
		last := 0
		for _, m := range reMasterField.FindAllStringIndex(r.text, -1) {
			emit(r.text[last:m[0]])
			f := `<text:page-count>` + strconv.Itoa(b.total) + `</text:page-count>`
			if r.text[m[0]:m[1]] == "{n}" {
				f = `<text:page-number text:select-page="current">` + slideNumCachedPh + `</text:page-number>`
			}
			if r.hasFmt() {
				f = `<text:span text:style-name="` + w.textStyle(r) + `">` + f + `</text:span>`
			}
			dst.WriteString(f)
			last = m[1]
		}
		emit(r.text[last:])
	}
}

// --- Diapositiva: fondo, patrón visible y transición ---

// efectosODP son las transiciones del editor con los tipos de SMIL que usa LibreOffice.
var efectosODP = map[string]string{
	"fade":    `smil:type="fade" smil:subtype="crossfade" `,
	"slide":   `smil:type="pushWipe" smil:subtype="fromRight" `,
	"wipe":    `smil:type="barWipe" smil:subtype="leftToRight" smil:direction="reverse" `,
	"cover":   `smil:type="slideWipe" smil:subtype="fromRight" `,
	"uncover": `smil:type="slideWipe" smil:subtype="fromRight" smil:direction="reverse" `,
	"split":   `smil:type="barnDoorWipe" smil:subtype="vertical" `,
	"box":     `smil:type="irisWipe" smil:subtype="rectangle" `,
	// ODF no tiene morph: fundido para quien no lo entiende, y la marca propia.
	"morph": `smil:type="fade" smil:subtype="crossfade" sytue:transition="morph" `,
}

// pageStyle es el estilo `drawing-page` de una diapositiva; "" si no se sale de lo
// normal (fondo del tema, patrón visible, sin transición).
func (b *odpBuild) pageStyle(st *strings.Builder, sl slideT) string {
	var p strings.Builder
	if img := b.fondos[fondoImagen(sl)]; img != "" {
		p.WriteString(img)
	} else if bg := normalizeColor(sl.Bg); bg != "" {
		p.WriteString(`draw:fill="solid" draw:fill-color="#` + bg + `" `)
	}
	if sl.HideMaster {
		p.WriteString(`presentation:background-objects-visible="false" `)
	}
	if sl.Hidden {
		p.WriteString(`presentation:visibility="hidden" `)
	}
	vel := `presentation:transition-speed="` + velocidadODP(sl) + `" `
	if efecto := efectosODP[sl.Transition]; efecto != "" {
		p.WriteString(vel + efecto)
	}
	p.WriteString(avanceODP(sl))
	if p.Len() == 0 {
		return ""
	}
	b.nD++
	name := "dp" + strconv.Itoa(b.nD)
	st.WriteString(`<style:style style:name="` + name + `" style:family="drawing-page"><style:drawing-page-properties ` +
		strings.TrimSpace(p.String()) + `/></style:style>`)
	return name
}

// --- Conectores ---

func (b *odpBuild) connectors(sl slideT, ids []int, st *strings.Builder) string {
	byID := map[string]int{}
	for i, bx := range sl.Boxes {
		if bx.ID != "" {
			byID[bx.ID] = i
		}
	}
	resolve := func(e connectorEnd) connEnd {
		if i, ok := byID[e.BoxID]; ok && ids[i] != 0 {
			bx := sl.Boxes[i]
			return connEnd{
				rect:   &crect{bx.X / 100 * b.pw, bx.Y / 100 * b.ph, bx.W / 100 * b.pw, bx.H / 100 * b.ph},
				anchor: e.Anchor, spid: ids[i], sites: cxnSites(bx),
			}
		}
		var x, y float64
		if e.X != nil {
			x = *e.X
		}
		if e.Y != nil {
			y = *e.Y
		}
		return connEnd{pt: cpt{x / 100 * b.pw, y / 100 * b.ph}}
	}
	var out strings.Builder
	for _, c := range sl.Connectors {
		from, to := resolve(c.From), resolve(c.To)
		a, z := from.at(to.target()), to.at(from.target())
		b.nG++
		sty := "gr" + strconv.Itoa(b.nG)
		color := b.tinta()
		if v := normalizeColor(c.Stroke); v != "" {
			color = v
		}
		marks := ""
		if c.StartArrow {
			marks += `draw:marker-start="Sytue_20_flecha" draw:marker-start-width="0.25cm" draw:marker-start-center="false" `
		}
		if c.EndArrow {
			marks += `draw:marker-end="Sytue_20_flecha" draw:marker-end-width="0.25cm" draw:marker-end-center="false" `
		}
		st.WriteString(`<style:style style:name="` + sty + `" style:family="graphic" style:parent-style-name="` + b.padre() + `">` +
			`<style:graphic-properties ` + b.trazoODP(color, c.StrokeWidth, c.Dash) +
			marks + `draw:fill="none"/></style:style>`)
		typ := ""
		switch c.Kind {
		case "curved":
			typ = ` draw:type="curve"`
		case "straight", "":
			typ = ` draw:type="line"`
		}
		glue := ""
		if from.rect != nil && from.sites != nil {
			glue += ` draw:start-shape="` + odpID(from.spid) + `" draw:start-glue-point="` + odpPuntoUnion[sideOf(*from.rect, a)] + `"`
		}
		if to.rect != nil && to.sites != nil {
			glue += ` draw:end-shape="` + odpID(to.spid) + `" draw:end-glue-point="` + odpPuntoUnion[sideOf(*to.rect, z)] + `"`
		}
		out.WriteString(`<draw:connector draw:style-name="` + sty + `"` + typ + ` svg:x1="` + cmStr(a.x) + `" svg:y1="` + cmStr(a.y) +
			`" svg:x2="` + cmStr(z.x) + `" svg:y2="` + cmStr(z.y) + `"` + glue + `><text:p/></draw:connector>`)
	}
	return out.String()
}

// --- Animaciones ---

func secs(ms int) string {
	return strconv.FormatFloat(float64(ms)/1000, 'f', -1, 64) + "s"
}

// odpTiming es el árbol de animaciones de una diapositiva; "" si no tiene animaciones
// ni medios que arranquen solos.
func odpTiming(boxes []slideBox, ids []int) string {
	steps, conVoz := timedSteps(boxes, ids), efectosConVoz(boxes, ids)
	var auto []int
	for i, bx := range boxes {
		if bx.Kind == "media" && bx.Autoplay && ids[i] != 0 {
			auto = append(auto, ids[i])
		}
	}
	if len(steps) == 0 && len(auto) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString(`<anim:par smil:dur="indefinite" smil:restart="never" presentation:node-type="timing-root">` +
		`<anim:seq smil:dur="indefinite" presentation:node-type="main-sequence">`)
	if len(auto) > 0 {
		b.WriteString(solosODP(auto, conVoz, ids))
	}
	if conVoz != nil {
		steps = nil
	}
	for _, st := range steps {
		b.WriteString(`<anim:par smil:begin="next" smil:fill="hold">`)
		delay := 0
		for gi, g := range st {
			begin := "0s"
			if gi > 0 {
				begin = secs(delay)
			}
			b.WriteString(`<anim:par smil:begin="` + begin + `" smil:fill="hold">`)
			longest := 0
			for ei, r := range g {
				node := "with-previous"
				if ei == 0 {
					node = "after-previous"
					if gi == 0 {
						node = "on-click"
					}
				}
				retardo := retardoAnim(r.anim)
				b.WriteString(odpEffect(r.anim, ids[r.box], node, retardo))
				longest = max(longest, retardo+efectoDe(r.anim).dur)
			}
			b.WriteString(`</anim:par>`)
			delay += longest
		}
		b.WriteString(`</anim:par>`)
	}
	b.WriteString(`</anim:seq></anim:par>`)
	return b.String()
}

// solosODP es el primer paso de una diapositiva con medios que se reproducen solos y, con ellos, las
// animaciones que se enseñaron hablando.
func solosODP(auto []int, conVoz []efectoConVoz, ids []int) string {
	var b strings.Builder
	b.WriteString(`<anim:par smil:begin="0s" smil:fill="hold"><anim:par smil:begin="0s" smil:fill="hold">`)
	for k, id := range auto {
		node := "with-previous"
		if k == 0 {
			node = "after-previous"
		}
		b.WriteString(`<anim:par smil:begin="0s" smil:fill="hold" presentation:node-type="` + node +
			`" presentation:preset-class="media-call" presentation:preset-id=""><anim:command smil:dur="0.001s" smil:fill="hold" ` +
			`smil:targetElement="` + odpID(id) + `" anim:command="play"/></anim:par>`)
	}
	for _, e := range conVoz {
		b.WriteString(odpEffect(e.anim, ids[e.box], "with-previous", e.en))
	}
	b.WriteString(`</anim:par></anim:par>`)
	return b.String()
}

// odpEffect es el `anim:par` de un efecto con sus comportamientos, que empieza a los `retardo` ms.
// Duraciones y desplazamientos son los del .pptx (effectXML), de modo que se ven igual.
func odpEffect(a slideAnim, id int, node string, retardo int) string {
	tgt := ` smil:targetElement="` + odpID(id) + `"`
	fx := efectoDe(a)
	set := func(val string, atMS int) string {
		return `<anim:set smil:begin="` + secs(atMS) + `" smil:dur="0.001s" smil:fill="hold"` + tgt +
			` smil:attributeName="visibility" smil:to="` + val + `"/>`
	}
	fade := func(mode string) string {
		m := ""
		if mode == "out" {
			m = ` smil:mode="out"`
		}
		return `<anim:transitionFilter smil:dur="` + secs(fx.dur) + `"` + tgt + ` smil:type="fade" smil:subtype="crossfade"` + m + `/>`
	}
	prop := func(attr, from, to string) string {
		return `<anim:animate smil:dur="` + secs(fx.dur) + `" smil:fill="hold"` + tgt + ` smil:attributeName="` + attr +
			`" smil:values="` + from + `;` + to + `" smil:keyTimes="0;1"/>`
	}
	scale := func(by string) string {
		return `<anim:animateTransform smil:dur="` + secs(fx.dur/2) + `" smil:fill="hold" smil:autoReverse="true"` + tgt +
			` smil:by="` + by + `" smil:attributeName="transform" svg:type="scale"/>`
	}
	hide := set("hidden", fx.dur-1)
	var beh string
	switch a.Type {
	case "appear":
		beh = set("visible", 0)
	case "fade":
		beh = set("visible", 0) + fade("in")
	case "fly":
		beh = set("visible", 0) + prop("y", "y+0.05", "y") + fade("in")
	case "zoom":
		beh = set("visible", 0) + prop("width", "width*0.82", "width") + prop("height", "height*0.82", "height") + fade("in")
	case "pulse":
		beh = scale("0.06,0.06")
	case "grow-shrink":
		beh = scale("0.22,0.22")
	case "spin":
		beh = `<anim:animateTransform smil:dur="` + secs(fx.dur) + `" smil:fill="hold"` + tgt +
			` smil:by="360" smil:attributeName="transform" svg:type="rotate"/>`
	case "disappear":
		beh = set("hidden", 0)
	case "fade-out":
		beh = fade("out") + hide
	case "fly-out":
		beh = prop("y", "y", "y+0.05") + fade("out") + hide
	case "zoom-out":
		beh = prop("width", "width", "width*0.82") + prop("height", "height", "height*0.82") + fade("out") + hide
	default:
		path := strings.TrimSuffix(motionPath(motionPointsOf(a)), " E")
		beh = `<anim:animateMotion smil:dur="` + secs(fx.dur) + `" smil:fill="hold"` + tgt + ` svg:path="` + path + `"/>`
	}
	class, preset, sub := "motion-path", "", ""
	if o, ok := odpFxOf[a.Type]; ok {
		class, preset, sub = o.class, o.id, o.sub
	}
	if sub != "" {
		sub = ` presentation:preset-sub-type="` + sub + `"`
	}
	return `<anim:par smil:begin="` + secs(retardo) + `" smil:fill="hold" presentation:node-type="` + node + `" presentation:preset-class="` + class +
		`" presentation:preset-id="` + preset + `"` + sub + `>` + beh + `</anim:par>`
}

// --- Estilos y maestra (styles.xml) ---

// odpFrameStyle es el estilo de los marcos de texto, imagen y medio: sin relleno ni
// trazo, con el margen interior de un cuadro de texto de PowerPoint.
// odpMarcoInvertido es Sytue_20_marco colgado de odpTintaInvertida.
const odpMarcoInvertido = "Sytue_20_marco_20_invertido"

// odpFlecha es la punta de un conector y de una flecha.
const odpFlecha = `<draw:marker draw:name="Sytue_20_flecha" svg:viewBox="0 0 20 30" svg:d="m10 0-10 30h20z"/>`

const odpFrameStyle = `<style:style style:name="Sytue_20_marco" style:family="graphic" style:parent-style-name="standard">` +
	`<style:graphic-properties draw:fill="none" draw:stroke="none" draw:textarea-vertical-align="top" draw:auto-grow-height="false" ` +
	`fo:padding-top="0.127cm" fo:padding-bottom="0.127cm" fo:padding-left="0.254cm" fo:padding-right="0.254cm" fo:wrap-option="wrap"/></style:style>`

const odpStylesNS = `xmlns:office="urn:oasis:names:tc:opendocument:xmlns:office:1.0" ` +
	`xmlns:style="urn:oasis:names:tc:opendocument:xmlns:style:1.0" ` +
	`xmlns:text="urn:oasis:names:tc:opendocument:xmlns:text:1.0" ` +
	`xmlns:fo="urn:oasis:names:tc:opendocument:xmlns:xsl-fo-compatible:1.0" ` +
	`xmlns:draw="urn:oasis:names:tc:opendocument:xmlns:drawing:1.0" ` +
	`xmlns:svg="urn:oasis:names:tc:opendocument:xmlns:svg-compatible:1.0" ` +
	`xmlns:xlink="http://www.w3.org/1999/xlink" ` +
	`xmlns:presentation="urn:oasis:names:tc:opendocument:xmlns:presentation:1.0" ` +
	`xmlns:smil="urn:oasis:names:tc:opendocument:xmlns:smil-compatible:1.0" ` +
	`xmlns:loext="urn:org:documentfoundation:names:experimental:office:xmlns:loext:1.0" ` +
	`xmlns:sytue="` + odpNSSytue + `"`

// estiloInvertido es el estilo común odpTintaInvertida, si alguna diapositiva lo usa.
func (b *odpBuild) estiloInvertido() string {
	if !b.alguna {
		return ""
	}
	return `<style:style style:name="` + odpTintaInvertida + `" style:family="graphic" style:parent-style-name="standard">` +
		`<style:text-properties fo:color="#` + b.th.Bg + `"/></style:style>`
}

// stylesXML es styles.xml: la fuente, el estilo «standard» (tinta y fuente del tema), las
// listas, la flecha de los conectores, el tamaño de página y la página maestra con el
// fondo del tema y las cajas del patrón.
func (b *odpBuild) stylesXML(autoStyles, masterShapes, maestrasDiseno string) string {
	font := xmlEscape(b.font)
	ink, bg := b.th.Ink, b.th.Bg
	return xmlHeader + `<office:document-styles ` + odpStylesNS + ` office:version="1.3">` +
		`<office:font-face-decls><style:font-face style:name="` + font + `" svg:font-family="&apos;` + font + `&apos;"/></office:font-face-decls>` +
		`<office:styles>` +
		`<style:style style:name="standard" style:family="graphic"><style:graphic-properties draw:fill="none" draw:stroke="none"/>` +
		`<style:text-properties style:font-name="` + font + `" fo:font-size="20pt" fo:color="#` + ink + `" fo:language="es" fo:country="ES"/></style:style>` +
		b.estiloInvertido() +
		odpFlecha + b.defs +
		odpListStyles(b.font) + b.layoutStyles() +
		`</office:styles><office:automatic-styles>` +
		`<style:page-layout style:name="PL1"><style:page-layout-properties fo:page-width="` + cmStr(b.pw) + `" fo:page-height="` + cmStr(b.ph) +
		`" fo:margin-top="0cm" fo:margin-bottom="0cm" fo:margin-left="0cm" fo:margin-right="0cm" style:print-orientation="landscape"/></style:page-layout>` +
		`<style:style style:name="Mdp1" style:family="drawing-page"><style:drawing-page-properties presentation:background-visible="true" ` +
		`presentation:background-objects-visible="true" draw:fill="solid" draw:fill-color="#` + bg + `"/></style:style>` +
		odpFrameStyle + autoStyles + `</office:automatic-styles>` +
		`<office:master-styles><style:master-page style:name="Default"` + b.themeName() + ` style:page-layout-name="PL1" draw:style-name="Mdp1">` +
		masterShapes + `</style:master-page>` + maestrasDiseno + `</office:master-styles></office:document-styles>`
}

// odpListStyles son las dos listas del editor: con viñeta y numerada.
func odpListStyles(font string) string {
	return odpListStyle("Lbullet", "", "", xmlEscape(font)) + odpListStyle("Lnumber", "1", ".", xmlEscape(font))
}

// odpListStyle es la lista con viñeta o, con un formato de número («1», «a», «i»…) y lo que va
// detrás, numerada, de nueve niveles (la sangría del .pptx: 0,79 cm por nivel). Sin letra, la
// viñeta va en la del documento.
func odpListStyle(name, formato, sufijo, font string) string {
	var s strings.Builder
	s.WriteString(`<text:list-style style:name="` + name + `">`)
	for lvl := 1; lvl <= 9; lvl++ {
		// Modo clásico (espacio antes + ancho de la etiqueta): es el que Impress aplica
		// a la sangría; el de «alineación de etiqueta» lo ignora en un cuadro de texto.
		props := `<style:list-level-properties text:space-before="` + cmStr(0.8*float64(lvl-1)) + `" text:min-label-width="0.8cm"/>`
		l := strconv.Itoa(lvl)
		if formato != "" {
			s.WriteString(`<text:list-level-style-number text:level="` + l + `" style:num-suffix="` + sufijo + `" style:num-format="` + formato + `">` + props +
				`<style:text-properties fo:font-size="100%"/></text:list-level-style-number>`)
		} else {
			letra := ""
			if font != "" {
				letra = `<style:text-properties style:font-name="` + font + `"/>`
			}
			s.WriteString(`<text:list-level-style-bullet text:level="` + l + `" text:bullet-char="•" text:bullet-relative-size="100%">` + props +
				letra + `</text:list-level-style-bullet>`)
		}
	}
	s.WriteString(`</text:list-style>`)
	return s.String()
}

// --- Diseños y tema propio ---

func odpLayoutName(id string) string { return "AL_" + id }

// layoutAttr es la referencia de una diapositiva a su diseño ("" si no lleva ninguno).
func (b *odpBuild) layoutAttr(id string) string {
	for _, l := range b.layouts {
		if l.ID == id {
			return ` presentation:presentation-page-layout-name="` + odpLayoutName(id) + `"`
		}
	}
	return ""
}

// layoutStyles son los diseños del modelo como `style:presentation-page-layout` de ODF: sus
// marcadores de posición (el título y el resto como esquema). El id y el nombre del diseño
// y la muestra de cada marcador van como atributos propios, que ODF deja pasar y los demás
// lectores ignoran.
func (b *odpBuild) layoutStyles() string {
	var out strings.Builder
	for _, l := range b.layouts {
		out.WriteString(`<style:presentation-page-layout style:name="` + odpLayoutName(l.ID) + `" sytue:id="` + xmlEscape(l.ID) +
			`" sytue:name="` + xmlEscape(l.Name) + `">`)
		for i, bx := range l.Boxes {
			obj := "outline"
			if i == 0 && esTitulo(bx.HTML) {
				obj = "title"
			}
			out.WriteString(`<presentation:placeholder presentation:object="` + obj + `" ` + b.pos(bx) +
				` sytue:html="` + xmlEscape(bx.HTML) + `"/>`)
		}
		out.WriteString(`</style:presentation-page-layout>`)
	}
	return out.String()
}

// themeName es el nombre visible de la página maestra: el del tema propio, si lo hay.
func (b *odpBuild) themeName() string {
	if b.th.Name == "" {
		return ""
	}
	return ` style:display-name="` + xmlEscape(b.th.Name) + `"`
}

// adornoODP es la marca de adorno de un objeto, como la escribe LibreOffice desde la 7.5.
func adornoODP(box slideBox) string {
	if !box.adorno() {
		return ""
	}
	return ` loext:decorative="true"`
}

// odpAlt es el texto alternativo de un objeto en su marco: `svg:title`, como el de las
// imágenes del .odt (export_odt.go), que es lo que LibreOffice enseña como «Texto
// alternativo»; "" si no lleva.
func odpAlt(box slideBox) string {
	alt := altDiapo(box.Alt)
	if alt == "" {
		return ""
	}
	return `<svg:title>` + xmlEscape(alt) + `</svg:title>`
}
