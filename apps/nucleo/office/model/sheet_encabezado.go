// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"cmp"
	"encoding/xml"
	"slices"
	"strconv"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
	"git.sytue.eu/sytue/one/apps/nucleo/formula/analisis"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/pdfdoc"
)

// El encabezado y el pie de una hoja (`print.headerFooter`) en el papel, en .xlsx y en .ods. Lo que
// dice cada zona, en analisis/encabezado.go.

// --- PDF ---

// marginales son los de una hoja con encabezado o pie propios; nil si lleva los de serie.
func (l *libroImpreso) marginales(e *analisis.EncabezadoHoja, hoja string) pdfdoc.Marginales {
	if e == nil {
		return nil
	}
	op := l.doc.Opciones()
	idioma, _ := i18n.FromTag(l.idioma)
	return func(n, total int, inicio bool) (cabecera, pie pdfdoc.Marginal) {
		datos := analisis.DatosDePagina{
			Pagina: n, Paginas: total, Libro: op.Titulo, Hoja: hoja,
			Fecha: i18n.FormatDate(idioma, op.Fecha), Hora: i18n.FormatTime(idioma, op.Fecha),
		}
		marginal := func(z analisis.Zonas) (out pdfdoc.Marginal) {
			for i, s := range z {
				for _, t := range analisis.LeerZona(s) {
					out[i] = append(out[i], pdfdoc.TextoMarginal{
						Fragmento: pdfdoc.Fragmento{
							Texto: t.Valor(datos), Negrita: t.Negrita, Cursiva: t.Cursiva, Subrayado: t.Subrayado, Tachado: t.Tachado, Color: t.Color,
						},
						Tam: float64(cmp.Or(t.Tam, analisis.TamZona)),
					})
				}
			}
			return out
		}
		p := e.De(n, inicio)
		return marginal(p.Header), marginal(p.Footer)
	}
}

// --- Excel ---

// encabezadoXlsx es el `headerFooter` de la hoja (ECMA-376 §18.3.1.46); "" si lleva los de serie.
func (p *impresionHoja) encabezadoXlsx() string {
	if p == nil || p.HeaderFooter == nil {
		return ""
	}
	e := p.HeaderFooter
	x := `<headerFooter`
	if e.Even != nil {
		x += ` differentOddEven="1"`
	}
	if e.First != nil {
		x += ` differentFirst="1"`
	}
	x += ` scaleWithDoc="0">` // aquí no encoge con la hoja
	parte := func(tag string, z analisis.Zonas) {
		var b strings.Builder
		for i, s := range z {
			if s != "" {
				b.WriteString("&" + "LCR"[i:i+1] + s)
			}
		}
		// Aunque esté en blanco: así, al volver, no lleva los de serie.
		x += `<` + tag + `>` + xmlEscape(b.String()) + `</` + tag + `>`
	}
	par := func(prefijo string, c analisis.CabeceraPie) {
		parte(prefijo+"Header", c.Header)
		parte(prefijo+"Footer", c.Footer)
	}
	par("odd", e.CabeceraPie)
	if e.Even != nil {
		par("even", *e.Even)
	}
	if e.First != nil {
		par("first", *e.First)
	}
	return x + `</headerFooter>`
}

func encabezadoDeXlsx(dec *xml.Decoder, se xml.StartElement) *analisis.EncabezadoHoja {
	var x struct {
		Pares       string  `xml:"differentOddEven,attr"`
		Primera     string  `xml:"differentFirst,attr"`
		OddHeader   *string `xml:"oddHeader"`
		OddFooter   *string `xml:"oddFooter"`
		EvenHeader  string  `xml:"evenHeader"`
		EvenFooter  string  `xml:"evenFooter"`
		FirstHeader string  `xml:"firstHeader"`
		FirstFooter string  `xml:"firstFooter"`
	}
	if dec.DecodeElement(&x, &se) != nil {
		return nil
	}
	si := func(s string) bool { return s == "1" || s == "true" }
	texto := func(s *string) string {
		if s == nil {
			return ""
		}
		return *s
	}
	e := &analisis.EncabezadoHoja{CabeceraPie: analisis.CabeceraPie{Header: zonasDeXlsx(texto(x.OddHeader)), Footer: zonasDeXlsx(texto(x.OddFooter))}}
	if si(x.Primera) {
		e.First = &analisis.CabeceraPie{Header: zonasDeXlsx(x.FirstHeader), Footer: zonasDeXlsx(x.FirstFooter)}
	}
	if si(x.Pares) {
		e.Even = &analisis.CabeceraPie{Header: zonasDeXlsx(x.EvenHeader), Footer: zonasDeXlsx(x.EvenFooter)}
	}
	if x.OddHeader == nil && x.OddFooter == nil && e.First == nil && e.Even == nil {
		return nil // un elemento sin nada dentro no dice que vaya en blanco
	}
	return e.Sano()
}

