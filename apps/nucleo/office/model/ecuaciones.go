// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"bytes"
	"cmp"
	"encoding/xml"
	"image/color"
	"image/png"
	"math"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/net/html"

	"git.sytue.eu/sytue/one/apps/nucleo/office/ecuacion"
)

// Las ecuaciones de Docus y de Diapos en los ficheros: OMML en .docx y en .pptx, un objeto de MathML en
// .odt, MathML en .html y en .pdf dibujadas si van aparte. Donde no hay más que texto, se leen en una línea
// (ecuacion.Lineal).

// tramoEcuacion es el tramo de una ecuación del HTML, con su formato. Su texto es cómo se lee.
func (b *rtBuilder) tramoEcuacion(latex string, aparte bool, f xrun) {
	n, _ := ecuacion.Leer(latex)
	f.eq, f.aparte, f.text = latex, aparte, n.Lineal()
	if f.eq != "" {
		b.para().runs = append(b.para().runs, f)
	}
}

// deMath lee un `<math>` de una página web.
func (b *rtBuilder) deMath(n *html.Node, f xrun) {
	var x bytes.Buffer
	if html.Render(&x, n) != nil {
		return
	}
	if latex, aparte, err := ecuacion.DeMathML(&x); err == nil {
		b.tramoEcuacion(ecuacion.Limpiar(latex), aparte, f)
	}
}

// soloEcuaciones dice si un párrafo no lleva más que ecuaciones aparte.
func soloEcuaciones(runs []xrun) bool {
	hay := false
	for _, r := range runs {
		hay = hay || r.aparte
		if !r.aparte && !r.brk && (r.eq != "" || !sinTexto(r)) {
			return false
		}
	}
	return hay
}

// sinTexto dice si de un tramo no se ve nada.
func sinTexto(r xrun) bool {
	return strings.TrimSpace(r.text) == "" && r.raw == "" && r.field == "" && r.image == nil && r.note == nil
}

// ---- .docx ----

// tramosConEcuaciones escribe los tramos de un párrafo. Si no lleva más que ecuaciones aparte, cada una
// es un m:oMathPara con la alineación del párrafo, y los saltos entre ellas sobran.
func (w *docxWriter) tramosConEcuaciones(p xpara, runs []xrun) {
	if soloEcuaciones(runs) {
		w.jcEcuacion = map[string]string{"center": "center", "right": "right"}[p.align]
		w.jcEcuacion = cmpOr(w.jcEcuacion, "left")
		runs = slices.DeleteFunc(slices.Clone(runs), func(r xrun) bool { return r.brk })
	}
	w.runs(runs)
	w.jcEcuacion = ""
}

// ecuacion escribe una ecuación.
func (w *docxWriter) ecuacion(r xrun) {
	jc := ""
	if r.aparte {
		jc = w.jcEcuacion
	}
	rPr := rPrDocx(xrun{color: r.color, tamPt: r.tamPt}, false)
	out := ecuacion.OMML(r.eq, rPr, jc)
	if r.track != nil {
		out = w.revisionOpen(r.track) + out + revisionCierra(r.track)
	}
	w.body.WriteString(out)
}

// leerEcuacion lee un m:oMath o un m:oMathPara a los tramos de un párrafo y devuelve la alineación de una
// ecuación aparte ("" si no lo es).
func (d *docxDec) leerEcuacion(runs *[]xrun, t xml.StartElement) string {
	ec := ecuacion.DeOMML(d.dec, t)
	css := ""
	if ec.Color != "" {
		css = "color:#" + ec.Color
	}
	if ec.Cuerpo > 0 {
		css = strings.TrimPrefix(css+";font-size:"+docxNum(ec.Cuerpo)+"pt", ";")
	}
	for _, latex := range ec.Latex {
		latex = ecuacion.Limpiar(latex)
		if latex == "" {
			continue
		}
		if n := len(*runs); n > 0 && ec.Alineacion != "" && (*runs)[n-1].aparte { // dos aparte, en dos renglones
			*runs = append(*runs, xrun{brk: true})
		}
		*runs = append(*runs, xrun{raw: ecuacion.HTML(latex, ec.Alineacion != "", css), aparte: ec.Alineacion != ""})
	}
	return ec.Alineacion
}

