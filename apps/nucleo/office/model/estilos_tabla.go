// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"math"
	"slices"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/office/tablas"
)

// El estilo de una tabla (apps/nucleo/office/tablas) en Word y en PowerPoint es uno de los suyos, con la
// tabla apuntando a él y diciendo qué partes enciende: allí se puede cambiar por otro. Por eso la celda
// no repite lo que ya le da, solo lo que lleva puesto a mano. En ODF la tabla dice su plantilla y el
// aspecto va en cada celda, como lo escribe LibreOffice.

// sitios son los de las celdas de la tabla, sin las que tapa otra; donde dice en qué fila y columna de
// `rows` está cada una.
func (t *xtable) sitios() (out []tablas.Sitio, donde [][2]int) {
	for f, fila := range t.rows {
		for c, celda := range fila {
			if !celda.covered {
				cs, rs := celda.span()
				out = append(out, tablas.Sitio{F: f, C: c, Filas: rs, Columnas: cs})
				donde = append(donde, [2]int{f, c})
			}
		}
	}
	return out, donde
}

// sinLoDelEstilo es la tabla con cada celda diciendo solo lo que no le da su estilo.
func (t *xtable) sinLoDelEstilo() *xtable {
	out := *t
	out.rows = make([][]xcell, len(t.rows))
	for f, fila := range t.rows {
		out.rows[f] = slices.Clone(fila)
	}
	sitios, donde := t.sitios()
	for k, a := range t.estilo.Aspectos(sitios, len(t.rows), t.cols) {
		c := &out.rows[donde[k][0]][donde[k][1]]
		// Office reparte el estilo por la primera fila de una celda combinada, y con una sola fila los
		// totales tapan al encabezado: esas llevan su aspecto escrito.
		if c.rowspan > 1 || len(t.rows) == 1 {
			continue
		}
		c.css = sinAspecto(c.css, a)
		c.paras = slices.Clone(c.paras)
		for i := range c.paras {
			c.paras[i].quitarLetra(a)
		}
		c.bloques = slices.Clone(c.bloques)
		for i, b := range c.bloques {
			if b.para != nil {
				p := *b.para
				p.quitarLetra(a)
				c.bloques[i].para = &p
			}
		}
	}
	return &out
}

// vestir da a una tabla recién importada el estilo `e`: cada celda dice su aspecto, como al ponerlo en
// el editor, y sus párrafos dejan de repetirlo. Lo que la celda traiga suyo se queda.
func (t *xtable) vestir(e tablas.Estilo) {
	if !e.Hay() {
		return
	}
	t.estilo = e
	sitios, donde := t.sitios()
	for k, a := range e.Aspectos(sitios, len(t.rows), t.cols) {
		c := &t.rows[donde[k][0]][donde[k][1]]
		c.css = conAspecto(sinAspecto(c.css, a), a)
		for i := range c.paras {
			c.paras[i].quitarLetra(a)
		}
	}
}

// sinAspecto quita del `style` de una celda lo que ya dice el aspecto. La letra la lleva su texto.
func sinAspecto(css string, a tablas.Aspecto) string {
	var out docxCSS
	for _, d := range declaracionesCSS(css) {
		k, v := d[0], d[1]
		lado := slices.Index(tablas.Lados[:], strings.TrimPrefix(k, "border-"))
		switch {
		case k == "color", k == "font-weight":
		case k == "background-color" && a.Fondo != "" && normalizeColor(v) == a.Fondo:
		case lado >= 0 && esRaya(v, a.Bordes[lado]):
		case k == "border" && !slices.ContainsFunc(a.Bordes[:], func(r tablas.Raya) bool { return !esRaya(v, r) }):
		default:
			out.add(k, v)
		}
	}
	return out.String()
}

// esRaya dice si un borde de CSS es esa raya. El de un .odt viene en puntos.
func esRaya(css string, r tablas.Raya) bool {
	c := camposCSS(css)
	if len(c) != 3 {
		return strings.EqualFold(css, r.CSS())
	}
	px, ok := pxDeCSS(c[0], 12)
	return ok && math.Abs(px-float64(r.Px)) < 0.05 && c[1] == "solid" && normalizeColor(c[2]) == r.Color
}

// conAspecto pone delante del `style` de una celda lo del aspecto que ella no dice.
func conAspecto(css string, a tablas.Aspecto) string {
	suyo := estiloCSS(css)
	var out docxCSS
	if a.Fondo != "" && suyo["background-color"] == "" && suyo["background"] == "" {
		out.add("background-color", "#"+a.Fondo)
	}
	if a.Tinta != "" {
		out.add("color", "#"+a.Tinta)
	}
	if a.Negrita {
		out.add("font-weight", "700")
	}
	for k, lado := range tablas.Lados {
		if suyo["border-"+lado] == "" && suyo["border"] == "" {
			out.add("border-"+lado, a.Bordes[k].CSS())
		}
	}
	return strings.Trim(out.String()+";"+css, ";")
}

// quitarLetra quita al texto de un párrafo la tinta y la negrita que ya da el aspecto de su celda, y
// apunta la negrita que un tramo no lleva. Un título o un párrafo con estilo se queda como está: su
// letra se resuelve contra ese estilo.
func (p *xpara) quitarLetra(a tablas.Aspecto) {
	if p.style != "" || p.propio != "" || p.era != nil {
		return
	}
	deBloque := false // la negrita del párrafo entero, que sus tramos no repiten
	if p.css != "" {
		var css docxCSS
		for _, d := range declaracionesCSS(p.css) {
			negrita := a.Negrita && d[0] == "font-weight" && d[1] == "700"
			deBloque = deBloque || negrita
			if !negrita && (d[0] != "color" || a.Tinta == "" || normalizeColor(d[1]) != a.Tinta) {
				css.add(d[0], d[1])
			}
		}
		p.css = css.String()
	}
	p.runs = slices.Clone(p.runs)
	for i := range p.runs {
		p.runs[i].quitarLetra(a, deBloque)
	}
}

func (r *xrun) quitarLetra(a tablas.Aspecto, deBloque bool) {
	if r.era != nil {
		return
	}
	if a.Tinta != "" && strings.EqualFold(r.color, a.Tinta) {
		r.color = ""
	}
	if !a.Negrita {
		return
	}
	if !r.b && !deBloque {
		r.sinB = true                                       // para quien exporta
		r.css = conDeclaracion(r.css, "font-weight", "400") // para quien importa
	}
	r.b = false
}
