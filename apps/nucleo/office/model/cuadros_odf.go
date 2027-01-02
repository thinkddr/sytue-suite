// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"cmp"
	"encoding/xml"
	"maps"
	"math"
	"strconv"
	"strings"
)

// Los cuadros de texto (cuadros_texto.go) en un .odt: un draw:frame con su draw:text-box (§10.4.2 y
// §10.4.3 de ODF 1.3), anclado al párrafo al que sigue el cuadro en el editor, que es el que lo rodea.

// cuadro escribe los bloques de un cuadro de texto. Su marco espera al párrafo siguiente; si lo que
// sigue no es uno, va en uno propio, sin alto, que al volver se reconoce (odfStyleInfo.ancla).
func (w *odtWriter) cuadro(blocks []xblock, sigueParrafo bool) {
	w.closeList()
	cuerpo, pendiente, hoja, vacia, lineas := w.body, w.pending, w.hoja, w.vacia, w.lineas
	w.body, w.pending, w.hoja, w.lineas = &strings.Builder{}, "", hojaODF{}, lineasHojaODF{}
	for _, b := range blocks {
		w.contenido(b)
	}
	w.closeList()
	dentro := w.body.String()
	w.body, w.hoja, w.vacia, w.lineas = cuerpo, hoja, vacia, lineas
	w.nCuadro++
	m := leerMarco(blocks[0].marco.css)
	n := strconv.Itoa(w.nCuadro)
	ancho, minimo := "", ` fo:min-width="1cm"`
	if m.ancho > 0 {
		ancho, minimo = ` svg:width="`+ptPx(m.ancho)+`"`, ""
	}
	if m.enSuSitio() {
		ancho += ` svg:x="` + ptPx(m.izq) + `"`
	}
	if m.bajado() {
		ancho += ` svg:y="` + ptPx(m.arriba) + `"`
	}
	nombre := "Cuadro "
	if m.capital != (Capital{}) {
		nombre = nombreCapitalODF + m.capital.String() + " "
	}
	w.styles.WriteString(`<style:style style:name="Cuadro` + n + `" style:family="graphic"><style:graphic-properties ` + m.propsODF() + `/></style:style>`)
	w.pending = pendiente + `<draw:frame draw:style-name="Cuadro` + n + `" draw:name="` + nombre + n + `" text:anchor-type="paragraph"` + ancho +
		` draw:z-index="0"><draw:text-box fo:min-height="0.4cm"` + minimo + `>` + dentro + `</draw:text-box></draw:frame>`
	if !sigueParrafo {
		w.anclar()
	}
}

const estiloAnclaODF = "AnclaCuadro"

// anclar escribe lo pendiente, un cuadro o un salto de página, en un párrafo que no ocupa nada.
func (w *odtWriter) anclar() {
	if _, ok := w.defs[estiloAnclaODF]; !ok {
		d := defParrafoODF{parrafo: `fo:margin-top="0cm" fo:margin-bottom="0cm" fo:line-height="1pt"`, texto: `<style:text-properties fo:font-size="1pt"/>`}
		if w.lineas.lleva {
			d.parrafo += ` text:number-lines="false"`
		}
		w.defs[estiloAnclaODF] = d
		w.styles.WriteString(`<style:style style:name="` + estiloAnclaODF + `" style:family="paragraph"><style:paragraph-properties ` + d.parrafo + `/>` + d.texto + `</style:style>`)
	}
	w.body.WriteString(`<text:p text:style-name="` + w.estiloQueEmpieza(estiloAnclaODF) + `">` + w.pending + `</text:p>`)
	w.pending = ""
}

// enSuSitio dice si el cuadro va a una distancia del margen que un margen de ODF, que no puede ser
// negativo ni cuenta en uno que no se rodea, no sabe decir.
func (m docxMarco) enSuSitio() bool {
	return m.flota != "right" && !m.centrado && (m.izq < 0 || m.flota == "" && m.izq > 0)
}

// bajado dice si va por debajo del principio de su párrafo. Un margen de ODF estrecharía también los
// renglones de antes.
func (m docxMarco) bajado() bool { return m.flota != "" && m.arriba > 0 }

