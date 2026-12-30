// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"encoding/xml"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/office/numeracion"
)

// Las hojas (hojas.go) en un .odt. Cada una es una página maestra (§16.9 de ODF 1.3) con su disposición
// de página, y la aplica el estilo del primer párrafo, o de la primera tabla, con
// style:master-page-name; el comienzo de la numeración va a su lado, en style:page-number.
//
// ODF no tiene «empieza en página impar»: eso va en el nombre de la página maestra, que es de donde
// vuelve, y otro programa la empieza en la página siguiente (si la numeración vuelve a empezar en un
// número impar o par, LibreOffice ya deja en blanco la que haga falta).

// hojaODF es la que está por empezar: la aplica lo primero que se escriba en ella. Con salto es una
// página más de la misma.
type hojaODF struct {
	maestra, numero string
	salto           bool
}

// atributos son los del estilo que la empieza; "" si no hay nada que empezar.
func (h hojaODF) atributos() (estilo, propiedades string) {
	switch {
	case h.maestra == "" && h.salto:
		return "", ` fo:break-before="page"`
	case h.maestra == "":
		return "", ""
	}
	return ` style:master-page-name="` + h.maestra + `"`, ` style:page-number="` + h.numero + `"`
}

var reMaestraODF = regexp.MustCompile(`^Seccion\d+(impar|par)$`)

// maestraODF es el nombre de la página maestra de la hoja k.
func maestraODF(k int, salto string) string {
	if k == 0 {
		return "Standard"
	}
	n := "Seccion" + strconv.Itoa(k+1)
	if salto == saltoImpar || salto == saltoPar {
		n += salto
	}
	return n
}

// empezarHoja deja la hoja k para lo próximo que se escriba. A la primera solo le hace falta si no
// empieza a contar en el uno.
func (w *odtWriter) empezarHoja(doc *xdoc, k int) {
	w.anchoTexto = doc.hojas[k].papel().anchoTexto()
	w.vacia = true
	w.lineas = doc.lineasODF(k)
	desde := doc.comienzoDe(k)
	if k == 0 && (desde < 0 || desde == 1) {
		return
	}
	w.hoja = hojaODF{maestra: maestraODF(k, doc.hojas[k].salto), numero: "auto"}
	if desde >= 0 {
		w.hoja.numero = strconv.Itoa(desde)
	}
}

// acabarHoja le pone un párrafo a la hoja que no tiene nada.
func (w *odtWriter) acabarHoja() {
	if w.vacia {
		w.block(xpara{})
	}
}

// saltoDePagina deja un salto de página para lo próximo que se escriba. Dos seguidos llevan entre medias
// un párrafo que no ocupa, que al volver se quita, y lo mismo uno sin nada delante.
func (w *odtWriter) saltoDePagina() {
	w.closeList()
	if w.hoja.salto || w.vacia {
		w.anclar()
	}
	w.hoja.salto = true
}

// acabarSaltos escribe el último salto, si no lleva nada detrás.
func (w *odtWriter) acabarSaltos() {
	w.closeList()
	if w.hoja.salto {
		w.anclar()
	}
}

// estiloQueEmpieza es el estilo de párrafo nombre con la hoja que está por empezar, si la hay.
func (w *odtWriter) estiloQueEmpieza(nombre string) string {
	w.vacia = false
	estilo, propiedades := w.hoja.atributos()
	propiedades += w.lineas.toma
	w.lineas.toma = ""
	if propiedades == "" {
		return nombre
	}
	w.hoja = hojaODF{}
	d, ok := w.defs[nombre]
	if !ok { // uno común: cuelga de él
		d.padre = ` style:parent-style-name="` + nombre + `"`
	}
	w.nP++
	nuevo := "P" + strconv.Itoa(w.nP)
	w.styles.WriteString(`<style:style style:name="` + nuevo + `" style:family="paragraph"` + d.padre + estilo + `>` +
		d.propiedades(propiedades) + d.texto + `</style:style>`)
	return nuevo
}

// defParrafoODF es lo que dice un estilo automático de párrafo.
type defParrafoODF struct{ padre, parrafo, paradas, texto string }

