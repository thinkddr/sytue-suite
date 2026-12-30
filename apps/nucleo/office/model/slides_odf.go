// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"bytes"
	"cmp"
	"encoding/xml"
	"image"
	"math"
	"slices"
	"strconv"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/htmltext"
	"git.sytue.eu/sytue/one/apps/nucleo/office/graficos"
)

// El estilo de los objetos de una diapositiva (slides_estilo.go) en ODF, de ida y de vuelta:
// grosor y tipo de trazo, opacidad, sombra, volteo, recorte, margen y alineación del texto,
// imagen de fondo, enlace web, avance automático, tablas y gráficos. Lo que ODF no sabe decir va
// además en un atributo propio (`sytue:`), que los demás lectores ignoran.

const cmPorPunto = 2.54 / 72 // 1 px del escenario, en la página de 13,333 pulgadas que se escribe

func cmPx(px float64) string { return cmStr(px * cmPorPunto) }

func porcentaje(f float64) string {
	return strconv.FormatFloat(redondeo(f*100, 2), 'f', -1, 64) + "%"
}

// --- Escribir ---

// rayasODP son los tipos de trazo del editor: el nombre de su `draw:stroke-dash` y su definición.
var rayasODP = map[string][2]string{
	"dash":    {"Sytue_20_dash", `draw:dots1="1" draw:dots1-length="400%"`},
	"dot":     {"Sytue_20_dot", `draw:dots1="1" draw:dots1-length="100%"`},
	"dashDot": {"Sytue_20_dash_20_dot", `draw:dots1="1" draw:dots1-length="400%" draw:dots2="1" draw:dots2-length="100%"`},
}

// trazoODP son los atributos de un trazo de color `hex` con su grosor y su tipo.
func (b *odpBuild) trazoODP(hex string, grosor float64, raya string) string {
	tipo := `draw:stroke="solid"`
	if r, ok := rayasODP[raya]; ok {
		tipo = `draw:stroke="dash" draw:stroke-dash="` + r[0] + `"`
	}
	ancho := "0.053cm" // 1,5 pt: el de siempre
	if g := grosorPropio(grosor); g > 0 {
		ancho = cmPx(g)
	}
	return tipo + ` svg:stroke-width="` + ancho + `" svg:stroke-color="#` + hex + `" `
}

// aspectoODP son los atributos gráficos de lo opcional de una caja; "" si no lleva nada.
func aspectoODP(box slideBox) string {
	var s strings.Builder
	if o := opacidadCaja(box); o < 1 {
		p := porcentaje(o)
		s.WriteString(`draw:opacity="` + p + `" svg:stroke-opacity="` + p + `" `)
		if box.Kind == "image" {
			s.WriteString(`draw:image-opacity="` + p + `" `)
		}
		s.WriteString(`sytue:boxOpacity="` + numeroXML(o) + `" `) // la del texto no la dice ODF
	}
	if box.Shadow {
		s.WriteString(`draw:shadow="visible" draw:shadow-offset-x="0cm" draw:shadow-offset-y="` + cmPx(4) +
			`" draw:shadow-color="#0A0A0A" draw:shadow-opacity="35%" `)
	}
	s.WriteString(halosODP(box))
	if seVoltea(box) && (box.FlipH || box.FlipV) {
		v := strings.TrimSpace(map[bool]string{true: "vertical"}[box.FlipV] + " " + map[bool]string{true: "horizontal"}[box.FlipH])
		s.WriteString(`style:mirror="` + v + `" `)
	}
	if box.Kind == "image" {
		s.WriteString(tonoODF(box.Tone))
	}
	if c, ok := recorteCaja(box); ok && box.Kind == "image" {
		s.WriteString(`sytue:crop="` + numeroXML(c.T) + ` ` + numeroXML(c.R) + ` ` + numeroXML(c.B) + ` ` + numeroXML(c.L) + `" `)
		if _, data, ok := decodeDataURL(box.Src); ok {
			if cfg, _, err := image.DecodeConfig(bytes.NewReader(data)); err == nil {
				// `fo:clip` va en medidas de la imagen a su tamaño: 96 puntos por pulgada.
				w, h := float64(cfg.Width)/96*2.54, float64(cfg.Height)/96*2.54
				s.WriteString(`fo:clip="rect(` + cmStr(c.T*h) + `, ` + cmStr(c.R*w) + `, ` + cmStr(c.B*h) + `, ` + cmStr(c.L*w) + `)" `)
			}
		}
	}
	return s.String()
}

