// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
)

// Los estilos propios (estilos_propios.go) en WordprocessingML: un w:style con w:customStyle="1"
// (§17.7.4.17) por cada uno, con lo que cambia frente al que lleva en basedOn, y en cada párrafo y
// tramo su w:pStyle o su w:rStyle y solo lo que dice aparte de él.

// Uno de siempre cambiado en el documento es el suyo de Word (Título 1 es «Heading1») con lo que cambia
// ya puesto. Normal no: en él se basan los demás, que en el editor no cambian con él, y en Word es
// «Texto independiente», que cuelga de Normal.

// finEstilosDocx cierra styles.xml: delante van los estilos propios.
const finEstilosDocx = `</w:styles>`

func (es EstilosPropios) deCaracter(id string) bool {
	e := es.De(id)
	return e != nil && e.Tipo == DeCaracter
}

// estiloWord es el styleId de uno de siempre.
func estiloWord(id string) string {
	switch id {
	case "title":
		return "Title"
	case "subtitle":
		return "Subtitle"
	case "blockquote":
		return "Quote"
	case "h1", "h2", "h3", "h4", "h5", "h6":
		return "Heading" + id[1:]
	}
	return "Normal"
}

// normalCambiado es el styleId con el que va Normal cuando el documento lo cambia.
const normalCambiado = "BodyText"

// idWord es [idWord] con los estilos de este documento.
func (es EstilosPropios) idWord(id string) string {
	if id == "p" && es.De(id) != nil {
		return normalCambiado
	}
	return idWord(id)
}

// idWord es el styleId de un estilo propio: el suyo, salvo que sea el de uno de siempre.
func idWord(id string) string {
	if slices.Contains(EstilosBase, id) {
		return estiloWord(id)
	}
	if deWord[strings.ToLower(id)] {
		return "Estilo" + id
	}
	return id
}

// neutro es el valor con el que un bloque quita lo que le daría su estilo; "" si no lo hay (una
// fuente o un tamaño: los dice cada tramo).
func neutro(prop string, titulo bool) string {
	switch prop {
	case "font-weight":
		if titulo {
			return "700"
		}
		return "400"
	case "font-style", "font-variant":
		return "normal"
	case "text-decoration", "text-transform", "border", "border-top", "border-right", "border-bottom", "border-left":
		return "none"
	case "text-align":
		return "left"
	case "break-after", "break-inside", "break-before":
		return "auto"
	case "orphans", "widows":
		return "2"
	case "letter-spacing", "margin-top", "margin-right", "margin-bottom", "margin-left", "text-indent":
		return "0"
	}
	return ""
}

// quitando son las declaraciones que faltan en ds de las de un estilo, con su valor neutro.
func quitando(ds, estilo []DeclaracionCSS, titulo bool) []DeclaracionCSS {
	var out []DeclaracionCSS
	for _, d := range estilo {
		if _, ok := valorCSS(ds, d[0]); ok {
			continue
		}
		if v := neutro(d[0], titulo); v != "" && !mismoCSS(d[0], v, d[1]) {
			out = append(out, DeclaracionCSS{d[0], v})
		}
	}
	return out
}

// resto es lo que un `style` dice aparte de su estilo propio: lo que cambia y lo que quita.
func (es EstilosPropios) resto(id, css string) string {
	ds, suyas := leerCSS(css), es.Declaraciones(id)
	return escribirCSS(append(sinLoDe(ds, suyas), quitando(ds, suyas, strings.HasPrefix(es.Raiz(id), "h"))...))
}

// conEstilo es el tramo con un estilo de carácter: lo que el estilo dice ya no lo dice él.
func (r xrun) conEstilo(es EstilosPropios, id string) xrun {
	r.propio = id
	for _, d := range es.Declaraciones(id) {
		switch d[0] {
		case "font-family":
			r.fuente, r.generica = "", ""
		case "font-size":
			r.tamPt = 0
		case "font-weight":
			r.b, r.sinB = false, false
		case "font-style":
			r.i, r.sinI = false, false
		case "text-decoration":
			r.u, r.strike, r.sinRaya = false, false, false
		case "text-transform":
			r.mayus, r.sinMayus = false, false
		case "font-variant":
			r.versalitas, r.sinVersalitas = false, false
		case "letter-spacing":
			r.espaciado, r.sinEspaciado = 0, false
		case "color":
			r.color = ""
		case "background-color":
			r.fondo = ""
		}
	}
	return r
}