// propsODF es su estilo gráfico.
func (m docxMarco) propsODF() string {
	var b strings.Builder
	poner := func(prop, v string) { b.WriteString(prop + `="` + v + `" `) }
	pos, rodea := "left", "none"
	switch {
	case m.enSuSitio():
		pos = "from-left"
	case m.centrado:
		pos = "center"
	case m.flota == "right":
		pos = "right"
	}
	if m.flota != "" { // el texto, por el otro lado
		rodea = map[string]string{"left": "right", "right": "left"}[m.flota]
	}
	poner("style:wrap", rodea)
	poner("style:number-wrapped-paragraphs", "no-limit")
	poner("style:horizontal-pos", pos)
	poner("style:horizontal-rel", "paragraph")
	vertical, arriba := "top", m.arriba
	if m.bajado() {
		vertical, arriba = "from-top", 0
	}
	poner("style:vertical-pos", vertical)
	poner("style:vertical-rel", "paragraph")
	izq := m.izq
	if m.enSuSitio() || m.centrado {
		izq = 0
	}
	for i, lado := range [4]string{"top", "right", "bottom", "left"} {
		poner("fo:margin-"+lado, ptPx(math.Max([4]float64{arriba, m.der, m.bajo, izq}[i], 0)))
		poner("fo:padding-"+lado, ptPx(m.relleno[i]))
	}
	borde := "none"
	if m.borde != "" {
		grosor, color, _ := bordeCSS(map[string]string{"border": m.borde}, "top")
		trazo := "solid"
		for _, t := range [3]string{"double", "dotted", "dashed"} {
			if strings.Contains(m.borde, t) {
				trazo = t
			}
		}
		borde = ptPx(grosor) + " " + trazo + " #" + strings.ToLower(cmp.Or(color, "000000"))
		if trazo == "double" { // las dos rayas y lo que las separa
			tercio := ptPx(grosor / 3)
			poner("style:border-line-width", tercio+" "+tercio+" "+tercio)
		}
	}
	poner("fo:border", borde)
	if m.fondo != "" {
		fondo := "#" + strings.ToLower(m.fondo)
		poner("fo:background-color", fondo)
		poner("draw:fill", "solid")
		poner("draw:fill-color", fondo)
	} else {
		poner("fo:background-color", "transparent")
		poner("draw:fill", "none")
	}
	return strings.TrimSpace(b.String())
}

// --- importación ---

// estiloGraficoODF es un estilo de la familia graphic: lo que dice y del que cuelga.
type estiloGraficoODF struct {
	padre string
	props map[string]string
}

// leerGraficosODF son los estilos gráficos comunes (styles.xml) y los automáticos del cuerpo.
func leerGraficosODF(partes ...[]byte) map[string]estiloGraficoODF {
	type estilo struct {
		Nombre  string `xml:"name,attr"`
		Familia string `xml:"family,attr"`
		Padre   string `xml:"parent-style-name,attr"`
		Props   struct {
			Todas []xml.Attr `xml:",any,attr"`
		} `xml:"graphic-properties"`
	}
	out := map[string]estiloGraficoODF{}
	for _, parte := range partes {
		var doc struct {
			Comunes     []estilo `xml:"styles>style"`
			Automaticos []estilo `xml:"automatic-styles>style"`
		}
		if len(parte) == 0 || xml.Unmarshal(parte, &doc) != nil {
			continue
		}
		for _, e := range append(doc.Comunes, doc.Automaticos...) {
			if e.Familia != "graphic" {
				continue
			}
			g := estiloGraficoODF{padre: e.Padre, props: map[string]string{}}
			for _, a := range e.Props.Todas {
				g.props[a.Name.Local] = a.Value
			}
			out[e.Nombre] = g
		}
	}
	return out
}

// graficoODF es lo que dice un estilo gráfico, suyo o de los que cuelga.
func (d *odfDec) graficoODF(nombre string) map[string]string {
	if d.graficos == nil {
		d.graficos = leerGraficosODF(d.files["styles.xml"], d.files["content.xml"])
	}
	var cadena []map[string]string
	for range 20 { // sin ciclos
		e, ok := d.graficos[nombre]
		if !ok {
			break
		}
		cadena = append(cadena, e.props)
		nombre = e.padre
	}
	out := map[string]string{}
	for i := len(cadena) - 1; i >= 0; i-- {
		for _, junto := range [3]string{"margin", "padding", "border"} { // el que dice los cuatro lados tapa los de antes
			if _, ok := cadena[i][junto]; ok {
				for _, lado := range [4]string{"-top", "-right", "-bottom", "-left"} {
					delete(out, junto+lado)
				}
			}
		}
		maps.Copy(out, cadena[i])
	}
	return out
}

// marcoDeFrame es el cuadro que dice un draw:frame.
func (d *odfDec) marcoDeFrame(se xml.StartElement) docxMarco {
	ps := d.graficoODF(attrLocal(se, "style-name"))
	lados := func(prop string) (v [4]string) {
		for i, lado := range [4]string{"-top", "-right", "-bottom", "-left"} {
			v[i] = cmp.Or(ps[prop+lado], ps[prop])
		}
		return v
	}
	margen := lados("margin")
	m := docxMarco{
		ancho: longitudPx(attrLocal(se, "width")), arriba: longitudPx(margen[0]), der: longitudPx(margen[1]),
		bajo: longitudPx(margen[2]), izq: longitudPx(margen[3]),
	}
	for i, v := range lados("padding") {
		m.relleno[i] = longitudPx(v)
	}
	if b := lados("border"); b[0] == b[1] && b[1] == b[2] && b[2] == b[3] {
		m.borde = bordeDeODF(b[0])
	}
	m.fondo = normalizeColor(ps["background-color"])
	if m.fondo == "" && ps["fill"] == "solid" {
		m.fondo = normalizeColor(ps["fill-color"])
	}
	d.situarMarco(&m, se, ps)
	if v, ok := strings.CutPrefix(attrLocal(se, "name"), nombreCapitalODF); ok {
		c := strings.Fields(v)
		m.capital = ComoCapital(strings.Join(c[:min(len(c), 2)], " "))
	}
	return m
}