// propiedades es su style:paragraph-properties, con otras de más.
func (d defParrafoODF) propiedades(mas string) string {
	abre := `<style:paragraph-properties ` + strings.TrimSpace(d.parrafo+mas)
	if d.paradas == "" {
		return abre + `/>`
	}
	return abre + `>` + d.paradas + `</style:paragraph-properties>`
}

// tablaQueEmpieza es el atributo de estilo de una tabla corriente: lo lleva la que tiene propiedades suyas
// y la que empieza hoja.
func (w *odtWriter) tablaQueEmpieza(suyas string) string {
	w.vacia = false
	estilo, propiedades := w.hoja.atributos()
	if propiedades == "" {
		return w.estiloODF("table", "Tabla.", suyas)
	}
	propiedades += suyas
	nombre := "Tabla" + w.hoja.maestra
	if w.hoja.maestra == "" {
		w.nP++
		nombre += strconv.Itoa(w.nP)
	}
	w.hoja = hojaODF{}
	w.styles.WriteString(`<style:style style:name="` + nombre + `" style:family="table"` + estilo + `><style:table-properties` + propiedades + `/></style:style>`)
	return ` table:style-name="` + nombre + `"`
}

// ptPx son unos px en puntos: exactos, para que vuelvan los mismos.
func ptPx(px float64) string {
	return strconv.FormatFloat(math.Round(px*7500)/10000, 'f', -1, 64) + "pt"
}

// altoBanda es lo que ocupa un encabezado o un pie en su margen, y aireBanda, lo que lo separa del texto:
// en ODF van DENTRO de la página, y su margen es lo que queda.
const (
	altoBanda = 24.0
	aireBanda = 10.0
)

// paginasMaestrasODF son las disposiciones y las páginas maestras de las hojas de un documento.
func paginasMaestrasODF(doc *xdoc, w *odtWriter) (disposiciones, maestras string) {
	var ds, ms strings.Builder
	pares, pieza := doc.conPares(), piezaDe(doc.blocks)
	for k := range doc.hojas {
		h := &doc.hojas[k]
		id := "pm" + strconv.Itoa(k+1)
		var bandas [2]string
		for clase := range bandas {
			bandas[clase] = w.bandasODF(doc, k, clase, pares)
		}
		p := h.papel()
		m := p.margenes
		estilos := [2]string{`<style:header-style/>`, `<style:footer-style/>`}
		for clase, lado := range [2]int{clEncabezado: 0, clPie: 2} {
			if bandas[clase] == "" {
				continue
			}
			caja := min(altoBanda+aireBanda, m[lado])
			alto := math.Round(caja * altoBanda / (altoBanda + aireBanda))
			m[lado] -= caja
			tipo, junto := "header", "bottom"
			if clase == clPie {
				tipo, junto = "footer", "top"
			}
			estilos[clase] = `<style:` + tipo + `-style><style:header-footer-properties fo:min-height="` + ptPx(alto) + `" fo:margin-` + junto + `="` + ptPx(caja-alto) + `"/></style:` + tipo + `-style>`
		}
		orientacion, color := "", ""
		if p.ancho > p.alto {
			orientacion = ` style:print-orientation="landscape"`
		}
		if c := doc.hojas[0].papel().color; c != "" {
			color = ` fo:background-color="#` + strings.ToLower(c) + `"`
		}
		ancho, alto, lados := ptPx(p.ancho), ptPx(p.alto), [4]string{ptPx(m[0]), ptPx(m[1]), ptPx(m[2]), ptPx(m[3])}
		if k == 0 && pieza != nil { // la de una hoja de etiquetas, como la dice el fabricante
			ancho, alto = cmMM(pieza.PapelAncho), cmMM(pieza.PapelAlto)
			for i, mm := range pieza.Margenes() {
				if m[i] == p.margenes[i] {
					lados[i] = cmMM(mm)
				}
			}
		}
		ds.WriteString(`<style:page-layout style:name="` + id + `"><style:page-layout-properties fo:page-width="` + ancho + `" fo:page-height="` + alto + `"` + orientacion +
			` fo:margin-top="` + lados[0] + `" fo:margin-bottom="` + lados[2] + `" fo:margin-left="` + lados[3] + `" fo:margin-right="` + lados[1] + `"` + color +
			` style:num-format="` + formatosODF[doc.numeroDe(k).Formato] + `"/>` + estilos[0] + estilos[1] + `</style:page-layout>`)
		ms.WriteString(`<style:master-page style:name="` + maestraODF(k, h.salto) + `" style:page-layout-name="` + id + `">` + bandas[0] + bandas[1] + `</style:master-page>`)
	}
	return ds.String(), ms.String()
}

