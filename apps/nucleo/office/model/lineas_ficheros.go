// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"encoding/xml"
	"slices"
	"strconv"

	"git.sytue.eu/sytue/one/apps/nucleo/office/numeracion"
)

// Los números de línea (numeracion.Lineas) en los ficheros. En Word son de la sección, como en Docus
// (w:lnNumType, §17.6.8). En ODF son de todo el documento (text:linenumbering-configuration, §16.29.1):
// solo saben si vuelven a empezar en cada página, y cada párrafo dice si los lleva (text:number-lines) y
// si con él empieza la cuenta (text:line-number). Un documento con varias numeraciones distintas sale
// con la de la primera sección que la lleva.

var modosDocx = map[string]string{
	numeracion.LineasSeguidas:   "continuous",
	numeracion.LineasPorPagina:  "newPage",
	numeracion.LineasPorSeccion: "newSection",
}

// lineasDocx es su lnNumType. Word lleva en w:start las que se salta: empieza en la siguiente.
func lineasDocx(l numeracion.Lineas) string {
	if l == (numeracion.Lineas{}) {
		return ""
	}
	start := ""
	if l.Desde > 1 {
		start = ` w:start="` + strconv.Itoa(l.Desde-1) + `"`
	}
	return `<w:lnNumType w:countBy="` + strconv.Itoa(l.Cada) + `"` + start + ` w:restart="` + modosDocx[l.Modo] + `"/>`
}

// lineasDeDocx es lo inverso; sin w:countBy no hay números, y sin w:restart empiezan en cada página.
func lineasDeDocx(t xml.StartElement) numeracion.Lineas {
	cada, desde := atoiDefault(attrLocal(t, "countBy"), 0), atoiDefault(attrLocal(t, "start"), 0)+1
	if cada < 1 {
		return numeracion.Lineas{}
	}
	l := numeracion.Lineas{Modo: numeracion.LineasPorPagina, Cada: min(cada, numeracion.CadaMax), Desde: min(max(desde, 1), numeracion.DesdeMax)}
	for modo, v := range modosDocx {
		if v == attrLocal(t, "restart") {
			l.Modo = modo
		}
	}
	return l
}

// sinLineasDocx es la propiedad del párrafo que no los lleva.
func sinLineasDocx(css string) string {
	if v, _ := valorCSS(leerCSS(css), numeracion.PropSinLineas); v == "no" {
		return `<w:suppressLineNumbers/>`
	}
	return ""
}

// lineasDelDocumento son las de la primera sección que las lleva.
func (d *xdoc) lineasDelDocumento() numeracion.Lineas {
	for i := range d.hojas {
		if l := d.hojas[i].papel().lineas; l != (numeracion.Lineas{}) {
			return l
		}
	}
	return numeracion.Lineas{}
}

func (d *xdoc) configuracionLineasODF() string {
	l := d.lineasDelDocumento()
	if l == (numeracion.Lineas{}) {
		return ""
	}
	return `<text:linenumbering-configuration text:number-lines="true" text:increment="` + strconv.Itoa(l.Cada) +
		`" text:restart-on-page="` + strconv.FormatBool(l.Modo == numeracion.LineasPorPagina) +
		`" text:count-empty-lines="true" text:count-in-text-boxes="false" text:number-position="left" text:offset="18pt" style:num-format="1"/>`
}

// lineasHojaODF es lo que le toca a la hoja que se escribe.
type lineasHojaODF struct {
	lleva   bool   // el documento lleva números
	sin     bool   // esta hoja no
	empieza string // los atributos con los que el primero de sus párrafos que los lleve empieza la cuenta
	toma    string // los mismos, cuando es el que se va a escribir
}

