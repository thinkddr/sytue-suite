// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"encoding/xml"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Los estilos propios (estilos_propios.go) en ODF: un style:style común (§16.2) en styles.xml por
// cada uno, con el suyo en style:parent-style-name, y en content.xml el estilo automático de cada
// párrafo y de cada tramo cuelga del suyo y dice solo lo que cambia.

// padreODF es el nombre que LibreOffice da al estilo de siempre: así lo reconoce al abrir. "" es que
// no hace falta decirlo.
func padreODF(id string) string {
	switch id {
	case "title":
		return "Title"
	case "subtitle":
		return "Subtitle"
	case "blockquote":
		return odfQuoteStyle
	case "h1", "h2", "h3", "h4", "h5", "h6":
		return "Heading_20_" + id[1:]
	}
	return ""
}

// letraODF es la letra con la que la exportación escribe cada estilo de siempre: quien no tenga el
// de LibreOffice la necesita en el propio, y a la vuelta no es suya.
func letraODF(raiz string) []DeclaracionCSS {
	switch raiz {
	case "title", "subtitle":
		return EstilosPropios(nil).Declaraciones(raiz)
	case "blockquote":
		return leerCSS("font-style: italic; margin-left: 1cm")
	case "h1", "h2", "h3", "h4", "h5", "h6":
		return leerCSS("font-weight: 700; font-size: " + headingPt(int(raiz[1]-'0')) + "pt")
	}
	return nil
}

// medidaODF es una longitud de CSS en las unidades de ODF, que no tiene píxeles ni em (de 12 pt).
func medidaODF(v string) string {
	if strings.HasSuffix(v, "cm") {
		return v
	}
	pt, ok := ptDeCSS(v, 12)
	if !ok {
		return ""
	}
	return docxNum(pt) + "pt"
}

// propsODF son unas declaraciones como atributos de style:paragraph-properties y de
// style:text-properties.
//
//nolint:gocyclo // una rama por propiedad de CSS: la ramificación ES la tabla
func propsODF(ds []DeclaracionCSS) (parrafo, texto string) {
	var p, t strings.Builder
	pon := func(b *strings.Builder, atributo, v string) {
		if v != "" {
			b.WriteString(" " + atributo + `="` + xmlEscape(v) + `"`)
		}
	}
	raya := func(si bool) string {
		if si {
			return "solid"
		}
		return "none"
	}
	for _, d := range ds {
		k, v := d[0], d[1]
		switch k {
		case "font-family", "color", "font-style", "font-variant", "text-transform":
			pon(&t, "fo:"+k, v)
		case "font-weight":
			pon(&t, "fo:font-weight", map[string]string{"400": "normal", "700": "bold"}[claveCSS(k, v)])
		case "font-size", "letter-spacing":
			if v != "normal" {
				v = medidaODF(v)
			}
			pon(&t, "fo:"+k, v)
		case "text-decoration":
			pon(&t, "style:text-underline-style", raya(strings.Contains(v, "underline")))
			pon(&t, "style:text-line-through-style", raya(strings.Contains(v, "line-through")))
		case "background-color":
			pon(&p, "fo:background-color", v)
		case "text-align":
			pon(&p, "fo:text-align", cmpOr(odfAlign(v), v))
		case "line-height":
			if n, err := strconv.ParseFloat(v, 64); err == nil { // como en Word: 1,2 es la línea natural
				v = docxNum(n/1.2*100) + "%"
			} else if v != "normal" {
				v = medidaODF(v)
			}
			pon(&p, "fo:line-height", v)
		case "margin-top", "margin-right", "margin-bottom", "margin-left", "text-indent":
			pon(&p, "fo:"+k, medidaODF(v))
		case "padding":
			if !strings.Contains(v, " ") {
				pon(&p, "fo:padding", medidaODF(v))
				continue
			}
			for i, px := range margenesCSS(v, [4]float64{}) {
				pon(&p, "fo:padding-"+ladosCSS[i], ptPx(px))
			}
		case "border", "border-top", "border-right", "border-bottom", "border-left":
			if ancho, resto, ok := strings.Cut(v, " "); ok {
				v = medidaODF(ancho) + " " + resto
			}
			pon(&p, "fo:"+k, v)
		default:
			if atributo, valor := repartoODF(k, v); atributo != "" {
				pon(&p, atributo, valor)
			}
		}
	}
	return p.String(), t.String()
}