// bandasODF son el encabezado o el pie de la hoja k: el de las impares, el de las pares y el de la primera
// página, en el orden del esquema. LibreOffice tiene un solo «igual en la primera página» para los dos.
func (w *odtWriter) bandasODF(doc *xdoc, k, clase int, pares bool) string {
	h := &doc.hojas[k]
	tag := [2]string{clEncabezado: "header", clPie: "footer"}[clase]
	normal := doc.regionDe(k, clase, false, false)
	par := doc.regionDe(k, clase, false, true)
	primera := doc.regionDe(k, clase, true, primeraPar(h.salto, doc.comienzoDe(k)))
	titulo := (h.distinta[clEncabezado] || h.distinta[clPie]) && (primera != normal || h.distinta[clase])
	if normal == nil && par == nil && primera == nil {
		return ""
	}
	out := w.bandaODF(tag, normal)
	if pares && par != normal {
		out += w.bandaODF(tag+"-left", par)
	}
	if titulo || normal != nil && (h.distinta[clEncabezado] || h.distinta[clPie]) {
		out += w.bandaODF(tag+"-first", primera)
	}
	return out
}

func (w *odtWriter) bandaODF(tag string, p *xpara) string {
	if p == nil || len(p.runs) == 0 {
		return `<style:` + tag + `><text:p/></style:` + tag + `>`
	}
	var b strings.Builder
	runs := slices.Clone(p.runs)
	for i := range runs {
		runs[i].track = nil // las revisiones viven en el cuerpo, no en styles.xml
	}
	w.runs(&b, runs)
	return `<style:` + tag + `><text:p>` + b.String() + `</text:p></style:` + tag + `>`
}

// ---- importación ----

// paginaMaestra es una página maestra de styles.xml.
type paginaMaestra struct {
	Nombre      string `xml:"name,attr"`
	Disposicion string `xml:"page-layout-name,attr"`
	Sigue       string `xml:"next-style-name,attr"`
	bandas      [2][3]*bandaLeida
	pagina      *disposicionODF
	Header      *bandaLeida `xml:"header"`
	HeaderLeft  *bandaLeida `xml:"header-left"`
	HeaderFirst *bandaLeida `xml:"header-first"`
	Footer      *bandaLeida `xml:"footer"`
	FooterLeft  *bandaLeida `xml:"footer-left"`
	FooterFirst *bandaLeida `xml:"footer-first"`
}

// bandaLeida es un encabezado o un pie. Uno que no se enseña es como si no estuviera.
type bandaLeida struct {
	Enseña string `xml:"display,attr"`
	Dentro string `xml:",innerxml"`
}

type bandaODF struct {
	Props struct {
		Alto   string `xml:"height,attr"`
		Minimo string `xml:"min-height,attr"`
		Arriba string `xml:"margin-top,attr"`
		Abajo  string `xml:"margin-bottom,attr"`
	} `xml:"header-footer-properties"`
}

// disposicionODF es un style:page-layout.
type disposicionODF struct {
	Nombre string `xml:"name,attr"`
	Props  struct {
		odfColumnas
		Ancho     string `xml:"page-width,attr"`
		Alto      string `xml:"page-height,attr"`
		Margen    string `xml:"margin,attr"`
		Arriba    string `xml:"margin-top,attr"`
		Derecha   string `xml:"margin-right,attr"`
		Abajo     string `xml:"margin-bottom,attr"`
		Izquierda string `xml:"margin-left,attr"`
		Formato   string `xml:"num-format,attr"`
		Fondo     string `xml:"background-color,attr"`
	} `xml:"page-layout-properties"`
	Encabezado bandaODF `xml:"header-style"`
	Pie        bandaODF `xml:"footer-style"`
}