// situarMarco le pone el lado y su sitio.
func (d *odfDec) situarMarco(m *docxMarco, se xml.StartElement, ps map[string]string) {
	pos, x := ps["horizontal-pos"], longitudPx(attrLocal(se, "x"))
	var pagina *xpagina
	if h := d.hojas; h != nil {
		pagina = h.leidas[len(h.leidas)-1].maestra.papel()
	} else {
		pagina = paginaSerie()
	}
	if rel := ps["horizontal-rel"]; strings.HasPrefix(rel, "page") && rel != "page-content" {
		x -= pagina.margenes[3]
	}
	hueco := pagina.ancho - pagina.margenes[1] - pagina.margenes[3] - m.ancho
	switch rodea := ps["wrap"]; {
	case rodea == "" || rodea == "none" || attrLocal(se, "anchor-type") == "as-char":
		switch m.centrado = pos == "center"; {
		case m.centrado:
			m.izq, m.der = 0, 0
		case pos == "right":
			m.izq = math.Max(hueco, 0)
		case pos == "from-left":
			m.izq = x
		}
	case pos == "right" || pos == "outside":
		m.flota = "right"
	case pos == "from-left" && x > hueco/2:
		m.flota, m.der = "right", math.Max(hueco-x, 0)
	default:
		m.flota = "left"
		if pos == "from-left" {
			m.izq = x
		}
	}
	if m.flota != "" && ps["vertical-pos"] == "from-top" && !strings.HasPrefix(ps["vertical-rel"], "page") {
		m.arriba = 0
		m.bajar(longitudPx(attrLocal(se, "y")))
	}
}

// bordeDeODF es un fo:border como lo escribe el editor; "" si no hay.
func bordeDeODF(v string) string {
	grosor, trazo, color := 1.0, "", "000000"
	for _, p := range strings.Fields(strings.ToLower(v)) {
		switch {
		case p == "solid" || p == "double" || p == "dotted" || p == "dashed":
			trazo = p
		case strings.HasPrefix(p, "#"):
			color = cmp.Or(normalizeColor(p), color)
		default:
			grosor = math.Max(longitudPx(p), 1) // un «0,06 pt» de Writer es una raya fina
		}
	}
	if trazo == "" {
		return ""
	}
	return docxNum(grosor) + "px " + trazo + " #" + strings.ToLower(color)
}

// leerCuadro lee un draw:text-box recién abierto. El cuadro va delante del párrafo que lo ancla, y uno
// dentro de otro se queda en su texto.
func (d *odfDec) leerCuadro(frame xml.StartElement) {
	pendientes, enCelda, enCuadro := d.cuadros, d.enCelda, d.enCuadro
	d.cuadros, d.enCelda, d.enCuadro = nil, true, true
	var dentro []xblock
	d.descend(func() { dentro = d.readTextBlocks("text-box", "", 0) })
	d.cuadros, d.enCelda, d.enCuadro = pendientes, enCelda, enCuadro
	if len(dentro) == 0 {
		return
	}
	if css := d.marcoDeFrame(frame).css(); css != "" && !enCuadro {
		dentro = append(append([]xblock{abrirMarco(css)}, dentro...), cerrarMarco)
	}
	d.cuadros = append(d.cuadros, dentro...)
}

// conCuadros pone un párrafo recién leído, con los cuadros que ancla delante y, si acaba su página, el
// salto detrás. El que solo servía para anclar no es del documento.
func (d *odfDec) conCuadros(blocks []xblock, b xblock, estilo string) []xblock {
	capital, letras := d.propios.capital(estilo)
	blocks = append(blocks, d.cuadros...)
	d.cuadros = nil
	if b.para != nil && d.paginaW == 0 {
		blocks = append(blocks, partirCapital(b.para, capital, letras)...)
	}
	if !d.styles[estilo].ancla || b.para == nil || len(b.para.runs) > 0 {
		blocks = append(blocks, b)
	}
	if d.styles[estilo].saltaTras && d.hojas != nil && !d.enCelda {
		blocks, d.trasSalto = append(blocks, xblock{pagina: true}), true
	}
	return blocks
}