// conAlternados son los tramos de un párrafo, con lo que hace falta decir de los que llevan un
// estilo de carácter: un interruptor que activan a la vez el estilo del párrafo y el del tramo se
// apaga en Word (§17.7.3), y en el editor no.
func (w *docxWriter) conAlternados(p xpara) []xrun {
	if !conEstiloPropio(p.runs) {
		return p.runs
	}
	bloque := w.letraDelEstilo(p)
	runs := slices.Clone(p.runs)
	for i := range runs {
		r := &runs[i]
		if r.propio == "" {
			continue
		}
		suyo := xrun{}.conCSS(escribirCSS(w.estilos.Declaraciones(r.propio)), false)
		for _, v := range []struct {
			tramo              *bool
			suyo, bloque, quit bool
		}{
			{&r.b, suyo.b, bloque.b, r.sinB},
			{&r.i, suyo.i, bloque.i, r.sinI},
			{&r.strike, suyo.strike, bloque.strike, r.sinRaya},
			{&r.mayus, suyo.mayus, bloque.mayus, r.sinMayus},
			{&r.versalitas, suyo.versalitas, bloque.versalitas, r.sinVersalitas},
		} {
			*v.tramo = *v.tramo || v.suyo && v.bloque && !v.quit
		}
	}
	return runs
}

// letraDelEstilo es la que da a su texto el estilo de un párrafo, propio o de siempre (docxStyles).
func (w *docxWriter) letraDelEstilo(p xpara) xrun {
	if p.propio == "" {
		return xrun{i: p.style == "Quote", b: p.style == "Title" || headingLevel(p.style) > 0}
	}
	r := xrun{}.conCSS(escribirCSS(w.estilos.Declaraciones(p.propio)), true)
	r.b = r.b || !r.sinB && strings.HasPrefix(w.estilos.Raiz(p.propio), "h")
	return r
}

func conEstiloPropio(runs []xrun) bool {
	return slices.ContainsFunc(runs, func(r xrun) bool { return r.propio != "" })
}

// deFabricaDocx es, en CSS, lo que docxStyles da a cada uno de siempre.
var deFabricaDocx = map[string]string{
	"title":      "font-weight: 700; font-size: 28pt; margin-bottom: 12pt",
	"subtitle":   "color: #475569; font-size: 14pt; margin-bottom: 7pt",
	"h1":         "font-weight: 700; font-size: 24pt; margin-top: 16.1pt; margin-bottom: 8.4pt",
	"h2":         "font-weight: 700; font-size: 18pt; margin-top: 14.95pt; margin-bottom: 6.3pt",
	"h3":         "font-weight: 700; font-size: 14pt; margin-top: 14.05pt; margin-bottom: 4.9pt",
	"h4":         "font-weight: 700; font-size: 12pt; margin-top: 12pt; margin-bottom: 4.2pt",
	"h5":         "font-weight: 700; font-size: 11pt; margin-top: 11.05pt; margin-bottom: 3.85pt",
	"h6":         "font-weight: 700; color: #475569; font-size: 10pt; margin-top: 10.2pt; margin-bottom: 3.55pt",
	"blockquote": "font-style: italic; color: #475569; margin-left: 36pt; margin-right: 36pt",
}

// formatoDocx es el w:pPr y el w:rPr que dicen unas declaraciones; en un título, con lo que lo hace
// serlo.
func formatoDocx(css string, parrafo, titulo bool, nivel string) string {
	var b strings.Builder
	if parrafo {
		medio, sangria := pPrDocx(css, "", false)
		r := leerReparto(estiloCSS(css))
		if titulo && r.siguiente == "" {
			r.siguiente = "avoid"
		}
		delante, detras := r.docx()
		p := delante + detras + medio + sangria
		if v, ok := valorCSS(leerCSS(css), "text-align"); ok && docxAlign(v) != "" {
			p += `<w:jc w:val="` + docxAlign(v) + `"/>`
		}
		if titulo {
			p += `<w:outlineLvl w:val="` + nivel + `"/>`
		}
		if p != "" {
			b.WriteString(`<w:pPr>` + p + `</w:pPr>`)
		}
	}
	if letra := rPrDocx(xrun{}.conCSS(css, parrafo), false); letra != "" {
		b.WriteString(`<w:rPr>` + letra + `</w:rPr>`)
	}
	return b.String()
}