// hojasODF lleva las hojas del cuerpo que se lee.
type hojasODF struct {
	maestras map[string]*paginaMaestra
	comunes  map[string]estiloComunODF
	estilos  map[string]odfStyleInfo // los automáticos de styles.xml, para sus encabezados
	files    map[string][]byte
	leidas   []hojaAplicada
	lineas   numeracion.Lineas // la numeración de los renglones, que es de todo el documento
	empezado bool              // ya se ha leído algo del cuerpo
	guiones  guionesODF        // si divide las palabras (guiones_ficheros.go)
	idioma   string            // el del texto, si las divide
}

// hojaAplicada es una hoja: la página maestra con la que empieza y desde qué número.
type hojaAplicada struct {
	maestra *paginaMaestra
	desde   int
	linea   int  // el número con el que empieza la cuenta de los renglones; 0, no lo dice
	contada bool // ya se ha leído un párrafo con números
	sin     bool // ninguno los lleva
}

type estiloComunODF struct {
	Nombre  string  `xml:"name,attr"`
	Padre   string  `xml:"parent-style-name,attr"`
	Maestra *string `xml:"master-page-name,attr"`
	Props   struct {
		Salto string `xml:"break-before,attr"`
	} `xml:"paragraph-properties"`
}

func leerHojasODF(files map[string][]byte) *hojasODF {
	h := &hojasODF{maestras: map[string]*paginaMaestra{}, comunes: map[string]estiloComunODF{}, files: files, leidas: []hojaAplicada{{desde: -1}}}
	var doc struct {
		Comunes  []estiloComunODF `xml:"styles>style"`
		Paginas  []disposicionODF `xml:"automatic-styles>page-layout"`
		Maestras []paginaMaestra  `xml:"master-styles>master-page"`
		Lineas   *lineasODF       `xml:"styles>linenumbering-configuration"`
	}
	styles := files["styles.xml"]
	if len(styles) == 0 || xml.Unmarshal(styles, &doc) != nil {
		return h
	}
	h.estilos = parseODFStyles(styles)
	h.lineas = doc.Lineas.leer()
	for _, e := range doc.Comunes {
		h.comunes[e.Nombre] = e
	}
	paginas := map[string]*disposicionODF{}
	for i := range doc.Paginas {
		paginas[doc.Paginas[i].Nombre] = &doc.Paginas[i]
	}
	for i := range doc.Maestras {
		m := &doc.Maestras[i]
		m.pagina = paginas[m.Disposicion]
		if m.pagina == nil {
			m.pagina = &disposicionODF{}
		}
		m.bandas = [2][3]*bandaLeida{{m.Header, m.HeaderFirst, m.HeaderLeft}, {m.Footer, m.FooterFirst, m.FooterLeft}}
		for c := range m.bandas {
			for v, b := range m.bandas[c] {
				if b != nil && b.Enseña == "false" {
					m.bandas[c][v] = nil
				}
			}
			if m.bandas[c][varNormal] == nil { // sin encabezado no lo hay en ninguna
				m.bandas[c] = [3]*bandaLeida{}
			}
		}
		h.maestras[m.Nombre] = m
	}
	if len(doc.Maestras) > 0 {
		h.leidas[0].maestra = &doc.Maestras[0]
		if m := h.maestras["Standard"]; m != nil {
			h.leidas[0].maestra = m
		}
	}
	return h
}

// maestraDe es la página maestra que aplica un estilo de párrafo o de tabla, suya o de la que cuelga.
func (h *hojasODF) maestraDe(info odfStyleInfo, estilo string) *paginaMaestra {
	if info.maestra != nil {
		return h.maestras[*info.maestra]
	}
	if info.padre != "" {
		estilo = info.padre
	}
	for range 20 { // sin ciclos
		c, ok := h.comunes[estilo]
		if !ok {
			return nil
		}
		if c.Maestra != nil {
			return h.maestras[*c.Maestra]
		}
		estilo = c.Padre
	}
	return nil
}

// salta dice si un estilo de párrafo o de tabla empieza página, por él o por el que cuelga: un título
// de Writer, por ejemplo, que siempre va en una nueva.
func (h *hojasODF) salta(info odfStyleInfo, estilo string) bool {
	if info.salto != "" {
		return info.salto == "page"
	}
	estilo = cmpOr(info.padre, estilo)
	for range 20 { // sin ciclos
		c, ok := h.comunes[estilo]
		if !ok {
			return false
		}
		if c.Props.Salto != "" {
			return c.Props.Salto == "page"
		}
		estilo = c.Padre
	}
	return false
}

