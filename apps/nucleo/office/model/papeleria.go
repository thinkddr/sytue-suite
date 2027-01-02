// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"math"
	"slices"
	"strconv"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/office/papeleria"
	"git.sytue.eu/sytue/one/apps/nucleo/pdfdoc"
)

// Las HOJAS DE ETIQUETAS y los SOBRES en los ficheros (office/papeleria). Lo que importa de ellos es
// que cada cosa caiga en su sitio del papel: columnas y filas de medida exacta, sin bordes, en una
// página de su tamaño y con sus márgenes, y sin nada delante —ni el título del documento— que lo baje.
//
// Que la tabla es una pieza, y cuál, va en su nombre: el de la tabla en .odt y el texto alternativo en
// .docx. Es lo que devuelve la pieza al volver a abrir el fichero.

// prefijoPieza empieza el nombre. Writer no admite en el de una tabla ni espacios ni puntos.
const prefijoPieza = "Sytue_"

func nombreDePieza(p papeleria.Pieza) string {
	return prefijoPieza + strings.NewReplacer(" ", "_", ".", "-").Replace(p.String())
}

func piezaDeNombre(nombre string) *papeleria.Pieza {
	v, ok := strings.CutPrefix(nombre, prefijoPieza)
	if !ok {
		return nil
	}
	p, ok := papeleria.Leer(strings.NewReplacer("_", " ", "-", ".").Replace(v))
	if !ok {
		return nil
	}
	return &p
}

// piezaDe es la primera pieza del documento, o nil.
func piezaDe(blocks []xblock) *papeleria.Pieza {
	for _, b := range blocks {
		if b.table != nil && b.table.pieza != nil {
			return b.table.pieza
		}
	}
	return nil
}

// tituloImpreso es el título que se escribe delante del documento: en una hoja de etiquetas o un
// sobre, ninguno.
func tituloImpreso(title string, blocks []xblock) string {
	if piezaDe(blocks) != nil {
		return ""
	}
	return title
}

// conPaginaDePieza le pone al documento la página de su pieza, que es la que la deja en su sitio.
func (d *xdoc) conPaginaDePieza() {
	p := piezaDe(d.blocks)
	if p == nil {
		return
	}
	pag := &xpagina{ancho: papeleria.PX(p.PapelAncho), alto: papeleria.PX(p.PapelAlto)}
	for i, m := range p.Margenes() {
		pag.margenes[i] = papeleria.PX(m)
	}
	pag.color = d.hojas[0].papel().color
	d.hojas[0].pagina = pag
}

// deImportada hace de t la pieza que dice su nombre, si su rejilla es la de esa pieza: las medidas
// salen de ella y no del fichero, que las trae redondeadas.
func (t *xtable) deImportada(p *papeleria.Pieza) {
	if p == nil || t == nil || len(t.rows)%p.FilasPorHoja() != 0 || t.cols != len(p.Anchos()) {
		return
	}
	for _, fila := range t.rows {
		if slices.ContainsFunc(fila, func(c xcell) bool { return c.covered || c.colspan > 1 || c.rowspan > 1 }) {
			return
		}
	}
	t.pieza, t.css = p, p.EstiloTabla()
	for i, fila := range t.rows {
		for j := range fila {
			c := &fila[j]
			css := p.EstiloCelda(i, j)
			if fondo, ok := valorCSS(leerCSS(c.css), "background-color"); ok {
				css += ";background-color:" + fondo
			}
			c.css = css
			for k := range c.paras {
				if q := &c.paras[k]; q.css == "" && q.style == "" && q.list == "" && tramosConTexto(q.runs) {
					q.css = papeleria.EstiloLinea
				}
			}
		}
	}
}

// sinFinDePieza quita el párrafo vacío que Word y Writer exigen detrás de la tabla.
func sinFinDePieza(blocks []xblock) []xblock {
	n := len(blocks)
	if n < 2 || blocks[n-1].para == nil || tramosConTexto(blocks[n-1].para.runs) {
		return blocks
	}
	if t := blocks[n-2].table; t == nil || t.pieza == nil {
		return blocks
	}
	return blocks[:n-1]
}

// ---- .docx ----

