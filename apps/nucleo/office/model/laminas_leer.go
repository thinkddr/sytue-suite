// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"cmp"
	"encoding/xml"
	"slices"
	"strconv"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/office/escena"
	"git.sytue.eu/sytue/one/apps/nucleo/office/laminas"
)

// Las figuras de Docus que trae un fichero: las que salieron de aquí (laminas_ficheros.go), que se
// reconocen por su nombre, y las de otros programas que van en su renglón y que Docus sabe pintar. Un
// gráfico que no sabe pintar entra como tabla, con todos sus valores.

// --- Word ---

// figuraLeida es el `<figure>` de un dibujo de Word, o "" si no es de los que se dibujan. `otra` dice
// que flota o que lleva una imagen: entonces solo valen los gráficos y los nuestros.
func (d *docxDec) figuraLeida(l lecturaForma, leidas []docxCaja, otra bool, alt string, w, h int) string {
	if l.grafico != "" {
		raw := d.files[docxRelTarget(d.rels[l.grafico])]
		p := &pptxDec{files: d.files}
		if g := p.graficoDePPTX(raw); g != nil && cabeEnDocus(g) {
			return graficoDeDocus(g)
		}
		return tablaDeGraficoPPTX(raw)
	}
	textos, parrafos := textosDeCajas(leidas)
	if resto, ok := strings.CutPrefix(l.nombre, prefijoSmart); ok {
		return smartDeDocus(resto, textos, alt)
	}
	tipo, nuestra := strings.CutPrefix(l.nombre, prefijoForma)
	if otra && !nuestra || l.formas != 1 || l.cuadro || parrafos > 1 && !nuestra {
		return ""
	}
	if g := l.geometria(w, h, nuestra || parrafos == 0, !nuestra || tipo == nombreFormaLibre); g != "" || !nuestra {
		tipo = g
	}
	trazo := ""
	if _, c, ok := strings.Cut(l.forma.borde, "#"); ok {
		trazo = "#" + strings.ToUpper(c)
	}
	return formaDeDocus(tipo, w, h, cmp.Or(d.h().degradadoDe(&l.pr), enHex(l.forma.fondo)), trazo, strings.Join(textos, " "), cmp.Or(alt, l.nombre))
}

// geometria es la forma de Sytue que dice su DrawingML. `recta` deja pasar el rectángulo, que con texto suele
// ser un cuadro, y `libre`, la dibujada a mano: una flecha nuestra son líneas y ya se sabe cuál es.
func (l lecturaForma) geometria(w, h int, recta, libre bool) string {
	if g := l.pr.kid("prstGeom"); g != nil {
		if g.attr("prst") != "rect" {
			return prstToShape(prstAjustado(g))
		}
		if recta {
			return "rect"
		}
	} else if g := l.pr.kid("custGeom"); g != nil && libre {
		return formaDeCustGeom(g, float64(w), float64(h))
	}
	return ""
}

// textosDeCajas es el texto de cada una, y cuántos párrafos suman sin contar los vacíos.
func textosDeCajas(cajas []docxCaja) (textos []string, parrafos int) {
	textos = make([]string, 0, len(cajas))
	for _, c := range cajas {
		textos = append(textos, textoLlanoDe(c.bloques))
		for _, b := range c.bloques {
			if bloqueConContenido(b) {
				parrafos++
			}
		}
	}
	return textos, parrafos
}

// formaSuelta lee una forma o un gráfico que flota: su figura, en un cuadro que la pone en su sitio. La que
// va detrás del texto, o delante y más ancha que él, es el fondo de una plantilla y no se trae.
func (d *docxDec) formaSuelta(l lecturaForma, leidas []docxCaja, a docxAncla, alt string, w, h float64) bool {
	texto := d.h().anchoTexto / 15
	if w <= 0 || a.detras || a.ajuste == "wrapNone" && texto > 0 && w > texto {
		return false
	}
	fig := d.figuraLeida(l, leidas, false, alt, int(w), int(h))
	if fig != "" {
		d.cajas = append(d.cajas, docxCaja{ancla: a, ancho: w, alto: h, anclado: true, bloques: []xblock{{raw: fig}}})
	}
	return fig != ""
}