// marcoODP es el estilo del marco de una caja: el común o, si la caja lleva algo suyo, uno propio
// (que repite el común: un estilo automático no puede heredar de otro).
func (b *odpBuild) marcoODP(box slideBox, st *strings.Builder) string {
	propio := aspectoODP(box)
	texto := box.Kind == "" || box.Kind == "text"
	if propio == "" && (!texto || atributosTextoDML(box) == "") {
		if b.invertida {
			return odpMarcoInvertido
		}
		return "Sytue_20_marco"
	}
	valign, arriba, lado := "top", "0.127cm", "0.254cm"
	if texto {
		if box.VAlign == "middle" || box.VAlign == "bottom" {
			valign = box.VAlign
		}
		if box.Pad != nil {
			arriba = cmPx(acotar(*box.Pad, 0, margenCajaMax))
			lado = arriba
		}
	}
	b.nG++
	nombre := "gr" + strconv.Itoa(b.nG)
	st.WriteString(`<style:style style:name="` + nombre + `" style:family="graphic" style:parent-style-name="` + b.padre() + `">` +
		`<style:graphic-properties draw:fill="none" draw:stroke="none" ` + propio + `draw:textarea-vertical-align="` + valign +
		`" draw:auto-grow-height="false" fo:padding-top="` + arriba + `" fo:padding-bottom="` + arriba + `" fo:padding-left="` + lado +
		`" fo:padding-right="` + lado + `" fo:wrap-option="wrap"/></style:style>`)
	return nombre
}

// enlazarODP envuelve una caja con el enlace que se abre al pulsarla.
func enlazarODP(box slideBox, x string) string {
	href := htmltext.EnlaceWeb(box.Link)
	if href == "" || x == "" {
		return x
	}
	return `<draw:a xlink:type="simple" xlink:href="` + xmlEscape(href) + `">` + x + `</draw:a>`
}

// definicionesODP son los trazos discontinuos y las imágenes de fondo que usa la presentación:
// en ODF se definen en los estilos comunes y se citan por su nombre.
func (b *odpBuild) definicionesODP() string {
	usadas := map[string]bool{}
	cajas := func(boxes []slideBox, conns []slideConnector) {
		for _, x := range boxes {
			usadas[x.Dash] = true
		}
		for _, c := range conns {
			usadas[c.Dash] = true
		}
	}
	if b.model.Master != nil {
		cajas(b.model.Master.Boxes, nil)
	}
	for _, l := range b.layouts {
		cajas(l.Decor, l.Connectors)
	}
	var out strings.Builder
	b.fondos = map[string]string{}
	for _, sl := range b.model.Slides {
		cajas(sl.Boxes, sl.Connectors)
		src := fondoImagen(sl)
		if src == "" || b.fondos[src] != "" {
			continue
		}
		ext, data, ok := decodeDataURL(src)
		if !ok {
			continue
		}
		n := strconv.Itoa(len(b.fondos) + 1)
		href := "Pictures/fondo" + n + "." + ext
		b.media[href] = data
		// Llena la página sin deformarse: a su proporción, centrada y tapando los dos lados.
		w, h := b.pw, b.ph
		if c, hay := recorteParaCubrir(data, b.pw/b.ph); hay {
			w, h = b.pw/(1-c.L-c.R), b.ph/(1-c.T-c.B)
		}
		b.fondos[src] = `draw:fill="bitmap" draw:fill-image-name="Sytue_20_fondo` + n + `" style:repeat="no-repeat" draw:fill-image-ref-point="center" ` +
			`draw:fill-image-width="` + cmStr(w) + `" draw:fill-image-height="` + cmStr(h) + `" `
		out.WriteString(`<draw:fill-image draw:name="Sytue_20_fondo` + n + `" xlink:href="` + href +
			`" xlink:type="simple" xlink:show="embed" xlink:actuate="onLoad"/>`)
	}
	return out.String() + rayasDefinidasODP(usadas)
}