// nombreODF es el style:name de un estilo propio: el suyo, salvo que no valga (un NCName no empieza
// por una cifra) o que sea el de uno automático o de los de LibreOffice.
func nombreODF(id string) string {
	if id == "p" { // Normal, cambiado: en Standard se basan los demás, que en el editor no cambian con él
		return "Text_20_body"
	}
	if n := padreODF(id); n != "" {
		return n
	}
	if reDeODF.MatchString(id) || !reNombreODF.MatchString(id) || reAutomatico.MatchString(id) {
		return "Estilo" + id
	}
	return id
}

var (
	reNombreODF  = regexp.MustCompile(`^[A-Za-z_]`)
	reAutomatico = regexp.MustCompile(`^[PT]\d+$`)
)

// estilosODF son los style:style comunes de los estilos propios.
func estilosODF(es EstilosPropios) string {
	var b strings.Builder
	for _, e := range es {
		familia, padre, nivel, ds := "text", "", "", leerCSS(e.CSS)
		visible, cambia := e.Nombre, ""
		if EsDeSiempre(e.ID) { // el suyo de LibreOffice, con lo que el documento le cambia
			visible = strings.ReplaceAll(nombreODF(e.ID), "_20_", " ")
			cambia = ` xmlns:sytue="` + odpNSSytue + `" sytue:changes="` + e.ID + `"`
		}
		if es.De(e.Base) != nil {
			padre = nombreODF(e.Base)
		}
		if e.Tipo == DeParrafo {
			familia = "paragraph"
			if es.De(e.Base) == nil {
				padre = padreODF(e.Base)
				ds = append(slices.DeleteFunc(letraODF(cmpOr(e.Base, e.ID)), func(d DeclaracionCSS) bool {
					_, ok := valorCSS(ds, d[0])
					return ok
				}), ds...)
			}
			if raiz := es.Raiz(e.ID); strings.HasPrefix(raiz, "h") {
				nivel = raiz[1:]
			}
		}
		b.WriteString(`<style:style style:name="` + nombreODF(e.ID) + `" style:display-name="` + xmlEscape(visible) + `" style:family="` + familia + `"` + cambia)
		if padre != "" {
			b.WriteString(` style:parent-style-name="` + padre + `"`)
		}
		if es.De(e.Siguiente) != nil {
			b.WriteString(` style:next-style-name="` + nombreODF(e.Siguiente) + `"`)
		} else if e.Siguiente != "" {
			b.WriteString(` style:next-style-name="` + cmpOr(padreODF(e.Siguiente), "Standard") + `"`)
		}
		if nivel != "" {
			b.WriteString(` style:default-outline-level="` + nivel + `"`)
		}
		b.WriteString(`>`)
		parrafo, texto := propsODF(ds)
		if parrafo != "" && e.Tipo == DeParrafo {
			b.WriteString(`<style:paragraph-properties` + parrafo + `/>`)
		} else if v, ok := valorCSS(ds, "background-color"); ok && e.Tipo == DeCaracter {
			texto += ` fo:background-color="` + v + `"`
		}
		if texto != "" {
			b.WriteString(`<style:text-properties` + texto + `/>`)
		}
		b.WriteString(`</style:style>`)
	}
	return b.String()
}

// ---- de vuelta ----

// odfPropios son los estilos comunes de styles.xml y los que de ellos son del autor. ODF no lo
// marca: lo es uno sin style:class (el que LibreOffice pone a los suyos) que no se llame como uno de
// los de siempre.
type odfPropios struct {
	orden  []string
	comun  map[string]*odfComun
	ids    map[string]string
	usados map[string]bool
	// automatico son los estilos automáticos, que llevan el formato directo, por familia y nombre (auto).
	automatico map[string]*odfComun
	// tabulador es el ancho del tabulador por defecto, en CSS, o "".
	tabulador string
	// porDefecto es lo que lleva todo párrafo que no diga otra cosa, o nil.
	porDefecto *odfComun
}

