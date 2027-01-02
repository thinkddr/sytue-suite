// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"cmp"
	"encoding/xml"
	"math"
	"slices"
	"strconv"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/office/efectos"
	"git.sytue.eu/sytue/one/apps/nucleo/office/numeracion"
)

// El formato directo de un documento en ODF, en los dos sentidos: la letra de cada tramo, el espaciado,
// las sangrías, el fondo y el borde de cada párrafo y lo que lleva cada celda. Lo de los estilos propios
// está en estilos_propios_odf.go.

// tipografiaODF es, en atributos de style:text-properties, la letra de un tramo que no es negrita,
// cursiva, raya ni color.
func (r xrun) tipografiaODF() string {
	var b strings.Builder
	pon := func(atributo, v string) {
		if v != "" {
			b.WriteString(atributo + `="` + xmlEscape(v) + `" `)
		}
	}
	if r.fuente != "" {
		f := r.fuente
		if strings.Contains(f, " ") {
			f = "'" + f + "'"
		}
		pon("fo:font-family", f)
		pon("style:font-family-generic", docxGenericas[r.generica])
	}
	if r.tamPt > 0 {
		pon("fo:font-size", docxNum(r.tamPt)+"pt")
	}
	if r.fondo != "" {
		pon("fo:background-color", "#"+r.fondo)
	}
	b.WriteString(bordeTramoODF(r.borde))
	conmuta := func(atributo string, si, no bool, puesto, quitado string) {
		switch {
		case si:
			pon(atributo, puesto)
		case no:
			pon(atributo, quitado)
		}
	}
	conmuta("fo:letter-spacing", r.espaciado != 0, r.sinEspaciado, docxNum(r.espaciado)+"pt", "normal")
	conmuta("fo:text-transform", r.mayus, r.sinMayus, "uppercase", "none")
	conmuta("fo:font-variant", r.versalitas, r.sinVersalitas, "small-caps", "normal")
	conmuta("text:display", r.oculto, false, "none", "")
	if r.posicion != 0 && r.vert == "" { // en tanto por ciento de su letra
		pon("style:text-position", docxNum(math.Round(r.posicion/cmp.Or(r.tamPt, 12)*100))+"% 100%")
	}
	conmuta("style:text-outline", r.esHueca(), false, "true", "")
	if s := r.sombra; s.Color != "" { // LibreOffice pinta la suya, sea cual sea
		pon("fo:text-shadow", sombraODF(s))
	}
	return b.String()
}

// bordeTramoODF es el borde de un tramo, que ODF dice como el de un párrafo; "" si no tiene.
func bordeTramoODF(css string) string {
	if css == "" || css == "none" {
		return ""
	}
	borde, _ := propsODF(leerCSS(CSSDeEstilo("border:"+css, DeParrafo)))
	return strings.TrimPrefix(borde+" ", " ")
}

// sombraODF es una sombra en puntos, que es en lo que mide todo lo demás en estos ficheros.
func sombraODF(s efectos.Sombra) string {
	pt := func(px float64) string { return docxNum(redondeo(px*0.75, 2)) + "pt " }
	return pt(s.X) + pt(s.Y) + pt(s.Desenfoque) + "#" + s.Color
}

// esHueca dice si solo se le ve el contorno. Es el único que tiene ODF, y va del color de la letra.
func (r xrun) esHueca() bool {
	return r.contorno.Px > 0 && r.color == "FFFFFF" && r.colorDeContorno() != r.color
}

// ahuecarODF le pone al tramo el contorno que dicen esos atributos.
func (r xrun) ahuecarODF(atributos []xml.Attr) xrun {
	if atributoODF(atributos, "text-outline") != "true" {
		return r
	}
	c := efectos.Contorno{Px: 2, Color: cmp.Or(normalizeColor(atributoODF(atributos, "color")), r.color, "000000")}
	r.css, r.color = conDeclaracion(r.css, efectos.PropContorno, c.CSS()), "FFFFFF"
	return r
}