// zonasDeXlsx reparte un encabezado por sus &L, &C y &R. Lo que va delante del primero, al centro.
func zonasDeXlsx(s string) (out analisis.Zonas) {
	zona := 1
	for s != "" {
		i := strings.IndexByte(s, '&')
		if i < 0 || i+1 == len(s) {
			out[zona] += s
			break
		}
		out[zona] += s[:i]
		n := i + 2
		if z := strings.IndexByte("LCR", s[i+1]); z >= 0 {
			zona = z
		} else {
			if s[i+1] == '"' { // el nombre de una fuente puede llevar de todo
				if j := strings.IndexByte(s[n:], '"'); j >= 0 {
					n += j + 1
				}
			}
			out[zona] += s[i:n]
		}
		s = s[n:]
	}
	return out
}

// --- ODF ---

// bordeMarginalMm es lo que se separan del borde del papel, los 0,3 pulgadas de Excel.
const bordeMarginalMm = 7.6

// disenoMarginales reparte los márgenes de arriba y de abajo entre el del papel y el alto del
// encabezado y del pie, que en ODF van aparte.
func disenoMarginales(m [4]float64, mm func(float64) string) (arriba, abajo float64, estilos string) {
	arriba, abajo = min(m[0], bordeMarginalMm), min(m[2], bordeMarginalMm)
	alto := func(tag, lado string, v float64) string {
		return `<style:` + tag + `-style><style:header-footer-properties fo:min-height="` + mm(v) + `" fo:margin-left="0mm" fo:margin-right="0mm" fo:margin-` + lado + `="0mm"/></style:` + tag + `-style>`
	}
	return arriba, abajo, alto("header", "bottom", m[0]-arriba) + alto("footer", "top", m[2]-abajo)
}

// marginalesODS son los `style:header` y `style:footer` de una página maestra (ODF 1.3 §16.10).
func (o *odsStyles) marginalesODS(e *analisis.EncabezadoHoja) string {
	if e == nil {
		return ""
	}
	var b strings.Builder
	parte := func(tag string, z analisis.Zonas) {
		b.WriteString(`<style:` + tag + `>`)
		for i, zona := range [3]string{"left", "center", "right"} {
			b.WriteString(`<style:region-` + zona + `>` + o.zonaODS(z[i]) + `</style:region-` + zona + `>`)
		}
		b.WriteString(`</style:` + tag + `>`)
	}
	grupo := func(tag string, de func(analisis.CabeceraPie) analisis.Zonas) {
		parte(tag, de(e.CabeceraPie))
		if e.Even != nil {
			parte(tag+"-left", de(*e.Even))
		}
		if e.First != nil {
			parte(tag+"-first", de(*e.First))
		}
	}
	grupo("header", func(p analisis.CabeceraPie) analisis.Zonas { return p.Header })
	grupo("footer", func(p analisis.CabeceraPie) analisis.Zonas { return p.Footer })
	return b.String()
}

// camposODS son los de analisis.CamposZona.
var camposODS = map[byte]string{
	'P': `<text:page-number>1</text:page-number>`, 'N': `<text:page-count>1</text:page-count>`,
	'D': `<text:date/>`, 'T': `<text:time/>`, 'F': `<text:file-name text:display="name-and-extension"/>`, 'A': `<text:sheet-name/>`,
}

func (o *odsStyles) zonaODS(zona string) string {
	var b strings.Builder
	b.WriteString(`<text:p>`)
	for _, t := range analisis.LeerZona(zona) {
		abre, cierra := "", ""
		if n := o.estiloTexto(t.AspectoZona); n != "" {
			abre, cierra = `<text:span text:style-name="`+n+`">`, `</text:span>`
		}
		if t.Campo != 0 {
			campo := camposODS[t.Campo]
			if t.Suma != 0 {
				campo = `<text:page-number text:page-adjust="` + strconv.Itoa(t.Suma) + `">1</text:page-number>`
			}
			b.WriteString(abre + campo + cierra)
			continue
		}
		for i, l := range strings.Split(t.Texto, "\n") {
			if i > 0 {
				b.WriteString(`</text:p><text:p>`)
			}
			if l != "" {
				b.WriteString(abre + espaciosODF(l) + cierra)
			}
		}
	}
	return b.String() + `</text:p>`
}