type odfComun struct {
	Nombre  string     `xml:"name,attr"`
	Visible string     `xml:"display-name,attr"`
	Familia string     `xml:"family,attr"`
	Padre   string     `xml:"parent-style-name,attr"`
	Sig     string     `xml:"next-style-name,attr"`
	Clase   string     `xml:"class,attr"`
	Nivel   string     `xml:"default-outline-level,attr"`
	Cambia  string     `xml:"urn:sytue:names:odf:1.0 changes,attr"` // el de siempre que Docus cambia con él
	Texto   odfPropsDe `xml:"text-properties"`
	Parrafo odfPropsDe `xml:"paragraph-properties"`
	Tabla   odfPropsDe `xml:"table-properties"`
	Columna odfPropsDe `xml:"table-column-properties"`
	Celda   odfPropsDe `xml:"table-cell-properties"`
}

type odfPropsDe struct {
	Atributos []xml.Attr  `xml:",any,attr"`
	Paradas   []odfParada `xml:"tab-stops>tab-stop"`
	Capital   *odfCapital `xml:"drop-cap"`
}

// reDeODF son los nombres de los estilos que trae LibreOffice (o Word, al guardar en ODF).
var reDeODF = regexp.MustCompile(`(?i)^(?:standard|normal|default.*|heading.*|title|subtitle|quotations|text_20_body.*|` +
	`first_20_line.*|hanging_20_indent|list.*|header.*|footer.*|caption|figure|illustration.*|table.*|drawing|text|index.*|contents.*|` +
	`user_20_index.*|object_20_index.*|bibliography.*|footnote.*|endnote.*|sender|addressee|salutation|signature|marginalia|` +
	`preformatted.*|horizontal_20_line|frame.*|internet_20_link|visited.*|page_20_number|line_20_numbering|numbering.*|bullet.*|` +
	`emphasis|strong_20_emphasis|citation|teletype|source_20_text|example|user_20_entry|variable|definition|placeholder|` +
	`main_20_index.*|rubies|vertical_20_numbering.*|drop_20_caps|annotation.*)$`)

func leerPropiosODF(styles, content []byte) odfPropios {
	var doc struct {
		Fuentes    []odfFuente `xml:"font-face-decls>font-face"`
		Styles     []*odfComun `xml:"styles>style"`
		PorDefecto []*odfComun `xml:"styles>default-style"`
	}
	p := odfPropios{comun: map[string]*odfComun{}, usados: map[string]bool{}}
	var cuerpo struct {
		Fuentes []odfFuente `xml:"font-face-decls>font-face"`
		Styles  []*odfComun `xml:"automatic-styles>style"`
	}
	if xml.Unmarshal(content, &cuerpo) == nil {
		p.automatico = map[string]*odfComun{}
		for _, s := range cuerpo.Styles {
			s.nombrarFuente(cuerpo.Fuentes)
			p.automatico[s.Familia+"/"+s.Nombre] = s
		}
	}
	if len(styles) == 0 || xml.Unmarshal(styles, &doc) != nil {
		return p
	}
	for _, s := range doc.PorDefecto {
		if s.Familia == "paragraph" {
			s.nombrarFuente(doc.Fuentes)
			p.porDefecto = s
			p.tabulador = pxDeODF(s.Parrafo.mapa()["tab-stop-distance"])
		}
	}
	for _, s := range doc.Styles {
		if s.Nombre != "" && p.comun[s.Nombre] == nil && (s.Familia == "paragraph" || s.Familia == "text") {
			s.nombrarFuente(doc.Fuentes)
			p.comun[s.Nombre] = s
			p.orden = append(p.orden, s.Nombre)
		}
	}
	p.ids = idsPropios(p.orden, func(n string) bool { return p.comun[n].Clase == "" && !reDeODF.MatchString(n) })
	for n, s := range p.comun {
		if s.Cambia != "" && EsDeSiempre(s.Cambia) && nombreODF(s.Cambia) == n && s.Familia == "paragraph" {
			p.ids[n] = s.Cambia
		} else {
			s.Cambia = ""
		}
	}
	return p
}