// lineasODF es lo que le toca a la hoja k. La primera que los lleva solo dice dónde empieza si no es en el
// uno, y las siguientes, si vuelven a empezar.
func (d *xdoc) lineasODF(k int) lineasHojaODF {
	if k >= len(d.hojas) || d.lineasDelDocumento() == (numeracion.Lineas{}) {
		return lineasHojaODF{}
	}
	l := d.hojas[k].papel().lineas
	out := lineasHojaODF{lleva: true, sin: l == numeracion.Lineas{}}
	primera := !slices.ContainsFunc(d.hojas[:k], func(h xhoja) bool { return h.papel().lineas != numeracion.Lineas{} })
	if !out.sin && (primera && l.Desde > 1 || !primera && l.Modo == numeracion.LineasPorSeccion) {
		out.empieza = ` text:number-lines="true" text:line-number="` + strconv.Itoa(l.Desde) + `"`
	}
	return out
}

// sinContar es el estilo de lo que Docus no cuenta y ODF sí, una raya.
func (l lineasHojaODF) sinContar() string {
	if l.lleva {
		return numeracion.PropSinLineas + ":no"
	}
	return ""
}

// numerado es un párrafo del cuerpo con lo que le toca por su hoja: no llevar números o empezar la cuenta.
func (w *odtWriter) numerado(p xpara) xpara {
	switch {
	case w.lineas.sin:
		p.css = conDeclaracion(p.css, numeracion.PropSinLineas, "no")
	case sinLineasDocx(p.css) == "":
		w.lineas.toma, w.lineas.empieza = w.lineas.empieza, ""
	}
	return p
}

// lineasODF es la configuración de un fichero.
type lineasODF struct {
	Lleva  string `xml:"number-lines,attr"`
	Cada   string `xml:"increment,attr"`
	Pagina string `xml:"restart-on-page,attr"`
}

func (c *lineasODF) leer() numeracion.Lineas {
	if c == nil || c.Lleva == "false" {
		return numeracion.Lineas{}
	}
	l := numeracion.Lineas{Modo: numeracion.LineasSeguidas, Cada: min(max(atoiDefault(c.Cada, 1), 1), numeracion.CadaMax), Desde: 1}
	if c.Pagina == "true" {
		l.Modo = numeracion.LineasPorPagina
	}
	return l
}

// leerLineas le pone a un párrafo ya leído si no lleva números y, si es el primero de su hoja que los lleva,
// a ella dónde empieza la cuenta.
func (d *odfDec) leerLineas(estilo string, p *xpara) {
	h := d.hojas
	if h == nil || d.enCelda || h.lineas == (numeracion.Lineas{}) {
		return
	}
	if v, _ := valorCSS(d.propios.deParrafo(estilo), numeracion.PropSinLineas); v == "no" {
		p.css = conDeclaracion(p.css, numeracion.PropSinLineas, "no")
		return
	}
	if hoja := &h.leidas[len(h.leidas)-1]; !hoja.contada {
		hoja.contada, hoja.linea = true, d.styles[estilo].linea
	}
}

// sinNumeros les quita los suyos a las hojas en las que no los lleva ningún párrafo, y a ellos, que lo digan.
func (h *hojasODF) sinNumeros(blocks []xblock) {
	if h.lineas == (numeracion.Lineas{}) {
		return
	}
	for k, hay := 0, blocks; k < len(h.leidas); k++ {
		n := slices.IndexFunc(hay, func(b xblock) bool { return b.hoja > k })
		if n < 0 {
			n = len(hay)
		}
		if h.leidas[k].sin = !h.leidas[k].contada; h.leidas[k].sin {
			for _, b := range hay[:n] {
				if b.para != nil {
					b.para.css = cssJunto(slices.DeleteFunc(leerCSS(b.para.css), func(q DeclaracionCSS) bool { return q[0] == numeracion.PropSinLineas }))
				}
			}
		}
		hay = hay[n:]
	}
}

// lineasDe son las de la hoja k: las del documento, desde donde diga su primer párrafo.
func (h *hojasODF) lineasDe(k int) numeracion.Lineas {
	l, hoja := h.lineas, h.leidas[k]
	if hoja.sin || l == (numeracion.Lineas{}) {
		return numeracion.Lineas{}
	}
	if hoja.linea > 0 {
		l.Desde = min(hoja.linea, numeracion.DesdeMax)
		if k > 0 && l.Modo == numeracion.LineasSeguidas {
			l.Modo = numeracion.LineasPorSeccion
		}
	}
	return l
}