// rayasDefinidasODP son las definiciones de los trazos discontinuos usados.
func rayasDefinidasODP(usadas map[string]bool) string {
	var out strings.Builder
	for _, r := range []string{"dash", "dot", "dashDot"} {
		if usadas[r] {
			out.WriteString(`<draw:stroke-dash draw:name="` + rayasODP[r][0] + `" draw:style="rect" ` + rayasODP[r][1] + ` draw:distance="300%"/>`)
		}
	}
	return out.String()
}

// partesDeTabla es la finura con la que se reparte el ancho de una tabla.
const partesDeTabla = 100_000_000

// tablaODP es una caja que es solo una tabla, como tabla de Impress; "" si no lo es.
func (b *odpBuild) tablaODP(n int, box slideBox, w *odtWriter, st *strings.Builder) string {
	t := tablaDeCaja(box)
	if t == nil {
		return ""
	}
	for _, fila := range t.rows {
		for k := range fila {
			if !fila[k].header {
				continue
			}
			for p := range fila[k].paras {
				for r := range fila[k].paras[p].runs {
					fila[k].paras[p].runs[r].b = true
				}
			}
		}
	}
	ancho := box.W / 100 * anchoEscenario // en puntos de la página que se escribe
	for _, a := range anchosDeTabla(t, partesDeTabla, ancho) {
		t.anchos = append(t.anchos, float64(a)/partesDeTabla*ancho/ptPorPx)
	}
	w.body.Reset()
	w.lists, w.inItem = nil, false
	w.table(t)
	return `<draw:frame draw:style-name="` + b.marcoODP(box, st) + `" ` + odpIDAttrs(n) + ` ` + b.pos(box) + `>` + w.body.String() + `</draw:frame>`
}

// tiposODF son los gráficos del editor con el nombre que les da Calcus, que ya los escribe en ODF.
var tiposODF = map[string]string{"bar": "bar", "barh": "hbar", "line": "line", "area": "area", "pie": "pie", "doughnut": "donut"}

// graficoODP es una caja de gráfico: un documento de gráfico incrustado con sus datos dentro.
func (b *odpBuild) graficoODP(n int, box slideBox, st *strings.Builder) string {
	if box.Chart == nil {
		return ""
	}
	rotulos, series := graficos.Datos(box.Chart.Grid)
	series = series[:min(len(series), len(coloresDeSerie))]
	if len(rotulos) == 0 || len(series) == 0 {
		return ""
	}
	sd := sheetData{Cells: map[string]string{}}
	var tabla strings.Builder
	celda := func(f, c int, v string, num bool) {
		sd.Cells[A1Ref(f+1, c+1)] = v
		if num {
			tabla.WriteString(`<table:table-cell office:value-type="float" office:value="` + v + `"><text:p>` + v + `</text:p></table:table-cell>`)
			return
		}
		tabla.WriteString(`<table:table-cell office:value-type="string"><text:p>` + xmlEscape(v) + `</text:p></table:table-cell>`)
	}
	tabla.WriteString(`<table:table table:name="local-table"><table:table-header-columns><table:table-column/></table:table-header-columns>` +
		`<table:table-columns><table:table-column table:number-columns-repeated="` + strconv.Itoa(len(series)) + `"/></table:table-columns>` +
		`<table:table-header-rows><table:table-row>`)
	celda(0, 0, "", false)
	for k, s := range series {
		celda(0, k+1, s.Nombre, false)
	}
	tabla.WriteString(`</table:table-row></table:table-header-rows><table:table-rows>`)
	for i, r := range rotulos {
		tabla.WriteString(`<table:table-row>`)
		celda(i+1, 0, r, false)
		for k, s := range series {
			celda(i+1, k+1, numeroXML(s.Valores[i]), true)
		}
		tabla.WriteString(`</table:table-row>`)
	}
	tabla.WriteString(`</table:table-rows></table:table>`)
	// Las medidas de Calcus son px a 96 por pulgada.
	w, h := box.W/100*b.pw/2.54*96, box.H/100*b.ph/2.54*96
	g := sheetChart{
		Type: cmp.Or(tiposODF[box.Chart.clase()], "bar"), Range: "A1:" + A1Ref(len(rotulos)+1, len(series)+1), W: &w, H: &h,
		Title: tituloGrafico(box.Chart.Title), Legend: cmp.Or(box.Chart.Legend, "none"), Labels: box.Chart.Labels,
	}
	for k := range coloresDeSerie {
		g.Colors = append(g.Colors, "#"+box.Chart.color(k))
	}
	b.nObj++
	obj := "Object " + strconv.Itoa(b.nObj)
	b.media[obj+"/content.xml"] = []byte(strings.Replace(graficoODS(sd, g, "local-table"), `</chart:chart>`, tabla.String()+`</chart:chart>`, 1))
	return `<draw:frame draw:style-name="` + b.marcoODP(box, st) + `" ` + odpIDAttrs(n) + adornoODP(box) + ` ` + b.pos(box) + `><draw:object xlink:href="./` + obj +
		`" xlink:type="simple" xlink:show="embed" xlink:actuate="onLoad"/>` + odpAlt(box) + `</draw:frame>`
}