// auto es el estilo automático de esa familia con ese nombre, o nil.
func (p odfPropios) auto(familia, nombre string) *odfComun { return p.automatico[familia+"/"+nombre] }

// odfFuente es una de las letras que declara un fichero: los estilos la nombran por su name, que no es
// siempre el de la familia («Arial1»).
type odfFuente struct {
	Nombre  string `xml:"name,attr"`
	Familia string `xml:"font-family,attr"`
}

// nombrarFuente cambia el nombre con el que el estilo dice su letra por el de su familia.
func (s *odfComun) nombrarFuente(fuentes []odfFuente) {
	for i, a := range s.Texto.Atributos {
		if a.Name.Local != "font-name" {
			continue
		}
		if k := slices.IndexFunc(fuentes, func(f odfFuente) bool { return f.Nombre == a.Value }); k >= 0 {
			nombre, _ := familiaDeCSS(fuentes[k].Familia)
			s.Texto.Atributos[i].Value = cmpOr(nombre, a.Value)
		}
	}
}

// raiz es el estilo de siempre en el que acaba basándose uno propio.
func (p odfPropios) raiz(nombre string) string {
	s := p.comun[nombre]
	if s.Familia == "text" {
		return ""
	}
	for range p.orden {
		if s == nil {
			break
		}
		if s.Cambia != "" {
			return s.Cambia
		}
		if n := atoiDefault(s.Nivel, 0); n >= 1 && n <= 6 {
			return "h" + s.Nivel
		}
		if b := raizODF(s.Padre); b != "" {
			return b
		}
		s = p.comun[s.Padre]
	}
	return "p"
}

// raizODF es lo inverso de padreODF; "" si no es ninguno.
func raizODF(nombre string) string {
	i := slices.IndexFunc(EstilosBase, func(id string) bool { return nombre != "" && padreODF(id) == nombre })
	if i < 0 {
		return ""
	}
	return EstilosBase[i]
}

// css es todo lo que da un estilo propio, con lo que hereda de los que tiene encima hasta uno de
// siempre, que es del editor.
func (p odfPropios) css(nombre string) []DeclaracionCSS {
	s := p.comun[nombre]
	var cadena []*odfComun
	for cur := s; cur != nil && !slices.Contains(cadena, cur) && cur.Nombre != "Standard" && (cur.Cambia != "" || raizODF(cur.Nombre) == ""); cur = p.comun[cur.Padre] {
		cadena = append(cadena, cur)
	}
	var out []DeclaracionCSS
	for _, c := range slices.Backward(cadena) {
		for _, d := range leerCSS(cssDeODF(c.Parrafo.Atributos) + ";" + cssDeODF(c.Texto.Atributos)) {
			out = ponerCSS(out, d[0], d[1])
		}
	}
	if s.Familia == "text" {
		return leerCSS(CSSDeEstilo(escribirCSS(out), DeCaracter))
	}
	raiz := p.raiz(nombre)
	todo := EstilosPropios(nil).Declaraciones(raiz) // la letra de Título y Subtítulo, que es del editor
	for _, d := range sinLoDe(leerCSS(CSSDeEstilo(escribirCSS(out), DeParrafo)), letraODF(raiz)) {
		todo = ponerCSS(todo, d[0], d[1])
	}
	return todo
}

