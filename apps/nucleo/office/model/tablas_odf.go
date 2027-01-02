// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"encoding/xml"
	"maps"
	"slices"
	"strconv"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/office/tablas"
)

// El formato de una tabla corriente en ODF, en los dos sentidos: el ancho y el sitio de la tabla, los de
// sus columnas y el borde, el fondo, el relleno y la altura del texto de cada celda. Las hojas de
// etiquetas y los sobres llevan el suyo (papeleria.go).

// cuadricula empieza el nombre del estilo de una celda que no dice su borde y lleva el que pinta el
// editor, como en Word (bordesDeTabla): a la vuelta no es suyo.
const (
	cuadricula        = "Cuadricula"
	bordeCuadricula   = `fo:border="0.5pt solid #000000"`
	rellenoCuadricula = `fo:padding="0.1cm"`
)

// estiloODF registra un estilo automático de esa familia, uno por cada props distintas, y da el atributo
// que lo aplica.
func (w *odtWriter) estiloODF(familia, prefijo, props string) string {
	if props == "" {
		return ""
	}
	clave := familia + "|" + prefijo + "|" + props
	nombre := w.tablaSty[clave]
	if nombre == "" {
		nombre = prefijo + strconv.Itoa(len(w.tablaSty)+1)
		w.tablaSty[clave] = nombre
		w.styles.WriteString(`<style:style style:name="` + nombre + `" style:family="` + familia + `"><style:` + familia + `-properties ` +
			strings.TrimSpace(props) + `/></style:style>`)
	}
	return ` table:style-name="` + nombre + `"`
}

// anchosDeColumna son los de las columnas de la tabla, en px, por los que dicen sus celdas; nil si de
// alguna no se sabe.
func (t *xtable) anchosDeColumna() []float64 {
	if t.anchos != nil {
		return t.anchos
	}
	anchos := make([]float64, t.cols)
	for _, fila := range t.rows {
		for j, c := range fila {
			if cs, _ := c.span(); j >= t.cols || c.covered || cs > 1 || anchos[j] > 0 {
				continue
			}
			if v, ok := valorCSS(leerCSS(c.css), "width"); ok {
				anchos[j], _ = pxDeCSS(v, 12)
			}
		}
	}
	if slices.ContainsFunc(anchos, func(a float64) bool { return a <= 0 }) {
		return nil
	}
	return anchos
}

// propsTablaODF son las de la tabla: su ancho, que es el que dice o el de sus columnas, y su sitio.
func propsTablaODF(css string, anchos []float64) string {
	ds := leerCSS(css)
	v, _ := valorCSS(ds, "width")
	ancho, _ := pxDeCSS(v, 12)
	if ancho <= 0 {
		for _, a := range anchos {
			ancho += a
		}
	}
	const junta = ` table:border-model="collapsing"` // un borde entre dos celdas, no uno de cada una
	if ancho <= 0 {
		return junta
	}
	izq, _ := valorCSS(ds, "margin-left")
	der, _ := valorCSS(ds, "margin-right")
	sitio := ` table:align="left"`
	switch px, ok := pxDeCSS(izq, 12); {
	case izq == "auto" && der == "auto":
		sitio = ` table:align="center"`
	case izq == "auto":
		sitio = ` table:align="right"`
	case ok && px > 0:
		sitio += ` fo:margin-left="` + ptPx(px) + `"`
	}
	return ` style:width="` + ptPx(ancho) + `"` + sitio + junta
}

// estiloDeCelda es el atributo de estilo de una celda; conBorde es que la tabla dice los suyos.
func (w *odtWriter) estiloDeCelda(css string, conBorde bool) string {
	ds := leerCSS(CSSDeEstilo(css, DeParrafo))
	ds = slices.DeleteFunc(ds, func(d DeclaracionCSS) bool {
		return d[0] != "background-color" && d[0] != "padding" && !strings.HasPrefix(d[0], "border")
	})
	props, _ := propsODF(ds)
	switch v, _ := valorCSS(leerCSS(css), "vertical-align"); v {
	case "middle", "bottom":
		props += ` style:vertical-align="` + v + `"`
	}
	if conBorde {
		return w.estiloODF("table-cell", "Celda", props)
	}
	if !strings.Contains(props, "fo:padding") {
		props += " " + rellenoCuadricula
	}
	return w.estiloODF("table-cell", cuadricula, props+" "+bordeCuadricula)
}

// tabla escribe una corriente.
func (w *odtWriter) tabla(t *xtable) {
	anchos := t.anchosDeColumna()
	w.body.WriteString(`<table:table table:name="Tabla"` + w.tablaQueEmpieza(propsTablaODF(t.css, anchos)) + plantillaODF(t.estilo) + `>`)
	if anchos == nil {
		w.body.WriteString(`<table:table-column table:number-columns-repeated="` + strconv.Itoa(t.cols) + `"/>`)
	}
	for _, a := range anchos {
		w.body.WriteString(`<table:table-column` + w.estiloODF("table-column", "Columna", `style:column-width="`+ptPx(a)+`"`) + `/>`)
	}
	conBorde := t.conBorde()
	for _, row := range t.rows {
		w.body.WriteString(`<table:table-row>`)
		for _, cell := range row {
			if cell.covered {
				w.body.WriteString(`<table:covered-table-cell/>`)
				continue
			}
			w.body.WriteString(`<table:table-cell` + w.estiloDeCelda(cell.css, conBorde) + ` office:value-type="string"`)
			cs, rs := cell.span()
			if cs > 1 {
				w.body.WriteString(` table:number-columns-spanned="` + strconv.Itoa(cs) + `"`)
			}
			if rs > 1 {
				w.body.WriteString(` table:number-rows-spanned="` + strconv.Itoa(rs) + `"`)
			}
			w.body.WriteString(`>`)
			w.contenidoDeCelda(cell)
			w.body.WriteString(`</table:table-cell>`)
		}
		w.body.WriteString(`</table:table-row>`)
	}
	w.body.WriteString(`</table:table>`)
}