// avanceODP son los atributos de página del avance automático y de la duración de la transición.
func avanceODP(sl slideT) string {
	out := ""
	if s := avanceSeg(sl.Advance); s > 0 {
		out += `presentation:transition-type="automatic" presentation:duration="PT` + numeroXML(s) + `S" `
	}
	if ms := transicionMS(sl); ms > 0 && sl.Transition != "" {
		out += `sytue:transitionMs="` + strconv.Itoa(ms) + `" `
	}
	return out
}

func velocidadODP(sl slideT) string {
	switch ms := transicionMS(sl); {
	case ms > 1000:
		return "slow"
	case ms > 500:
		return "medium"
	}
	return "fast"
}

// --- Leer ---

// aspectoODF es lo que dice un estilo gráfico o de página de lo de este fichero. Los campos
// vacíos son «no lo dice».
type aspectoODF struct {
	ancho, raya                    string
	valign                         string
	pTop, pRight, pBottom, pLeft   string
	opacidad, sombra, espejo, clip string
	imagen                         string // draw:fill-image-name
	tono                           string // el de su imagen, como lo guarda el editor
	resplandor, suave              string // «radio color» y radio, en las medidas del fichero
	avance, duracion, transicionMs string
	visible                        string // presentation:visibility
}

func leerAspectoODF(t xml.StartElement) aspectoODF {
	a := aspectoODF{
		ancho: attrLocal(t, "stroke-width"), raya: attrLocal(t, "stroke-dash"), valign: attrLocal(t, "textarea-vertical-align"),
		pTop: attrLocal(t, "padding-top"), pRight: attrLocal(t, "padding-right"), pBottom: attrLocal(t, "padding-bottom"), pLeft: attrLocal(t, "padding-left"),
		opacidad: attrLocal(t, "boxOpacity"), sombra: attrLocal(t, "shadow"), espejo: attrLocal(t, "mirror"), clip: attrLocal(t, "crop"),
		imagen: attrLocal(t, "fill-image-name"), avance: attrLocal(t, "transition-type"), duracion: attrLocal(t, "duration"),
		resplandor: strings.TrimSpace(attrLocal(t, "glow-radius") + " " + attrLocal(t, "glow-color")), suave: attrLocal(t, "softedge-radius"),
		tono:         tonoDeODF(func(a string) string { return attrLocal(t, a) }),
		transicionMs: attrLocal(t, "transitionMs"), visible: attrLocal(t, "visibility"),
	}
	if p := attrLocal(t, "padding"); p != "" {
		a.pTop, a.pRight, a.pBottom, a.pLeft = cmp.Or(a.pTop, p), cmp.Or(a.pRight, p), cmp.Or(a.pBottom, p), cmp.Or(a.pLeft, p)
	}
	if v := attrLocal(t, "image-opacity"); a.opacidad == "" && v != "" {
		a.opacidad = numeroXML(atof(strings.TrimSuffix(v, "%")) / 100)
	}
	return a
}