// cssDeODF es lo inverso de propsODF.
func cssDeODF(atributos []xml.Attr) string {
	var css docxCSS
	raya, letra, generica := "", "", ""
	for _, a := range atributos {
		v := strings.TrimSpace(a.Value)
		if strings.ContainsAny(v, ";{}") {
			continue
		}
		switch k := a.Name.Local; k {
		case "font-family":
			letra = v
		case "font-family-generic":
			generica = genericaODF(v)
		case "font-size", "font-weight", "font-style", "font-variant", "text-transform", "letter-spacing", "color",
			"background-color", "margin", "margin-top", "margin-right", "margin-bottom", "margin-left", "text-indent",
			"border", "border-top", "border-right", "border-bottom", "border-left":
			css.add(k, medidaDeODF(v))
		case "font-name":
			letra = cmpOr(letra, (&docxHoja{}).familiaCSS(v))
		case "text-align":
			css.add(k, cmpOr(odfAlignToInternal(v), "left"))
		case "line-height":
			if n, ok := strings.CutSuffix(v, "%"); ok {
				f, _ := strconv.ParseFloat(n, 64)
				v = docxNum(f / 100 * 1.2)
			}
			css.add(k, medidaDeODF(v))
		case "text-underline-style", "text-line-through-style":
			if v != "none" {
				raya += map[string]string{"text-underline-style": " underline", "text-line-through-style": " line-through"}[k]
			} else if raya == "" {
				raya = " "
			}
		default:
			if prop, valor := repartoDeODF(k, v); valor != "" {
				css.add(prop, valor)
			}
		}
	}
	if generica == "serif" && strings.Contains(strings.ToLower(letra), "sans") {
		generica = "sans-serif" // LibreOffice le dice «roman» a cualquiera
	}
	if letra != "" && generica != "" && !strings.Contains(letra, ",") {
		letra += "," + generica
	}
	css.add("font-family", letra)
	css.add("padding", rellenoDeODF(atributos))
	if raya != "" {
		css.add("text-decoration", cmpOr(strings.TrimSpace(raya), "none"))
	}
	return css.String()
}

var reMedidaODF = regexp.MustCompile(`(-?\d*\.?\d+)(in|mm|cm|pc)\b`)

// medidaDeODF pasa a puntos las longitudes de un valor; las que ya lo están se quedan.
func medidaDeODF(v string) string {
	return reMedidaODF.ReplaceAllStringFunc(v, func(m string) string {
		p := reMedidaODF.FindStringSubmatch(m)
		n, _ := strconv.ParseFloat(p[1], 64)
		return docxNum(n*map[string]float64{"in": 72, "mm": 72 / 25.4, "cm": 72 / 2.54, "pc": 12}[p[2]]) + "pt"
	})
}

// estilosPropios son las definiciones de los estilos del fichero: las de los que escribió Docus o,
// en otro fichero, las de los que usa y aquellos en los que se basan.
func (p odfPropios) estilosPropios() EstilosPropios {
	quiere := map[string]bool{}
	for _, n := range p.orden {
		for cur := n; p.usados[n] && p.ids[cur] != "" && !quiere[cur]; cur = p.comun[cur].Padre {
			quiere[cur] = true
		}
	}
	var out EstilosPropios
	for _, n := range p.orden {
		s := p.comun[n]
		if p.ids[n] == "" || len(out) == maxEstilos || !quiere[n] && s.Visible == "" {
			continue
		}
		e := EstiloPropio{ID: p.ids[n], Nombre: cmpOr(NombreDeEstilo(cmpOr(s.Visible, n)), p.ids[n]), Tipo: DeCaracter, Base: p.raiz(n)}
		if s.Familia == "paragraph" {
			e.Tipo = DeParrafo
		}
		css, base := p.css(n), EstilosPropios(nil).Declaraciones(e.Base)
		if b := p.comun[s.Padre]; b != nil && p.ids[s.Padre] != "" && b.Familia == s.Familia && p.raiz(s.Padre) == e.Base {
			e.Base, base = p.ids[s.Padre], p.css(s.Padre)
		}
		if s.Cambia != "" {
			e.Nombre, e.Base = s.Cambia, ""
		}
		e.CSS = escribirCSS(append(sinLoDe(css, base), quitando(css, base, strings.HasPrefix(p.raiz(n), "h"))...))
		if e.Siguiente = cmpOr(p.ids[s.Sig], raizODF(s.Sig)); s.Sig == "Standard" {
			e.Siguiente = "p"
		}
		out = append(out, e)
	}
	return out.enOrden()
}