// ---- .pptx ----

// conEcuaciones escribe una caja. Si lleva ecuaciones van dentro de un mc:AlternateContent, como las de
// PowerPoint, que las lee desde 2010: quien no las entienda se queda con cómo se leen en una línea.
func (pb *pptxBuild) conEcuaciones(caja func() string) string {
	pb.conOMML = true
	x := caja()
	pb.conOMML = false
	if !strings.Contains(x, "<a14:m>") {
		return x
	}
	return `<mc:AlternateContent xmlns:mc="` + nsMC + `"><mc:Choice xmlns:a14="http://schemas.microsoft.com/office/drawing/2010/main" Requires="a14">` +
		x + `</mc:Choice><mc:Fallback>` + caja() + `</mc:Fallback></mc:AlternateContent>`
}

// ecuacion es una en su párrafo: la que va aparte, y sola en él, con su alineación.
func (pb *pptxBuild) ecuacion(r xrun, p xpara, sz int) string {
	if r.tam > 0 {
		sz = pb.aDiapositiva(int(math.Round(r.tam * 100)))
	}
	jc := ""
	if r.aparte && len(p.runs) == 1 {
		jc = cmpOr(map[string]string{"left": "left", "right": "right"}[p.align], "centerGroup")
	}
	const cara = `<a:latin typeface="Cambria Math"/><a:ea typeface="Cambria Math"/>`
	return "<a14:m>" + ecuacion.OMMLDeDiapositiva(r.eq, `<a:rPr lang="es-ES" sz="`+strconv.Itoa(sz)+`">`+pb.tintaDML(r)+cara+`</a:rPr>`, jc) + "</a14:m>"
}

// ecuaciones lee un m:oMath o un m:oMathPara de un párrafo de una diapositiva, y su cuerpo en centésimas de
// punto.
func (p *pptxDec) ecuaciones(t xml.StartElement) (runs []xrun, sz int) {
	ec := ecuacion.DeOMML(p.dec, t)
	hex := cmp.Or(ec.Color, p.esquema(ec.DelTema))
	if p.opaca && ec.DelTema == "tx1" {
		hex = "" // va escrito solo para llevar la transparencia de la caja
	}
	for _, latex := range ec.Latex {
		if latex = ecuacion.Limpiar(latex); latex == "" {
			continue
		}
		if len(runs) > 0 {
			runs = append(runs, xrun{brk: true})
		}
		n, _ := ecuacion.Leer(latex)
		runs = append(runs, xrun{eq: latex, aparte: ec.Alineacion != "", text: n.Lineal(), color: hex})
	}
	return runs, int(math.Round(ec.Cuerpo * 100))
}

// ---- .odt ----

const estiloEcuacionODF = "Ecuacion"

// ecuacion escribe una ecuación como un objeto de fórmula, con su línea base en la del texto.
func (w *odtWriter) ecuacion(dst *strings.Builder, r xrun) {
	pt := cmp.Or(r.tamPt, 11)
	n, _ := ecuacion.Leer(r.eq)
	c := n.Maquetar(r.aparte)
	w.nObj++
	obj := "Object " + strconv.Itoa(w.nObj)
	w.media[obj+"/content.xml"] = []byte(xmlHeader + ecuacion.ODF(r.eq, r.aparte, pt))
	if w.nObj == 1 {
		w.styles.WriteString(`<style:style style:name="` + estiloEcuacionODF + `" style:family="graphic"><style:graphic-properties ` +
			`style:vertical-pos="from-top" style:vertical-rel="baseline" fo:margin="0cm" fo:padding="0cm" fo:border="none"/></style:style>`)
	}
	largo := func(em float64) string { return numeroXML(redondeo(em*pt, 2)) + "pt" }
	dst.WriteString(`<draw:frame draw:style-name="` + estiloEcuacionODF + `" text:anchor-type="as-char" svg:y="` + largo(-c.Sube) +
		`" svg:width="` + largo(c.Ancho) + `" svg:height="` + largo(c.Sube+c.Baja) + `"><draw:object xlink:href="./` + obj +
		`" xlink:type="simple" xlink:show="embed" xlink:actuate="onLoad"/><svg:title>` + xmlEscape(r.text) + `</svg:title></draw:frame>`)
}