// cambiadoDocx es el w:style de uno de siempre con lo que el documento le cambia.
func cambiadoDocx(e EstiloPropio, siguiente string) string {
	id, nombre := estiloWord(e.ID), estiloWord(e.ID)
	titulo, nivel := e.ID[0] == 'h', ""
	switch {
	case e.ID == "p":
		id, nombre = normalCambiado, "Body Text"
	case titulo:
		nombre, nivel = "heading "+e.ID[1:], strconv.Itoa(int(e.ID[1]-'1'))
	}
	ds := leerCSS(deFabricaDocx[e.ID])
	for _, d := range leerCSS(e.CSS) {
		ds = ponerCSS(ds, d[0], d[1])
	}
	return abreEstiloDocx(id) + `<w:name w:val="` + nombre + `"/><w:basedOn w:val="Normal"/>` + siguiente + `<w:qFormat/>` +
		formatoDocx(escribirCSS(ds), true, titulo, nivel) + `</w:style>`
}

func abreEstiloDocx(id string) string {
	return `<w:style w:type="paragraph" w:styleId="` + id + `">`
}

// piezasDocx es docxStyles partido: lo de delante, con Normal, y uno a uno los demás.
var piezasDocx = sync.OnceValues(func() (cabeza string, fijos []string) {
	partes := strings.SplitAfter(strings.TrimSuffix(docxStyles, finEstilosDocx), `</w:style>`)
	return partes[0], partes[1 : len(partes)-1]
})

// hojaDeEstilosDocx es styles.xml: los de siempre, los que el documento cambia con su cambio, y los
// propios.
func hojaDeEstilosDocx(es EstilosPropios) string {
	siguiente := func(e EstiloPropio) string {
		if e.Siguiente == "" {
			return ""
		}
		return `<w:next w:val="` + es.idWord(e.Siguiente) + `"/>`
	}
	cabeza, fijos := piezasDocx()
	var b strings.Builder
	b.WriteString(cabeza)
	for _, fijo := range fijos {
		i := slices.IndexFunc(es, func(e EstiloPropio) bool {
			return EsDeSiempre(e.ID) && e.ID != "p" && strings.HasPrefix(fijo, abreEstiloDocx(estiloWord(e.ID)))
		})
		if i >= 0 {
			fijo = cambiadoDocx(es[i], siguiente(es[i]))
		}
		b.WriteString(fijo)
	}
	if e := es.De("p"); e != nil {
		b.WriteString(cambiadoDocx(*e, siguiente(*e)))
	}
	return b.String() + estilosDocx(es) + finEstilosDocx
}

// estilosDocx son los w:style de los estilos propios.
func estilosDocx(es EstilosPropios) string {
	var b strings.Builder
	// Dos estilos con el mismo nombre son el mismo para Word, y estos son los suyos.
	nombres := map[string]bool{"normal": true, "body text": true, "title": true, "subtitle": true, "quote": true, "list paragraph": true}
	for n := range 9 {
		nombres["heading "+strconv.Itoa(n+1)] = true
	}
	for _, e := range es {
		if EsDeSiempre(e.ID) {
			continue // cambiadoDocx
		}
		nombre := e.Nombre
		for n := 2; nombres[strings.ToLower(nombre)]; n++ {
			nombre = e.Nombre + " (" + strconv.Itoa(n) + ")"
		}
		nombres[strings.ToLower(nombre)] = true
		tipo := "character"
		if e.Tipo == DeParrafo {
			tipo = "paragraph"
		}
		b.WriteString(`<w:style w:type="` + tipo + `" w:customStyle="1" w:styleId="` + idWord(e.ID) + `"><w:name w:val="` + xmlEscape(nombre) + `"/>`)
		if e.Base != "" {
			b.WriteString(`<w:basedOn w:val="` + es.idWord(e.Base) + `"/>`)
		}
		if e.Siguiente != "" {
			b.WriteString(`<w:next w:val="` + es.idWord(e.Siguiente) + `"/>`)
		}
		b.WriteString(`<w:qFormat/>` + formatoDocx(e.CSS, e.Tipo == DeParrafo, false, "") + `</w:style>`)
	}
	return b.String()
}