// tras es la página maestra de las páginas que siguen a la primera de m; nil si es ella misma. Las que
// se alternan (una para las derechas y otra para las izquierdas) no cuentan.
func (h *hojasODF) tras(m *paginaMaestra) *paginaMaestra {
	if m == nil || m.Sigue == "" || m.Sigue == m.Nombre {
		return nil
	}
	if s := h.maestras[m.Sigue]; s != nil && s.Sigue != m.Nombre {
		return s
	}
	return nil
}

func mismoPapelODF(a, b *paginaMaestra) bool {
	pa, pb := a.papel(), b.papel()
	return math.Abs(pa.ancho-pb.ancho) < 1 && math.Abs(pa.alto-pb.alto) < 1
}

// empiezaHoja mira si un párrafo o una tabla del cuerpo empieza una hoja, y da su marca. Lo que aplica el
// primero es la primera.
func (d *odfDec) empiezaHoja(t xml.StartElement) []xblock {
	h := d.hojas
	if h == nil || d.enCelda {
		return nil
	}
	nombre := attrLocal(t, "style-name")
	info := d.styles[nombre]
	primera := !h.empezado
	h.empezado = true
	m, salta := h.maestraDe(info, nombre), h.salta(info, nombre)
	if m == nil && !primera && salta {
		// Un salto corriente detrás de una página suelta («Primera página», una apaisada): lo que sigue
		// va en la que ella dice.
		if s := h.tras(h.leidas[len(h.leidas)-1].maestra); s != nil && !mismoPapelODF(h.leidas[len(h.leidas)-1].maestra, s) {
			m = s
		}
	}
	tras := d.trasSalto
	d.trasSalto = false
	if m == nil {
		if salta && !primera && !tras {
			return []xblock{{pagina: true}}
		}
		return nil
	}
	hoja := hojaAplicada{maestra: m, desde: -1}
	if n, err := strconv.Atoi(info.numero); err == nil && n >= 0 && n <= maxDesde {
		hoja.desde = n
	}
	if primera {
		h.leidas[0] = hoja
		return nil
	}
	h.leidas = append(h.leidas, hoja)
	return []xblock{{hoja: len(h.leidas) - 1}}
}

// papel es el de una página maestra, con el sitio del encabezado y del pie en sus márgenes.
func (m *paginaMaestra) papel() *xpagina {
	p := paginaSerie()
	if m == nil {
		return p
	}
	props := &m.pagina.Props
	if a, l := longitudPx(props.Ancho), longitudPx(props.Alto); a > 0 && l > 0 {
		p.ancho, p.alto = a, l
	}
	for i, v := range []string{props.Arriba, props.Derecha, props.Abajo, props.Izquierda} {
		if v = cmpOr(v, props.Margen); v != "" {
			p.margenes[i] = longitudPx(v)
		}
	}
	const renglon = 18 // el alto que se da a una banda que crece con lo que lleva
	for clase, b := range [2]*bandaODF{clEncabezado: &m.pagina.Encabezado, clPie: &m.pagina.Pie} {
		if m.bandas[clase][varNormal] == nil {
			continue
		}
		alto := max(longitudPx(b.Props.Alto), longitudPx(b.Props.Minimo))
		if alto == 0 {
			alto = renglon
		}
		if clase == clEncabezado {
			p.margenes[0] += alto + longitudPx(b.Props.Abajo)
		} else {
			p.margenes[2] += alto + longitudPx(b.Props.Arriba)
		}
	}
	for i, v := range p.margenes {
		p.margenes[i] = math.Round(v*10) / 10
	}
	return p
}

// salto es cómo empieza la hoja, que en ODF solo lo dice el nombre que le pone la exportación.
func (m *paginaMaestra) salto() string {
	if m != nil {
		if s := reMaestraODF.FindStringSubmatch(m.Nombre); s != nil {
			return s[1]
		}
	}
	return saltoPagina
}