// twMM es una medida en milímetros en veinteavos de punto.
func twMM(mm float64) string { return strconv.Itoa(int(math.Round(mm * 1440 / 25.4))) }

// finDePiezaDocx es el párrafo de detrás: de un punto, que es lo que sobra en la página.
const finDePiezaDocx = `<w:p><w:pPr><w:spacing w:before="0" w:after="0" w:line="20" w:lineRule="exact"/><w:rPr><w:sz w:val="2"/></w:rPr></w:pPr></w:p>`

func (w *docxWriter) pieza(t *xtable) {
	p := t.pieza
	anchos, altos := p.Anchos(), p.Altos()
	total := 0.0
	for _, a := range anchos {
		total += a
	}
	margen := ""
	for _, lado := range []string{"top", "left", "bottom", "right"} {
		margen += `<w:` + lado + ` w:w="0" w:type="dxa"/>`
	}
	w.body.WriteString(`<w:tbl><w:tblPr><w:tblW w:w="` + twMM(total) + `" w:type="dxa"/><w:tblInd w:w="0" w:type="dxa"/>` +
		`<w:tblLayout w:type="fixed"/><w:tblCellMar>` + margen + `</w:tblCellMar>` +
		`<w:tblCaption w:val="` + nombreDePieza(*p) + `"/></w:tblPr><w:tblGrid>`)
	for _, a := range anchos {
		w.body.WriteString(`<w:gridCol w:w="` + twMM(a) + `"/>`)
	}
	w.body.WriteString(`</w:tblGrid>`)
	for i, fila := range t.rows {
		w.body.WriteString(`<w:tr><w:trPr><w:cantSplit/><w:trHeight w:val="` + twMM(altos[i%len(altos)]) + `" w:hRule="exact"/>`)
		if r := revisionDeFila(fila); r != nil {
			w.body.WriteString(w.revisionSola(r))
		}
		w.body.WriteString(`</w:trPr>`)
		for _, c := range fila {
			w.celda(c, c.css, 1, "")
		}
		w.body.WriteString(`</w:tr>`)
	}
	w.body.WriteString(`</w:tbl>`)
}

// ---- .odt ----

func cmMM(mm float64) string { return strconv.FormatFloat(mm/10, 'f', 3, 64) + "cm" }

// finDePiezaODT es el estilo del párrafo de detrás.
const finDePiezaODT = "FinDePieza"

// pieza escribe la tabla con sus estilos: el de la tabla, los de sus columnas, los de las filas de una
// página y los de sus celdas.
func (w *odtWriter) pieza(t *xtable) {
	p := t.pieza
	w.nPieza++
	base := "Pieza" + strconv.Itoa(w.nPieza)
	empieza, numero := w.hoja.atributos()
	w.hoja, w.vacia = hojaODF{}, false
	estilo := func(nombre, familia, props string) {
		w.styles.WriteString(`<style:style style:name="` + base + nombre + `" style:family="` + familia + `"` + empieza + `>` + props + `</style:style>`)
		empieza = "" // la aplica la tabla, que es la primera
	}
	anchos, altos := p.Anchos(), p.Altos()
	total := 0.0
	for _, a := range anchos {
		total += a
	}
	estilo("", "table", `<style:table-properties style:width="`+cmMM(total)+`" table:align="left" fo:margin-top="0cm" fo:margin-bottom="0cm" table:border-model="collapsing"`+numero+`/>`)
	for i, a := range anchos {
		estilo("."+strconv.Itoa(i+1), "table-column", `<style:table-column-properties style:column-width="`+cmMM(a)+`"/>`)
	}
	for i, a := range altos {
		estilo(".F"+strconv.Itoa(i+1), "table-row", `<style:table-row-properties style:row-height="`+cmMM(a)+`" fo:keep-together="always"/>`)
	}
	w.body.WriteString(`<table:table table:name="` + nombreDePieza(*p) + `" table:style-name="` + base + `">`)
	for i := range anchos {
		w.body.WriteString(`<table:table-column table:style-name="` + base + "." + strconv.Itoa(i+1) + `"/>`)
	}
	celdas := map[string]string{} // propiedades -> estilo
	for i, fila := range t.rows {
		w.body.WriteString(`<table:table-row table:style-name="` + base + ".F" + strconv.Itoa(i%len(altos)+1) + `">`)
		for j, c := range fila {
			props := celdaODT(p, i, j, c.css)
			if celdas[props] == "" {
				celdas[props] = ".C" + strconv.Itoa(len(celdas)+1)
				estilo(celdas[props], "table-cell", props)
			}
			w.body.WriteString(`<table:table-cell table:style-name="` + base + celdas[props] + `" office:value-type="string">`)
			w.contenidoDeCelda(c)
			w.body.WriteString(`</table:table-cell>`)
		}
		w.body.WriteString(`</table:table-row>`)
	}
	w.body.WriteString(`</table:table>`)
}