// ---- de vuelta: también los estilos propios de un fichero de Word ----

// docxPropios es lo que hace falta de los estilos propios de un fichero: los del autor llevan
// w:customStyle="1"; los demás son de Word, y lo que dan ya va escrito en cada párrafo.
type docxPropios struct {
	fabrica map[string]string       // styleId de uno de siempre cambiado por Docus -> su identificador
	orden   []string                // los styleId, en el orden del fichero
	ids     map[string]string       // styleId de un estilo propio -> su identificador en el editor
	usados  map[string]bool         // los que lleva algún párrafo o algún tramo
	leidos  map[string]*estiloLeido // lo que da cada uno, ya heredado
}

// estiloLeido es un estilo propio del fichero: su identificador, el de siempre en el que se basa y
// todo lo que da, con lo heredado.
type estiloLeido struct {
	id, raiz string
	css      []DeclaracionCSS
}

// dice es si el estilo propio con ese identificador del editor da la propiedad.
func (p docxPropios) dice(id, prop string) bool {
	for _, l := range p.leidos {
		if l.id == id {
			_, ok := valorCSS(l.css, prop)
			return ok
		}
	}
	return false
}

var reNoID = regexp.MustCompile(`[^A-Za-z0-9_-]+`)

// ponerIDsPropios da a cada estilo propio su identificador del editor: el del fichero, si vale.
func (h *docxHoja) ponerIDsPropios() {
	h.propios.usados, h.propios.leidos = map[string]bool{}, map[string]*estiloLeido{}
	h.propios.ids = idsPropios(h.propios.orden, func(id string) bool {
		e := h.estilos[id]
		return e.propio && (e.tipo == "paragraph" || e.tipo == "character") || h.propios.fabrica[id] != ""
	})
	maps.Copy(h.propios.ids, h.propios.fabrica)
}

// quitarFijosDocx separa de un styles.xml que escribió Docus los estilos propios y los de siempre que
// el documento cambia; ok es false si no lo escribió él, o ya no está como lo escribió.
func quitarFijosDocx(data string) (propios string, fabrica map[string]string, ok bool) {
	cabeza, fijos := piezasDocx()
	data, ok = strings.CutPrefix(data, cabeza)
	if !ok {
		return "", nil, false
	}
	var cambiados strings.Builder
	fabrica = map[string]string{}
	coge := func(id string) bool {
		if !strings.HasPrefix(data, abreEstiloDocx(id)) {
			return false
		}
		uno, resto, cierra := strings.Cut(data, `</w:style>`)
		if cierra {
			cambiados.WriteString(uno + `</w:style>`)
			data = resto
		}
		return cierra
	}
	for _, fijo := range fijos {
		if resto, igual := strings.CutPrefix(data, fijo); igual {
			data = resto
			continue
		}
		i := slices.IndexFunc(EstilosBase, func(id string) bool { return strings.HasPrefix(fijo, abreEstiloDocx(estiloWord(id))) })
		if i < 0 || !coge(estiloWord(EstilosBase[i])) {
			return "", nil, false
		}
		fabrica[estiloWord(EstilosBase[i])] = EstilosBase[i]
	}
	if coge(normalCambiado) {
		fabrica[normalCambiado] = "p"
	}
	return cambiados.String() + data, fabrica, true
}