// estiloTexto registra el de un tramo; "" si va liso.
func (o *odsStyles) estiloTexto(a analisis.AspectoZona) string {
	x := ""
	if a.Negrita {
		x += ` fo:font-weight="bold"`
	}
	if a.Cursiva {
		x += ` fo:font-style="italic"`
	}
	if a.Subrayado {
		x += ` style:text-underline-style="solid" style:text-underline-width="auto" style:text-underline-color="font-color"`
	}
	if a.Tachado {
		x += ` style:text-line-through-style="solid"`
	}
	if a.Tam > 0 {
		x += ` fo:font-size="` + strconv.Itoa(a.Tam) + `pt"`
	}
	if a.Color != "" {
		x += ` fo:color="#` + strings.ToLower(a.Color) + `"`
	}
	if x == "" {
		return ""
	}
	if n, ok := o.seen["mt:"+x]; ok {
		return n
	}
	o.n++
	n := "Marginal" + strconv.Itoa(o.n)
	o.seen["mt:"+x] = n
	o.paginas.WriteString(`<style:style style:name="` + n + `" style:family="text"><style:text-properties` + x + `/></style:style>`)
	return n
}

// disenoODS es lo que dice un `style:page-layout`.
type disenoODS struct {
	impresionHoja
	margenes [4]float64
	propios  bool       // trae márgenes
	altos    [2]float64 // los del encabezado y del pie, en mm
}

// conMarginales es la impresión con el encabezado de la página maestra, si lo lleva.
func (d *disenoODS) conMarginales(e *analisis.EncabezadoHoja) impresionHoja {
	p, m := d.impresionHoja, d.margenes
	if e != nil {
		p.HeaderFooter = e.Sano()
		m[0], m[2] = m[0]+d.altos[0], m[2]+d.altos[1]
	}
	if d.propios {
		p.Margins = margenesLeidos(m[:]...)
	}
	return p
}

// deSerieODS dice si son los que Calc pone en una hoja nueva: el nombre de la hoja y «Página 1».
func deSerieODS(e *analisis.EncabezadoHoja) bool {
	campos := ""
	for _, t := range analisis.LeerZona(e.Footer[1]) {
		if t.Campo != 0 {
			campos += string(t.Campo)
		}
	}
	return e.First == nil && e.Even == nil && e.Header == analisis.Zonas{1: "&A"} && e.Footer[0]+e.Footer[2] == "" && campos == "P"
}

// altoMarginalODS es lo que ocupa un encabezado o un pie, con lo que lo separa de la hoja, en mm.
func altoMarginalODS(t xml.StartElement) float64 {
	alto := max(mmDeODS(attrLocal(t, "min-height")), mmDeODS(attrLocal(t, "height")))
	return alto + mmDeODS(attrLocal(t, "margin-bottom")) + mmDeODS(attrLocal(t, "margin-top"))
}

// lectorMaestra lee los encabezados y los pies de una página maestra.
type lectorMaestra struct {
	estilos  map[string]map[string]string // los de texto, por su nombre
	out      analisis.EncabezadoHoja
	hay      bool
	regiones bool            // reparte en zonas, que Calc no lo hace en los de serie
	zonas    *analisis.Zonas // las del encabezado o el pie abierto
	zona     int
	trozos   []analisis.TrozoZona
	pila     []analisis.AspectoZona // el de cada párrafo y tramo abierto
}

var reBlancosODF = expresion.Perezosa(`[ \t\r\n]+`)

// encabezadoDeODS consume un `style:master-page`; nil si no lleva encabezado ni pie, o son los que
// Calc pone solo.
func encabezadoDeODS(dec *xml.Decoder, estilos map[string]map[string]string) *analisis.EncabezadoHoja {
	l := &lectorMaestra{estilos: estilos}
	for hondo := 1; hondo > 0; {
		tok, err := dec.Token()
		if err != nil {
			break
		}
		switch t := tok.(type) {
		case xml.StartElement:
			if attrLocal(t, "display") == "false" || !l.abrir(t) {
				_ = dec.Skip()
				continue
			}
			hondo++
		case xml.EndElement:
			hondo--
			l.cerrar(t.Name.Local)
		case xml.CharData:
			if len(l.pila) > 0 {
				l.poner(analisis.TrozoZona{Texto: reBlancosODF.ReplaceAllString(string(t), " ")})
			}
		}
	}
	if !l.hay || !l.regiones && deSerieODS(&l.out) {
		return nil
	}
	return &l.out
}