// leida es la hoja k con lo que sale en sus páginas.
func (h *hojasODF) leida(k int, cache map[claveBandaODF]string) hojaLeida {
	a := h.leidas[k]
	m := a.maestra
	out := hojaLeida{salto: m.salto(), desde: a.desde, pares: true, texto: func(int, int, int) string { return "" }}
	p := m.papel()
	p.lineas = h.lineasDe(k)
	out.medidas = p.medidas()
	if m == nil {
		return out
	}
	resto := m
	if s := h.tras(m); s != nil && mismoPapelODF(m, s) {
		resto, out.titulo = s, true
	} else {
		out.titulo = m.bandas[clEncabezado][varPrimera] != nil || m.bandas[clPie][varPrimera] != nil
	}
	par := primeraPar(out.salto, out.desde)
	out.texto = func(clase, variante, desde int) string {
		de, banda := resto, (*bandaLeida)(nil)
		switch variante {
		case varPrimera:
			if de = m; resto == m {
				banda = m.bandas[clase][varPrimera]
			}
			if banda == nil && par {
				banda = de.bandas[clase][varPares]
			}
		case varPares:
			banda = de.bandas[clase][varPares]
		}
		if banda == nil {
			banda = de.bandas[clase][varNormal]
		}
		if banda == nil {
			return ""
		}
		c := claveBandaODF{banda, desde}
		if _, ok := cache[c]; !ok {
			cache[c] = h.textoDe(de, banda, desde)
		}
		return cache[c]
	}
	return out
}

type claveBandaODF struct {
	banda *bandaLeida
	desde int
}

// textoDe es el HTML en línea de un encabezado o un pie.
func (h *hojasODF) textoDe(m *paginaMaestra, b *bandaLeida, desde int) string {
	d := &odfDec{
		dec: xml.NewDecoder(strings.NewReader(`<banda>` + b.Dentro + `</banda>`)), styles: h.estilos, files: h.files, doc: true,
		numero: numeracion.Pagina{Formato: formatoDeODF(m.pagina.Props.Formato), Desde: desde},
	}
	if _, err := d.dec.Token(); err != nil {
		return ""
	}
	return textoEnLinea(d.readTextBlocks("banda", "", 0))
}

// formatoDeODF es el formato de un style:num-format; lo que el editor no tiene son cifras.
func formatoDeODF(f string) string {
	switch f {
	case formatosODF["lower-roman"]:
		return "lower-roman"
	case formatosODF["upper-roman"]:
		return "upper-roman"
	}
	return "decimal"
}

// cuerpo pone en su sitio las hojas de los bloques que se han leído: las columnas de cada página, las
// marcas y sus encabezados y pies.
func (h *hojasODF) cuerpo(blocks []xblock, p *presupuesto) []xblock {
	out := make([]xblock, 0, len(blocks)+2)
	for k, hay := 0, blocks; k < len(h.leidas); k++ {
		n := slices.IndexFunc(hay, func(b xblock) bool { return b.hoja > k })
		if n < 0 {
			n = len(hay)
		}
		cols := 1
		if m := h.leidas[k].maestra; m != nil {
			cols = m.pagina.Props.n()
		}
		out = append(out, enColumnas(hay[:n:n], cols)...)
		if n < len(hay) {
			out = append(out, hay[n])
			n++
		}
		hay = hay[n:]
	}
	out = encajarSecciones(out)
	hojas := make([]hojaLeida, len(h.leidas))
	cache := map[claveBandaODF]string{}
	for k := range hojas {
		hojas[k] = h.leida(k, cache)
	}
	return ponerHojas(out, hojas, p)
}

// capaPagina es la página de la primera hoja y el color del papel; "" si el fichero no los dice.
func (h *hojasODF) capaPagina() string {
	m := h.leidas[0].maestra
	if m == nil || m.pagina.Props.Ancho == "" {
		return ""
	}
	p := m.papel()
	p.lineas = h.lineasDe(0)
	out := `<div data-sytue-page=""` + p.medidas()
	if c := normalizeColor(m.pagina.Props.Fondo); c != "" && c != "FFFFFF" {
		out += ` data-color="#` + c + `"`
	}
	return out + atributosIdioma(h.idioma, h.guiones.alguno) + ` contenteditable="false" aria-hidden="true"></div>`
}