// soloLoCambiado deja a los de siempre lo que el documento les cambia: lo demás es del editor, que no
// lo necesita escrito (ver parseDocxHoja).
func (h *docxHoja) soloLoCambiado() {
	traen := &docxHoja{estilos: map[string]*docxEstilo{}, defecto: map[string]string{}}
	traen.leerEstilos([]byte(docxStyles))
	for id := range h.propios.fabrica {
		e, de := h.estilos[id], traen.estilos[id]
		if de == nil {
			continue
		}
		igual(&e.r.b, de.r.b)
		igual(&e.r.i, de.r.i)
		igual(&e.r.color, de.r.color)
		if e.r.sz == de.r.sz {
			e.r.sz = 0
		}
		igual(&e.p.antes, de.p.antes)
		igual(&e.p.despues, de.p.despues)
		igual(&e.p.izq, de.p.izq)
		igual(&e.p.der, de.p.der)
		if e.r.b == nil && id != "Title" && de.r.b != nil {
			e.r.b = de.r.b // la negrita de un título, que es también la del editor
		}
	}
}

// igual quita v si vale lo mismo que w.
func igual[T comparable](v **T, w *T) {
	if *v != nil && w != nil && **v == *w {
		*v = nil
	}
}

// idsPropios da un identificador distinto a cada nombre de un fichero que sea de un estilo propio.
func idsPropios(orden []string, propio func(string) bool) map[string]string {
	ids, hay := map[string]string{}, map[string]bool{}
	for _, nombre := range orden {
		if !propio(nombre) {
			continue
		}
		id := reNoID.ReplaceAllString(nombre, "")
		id = id[:min(len(id), 56)]
		if id == "" || slices.Contains(EstilosBase, id) {
			id = "Estilo" + id
		}
		libre := id
		for n := 2; hay[libre]; n++ {
			libre = id + strconv.Itoa(n)
		}
		ids[nombre], hay[libre] = libre, true
	}
	return ids
}

// propio es el estilo propio del fichero con ese styleId; nil si no lo es, o es de otro tipo.
func (d *docxDec) propio(estilo, tipo string) *estiloLeido {
	h := d.h()
	id := h.propios.ids[estilo]
	if id == "" || h.estilos[estilo].tipo != tipo {
		return nil
	}
	h.propios.usados[estilo] = true
	if l := h.propios.leidos[estilo]; l != nil {
		return l
	}
	l := &estiloLeido{id: id}
	var css, de string
	if tipo == "character" {
		r := h.estiloR(estilo)
		de = DeCaracter
		css = h.cssTramo(r, docxRPr{}) + ";" + letraDocx(r, false)
		if r.color != nil && *r.color != "" {
			css += ";color:#" + *r.color
		}
	} else {
		l.raiz = d.raizDe(estilo)
		de = DeParrafo
		p, r := h.estiloP(estilo)
		pp := h.pDef
		pp.sobre(p)
		base := h.resolverR(docxRPr{}, r, docxRPr{}, docxRPr{})
		titulo := strings.HasPrefix(l.raiz, "h")
		css = d.cssParrafo(pp, base, base, false, titulo, false) + ";" + letraDocx(base, titulo)
		if a := cssAlign(docxJcToAlign(pp.jc)); a != "" {
			css += ";text-align:" + a
		}
		if h.propios.fabrica[estilo] != "" {
			css += ";" + apagadoDocx(r)
		}
	}
	l.css = EstilosPropios(nil).Declaraciones(l.raiz) // la letra de Título y Subtítulo
	for _, q := range leerCSS(CSSDeEstilo(css, de)) {
		l.css = ponerCSS(l.css, q[0], q[1])
	}
	h.propios.leidos[estilo] = l
	return l
}

// apagadoDocx es, en CSS, lo que uno de siempre cambiado quita de lo que trae.
func apagadoDocx(r docxRPr) string {
	var css docxCSS
	if r.b != nil && !*r.b {
		css.add("font-weight", "400")
	}
	if r.i != nil && !*r.i {
		css.add("font-style", "normal")
	}
	return css.String()
}

// estiloDeParrafo es el estilo semántico de un párrafo por su w:pStyle y, si es uno del autor, ese.
func (d *docxDec) estiloDeParrafo(id string) (string, *estiloLeido) {
	h := d.h()
	if id == "" {
		return d.styles[h.defecto["paragraph"]], nil
	}
	estilo, declarado := d.styles[id]
	if !declarado {
		estilo = docxStyleToBlock(id)
	}
	if h.exportado && !h.exportadoAntes && (id == "Title" || id == "Subtitle") && h.propios.fabrica[id] == "" {
		return id, nil // los de Docus; el Título de otro fichero es un título 1
	}
	propio := d.propio(id, "paragraph")
	if propio != nil && (propio.raiz == "title" || propio.raiz == "subtitle") {
		estilo = estiloWord(propio.raiz)
	}
	return estilo, propio
}