func (a aspectoODF) sobre(b aspectoODF) aspectoODF {
	return aspectoODF{
		ancho: cmp.Or(b.ancho, a.ancho), raya: cmp.Or(b.raya, a.raya), valign: cmp.Or(b.valign, a.valign),
		pTop: cmp.Or(b.pTop, a.pTop), pRight: cmp.Or(b.pRight, a.pRight), pBottom: cmp.Or(b.pBottom, a.pBottom), pLeft: cmp.Or(b.pLeft, a.pLeft),
		opacidad: cmp.Or(b.opacidad, a.opacidad), sombra: cmp.Or(b.sombra, a.sombra), espejo: cmp.Or(b.espejo, a.espejo), clip: cmp.Or(b.clip, a.clip),
		resplandor: cmp.Or(b.resplandor, a.resplandor), suave: cmp.Or(b.suave, a.suave),
		tono: cmp.Or(b.tono, a.tono), imagen: cmp.Or(b.imagen, a.imagen), avance: cmp.Or(b.avance, a.avance), duracion: cmp.Or(b.duracion, a.duracion),
		transicionMs: cmp.Or(b.transicionMs, a.transicionMs), visible: cmp.Or(b.visible, a.visible),
	}
}

// pxODP pasa una longitud del fichero a px del escenario.
func (d *odfDec) pxODP(l string) float64 {
	if d.paginaW <= 0 {
		return 0
	}
	cm := parseLenCm(l)
	if p, ok := strings.CutSuffix(strings.TrimSpace(l), "pt"); ok {
		cm = atof(p) * cmPorPunto
	}
	return cm / d.paginaW * 960
}

// lineaODP son el grosor y el tipo de un trazo; los de serie quedan sin decir.
func (d *odfDec) lineaODP(s odpStyle) (grosor float64, raya string) {
	if w := d.pxODP(s.ancho); w > 0 && math.Abs(w-1.5) > 0.03 && math.Abs(parseLenCm(s.ancho)-0.053) > 0.001 {
		grosor = redondeo(acotar(w, grosorMin, grosorMax), 1)
	}
	if s.strokeType != "dash" {
		return grosor, ""
	}
	n := strings.ToLower(s.raya)
	switch punto := strings.Contains(n, "dot"); {
	case punto && strings.Contains(n, "dash"):
		return grosor, "dashDot"
	case punto:
		return grosor, "dot"
	}
	return grosor, "dash"
}

// ponerAspectoODP deja en la caja lo que su estilo dice de lo opcional.
func (d *odfDec) ponerAspectoODP(b *slideBox, s odpStyle) {
	if o, err := strconv.ParseFloat(s.opacidad, 64); err == nil && o < 1 {
		o = redondeo(acotar(o, 0, 1), 3)
		b.Opacity = &o
	}
	b.Shadow = s.sombra == "visible"
	d.ponerHalosODP(b, s.aspectoODF)
	if b.Kind == "image" {
		b.Tone = s.tono
	}
	if seVoltea(*b) {
		b.FlipH, b.FlipV = b.FlipH != strings.Contains(s.espejo, "horizontal"), strings.Contains(s.espejo, "vertical")
	}
	if f := strings.Fields(s.clip); b.Kind == "image" && len(f) == 4 {
		b.Crop = &slideCrop{T: atof(f[0]), R: atof(f[1]), B: atof(f[2]), L: atof(f[3])}
		if c, ok := recorteCaja(*b); ok {
			b.Crop = &c
		} else {
			b.Crop = nil
		}
	}
	if b.Kind != "text" {
		return
	}
	if s.valign == "middle" || s.valign == "bottom" {
		b.VAlign = s.valign
	}
	if s.pTop != "" && s.pTop == s.pRight && s.pTop == s.pBottom && s.pTop == s.pLeft {
		p := redondeo(acotar(d.pxODP(s.pTop), 0, margenCajaMax), 1)
		b.Pad = &p
	}
}