// propio es el estilo común del autor de un elemento, por el nombre de su estilo o el del que cuelga
// el automático que lleva; "" si no es de los suyos.
func (d *odfDec) propio(se xml.StartElement, familia string) string {
	nombre := attrLocal(se, "style-name")
	if info, ok := d.styles[nombre]; ok {
		nombre = info.padre
	}
	if s := d.propios.comun[nombre]; s == nil || s.Familia != familia || d.propios.ids[nombre] == "" {
		return ""
	}
	d.propios.usados[nombre] = true
	return nombre
}

// conPropio lee los tramos de un párrafo y le da su estilo propio, si lleva uno: en su `style`, lo
// que ese estilo dice y lo que el párrafo dice aparte.
func (d *odfDec) conPropio(se xml.StartElement, p *xpara, hasta string) []xrun {
	if d.paginaW > 0 {
		return d.parrafoODP(se, p, hasta)
	}
	nombre := d.propio(se, "paragraph")
	if nombre == "" {
		return fundirTramos(d.readRuns(hasta, xrun{}))
	}
	p.propio = d.propios.ids[nombre]
	raiz := d.propios.raiz(nombre)
	if raiz == "title" || raiz == "subtitle" || raiz == "blockquote" {
		p.style = estiloWord(raiz)
	}
	ds := d.propios.css(nombre)
	if auto := d.propios.auto("paragraph", attrLocal(se, "style-name")); auto != nil {
		for _, q := range leerCSS(CSSDeEstilo(cssDeODF(auto.Parrafo.Atributos), DeParrafo)) {
			ds = ponerCSS(ds, q[0], q[1])
		}
	}
	p.align = ""
	if v, ok := valorCSS(ds, "text-align"); ok {
		p.align = v
	}
	ds = slices.DeleteFunc(ds, func(q DeclaracionCSS) bool { return q[0] == "text-align" })
	p.css = cssJunto(sinLoDe(ds, EstilosPropios(nil).Declaraciones(raiz))) // esa ya la escribe su estilo
	fuera := d.parrafo
	d.parrafo = nombre
	defer func() { d.parrafo = fuera }()
	return d.readRuns(hasta, xrun{})
}

// tramoPropio es el tramo de un text:span con su letra: la de su estilo de carácter propio y la que lleva
// puesta y, si su párrafo la tiene, con la negrita o la cursiva que le quita.
func (d *odfDec) tramoPropio(se xml.StartElement, r xrun) xrun {
	if d.paginaW > 0 {
		return r.conLetraODP(d.look.resolver(attrLocal(se, "style-name")).texto)
	}
	r = applyODFStyle(r, d.styles[attrLocal(se, "style-name")])
	if nombre := d.propio(se, "text"); nombre != "" {
		r.propio, r.css = d.propios.ids[nombre], cssJunto(d.propios.css(nombre))
	}
	suelto := d.parrafo == "" && r.propio == ""
	if s := d.propios.comunDeWriter(se); s != nil && r.propio == "" {
		r = r.conComunODF(s.Texto.Atributos)
	}
	if auto := d.propios.auto("text", attrLocal(se, "style-name")); auto != nil {
		for _, q := range leerCSS(cssTramoODF(auto.Texto.Atributos, suelto)) {
			r.css = conDeclaracion(r.css, q[0], q[1])
		}
		r = r.ahuecarODF(auto.Texto.Atributos).conRayasODF(auto.Texto.Atributos)
	}
	if suelto {
		return r
	}
	info := d.styles[attrLocal(se, "style-name")]
	if info.sinB {
		r.css = conDeclaracion(r.css, "font-weight", "400")
	}
	if info.sinI {
		r.css = conDeclaracion(r.css, "font-style", "normal")
	}
	return r
}
