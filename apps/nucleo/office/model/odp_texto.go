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
)

// El texto de una diapositiva en .odp, en los dos sentidos: su letra y su espaciado, en puntos de la
// página, que son px del escenario del editor si mide 13,333 pulgadas de ancho, como la que se escribe.

var reLargoCSS = regexp.MustCompile(`(-?\d*\.?\d+)(px|pt)\b`)

// paraODP es un párrafo de una caja con sus medidas en puntos de la página.
func paraODP(p xpara) xpara {
	const pt = 4.0 / 3 // lo que en CSS son 0,75 pt es aquí uno
	p.css = reLargoCSS.ReplaceAllStringFunc(p.css, func(m string) string {
		return docxNum(math.Round(atof(m[:len(m)-2])*pt*100)/100) + m[len(m)-2:]
	})
	p.runs = slices.Clone(p.runs)
	for i := range p.runs {
		r := &p.runs[i]
		r.tamPt, r.espaciado = r.tam, r.espaciado*pt
		r.sombra = r.sombra.Por(pt)
	}
	return p
}

// ---- de vuelta ----

// conAtributosODF son los de un estilo con los de otro encima. Decir una letra quita también la familia
// genérica de la de debajo, y decir que el color es el automático, su color.
func conAtributosODF(debajo, encima []xml.Attr) []xml.Attr {
	out := slices.Clone(debajo)
	for _, a := range encima {
		out = slices.DeleteFunc(out, func(b xml.Attr) bool {
			return b.Name.Local == a.Name.Local ||
				a.Name.Local == "font-family" && b.Name.Local == "font-family-generic" ||
				a.Name.Local == "use-window-font-color" && a.Value == "true" && b.Name.Local == "color"
		})
	}
	return append(out, encima...)
}

// atributoODF es el valor de uno; "" si no está.
func atributoODF(atributos []xml.Attr, local string) string {
	return attrLocal(xml.StartElement{Attr: atributos}, local)
}

// letraODP son los atributos de unas style:text-properties con el nombre de su letra cambiado por el de su
// familia, y fuentes, las que declara su parte.
func letraODP(atributos []xml.Attr, fuentes map[string]string) []xml.Attr {
	out := slices.Clone(atributos)
	conFamilia := slices.ContainsFunc(out, func(a xml.Attr) bool { return a.Name.Local == "font-family" })
	for i, a := range out {
		if a.Name.Local != "font-name" || conFamilia {
			continue
		}
		nombre := strings.Trim(fuentes[a.Value], `'" `)
		out[i].Name.Local, out[i].Value = "font-family", (&docxHoja{}).familiaCSS(cmpOr(nombre, a.Value))
	}
	return out
}

// deNivel es el estilo de una caja para sus párrafos de ese nivel (1 el primero): en un esquema cada uno
// tiene el suyo («Default-outline2»), que el fichero no nombra en ningún otro sitio.
func (l odpLook) deNivel(nombre string, nivel int) odpStyle {
	s := l.resolver(nombre)
	for i, n := 0, nombre; nivel > 1 && i < maxHerencia && n != ""; i++ {
		if raiz, ok := strings.CutSuffix(n, "-outline1"); ok {
			return l.resolver(raiz + "-outline" + strconv.Itoa(min(nivel, 9))).sobre(l.suyo(nombre))
		}
		n = l.suyo(n).parent
	}
	return s
}

// suyo es el estilo con ese nombre, sin lo que hereda.
func (l odpLook) suyo(nombre string) odpStyle {
	if s, ok := l.primaria[nombre]; ok {
		return s
	}
	return l.otra[nombre]
}

// empiezaCajaODP apunta la caja cuyo texto se va a leer.
func (d *odfDec) empiezaCajaODP(se xml.StartElement) {
	d.caja, d.parrafos = attrLocal(se, "style-name"), 0
}

// parrafoODP lee el texto de un párrafo de una caja con lo que le dan su estilo y el de ella.
func (d *odfDec) parrafoODP(se xml.StartElement, p *xpara, hasta string) []xrun {
	caja, suyo := d.look.deNivel(d.caja, p.level+1), d.look.resolver(attrLocal(se, "style-name"))
	d.parrafos++
	d.espaciadoODP(p, caja.parrafo, suyo.parrafo, d.parrafos == 1)
	debajo := xrun{}.conLetraODP(conAtributosODF(caja.texto, suyo.texto))
	if strings.EqualFold(debajo.color, d.ink) {
		debajo.color = "" // la del tema: ya la pinta el editor
	}
	runs := fundirTramos(d.readRuns(hasta, debajo))
	serie := float64(slideRunSize(p.style)) / 100
	tema := d.look.resolver("standard").font
	for i := range runs {
		runs[i].css = d.cssTramoODP(runs[i].css, serie, tema)
		if headingLevel(p.style) == 0 || !esTextoCorriente(runs[i]) {
			continue
		}
		if !runs[i].b { // los del editor van en negrita
			runs[i].css = conDeclaracion(runs[i].css, "font-weight", "400")
		}
		runs[i].b = false
	}
	junto := xpara{runs: runs, css: p.css}
	subirComun(&junto)
	p.css = junto.css
	return junto.runs
}