// cssTramoODF es lo inverso: lo que dicen esos atributos y no llevan ya los campos del tramo. suelto es que
// no hay un estilo propio debajo: entonces quitar algo no es decir nada.
func cssTramoODF(atributos []xml.Attr, suelto bool) string {
	ds := leerCSS(CSSDeEstilo(cssDeODF(atributos), DeCaracter))
	ds = slices.DeleteFunc(ds, func(d DeclaracionCSS) bool {
		return slices.Contains([]string{"color", "font-weight", "font-style", "text-decoration"}, d[0]) ||
			d[0] == "background-color" && d[1] == "transparent" ||
			suelto && (d[0] == "letter-spacing" || d[0] == "font-variant" || d[0] == "text-transform") && (d[1] == "normal" || d[1] == "none")
	})
	ds = conBordeODF(ds, atributos)
	for _, a := range atributos {
		switch a.Name.Local {
		case "display":
			if a.Value == "none" {
				ds = ponerCSS(ds, "display", "none")
			}
		case "text-position":
			alto, letra, _ := strings.Cut(a.Value, " ")
			if n, err := strconv.ParseFloat(strings.TrimSuffix(alto, "%"), 64); err == nil && n != 0 && letra == "100%" {
				ds = ponerCSS(ds, "vertical-align", docxNum(n/100)+"em")
			}
		case "text-shadow":
			s, ok := efectos.LeerSombra(a.Value)
			if !ok { // la de LibreOffice no dice su color
				s = efectos.Sombra{X: 2, Y: 2, Color: "94A3B8"}
			}
			if s.Color != "" {
				ds = ponerCSS(ds, efectos.PropSombra, sombraODF(s))
			}
		}
	}
	return cssJunto(ds)
}

// conBordeODF le pone el borde del tramo, que no cabe en un estilo de carácter pero sí en uno suelto.
func conBordeODF(ds []DeclaracionCSS, atributos []xml.Attr) []DeclaracionCSS {
	if v, ok := valorCSS(leerCSS(CSSDeEstilo(cssDeODF(atributos), DeParrafo)), "border"); ok && v != "none" {
		return ponerCSS(ds, "border", v)
	}
	return ds
}

// formatoDirectoODF es, de lo que dice el `style` de un párrafo, lo que va en sus propiedades de párrafo:
// lo demás lo llevan sus tramos. Un elemento de lista no tiene sangrías propias: se las da la lista.
func formatoDirectoODF(p xpara) string {
	ds := slices.DeleteFunc(leerCSS(CSSDeEstilo(p.css, DeParrafo)), func(d DeclaracionCSS) bool {
		switch d[0] {
		case "text-align": // la dice p.align
			return true
		case "margin-left":
			return p.list != "" || p.sangria > 0
		case "margin-right", "text-indent":
			return p.list != ""
		}
		return false
	})
	if v, ok := valorCSS(leerCSS(p.css), numeracion.PropSinLineas); ok { // no es de un estilo propio
		ds = append(ds, DeclaracionCSS{numeracion.PropSinLineas, v})
	}
	props, _ := propsODF(ds)
	return strings.TrimSpace(props)
}

// comunDeWriter es el estilo de carácter de siempre de un text:span («Destacado», «Texto fuente»), o nil.
// El de un enlace no cuenta: los enlaces los pinta el editor.
func (p odfPropios) comunDeWriter(se xml.StartElement) *odfComun {
	nombre := attrLocal(se, "style-name")
	if auto := p.auto("text", nombre); auto != nil {
		nombre = auto.Padre
	}
	s := p.comun[nombre]
	if s == nil || s.Familia != "text" || p.ids[nombre] != "" || strings.Contains(nombre, "nternet_20_") {
		return nil
	}
	return s
}

// conComunODF le pone al tramo lo que dicen esos atributos: en sus campos lo que tiene uno.
func (r xrun) conComunODF(atributos []xml.Attr) xrun {
	for _, q := range leerCSS(cssDeODF(atributos)) {
		switch q[0] {
		case "font-weight":
			r.b = r.b || claveCSS(q[0], q[1]) == "700"
		case "font-style":
			r.i = r.i || q[1] == "italic"
		case "text-decoration":
			r.u, r.strike = r.u || strings.Contains(q[1], "underline"), r.strike || strings.Contains(q[1], "line-through")
		case "color":
			r.color = cmpOr(r.color, normalizeColor(q[1]))
		}
	}
	for _, q := range leerCSS(cssTramoODF(atributos, true)) {
		r.css = conDeclaracion(r.css, q[0], q[1])
	}
	return r.ahuecarODF(atributos).conRayasODF(atributos)
}

// cadena es el estilo de párrafo con ese nombre, los que hereda, de más cerca a más lejos, y el de todos.
func (p odfPropios) cadena(nombre string) []*odfComun {
	var cadena []*odfComun
	s := p.auto("paragraph", nombre)
	if s == nil {
		s = p.comun[nombre]
	}
	for s != nil && !slices.Contains(cadena, s) {
		cadena = append(cadena, s)
		s = p.comun[s.Padre]
	}
	if p.porDefecto != nil {
		cadena = append(cadena, p.porDefecto)
	}
	return cadena
}