// tiemposODP son la duración y el retardo propios de un efecto leído, como tiemposDeEfecto.
func tiemposODP(e *xnode, tipo string) (dur, delay float64) {
	delay = math.Min(msODF(e.attr("begin")), durMax)
	serie := motionDurMS
	if fx, ok := animFxOf[tipo]; ok {
		serie = fx.dur
	}
	if serie == 0 {
		return 0, delay
	}
	for i := range e.Kids {
		v := msODF(e.Kids[i].attr("dur"))
		if e.Kids[i].attr("autoReverse") == "true" {
			v *= 2
		}
		dur = math.Max(dur, v+msODF(e.Kids[i].attr("begin")))
	}
	if dur < durMin || math.Abs(dur-float64(serie)) <= 1 {
		return 0, delay
	}
	return math.Min(dur, durMax), delay
}

// msODF pasa un tiempo de SMIL («0.45s») a ms; 0 si no es un tiempo.
func msODF(s string) float64 {
	v, ok := strings.CutSuffix(s, "s")
	n, err := strconv.ParseFloat(v, 64)
	if !ok || err != nil || n <= 0 {
		return 0
	}
	return math.Round(n * 1000)
}

// segundosODF pasa una duración de XML («PT5S», «PT00H01M05.5S») a segundos.
func segundosODF(s string) float64 {
	s, ok := strings.CutPrefix(s, "PT")
	if !ok {
		return 0
	}
	total := 0.0
	for _, u := range []struct {
		letra string
		k     float64
	}{{"H", 3600}, {"M", 60}, {"S", 1}} {
		if n, resto, hay := strings.Cut(s, u.letra); hay {
			total += atof(n) * u.k
			s = resto
		}
	}
	return total
}

// imagenesDeRelleno son los `draw:fill-image` de unas partes: su nombre → su fichero.
func imagenesDeRelleno(partes ...[]byte) map[string]string {
	out := map[string]string{}
	for _, p := range partes {
		if !bytes.Contains(p, []byte("fill-image ")) {
			continue
		}
		dec := xml.NewDecoder(bytes.NewReader(p))
		for {
			tok, err := dec.Token()
			if err != nil {
				break
			}
			if se, ok := tok.(xml.StartElement); ok && se.Name.Local == "fill-image" {
				out[attrLocal(se, "name")] = attrLocal(se, "href")
			}
		}
	}
	return out
}

// ponerPaginaODP deja en la diapositiva su imagen de fondo, su avance y lo que dura su transición.
func (d *odfDec) ponerPaginaODP(sl *slideT, s odpStyle) {
	if s.fillType == "bitmap" {
		if src := dataURLFromZip(d.rellenos[s.imagen], d.files); reImagenIncrustada.MatchString(src) {
			sl.BgImage = src
		}
	}
	sl.Hidden = s.visible == "hidden"
	if s.avance == "automatic" {
		sl.Advance = avanceSeg(segundosODF(s.duracion))
	}
	if sl.Transition != "" {
		sl.TransitionMS = float64(enMS(atof(s.transicionMs), durMin, transicionMax))
	}
}