// conLetraODP le pone al tramo lo que dicen esos atributos, y le quita lo que quitan.
func (r xrun) conLetraODP(atributos []xml.Attr) xrun {
	for _, q := range leerCSS(cssDeODF(atributos)) {
		switch q[0] {
		case "font-weight":
			r.b = claveCSS(q[0], q[1]) == "700"
		case "font-style":
			r.i = q[1] == "italic" || q[1] == "oblique"
		case "text-decoration":
			r.u, r.strike = strings.Contains(q[1], "underline"), strings.Contains(q[1], "line-through")
		case "color":
			r.color = normalizeColor(q[1])
		}
	}
	for _, a := range atributos {
		if a.Name.Local != "text-position" {
			continue
		}
		switch alto, _, _ := strings.Cut(a.Value, " "); {
		case alto == "super", alto != "sub" && atof(strings.TrimSuffix(alto, "%")) > 0:
			r.vert = "sup"
		case alto == "sub", atof(strings.TrimSuffix(alto, "%")) < 0:
			r.vert = "sub"
		default:
			r.vert = ""
		}
	}
	for _, q := range leerCSS(cssTramoODF(atributos, false)) {
		if q[0] != "vertical-align" {
			r.css = conDeclaracion(r.css, q[0], q[1])
		}
	}
	return r.ahuecarODF(atributos).conRayasODF(atributos)
}

// cssTramoODP es el estilo de un tramo en px del escenario y sin lo que el editor pone solo: el tamaño de
// su párrafo y la letra del tema.
func (d *odfDec) cssTramoODP(css string, serie float64, tema string) string {
	ds := leerCSS(d.aEscenarioODP(css))
	return cssJunto(slices.DeleteFunc(ds, func(q DeclaracionCSS) bool {
		switch q[0] {
		case "font-size":
			px, ok := strings.CutSuffix(q[1], "px")
			return !ok || math.Abs(atof(px)-serie) < 0.05
		case "font-family":
			primera := func(f string) string { f, _, _ = strings.Cut(f, ","); return strings.Trim(f, `'" `) }
			return strings.EqualFold(primera(q[1]), primera(tema))
		}
		return q[1] == "normal" || q[1] == "none" && q[0] != "display" || strings.HasPrefix(q[0], "letter") && sinMedida(q[1])
	}))
}

// aEscenarioODP pasa las medidas de unos estilos, en puntos de la página, a px del escenario.
func (d *odfDec) aEscenarioODP(css string) string {
	return reLargoCSS.ReplaceAllStringFunc(css, func(m string) string {
		return docxNum(redondeo(d.pxODP(m[:len(m)-2]+"pt"), 1)) + "px"
	})
}

// espaciadoODP le pone al párrafo su alineación, su interlineado y lo que lo separa de los de al lado. De
// lo que hereda de su caja no cuentan el interlineado de una línea, que es no decir nada, ni lo que separa
// de lo de antes al primero.
func (d *odfDec) espaciadoODP(p *xpara, caja, suyo []xml.Attr, primero bool) {
	propio := leerCSS(d.aEscenarioODP(cssDeODF(suyo)))
	for _, q := range leerCSS(d.aEscenarioODP(cssDeODF(conAtributosODF(caja, suyo)))) {
		_, dicho := valorCSS(propio, q[0])
		switch q[0] {
		case "text-align":
			if p.align = q[1]; p.align == "left" {
				p.align = ""
			}
		case "line-height":
			if dicho || q[1] != docxNum(lineaNatural) {
				p.css = conDeclaracion(p.css, q[0], q[1])
			}
		case "margin-top":
			if !sinMedida(q[1]) && (dicho || !primero) {
				p.css = conDeclaracion(p.css, q[0], q[1])
			}
		case "margin-bottom":
			if sinMedida(q[1]) {
				q[1] = "0"
			}
			p.css = conDeclaracion(p.css, q[0], q[1])
		case "text-indent":
			if dicho && p.list == "" && !sinMedida(q[1]) {
				p.css = conDeclaracion(p.css, q[0], q[1])
			}
		}
	}
}
