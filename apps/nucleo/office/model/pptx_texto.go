// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"cmp"
	"encoding/xml"
	"math"
	"strconv"
	"strings"
)

// La letra y el espaciado del texto de una diapositiva en DrawingML, en los dos sentidos: el tipo de
// letra, el resaltado, las mayúsculas y el espaciado entre letras de cada tramo, y el interlineado y lo
// que separa cada párrafo. El tamaño, el color y la alineación están en export_slides.go e
// import_pptx.go.

// lineaNatural es lo que mide en CSS el 100 % de interlineado de PowerPoint: 1,2 veces la letra, como el
// de Word.
const lineaNatural = 1.2

// letraDML son los atributos de a:rPr de un tramo que no son su tamaño, su negrita ni sus rayas.
func (pb *pptxBuild) letraDML(r xrun) string {
	out := ""
	if r.espaciado != 0 {
		out += ` spc="` + strconv.Itoa(pb.aDiapositiva(int(math.Round(r.espaciado/0.75*100)))) + `"`
	}
	switch {
	case r.mayus:
		out += ` cap="all"`
	case r.versalitas:
		out += ` cap="small"`
	}
	return out
}

// tipoDML son sus hijos, detrás del color y delante del enlace (CT_TextCharacterProperties): el resaltado,
// el color de su raya y el tipo de letra.
func (pb *pptxBuild) tipoDML(r xrun) string {
	out := ""
	if r.fondo != "" {
		out = `<a:highlight><a:srgbClr val="` + r.fondo + `"/></a:highlight>`
	}
	if r.u && r.raya.Color != "" {
		out += `<a:uFill><a:solidFill><a:srgbClr val="` + r.raya.Color + `">` + pb.alfa + `</a:srgbClr></a:solidFill></a:uFill>`
	}
	if r.fuente != "" {
		f := xmlEscape(r.fuente)
		out += `<a:latin typeface="` + f + `"/><a:ea typeface="` + f + `"/><a:cs typeface="` + f + `"/>`
	}
	return out
}

// espaciadoDML es lo primero de un a:pPr: el interlineado y lo que separa el párrafo del de antes y del
// de después, si los dice.
func (pb *pptxBuild) espaciadoDML(css string) string {
	ds := leerCSS(css)
	out := ""
	for _, q := range [3][2]string{{"line-height", "lnSpc"}, {"margin-top", "spcBef"}, {"margin-bottom", "spcAft"}} {
		v, _ := valorCSS(ds, q[0])
		dentro := ""
		if n, em := strings.CutSuffix(v, "em"); em || q[0] == "line-height" {
			veces, err := strconv.ParseFloat(strings.TrimSuffix(n, "%"), 64)
			if strings.HasSuffix(n, "%") {
				veces /= 100
			}
			if err == nil && veces >= 0 && veces <= 10 {
				dentro = `<a:spcPct val="` + strconv.Itoa(int(math.Round(veces/lineaNatural*100000))) + `"/>`
			}
		}
		if px, ok := pxDeCSS(v, 0); dentro == "" && ok && px >= 0 && (v == "0" || strings.HasSuffix(v, "px") || strings.HasSuffix(v, "pt")) {
			dentro = `<a:spcPts val="` + strconv.Itoa(min(pb.aDiapositiva(int(math.Round(px*100))), 158400)) + `"/>`
		}
		if dentro != "" {
			out += `<a:` + q[1] + `>` + dentro + `</a:` + q[1] + `>`
		}
	}
	return out
}

// espacioDML es lo inverso de uno de ellos: en veces la letra o en px del escenario. reduce es lo que le
// quita el ajuste automático del cuerpo (lnSpcReduction), en milésimas de por ciento.
func (p *pptxDec) espacioDML(n *xnode, reduce int, veces string) string {
	if n == nil {
		return ""
	}
	if pct := n.kid("spcPct"); pct != nil {
		v := milesimas(pct.attr("val")) - float64(reduce)/100000
		return strconv.FormatFloat(math.Round(max(v, 0)*lineaNatural*1000)/1000, 'f', -1, 64) + veces
	}
	if pts := n.kid("spcPts"); pts != nil {
		return numeroXML(redondeo(float64(p.aEscenario(atoiDefault(pts.attr("val"), 0)))/100, 1)) + "px"
	}
	return ""
}