// celdaODT son las propiedades de una celda: el relleno, sin borde, y cómo va su texto a lo alto.
func celdaODT(p *papeleria.Pieza, fila, col int, css string) string {
	r := p.Relleno(fila, col)
	ds := leerCSS(css)
	alto := map[string]string{"middle": "middle", "bottom": "bottom"}
	v, _ := valorCSS(ds, "vertical-align")
	out := `<style:table-cell-properties fo:padding-top="` + cmMM(r[0]) + `" fo:padding-right="` + cmMM(r[1]) +
		`" fo:padding-bottom="` + cmMM(r[2]) + `" fo:padding-left="` + cmMM(r[3]) + `" fo:border="none" style:vertical-align="` + cmpOr(alto[v], "top") + `"`
	if f, ok := valorCSS(ds, "background-color"); ok {
		if c := normalizeColor(f); c != "" {
			out += ` fo:background-color="#` + strings.ToLower(c) + `"`
		}
	}
	return out + `/>`
}

// finDePieza es el párrafo de detrás, de un punto.
func (w *odtWriter) finDePieza() {
	w.styles.WriteString(`<style:style style:name="` + finDePiezaODT + `" style:family="paragraph"><style:paragraph-properties fo:margin-top="0cm" fo:margin-bottom="0cm" fo:line-height="0.035cm"/>` +
		`<style:text-properties fo:font-size="1pt"/></style:style>`)
	w.body.WriteString(`<text:p text:style-name="` + finDePiezaODT + `"/>`)
}

// ---- .pdf ----

// uaPieza es la pieza a su tamaño, en puntos.
func uaPieza(t *xtable, inf *InformePDF) pdfdoc.TablaFija {
	p := t.pieza
	pt := func(mm float64) float64 { return mm * 72 / 25.4 }
	pts := func(v []float64) []float64 {
		out := make([]float64, len(v))
		for i, x := range v {
			out[i] = pt(x)
		}
		return out
	}
	m := p.Margenes()
	out := pdfdoc.TablaFija{
		Folio:  pdfdoc.Folio{Ancho: pt(p.PapelAncho), Alto: pt(p.PapelAlto), Arriba: pt(m[0]), Derecha: pt(m[1]), Abajo: pt(m[2]), Izquierda: pt(m[3])},
		Anchos: pts(p.Anchos()), Altos: pts(p.Altos()), Centrar: !p.Sobre,
		Relleno: func(fila, col int) [4]float64 {
			r := p.Relleno(fila, col)
			return [4]float64{pt(r[0]), pt(r[1]), pt(r[2]), pt(r[3])}
		},
		Filas: make([][]pdfdoc.Celda, len(t.rows)),
	}
	for i, fila := range t.rows {
		for _, c := range fila {
			cel := pdfdoc.Celda{}
			for _, q := range parrafosDe(nil, []xblock{{table: &xtable{rows: [][]xcell{{c}}}}}) {
				bs := uaParrafoDeCelda(*q, inf)
				if n := len(cel.Bloques); len(bs) == 0 && n > 0 && cel.Bloques[n-1].Parrafo != nil {
					cel.Bloques[n-1].Parrafo.Despues += p.Letra() // una línea en blanco
				}
				for _, b := range bs {
					if b.Parrafo != nil {
						b.Parrafo.Despues = 0 // las líneas de una dirección van juntas
						if b.Parrafo.Rol == "" {
							b.Parrafo.Tam = p.Letra()
						}
					}
					cel.Bloques = append(cel.Bloques, b)
				}
			}
			out.Filas[i] = append(out.Filas[i], cel)
		}
	}
	return out
}