// raizDe es el estilo de siempre en el que acaba basándose uno propio.
func (d *docxDec) raizDe(estilo string) string {
	h := d.h()
	if id := h.propios.fabrica[estilo]; id != "" {
		return id
	}
	if h.exportado { // el Título y el Subtítulo de Docus; el Título de otro fichero es un título 1
		cur := estilo
		for range len(h.estilos) + 1 {
			e := h.estilos[cur]
			if e == nil || cur == "Title" || cur == "Subtitle" {
				break
			}
			cur = e.base
		}
		if cur == "Title" || cur == "Subtitle" {
			return strings.ToLower(cur)
		}
	}
	return raizDeBloque(d.styles[estilo])
}

// raizDeBloque es el estilo de siempre de un xpara.style.
func raizDeBloque(estilo string) string {
	switch n := headingLevel(estilo); {
	case n > 0:
		return "h" + strconv.Itoa(n)
	case estilo == "Quote":
		return "blockquote"
	}
	return "p"
}

// letraDocx es, en CSS, la letra que un estilo da a su texto y que en un tramo importado va en
// etiquetas (o en el tramo aunque sea del estilo). La negrita de un título ya la pone el editor.
func letraDocx(r docxRPr, titulo bool) string {
	si := func(b *bool) bool { return b != nil && *b }
	var css docxCSS
	switch {
	case !titulo && si(r.b):
		css.add("font-weight", "700")
	case titulo && r.b != nil && !*r.b:
		css.add("font-weight", "400")
	}
	if si(r.i) {
		css.add("font-style", "italic")
	}
	switch {
	case si(r.u) && si(r.strike):
		css.add("text-decoration", "underline line-through")
	case si(r.u):
		css.add("text-decoration", "underline")
	case si(r.strike):
		css.add("text-decoration", "line-through")
	}
	if si(r.caps) {
		css.add("text-transform", "uppercase")
	} else if si(r.smallCaps) {
		css.add("font-variant", "small-caps")
	}
	if r.espaciado != nil && *r.espaciado != 0 {
		css.add("letter-spacing", docxNum(*r.espaciado)+"pt")
	}
	return css.String()
}

// sinDeclaracion quita del tramo la declaración d, esté en su etiqueta o en su css, y dice si la
// tenía.
func (r *xrun) sinDeclaracion(d DeclaracionCSS) bool {
	quita := func(vs ...*bool) bool {
		for _, v := range vs {
			if !*v {
				return false
			}
		}
		for _, v := range vs {
			*v = false
		}
		return true
	}
	switch d[0] + ":" + d[1] {
	case "font-weight:700":
		return quita(&r.b)
	case "font-style:italic":
		return quita(&r.i)
	case "text-decoration:underline":
		return quita(&r.u)
	case "text-decoration:line-through":
		return quita(&r.strike)
	case "text-decoration:underline line-through":
		return quita(&r.u, &r.strike)
	}
	ds := strings.Split(r.css, ";")
	i := slices.Index(ds, d[0]+":"+d[1])
	if i < 0 {
		return false
	}
	r.css = strings.Join(slices.Delete(ds, i, i+1), ";")
	return true
}

// cssJunto escribe unas declaraciones como las demás del importador, sin blancos.
func cssJunto(ds []DeclaracionCSS) string {
	var css docxCSS
	for _, d := range ds {
		css.add(d[0], d[1])
	}
	return css.String()
}