// ponerEspaciado le pone al párrafo su interlineado y su separación, los suyos o los que hereda. Quien
// dice uno de los dos lados dice el otro: el que no está es 0, y no el del editor.
func (p *pptxDec) ponerEspaciado(para *xpara, suyo espacioTexto, hereda ...espacioTexto) {
	dicho, separa := suyo[0] != nil, suyo[1] != nil || suyo[2] != nil
	for _, h := range hereda {
		separa = separa || h[1] != nil || h[2] != nil
		for i := range suyo {
			if i != 1 || !p.primero { // lo de antes no separa de nada al primero de la caja
				suyo[i] = cmp.Or(suyo[i], h[i])
			}
		}
	}
	linea := p.espacioDML(suyo[0], p.menosLinea, "")
	if !dicho && linea == docxNum(lineaNatural) {
		linea = "" // heredar el de una línea es no decir nada
	}
	antes, despues := p.espacioDML(suyo[1], 0, "em"), p.espacioDML(suyo[2], 0, "em")
	if linea != "" {
		para.css = conDeclaracion(para.css, "line-height", linea)
	}
	if !separa {
		return
	}
	if v := strings.TrimRight(antes, "pxem"); v != "" && v != "0" {
		para.css = conDeclaracion(para.css, "margin-top", antes)
	}
	if v := strings.TrimRight(despues, "pxem"); v == "" || v == "0" {
		despues = "0"
	}
	para.css = conDeclaracion(para.css, "margin-bottom", despues)
}

// espacioTexto son el interlineado (a:lnSpc), lo de antes (a:spcBef) y lo de después (a:spcAft).
type espacioTexto [3]*xnode

// poner apunta el nodo si es uno de los tres.
func (e *espacioTexto) poner(n *xnode) {
	for i, nombre := range [3]string{"lnSpc", "spcBef", "spcAft"} {
		if n != nil && n.XMLName.Local == nombre && e[i] == nil {
			e[i] = n
		}
	}
}

// atributosDeLetra le pone al tramo los de su a:rPr: negrita, cursiva, rayas, altura, espaciado y mayúsculas.
func (p *pptxDec) atributosDeLetra(r *xrun, se xml.StartElement) {
	// `b` e `i` son xsd:boolean: «1» o «true» (Keynote y Google escriben «true»).
	r.b = verdadero(attrLocal(se, "b"))
	r.i = verdadero(attrLocal(se, "i"))
	r.sinB, r.sinI = !r.b && attrLocal(se, "b") != "", !r.i && attrLocal(se, "i") != ""
	if u := attrLocal(se, "u"); u != "" && u != "none" {
		r.u, r.raya.Clase = true, claseDeRayaOOXML(u)
	}
	if s := attrLocal(se, "strike"); s != "" && s != "noStrike" {
		r.strike, r.tachadoDoble = true, s == "dblStrike"
	}
	switch b := milesimas(attrLocal(se, "baseline")); {
	case b > 0:
		r.vert = "sup"
	case b < 0:
		r.vert = "sub"
	}
	if s := p.aEscenario(atoiDefault(attrLocal(se, "spc"), 0)); s != 0 {
		r.css = conDeclaracion(r.css, "letter-spacing", docxNum(float64(s)/100)+"px")
	}
	switch attrLocal(se, "cap") {
	case "all":
		r.css = conDeclaracion(r.css, "text-transform", "uppercase")
	case "small":
		r.css = conDeclaracion(r.css, "font-variant", "small-caps")
	}
}

// heredarPeso le pone al tramo la negrita y la cursiva que hereda si no dice las suyas. En un título, que
// en el editor va en negrita, lo que se dice es que no la lleva.
func (r *xrun) heredarPeso(titulo bool, propia, resto textoHeredado) {
	r.b = r.b || !r.sinB && verdadero(cmp.Or(propia.b, resto.b))
	r.i = r.i || !r.sinI && verdadero(cmp.Or(propia.i, resto.i))
	r.sinB, r.sinI = r.sinB && !titulo, false // en una tabla, su estilo aún no ha dado la suya
	if !titulo {
		return
	}
	if !r.b && esTextoCorriente(*r) {
		r.css = conDeclaracion(r.css, "font-weight", "400")
	}
	r.b = false
}

// tipoDeLetra es el `font-family` de un tramo por su a:latin («+mn-lt» y «+mj-lt» son los del tema): ""
// si es el del tema, que es el que pinta el editor.
func (p *pptxDec) tipoDeLetra(cara string) string {
	if p.theme == nil {
		return ""
	}
	switch {
	case strings.HasPrefix(cara, "+mj"):
		cara = p.theme.titulos
	case strings.HasPrefix(cara, "+"):
		cara = p.theme.cuerpo
	}
	if cara == "" || strings.EqualFold(cara, p.theme.fuente) {
		return ""
	}
	return (&docxHoja{}).familiaCSS(cara)
}