// objetoEcuacion es la ecuación de un draw:object, o "" si no es una fórmula. Consume el elemento, que
// puede llevar el MathML dentro.
func (d *odfDec) objetoEcuacion(se xml.StartElement) (latex string, aparte bool) {
	dir := strings.TrimSuffix(strings.TrimPrefix(attrLocal(se, "href"), "./"), "/")
	if datos := d.files[dir+"/content.xml"]; dir != "" && bytes.Contains(datos, []byte("math")) {
		_ = d.dec.Skip()
		latex, aparte, _ = ecuacion.DeMathML(bytes.NewReader(datos))
		return ecuacion.Limpiar(latex), aparte
	}
	for {
		tok, err := d.dec.Token()
		if err != nil {
			return ecuacion.Limpiar(latex), aparte
		}
		switch t := tok.(type) {
		case xml.StartElement:
			if t.Name.Local != "math" || latex != "" {
				_ = d.dec.Skip()
				continue
			}
			latex, aparte = ecuacion.LeerMathML(d.dec, t)
		case xml.EndElement:
			return ecuacion.Limpiar(latex), aparte
		}
	}
}

// ecuacionesEnLinea quita el «aparte» a las ecuaciones que comparten párrafo con otra cosa: LibreOffice
// las marca todas así, vayan donde vayan.
func ecuacionesEnLinea(runs []xrun) {
	if soloEcuaciones(runs) {
		return
	}
	for i, r := range runs {
		if r.aparte {
			runs[i].raw, runs[i].aparte = strings.Replace(r.raw, " "+ecuacion.AtributoAparte+`="`+ecuacion.AparteSi+`"`, "", 1), false
		}
	}
}

// ---- .html y .pdf ----

// conMathML pinta las ecuaciones de un documento para quien lo abra en un navegador: dentro de su pieza,
// el `<math>` en lugar de la línea de texto.
func conMathML(s string) string {
	if !strings.Contains(s, ecuacion.Atributo) {
		return s
	}
	doc, err := html.Parse(strings.NewReader("<body>" + s))
	if err != nil {
		return s
	}
	var ir func(n *html.Node)
	ir = func(n *html.Node) {
		if latex := attr(n, ecuacion.Atributo); latex != "" {
			nuevos, err := html.ParseFragment(strings.NewReader(ecuacion.MathML(latex, attr(n, ecuacion.AtributoAparte) == ecuacion.AparteSi)), n)
			if err != nil {
				return
			}
			for n.FirstChild != nil {
				n.RemoveChild(n.FirstChild)
			}
			for _, h := range nuevos {
				n.AppendChild(h)
			}
			return
		}
		for h := n.FirstChild; h != nil; h = h.NextSibling {
			ir(h)
		}
	}
	var b strings.Builder
	cuerpo := findNode(doc, "body")
	ir(cuerpo)
	for h := cuerpo.FirstChild; h != nil; h = h.NextSibling {
		if html.Render(&b, h) != nil {
			return s
		}
	}
	return b.String()
}

// imagenEcuacion dibuja una ecuación aparte en un PNG a 300 ppp o más, con sus medidas en puntos.
func imagenEcuacion(r xrun) (datos []byte, ancho, alto, baja float64) {
	const px = 6 // por punto
	n, _ := ecuacion.Leer(r.eq)
	c, pt := n.Maquetar(r.aparte), cmp.Or(r.tamPt, 11)
	ancho, alto = c.Ancho*pt, (c.Sube+c.Baja)*pt
	tinta := color.NRGBA{A: 255}
	if v, err := strconv.ParseUint(r.color, 16, 32); err == nil && len(r.color) == 6 {
		tinta.R, tinta.G, tinta.B = uint8(v>>16), uint8(v>>8), uint8(v) //nolint:gosec // son sus tres bytes
	}
	var b bytes.Buffer
	if png.Encode(&b, c.Pintar(int(ancho*px), int(alto*px), tinta)) != nil {
		return nil, 0, 0, 0
	}
	return b.Bytes(), ancho, alto, c.Baja * pt
}