// deParrafo es todo lo que dice de un párrafo el estilo que lleva, automático o común, con lo que heredan
// uno de otro y lo que el fichero da a todos. Un tamaño en tanto por ciento lo es del que hereda.
func (p odfPropios) deParrafo(nombre string) []DeclaracionCSS {
	var out []DeclaracionCSS
	tam := 12.0
	for _, s := range slices.Backward(p.cadena(nombre)) {
		for _, q := range leerCSS(cssDeODF(s.Parrafo.Atributos) + ";" + cssDeODF(s.Texto.Atributos)) {
			if q[0] == "font-size" {
				pt, ok := ptDeCSS(q[1], tam)
				if !ok {
					continue
				}
				tam = pt
				q[1] = docxNum(pt) + "pt"
			}
			out = ponerCSS(out, q[0], q[1])
		}
	}
	return out
}

// darFormato le pone a un párrafo ya leído lo que dice el estilo que lleva, si no es uno propio, sin lo que
// la exportación escribe en todos los de su estilo ni lo que no cambia nada, y sus blancos. En una
// presentación la maqueta la da su caja.
func (d *odfDec) darFormato(se xml.StartElement, p *xpara) {
	if d.paginaW > 0 {
		return
	}
	defer d.ponerBlancos(se, p)
	defer d.leerLineas(attrLocal(se, "style-name"), p)
	defer d.leerGuiones(attrLocal(se, "style-name"), p)
	nombre := attrLocal(se, "style-name")
	if p.propio != "" || d.styles[nombre].ancla {
		return
	}
	raiz := raizDeBloque(p.style)
	if p.style == "" && p.list == "" {
		if raiz = d.propios.raizDe(nombre); raiz == "title" || raiz == "subtitle" {
			p.style = estiloWord(raiz)
		}
	}
	ds := leerCSS(CSSDeEstilo(escribirCSS(d.propios.deParrafo(nombre)), DeParrafo))
	if v, _ := valorCSS(ds, "text-align"); p.align == "" && v != "left" {
		p.align = v
	}
	p.css = cssJunto(slices.DeleteFunc(sinLoDe(ds, letraODF(raiz)), func(q DeclaracionCSS) bool {
		return q[0] == "text-align" || noCambiaNada(q, raiz, p.list != "")
	}))
	d.propios.bajarRayas(nombre, p)
}

// noCambiaNada dice si un párrafo de ese estilo de siempre es igual sin esa declaración.
func noCambiaNada(q DeclaracionCSS, raiz string, lista bool) bool {
	switch q[0] {
	case "margin-left", "margin-right", "text-indent": // las de una lista son de ella
		return lista || sinMedida(q[1])
	case "padding":
		return sinMedida(q[1])
	case "background-color":
		return q[1] == "transparent"
	case "letter-spacing", "font-variant", "font-style", "text-transform", "text-decoration":
		return q[1] == "normal" || q[1] == "none"
	case "font-weight":
		negrita := claveCSS(q[0], q[1]) == "700"
		return negrita == strings.HasPrefix(raiz, "h") && raiz != "title" && raiz != "subtitle"
	case "color":
		return q[1] == "#000000"
	}
	return strings.HasPrefix(q[0], "border") && q[1] == "none" || repartoDeSiempre(q, raiz)
}

// sinMedida dice si unas medidas de CSS son todas 0.
func sinMedida(v string) bool { return strings.Trim(v, "0ptcmx. ") == "" }

// raizDe es el estilo de siempre del que cuelga un párrafo, o "p".
func (p odfPropios) raizDe(nombre string) string {
	if s := p.auto("paragraph", nombre); s != nil {
		nombre = s.Padre
	}
	for range len(p.orden) + 1 {
		if r := raizODF(nombre); r != "" {
			return r
		}
		s := p.comun[nombre]
		if s == nil {
			break
		}
		nombre = s.Padre
	}
	return "p"
}

// genericaODF es la familia genérica de CSS de una de ODF, que son las de Word.
func genericaODF(v string) string {
	for g, w := range docxGenericas {
		if w == v {
			return g
		}
	}
	return ""
}

// rellenoDeODF es el `padding` que dicen fo:padding y los de cada lado, que mandan sobre él; "" si ninguno.
func rellenoDeODF(atributos []xml.Attr) string {
	var lados [4]*float64
	for _, lado := range append([]string{""}, ladosCSS[:]...) {
		nombre := strings.TrimSuffix("padding-"+lado, "-")
		k := slices.IndexFunc(atributos, func(a xml.Attr) bool { return a.Name.Local == nombre })
		if k < 0 {
			continue
		}
		pt, ok := ptDeCSS(medidaDeODF(atributos[k].Value), 12)
		if !ok {
			continue
		}
		twips := math.Round(pt * 20)
		for i := range lados {
			if lado == "" || ladosCSS[i] == lado {
				lados[i] = &twips
			}
		}
	}
	return cssRelleno(lados)
}