// --- LibreOffice ---

// figuraODF es el tramo con el `<figure>` de una forma en su renglón o de un diagrama nuestro. Consume
// el elemento.
func (d *odfDec) figuraODF(se xml.StartElement, f xrun) []xrun {
	suelta := attrLocal(se, "anchor-type") != "as-char"
	var m docxMarco
	if suelta {
		m = d.marcoDeFrame(se)
		m.borde, m.fondo, m.relleno = "", "", [4]float64{} // los pinta la forma
	}
	if f.raw = d.formaODF(se); f.raw == "" {
		return nil
	}
	if css := m.css(); suelta && css != "" && !d.enCuadro && !d.enCelda { // como la de Word (formaSuelta)
		d.cuadros = append(d.cuadros, abrirMarco(css), xblock{raw: f.raw}, cerrarMarco)
		return nil
	}
	f.track = d.track
	return []xrun{f}
}

func (d *odfDec) formaODF(se xml.StartElement) string {
	nombre := attrLocal(se, "name")
	disposicion, smart := strings.CutPrefix(nombre, prefijoSmart)
	tipo, nuestra := strings.CutPrefix(nombre, prefijoForma)
	if !d.doc || !nuestra && !smart && d.esFondo(se) || se.Name.Local == "g" && !smart {
		_ = d.dec.Skip()
		return ""
	}
	if smart {
		var n xnode
		if d.dec.DecodeElement(&n, &se) != nil {
			return ""
		}
		var textos []string
		alt := ""
		if t := n.kid("title"); t != nil {
			alt = strings.TrimSpace(t.Text)
		}
		for i := range n.Kids { // las líneas no llevan texto
			if p := n.Kids[i].kid("p"); p != nil {
				textos = append(textos, textoPlanoXNode(p))
			}
		}
		return smartDeDocus(disposicion, textos, alt)
	}
	// Las formas se leen con los estilos y las medidas de una diapositiva cuadrada.
	antes := d.odpState
	d.look = odpLook{primaria: readOdpStyles(d.files["content.xml"]), otra: readOdpStyles(d.files["styles.xml"])}
	d.paginaW, d.paginaH = lienzoFiguraCm, lienzoFiguraCm
	b := d.readODPShape(se)
	d.odpState, d.paginaW, d.paginaH = antes, 0, 0
	if b.Kind != "shape" {
		return ""
	}
	if !nuestra || tipo == nombreFormaLibre || b.Shape != "rect" && !escena.EsLibre(b.Shape) { // una flecha nuestra son líneas
		tipo = b.Shape
	}
	texto := strings.Join(htmlToParagraphs(b.HTML), " ")
	px := func(v float64) int { return int(v*pxPorCiento + 0.5) }
	return formaDeDocus(tipo, px(b.W), px(b.H), rellenoLeido(b.Fill), enHex(normalizeColor(b.Stroke)), texto, cmp.Or(b.Alt, nombre))
}

// esFondo dice si una forma va detrás del texto.
func (d *odfDec) esFondo(se xml.StartElement) bool {
	return attrLocal(se, "anchor-type") != "as-char" && d.graficoODF(attrLocal(se, "style-name"))["run-through"] == "background"
}

// objetoODF es el gráfico o la ecuación de un draw:object. Consume el elemento.
func (d *odfDec) objetoODF(se xml.StartElement) (grafico, latex string, aparte bool) {
	if d.doc {
		href := attrLocal(se, "href")
		if g := graficoDeODF(href, d.files); g != nil && cabeEnDocus(g) {
			grafico = graficoDeDocus(g)
		} else {
			grafico = tablaDeGraficoODF(href, nil, d.files)
		}
	}
	if grafico != "" {
		_ = d.dec.Skip()
		return grafico, "", false
	}
	latex, aparte = d.objetoEcuacion(se)
	return "", latex, aparte
}