// graficoDeODF lee un gráfico incrustado como gráfico del editor; nil si no es de los que pinta o
// si no se puede sin perder nada, y entonces entra como tabla.
func graficoDeODF(href string, files map[string][]byte) *slideChart {
	base := strings.Trim(strings.TrimPrefix(href, "./"), "/")
	raw := files[base+"/content.xml"]
	var root xnode
	if base == "" || len(raw) == 0 || xml.Unmarshal(raw, &root) != nil {
		return nil
	}
	ch := buscarChartODF(&root)
	if ch == nil || ch.kid("plot-area") == nil {
		return nil
	}
	_, clase, _ := strings.Cut(ch.attr("class"), ":")
	g, ok := map[string]slideChart{
		"bar": {Type: "bar"}, "line": {Type: "line"}, "area": {Type: "line", Variant: "area"},
		"circle": {Type: "pie"}, "ring": {Type: "pie", Variant: "doughnut"},
	}[clase]
	g.Grid = rejillaDeODF(filasTablaODF(ch.kid("table")))
	if !ok || g.Grid == nil {
		return nil
	}
	estilos := map[string]*xnode{}
	root.each("style", func(s *xnode) { estilos[s.attr("name")] = s })
	// prop es una propiedad del estilo de un elemento del gráfico.
	prop := func(n *xnode, attr string) string {
		v := ""
		if s := estilos[n.attr("style-name")]; s != nil {
			for i := range s.Kids {
				v = cmp.Or(v, s.Kids[i].attr(attr))
			}
		}
		return v
	}
	plot := ch.kid("plot-area")
	if g.Type == "bar" && prop(plot, "vertical") == "true" {
		g.Variant = "barh"
	}
	g.Title = tituloGrafico(textoPlanoXNode(ch.kid("title")))
	if l := ch.kid("legend"); l != nil {
		g.Legend = "right"
		if p := l.attr("legend-position"); p == "bottom" || p == "top" {
			g.Legend = "bottom"
		}
	}
	color := func(n *xnode) {
		k := len(g.Colors)
		hex := normalizeColor(prop(n, "fill-color"))
		if hex == "" || strings.EqualFold(hex, coloresDeSerie[k%len(coloresDeSerie)]) {
			g.Colors = append(g.Colors, "")
			return
		}
		g.Colors = append(g.Colors, "#"+strings.ToUpper(hex))
	}
	plot.each("series", func(ser *xnode) {
		if v := prop(ser, "data-label-number"); v != "" && v != "none" {
			g.Labels = true
		}
		if g.Type == "pie" {
			ser.each("data-point", color)
			return
		}
		color(ser)
	})
	g.sinColoresDeSerie()
	return &g
}

// rejillaDeODF son los datos de un gráfico de ODF como rejilla del editor; nil si no se pueden
// leer sin perder nada (una serie que se llama como un número, una celda que no lo es…).
func rejillaDeODF(filas [][]string) [][]string {
	if len(filas) < 2 || len(filas) > maxFilasImport+1 || len(filas[0]) < 2 || len(filas[0]) > len(coloresDeSerie)+1 {
		return nil
	}
	filas[0][0] = ""
	for r, f := range filas {
		if len(f) != len(filas[0]) {
			return nil
		}
		for c := 1; c < len(f); c++ {
			n, err := strconv.ParseFloat(f[c], 64) // en el fichero, con punto
			switch {
			case r == 0:
				if _, _, num := graficos.Celda(f[c]); num || f[c] == "" {
					return nil
				}
			case err == nil:
				f[c] = strings.Replace(numeroXML(n), ".", ",", 1)
			case f[c] != "":
				return nil
			}
		}
	}
	return filas
}

// tablaDeMarcoODP es la tabla de un marco, como HTML; "" si está vacía.
func (d *odfDec) tablaDeMarcoODP(se xml.StartElement) (out string) {
	d.caja = ""                                                                                         // su texto no lleva la letra del marco
	se.Attr = slices.DeleteFunc(se.Attr, func(a xml.Attr) bool { return a.Name.Local == "style-name" }) // mide lo que su caja
	d.descend(func() {
		if tb := d.readODFTable(se); tb != nil {
			tb.anchosEnPartes()
			out = blocksToHTML([]xblock{{table: tb}})
		}
	})
	return out
}

// anchosEnPartes deja el ancho de las columnas como el de una tabla de Diapos: en % y en la primera fila,
// que es la que manda, para que siga a la caja al cambiarla de tamaño.
func (t *xtable) anchosEnPartes() {
	for i, fila := range t.rows {
		for k := range fila {
			c := &fila[k]
			c.css = sinDeclaraciones(c.css, func(d [2]string) bool { return d[0] == "width" })
			if cs, _ := c.span(); i == 0 && !c.covered && cs == 1 {
				c.css = strings.TrimPrefix(c.css+anchoDeColumna(t.anchos, k), ";")
			}
		}
	}
}

// ponerGrafico convierte la caja en la del gráfico `g`, si lo hay.
func (b *slideBox) ponerGrafico(g *slideChart) {
	if g != nil {
		b.Kind, b.HTML, b.Chart = "chart", "", g
	}
}