// Los tabuladores. Sus paradas se cuentan desde la sangría del párrafo, como en el editor.

// odfParada es una de un estilo de párrafo.
type odfParada struct {
	Posicion string `xml:"position,attr"`
	Tipo     string `xml:"type,attr"`
	Raya     string `xml:"leader-style,attr"`
	Relleno  string `xml:"leader-text,attr"`
}

// rellenosODF son los de una parada: cómo es la raya y el carácter con el que se escribe.
var rellenosODF = map[string][2]string{
	"dot": {"dotted", "."}, "hyphen": {"dash", "-"}, "underscore": {"solid", "_"}, "heavy": {"solid", "_"}, "middledot": {"dotted", "·"},
}

// paradasODF son las de --sytue-tabs como style:tab-stops.
func paradasODF(css string) string {
	v, _ := valorCSS(leerCSS(css), "--sytue-tabs")
	var b strings.Builder
	for parada := range strings.SplitSeq(v, ",") {
		c := strings.Fields(parada)
		if len(c) < 2 {
			continue
		}
		px, ok := pxDeCSS(c[0], 12)
		if !ok || px == 0 { // la de la sangría francesa la pone sola quien lo abre
			continue
		}
		b.WriteString(`<style:tab-stop style:position="` + ptPx(px) + `"`)
		switch c[1] {
		case "center", "right":
			b.WriteString(` style:type="` + c[1] + `"`)
		case "decimal":
			b.WriteString(` style:type="char" style:char=","`)
		}
		if len(c) > 2 {
			if r, ok := rellenosODF[c[2]]; ok {
				b.WriteString(` style:leader-style="` + r[0] + `" style:leader-text="` + r[1] + `"`)
			}
		}
		b.WriteString(`/>`)
	}
	if b.Len() == 0 {
		return ""
	}
	return `<style:tab-stops>` + b.String() + `</style:tab-stops>`
}

// css es lo inverso: una parada como la de --sytue-tabs.
func (p odfParada) css() string {
	px, ok := pxDeCSS(medidaDeODF(p.Posicion), 12)
	if !ok {
		return ""
	}
	tipo := map[string]string{"center": "center", "right": "right", "char": "decimal"}[p.Tipo]
	relleno := ""
	if p.Raya != "" && p.Raya != "none" || p.Relleno != "" && p.Relleno != " " {
		relleno = map[string]string{"-": "hyphen", "_": "underscore", "·": "middledot"}[p.Relleno]
		relleno = cmpOr(relleno, "dot")
	}
	return strings.TrimSpace(docxNum(px) + "px " + cmpOr(tipo, "left") + " " + relleno)
}

// porDefectoODF es el estilo de todos los párrafos: el ancho del tabulador del documento, si lo dice, su
// idioma y si divide las palabras.
func porDefectoODF(doc *xdoc) string {
	var parrafo string
	if n, err := strconv.ParseFloat(tabuladorDocx(doc.blocks), 64); err == nil {
		parrafo = `<style:paragraph-properties style:tab-stop-distance="` + docxNum(n/20) + `pt"/>`
	}
	texto := textoPorDefectoODF(doc.hojas[0].papel())
	if parrafo+texto == "" {
		return ""
	}
	return `<style:default-style style:family="paragraph">` + parrafo + texto + `</style:default-style>`
}

// tabuladorPorDefecto es el de Writer: 1,25 cm.
const tabuladorPorDefecto = "47.24px"

// ponerBlancos le dice al párrafo que sus blancos son del documento, si los lleva seguidos o con
// tabuladores, y dónde paran estos.
func (d *odfDec) ponerBlancos(se xml.StartElement, p *xpara) {
	tab := tieneTab(p.runs)
	if d.paginaW > 0 || !tab && !slices.ContainsFunc(p.runs, func(r xrun) bool { return r.raw == "" && strings.Contains(r.text, "  ") }) {
		return
	}
	p.css = conDeclaracion(p.css, "white-space", "pre-wrap")
	if !tab {
		return
	}
	p.css = conDeclaracion(p.css, "tab-size", cmpOr(d.propios.tabulador, tabuladorPorDefecto))
	var paradas []string
	if auto := d.propios.auto("paragraph", attrLocal(se, "style-name")); auto != nil {
		for _, q := range auto.Parrafo.Paradas {
			if v := q.css(); v != "" {
				paradas = append(paradas, v)
			}
		}
	}
	if len(paradas) > 0 {
		p.css = conDeclaracion(p.css, "--sytue-tabs", strings.Join(paradas, ", "))
	}
}