// --- Las figuras ---

func enHex(color string) string {
	if color == "" {
		return ""
	}
	return "#" + color
}

// formaDeDocus es la figura de una forma; "" si no tiene forma o no se vería.
func formaDeDocus(tipo string, w, h int, relleno, trazo, texto, alt string) string {
	if tipo == "" || relleno == "" && trazo == "" {
		return ""
	}
	texto = strings.Join(strings.Fields(texto), " ")
	f := laminas.SanearForma(tipo, strconv.Itoa(w), strconv.Itoa(h), cmp.Or(relleno, "transparent"), cmp.Or(trazo, relleno), texto)
	return f.HTML(strings.TrimSuffix(alt, " — "+texto)) // el texto se lo vuelve a poner él
}

// cabeEnDocus dice si el gráfico entra en la rejilla de uno de Docus sin perder datos.
func cabeEnDocus(g *slideChart) bool {
	return len(g.Grid) <= laminas.MaxFilasGraf && len(g.Grid[0]) <= laminas.MaxColsGraf
}

func graficoDeDocus(g *slideChart) string {
	return laminas.HTMLDeGrafico(g.figura(), laminas.TextosGrafico{})
}

// smartDeDocus es la figura de un diagrama nuestro. Lo que dice su nombre es la disposición y el nivel
// de cada elemento; si en el otro programa se ha añadido alguno, va al nivel del último.
func smartDeDocus(nombre string, textos []string, alt string) string {
	campos := strings.Fields(nombre)
	if len(campos) == 0 {
		return ""
	}
	sa := laminas.SmartArt{Disposicion: laminas.SanearDisposicion(campos[0])}
	nivel := 0
	for i, t := range textos {
		if i+1 < len(campos) {
			nivel = min(max(atoiDefault(campos[i+1], 0), 0), len(textos))
		}
		t = strings.TrimPrefix(strings.Join(strings.Fields(t), " "), strings.TrimSpace(vinetaSmart))
		sa.Elementos = append(sa.Elementos, laminas.ElementoSmart{Texto: strings.TrimSpace(t), Nivel: nivel})
	}
	return sa.HTML(alt, "")
}

// textoLlanoDe es el texto de los párrafos de unos bloques, en una línea.
func textoLlanoDe(blocks []xblock) string {
	var b strings.Builder
	for _, blk := range blocks {
		if blk.para == nil {
			continue
		}
		for _, r := range blk.para.runs {
			b.WriteString(r.text)
			if r.brk {
				b.WriteByte(' ')
			}
		}
		b.WriteByte(' ')
	}
	return strings.TrimSpace(b.String())
}

// conFigurasAparte saca de un párrafo las figuras y las tablas que lleva entre sus tramos: dentro de
// un `<p>` el navegador las sacaría él, y dejaría dos párrafos vacíos.
func conFigurasAparte(p xpara) []xblock {
	aparte := func(r xrun) bool {
		return r.track == nil && r.mark == "" && (strings.HasPrefix(r.raw, "<figure ") || strings.HasPrefix(r.raw, "<table"))
	}
	if !slices.ContainsFunc(p.runs, aparte) {
		return []xblock{{para: &p}}
	}
	var out []xblock
	var seguidos []xrun
	soltar := func() {
		if slices.ContainsFunc(seguidos, func(r xrun) bool {
			return r.raw != "" || r.eq != "" || r.field != "" || strings.TrimSpace(r.text) != ""
		}) {
			q := p
			q.runs = seguidos
			out = append(out, xblock{para: &q})
			p.id = ""
		}
		seguidos = nil
	}
	for _, r := range p.runs {
		if aparte(r) {
			soltar()
			out = append(out, xblock{raw: r.raw})
		} else {
			seguidos = append(seguidos, r)
		}
	}
	soltar()
	return out
}