// partesODF son los atributos de `table:table` que encienden cada parte de su plantilla.
var partesODF = [][2]string{
	{"use-first-row-styles", tablas.Encabezado},
	{"use-last-row-styles", tablas.Total},
	{"use-first-column-styles", tablas.Primera},
	{"use-last-column-styles", tablas.Ultima},
	{"use-banding-rows-styles", tablas.Filas},
	{"use-banding-columns-styles", tablas.Columnas},
}

// plantillaODF dice el estilo de una tabla como su plantilla (§19.732).
func plantillaODF(e tablas.Estilo) string {
	if !e.Hay() {
		return ""
	}
	out := ` table:template-name="` + prefijoEstiloTabla + e.ID() + `"`
	for _, p := range partesODF {
		out += ` table:` + p[0] + `="` + strconv.FormatBool(e.Con(p[1])) + `"`
	}
	return out
}

// estiloDeTablaODF es lo inverso de plantillaODF; el valor cero, si la plantilla no es de las nuestras.
func estiloDeTablaODF(se xml.StartElement) tablas.Estilo {
	id, ok := strings.CutPrefix(attrLocal(se, "template-name"), prefijoEstiloTabla)
	if !ok {
		return tablas.Estilo{}
	}
	var partes []string
	for _, p := range partesODF {
		if attrLocal(se, p[0]) == "true" {
			partes = append(partes, p[1])
		}
	}
	return tablas.PorID(id, partes...)
}

// conBorde dice si las celdas de la tabla traen sus bordes.
func (t *xtable) conBorde() bool {
	return slices.ContainsFunc(t.rows, func(fila []xcell) bool {
		return slices.ContainsFunc(fila, func(c xcell) bool { return strings.Contains(c.css, "border") })
	})
}

// cssTablaODF es lo inverso de propsTablaODF. La que llega de margen a margen no dice ancho.
func (p odfPropios) cssTablaODF(nombre string) string {
	s := p.auto("table", nombre)
	if s == nil {
		return ""
	}
	dice := s.Tabla.mapa()
	var css docxCSS
	sitio := dice["align"]
	if sitio != "left" && sitio != "center" && sitio != "right" {
		return ""
	}
	css.add("width", pxDeODF(dice["width"]))
	switch sitio {
	case "center":
		css.add("margin-left", "auto")
		css.add("margin-right", "auto")
	case "right":
		css.add("margin-left", "auto")
	default:
		css.add("margin-left", pxDeODF(dice["margin-left"]))
	}
	return css.String()
}

// anchosODF son, en px, los de las columnas que dice un table:table-column; 0, el que no se sabe.
func (p odfPropios) anchosODF(t xml.StartElement) []float64 {
	px := 0.0
	if s := p.auto("table-column", attrLocal(t, "style-name")); s != nil {
		px, _ = pxDeCSS(medidaDeODF(s.Columna.mapa()["column-width"]), 12)
	}
	n := min(max(atoiDefault(attrLocal(t, "number-columns-repeated"), 1), 1), maxColumnasODF)
	return slices.Repeat([]float64{px}, n)
}

// maxColumnasODF acota lo que un fichero ajeno puede hacer repetir.
const maxColumnasODF = 1024

// tablasAutomaticasODF son los estilos automáticos de las celdas y las columnas de una presentación. El formato de su
// texto lo lee odfStyleInfo.
func tablasAutomaticasODF(content []byte) map[string]*odfComun {
	estilos := leerPropiosODF(nil, content).automatico
	maps.DeleteFunc(estilos, func(_ string, s *odfComun) bool {
		return s.Familia != "table-cell" && s.Familia != "table-column"
	})
	return estilos
}

// cssCeldaODF es lo inverso de estiloDeCelda, con el ancho de sus columnas.
func (p odfPropios) cssCeldaODF(nombre string, anchos []float64) string {
	var css docxCSS
	if s := p.auto("table-cell", nombre); s != nil {
		ds := leerCSS(CSSDeEstilo(cssDeODF(s.Celda.Atributos), DeParrafo))
		for _, d := range ds {
			suya := !strings.HasPrefix(nombre, cuadricula) || d[0] != "border" && (d[0] != "padding" || d[1] != "3.8px")
			if suya && d[1] != "transparent" {
				css.add(d[0], d[1])
			}
		}
		if v := s.Celda.mapa()["vertical-align"]; v == "middle" || v == "bottom" {
			css.add("vertical-align", v)
		}
	}
	ancho := 0.0
	for _, a := range anchos {
		if a <= 0 {
			return css.String()
		}
		ancho += a
	}
	if ancho > 0 {
		css.add("width", docxNum(ancho)+"px")
	}
	return css.String()
}

// pxDeODF es una medida de ODF en px, o "" si no lo es o es 0.
func pxDeODF(v string) string {
	px, ok := pxDeCSS(medidaDeODF(v), 12)
	if !ok || px <= 0 {
		return ""
	}
	return docxNum(px) + "px"
}

// mapa son los atributos por su nombre.
func (p odfPropsDe) mapa() map[string]string {
	return maps.Collect(func(yield func(string, string) bool) {
		for _, a := range p.Atributos {
			if !yield(a.Name.Local, strings.TrimSpace(a.Value)) {
				return
			}
		}
	})
}