// ponerPropio da al párrafo su estilo propio. La letra que el estilo da sube al bloque, que es donde
// la escribe el editor, y el tramo que no la lleva la quita; la raya no se puede quitar dentro de un
// bloque que la lleva, así que si falta en alguno se queda en los demás.
func (d *docxDec) ponerPropio(p *xpara, l *estiloLeido) {
	p.propio = l.id
	ds := leerCSS(p.css)
	for _, q := range l.css {
		if !deLetraEnTramos(q[0]) || q[0] == "font-weight" && q[1] == "400" {
			continue
		}
		runs := slices.Clone(p.runs)
		con, sin := 0, []*xrun{}
		for i := range runs {
			if r := &runs[i]; !esTextoCorriente(*r) || d.h().propios.dice(r.propio, q[0]) {
				continue
			} else if r.sinDeclaracion(q) {
				con++
			} else {
				sin = append(sin, r)
			}
		}
		if len(sin) > 0 && (con == 0 || q[0] == "text-decoration") {
			continue
		}
		for _, r := range sin {
			r.css = conDeclaracion(r.css, q[0], neutro(q[0], false))
		}
		p.runs, ds = runs, ponerCSS(ds, q[0], q[1])
	}
	if _, suyo := valorCSS(l.css, "margin-bottom"); p.list != "" && !suyo && d.h().exportado {
		// El espacio que la exportación quita a un elemento de lista (paraProps).
		ds = slices.DeleteFunc(ds, func(d DeclaracionCSS) bool { return d == DeclaracionCSS{"margin-bottom", "0"} })
	}
	p.css = cssJunto(ds)
}

// deLetraEnTramos son las propiedades que un tramo importado lleva aunque se las dé su estilo.
func deLetraEnTramos(prop string) bool {
	switch prop {
	case "font-weight", "font-style", "text-decoration", "text-transform", "font-variant", "letter-spacing":
		return true
	}
	return false
}

// ponerPropioDeTramo da al tramo su estilo de carácter, con lo que ese estilo dice en su `style`.
func (r *xrun) ponerPropioDeTramo(l *estiloLeido) {
	r.propio = l.id
	ds := leerCSS(r.css)
	for _, q := range l.css {
		if _, ya := valorCSS(ds, q[0]); !ya && deLetraEnTramos(q[0]) && r.sinDeclaracion(q) {
			ds = append(ds, q)
		}
	}
	r.css = cssJunto(ds)
}

// estilosPropios son las definiciones de los estilos del fichero que el documento usa, de aquellos
// en los que se basan y de los que Word enseña en su galería (w:qFormat).
func (d *docxDec) estilosPropios() EstilosPropios {
	h := d.h()
	quiere := map[string]bool{}
	pedir := func(id string) {
		for ; h.propios.ids[id] != "" && !quiere[id]; id = h.estilos[id].base {
			quiere[id] = true
		}
	}
	for _, id := range h.propios.orden {
		if h.propios.usados[id] {
			pedir(id)
		}
	}
	for _, id := range h.propios.orden {
		if e := h.estilos[id]; e.enGaleria && !e.oculto && len(quiere) < maxEstilos/2 {
			pedir(id)
		}
	}
	var out EstilosPropios
	for _, id := range h.propios.orden {
		if !quiere[id] || len(out) == maxEstilos {
			continue
		}
		e := h.estilos[id]
		l := d.propio(id, e.tipo)
		n := EstiloPropio{ID: l.id, Nombre: cmpOr(NombreDeEstilo(e.nombre), l.id), Tipo: DeCaracter, Base: l.raiz}
		if e.tipo == "paragraph" {
			n.Tipo = DeParrafo
		}
		base := EstilosPropios(nil).Declaraciones(l.raiz)
		if b := d.propio(e.base, e.tipo); b != nil && b.raiz == l.raiz {
			n.Base, base = b.id, b.css
		}
		if h.propios.fabrica[id] != "" {
			n.Nombre, n.Base = l.id, ""
		}
		n.CSS = escribirCSS(append(sinLoDe(l.css, base), quitando(l.css, base, strings.HasPrefix(l.raiz, "h"))...))
		if s := h.estilos[e.siguiente]; s != nil && e.siguiente != id {
			n.Siguiente = cmpOr(h.propios.ids[e.siguiente], raizDeBloque(d.styles[e.siguiente]))
		} else if h.exportado && e.siguiente != "" {
			n.Siguiente = baseDeWord(e.siguiente)
		}
		out = append(out, n)
	}
	return out.enOrden()
}

// baseDeWord es lo inverso de estiloWord.
func baseDeWord(id string) string {
	if id == "Title" || id == "Subtitle" {
		return strings.ToLower(id)
	}
	return raizDeBloque(id)
}