func (l *lectorMaestra) poner(t analisis.TrozoZona) {
	if l.zonas == nil || len(l.trozos) >= maxEstilosHoja {
		return
	}
	if n := len(l.pila); n > 0 {
		t.AspectoZona = l.pila[n-1]
	}
	l.trozos = append(l.trozos, t)
}

// a es la zona en la que cae lo que sigue; lo de la anterior se queda escrito.
func (l *lectorMaestra) a(zonas *analisis.Zonas, zona int) {
	if l.zonas != nil && l.zonas[l.zona] == "" {
		l.zonas[l.zona] = analisis.EscribirZona(l.trozos)
	}
	l.zonas, l.zona, l.trozos = zonas, zona, nil
}

// abrir entra en un elemento; false si no hay nada que buscar dentro de él.
func (l *lectorMaestra) abrir(t xml.StartElement) bool {
	tipo, cual, _ := strings.Cut(t.Name.Local, "-")
	switch tipo {
	case "header", "footer":
		p := &l.out.CabeceraPie
		switch cual {
		case "left": // las de la izquierda son las pares
			l.out.Even = cmp.Or(l.out.Even, &analisis.CabeceraPie{})
			p = l.out.Even
		case "first":
			l.out.First = cmp.Or(l.out.First, &analisis.CabeceraPie{})
			p = l.out.First
		}
		l.hay = true
		if tipo == "header" {
			l.a(&p.Header, 1)
		} else {
			l.a(&p.Footer, 1)
		}
	case "region":
		l.regiones = true
		l.a(l.zonas, max(slices.Index([]string{"left", "center", "right"}, cual), 0))
	case "p":
		if len(l.trozos) > 0 {
			l.poner(analisis.TrozoZona{Texto: "\n"})
		}
		l.pila = append(l.pila, analisis.AspectoZona{})
	case "span":
		l.pila = append(l.pila, l.aspecto(attrLocal(t, "style-name")))
	default:
		l.hoja(t)
		return false
	}
	return true
}

// hoja es un elemento sin nada dentro que leer: un campo o un blanco.
func (l *lectorMaestra) hoja(t xml.StartElement) {
	switch n := t.Name.Local; n {
	case "s":
		c, _ := strconv.Atoi(attrLocal(t, "c"))
		l.poner(analisis.TrozoZona{Texto: strings.Repeat(" ", min(max(c, 1), 100))})
	case "tab":
		l.poner(analisis.TrozoZona{Texto: " "})
	case "line-break":
		l.poner(analisis.TrozoZona{Texto: "\n"})
	case "page-number":
		suma, _ := strconv.Atoi(attrLocal(t, "page-adjust"))
		l.poner(analisis.TrozoZona{Campo: 'P', Suma: min(max(suma, -9999), 9999)})
	default:
		if c, ok := campoDeODS[n]; ok {
			l.poner(analisis.TrozoZona{Campo: c})
		}
	}
}

var campoDeODS = map[string]byte{"page-count": 'N', "date": 'D', "time": 'T', "title": 'F', "file-name": 'F', "sheet-name": 'A'}

func (l *lectorMaestra) cerrar(n string) {
	switch tipo, _, _ := strings.Cut(n, "-"); tipo {
	case "header", "footer":
		l.a(nil, 0)
	case "region":
		l.a(l.zonas, 1)
	case "p", "span":
		l.pila = l.pila[:max(len(l.pila)-1, 0)]
	}
}

// aspecto es el de un estilo de texto, sobre el del tramo en el que va.
func (l *lectorMaestra) aspecto(estilo string) analisis.AspectoZona {
	var a analisis.AspectoZona
	if n := len(l.pila); n > 0 {
		a = l.pila[n-1]
	}
	p := l.estilos[estilo]
	pone := func(donde *bool, attr string, no ...string) {
		if v, hay := p[attr]; hay {
			*donde = !slices.Contains(no, v)
		}
	}
	pone(&a.Negrita, "font-weight", "normal", "400")
	pone(&a.Cursiva, "font-style", "normal")
	pone(&a.Subrayado, "text-underline-style", "none")
	pone(&a.Tachado, "text-line-through-style", "none")
	if px := longitudPx(p["font-size"]); px > 0 {
		a.Tam = int(px*puntosPorPx + 0.5)
	}
	if c := sinAlmohadilla(colorHex(p["color"])); c != "" {
		a.Color = c
	}
	return a
}
