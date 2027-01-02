// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"encoding/json"
	"fmt"
	"maps"
	"strings"
	"testing"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"

	"git.sytue.eu/sytue/one/apps/nucleo/office/tablas"
)

// tablaVestida es una de 5 × 4 con ese estilo, como la deja el editor. La celda de la primera columna de
// la segunda fila ocupa dos filas; la última de la última, su anterior también.
func tablaVestida(e tablas.Estilo, texto, css func(f, c int) string) string {
	const filas, columnas = 5, 4
	sitios := make([]tablas.Sitio, 0, filas*columnas)
	for f := range filas {
		for c := range columnas {
			s := tablas.Sitio{F: f, C: c, Filas: 1, Columnas: 1}
			switch {
			case f == 2 && c == 0, f == 4 && c == 3:
				continue
			case f == 1 && c == 0:
				s.Filas = 2
			case f == 4 && c == 2:
				s.Columnas = 2
			}
			sitios = append(sitios, s)
		}
	}
	var b strings.Builder
	b.WriteString(`<table data-estilo-tabla="` + e.String() + `"><tbody>`)
	fila := -1
	for k, a := range e.Aspectos(sitios, filas, columnas) {
		s := sitios[k]
		if s.F != fila {
			if fila >= 0 {
				b.WriteString(`</tr>`)
			}
			b.WriteString(`<tr>`)
			fila = s.F
		}
		b.WriteString(`<td`)
		if s.Filas > 1 {
			fmt.Fprintf(&b, ` rowspan="%d"`, s.Filas)
		}
		if s.Columnas > 1 {
			fmt.Fprintf(&b, ` colspan="%d"`, s.Columnas)
		}
		b.WriteString(` style="` + conAspecto(css(s.F, s.C), a) + `">` + texto(s.F, s.C) + `</td>`)
	}
	return b.String() + `</tr></tbody></table>`
}

// aspectoDeCeldas es lo que se ve de cada celda de la primera tabla: fondo, tinta, negrita y bordes, y su
// HTML.
func aspectoDeCeldas(t *testing.T, documento string) (estilo string, celdas []string) {
	t.Helper()
	raiz, err := html.Parse(strings.NewReader(documento))
	if err != nil {
		t.Fatal(err)
	}
	var ver func(n *html.Node)
	ver = func(n *html.Node) {
		switch n.DataAtom {
		case atom.Table:
			estilo = attr(n, tablas.Atributo)
		case atom.Td:
			css := estiloCSS(attr(n, "style"))
			s := cmpOr(normalizeColor(cmpOr(css["background-color"], css["background"])), "-") + " " + cmpOr(normalizeColor(css["color"]), "-") + " " + cmpOr(css["font-weight"], "-")
			for _, l := range tablas.Lados {
				s += " " + strings.ToUpper(cmpOr(css["border-"+l], css["border"]))
			}
			var dentro strings.Builder
			for c := n.FirstChild; c != nil; c = c.NextSibling {
				_ = html.Render(&dentro, c)
			}
			celdas = append(celdas, s+" | "+dentro.String())
		default: // lo demás no se ve
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			ver(c)
		}
	}
	ver(raiz)
	return estilo, celdas
}

// TestLosEstilosDeTablaVanYVuelven: cada estilo de la galería, con unas partes o con otras, vuelve de Word,
// de PowerPoint y de OpenDocument con su nombre y con el mismo aspecto en cada celda.
func TestLosEstilosDeTablaVanYVuelven(t *testing.T) {
	t.Parallel()
	porCSS := func(f, c int) string {
		if f == 3 && c == 1 {
			return "background-color:#FEF08A" // puesto a mano
		}
		return ""
	}
	partes := [][]string{{"encabezado", "filas"}, tablas.Partes, {"total", "ultima"}, {"encabezado", "columnas", "primera"}, nil}
	n := 0
	for _, familia := range tablas.Familias {
		for _, color := range tablas.Colores {
			e := tablas.PorID(familia+"-"+color, partes[n%len(partes)]...)
			n++
			porTexto := func(f, c int) string {
				if f == 0 && c == 1 && e.Con(tablas.Encabezado) {
					return `<span style="font-weight:400">sin negrita</span>`
				}
				return fmt.Sprintf("c%d%d", f, c)
			}
			va := tablaVestida(e, porTexto, porCSS)
			estilo, quiero := aspectoDeCeldas(t, va)
			compara := func(donde, vuelta string) {
				t.Helper()
				got, celdas := aspectoDeCeldas(t, vuelta)
				if got != estilo {
					t.Errorf("%s %s: vuelve con el estilo %q", donde, e, got)
				}
				if len(celdas) != len(quiero) {
					t.Errorf("%s %s: vuelven %d celdas de %d", donde, e, len(celdas), len(quiero))
					return
				}
				for k := range quiero {
					if celdas[k] != quiero[k] {
						t.Errorf("%s %s, celda %d:\n vuelve %s\n quiero %s", donde, e, k, celdas[k], quiero[k])
						return
					}
				}
			}
			for _, f := range []BlobFormat{FormatOOXML, FormatODF} {
				_, vuelta := idaYVuelta(t, va, f)
				compara("documento "+string(f), vuelta)
				if limpio := SanearContenido("doc:html", vuelta); limpio != vuelta {
					t.Errorf("lo importado cambia al sanearlo, %s", difiere(vuelta, limpio))
				}
				caja, _ := json.Marshal(va)
				modelo := `{"slides":[{"boxes":[{"x":10,"y":10,"w":50,"h":50,"html":` + string(caja) + `}]}]}`
				data, _, ext, err := Export(KindPresentation, "x", stateWithContent(t, "doc:slides", modelo), f)
				if err != nil {
					t.Fatal(err)
				}
				compara("presentación "+string(f), reimportar(t, "x."+ext, data).Slides[0].Boxes[0].HTML)
			}
		}
	}
}

// TestEnOfficeElEstiloMandaEnLasCeldas: la tabla apunta a su estilo y las celdas no repiten lo que les da,
// así que en Word y en PowerPoint se puede elegir otro.
func TestEnOfficeElEstiloMandaEnLasCeldas(t *testing.T) {
	t.Parallel()
	e := tablas.PorID("media-blue", "encabezado", "filas")
	va := `<table data-estilo-tabla="` + e.String() + `"><tbody>`
	sitios := []tablas.Sitio{{F: 0, C: 0, Filas: 1, Columnas: 1}, {F: 1, C: 0, Filas: 1, Columnas: 1}, {F: 2, C: 0, Filas: 1, Columnas: 1}}
	for _, a := range e.Aspectos(sitios, 3, 1) {
		va += `<tr><td style="` + conAspecto("", a) + `">x</td></tr>`
	}
	va += `</tbody></table>`
	partes, _ := idaYVuelta(t, va, FormatOOXML)
	doc := partes["word/document.xml"]
	mustContain(t, "la tabla", doc, `<w:tblPr><w:tblStyle w:val="SytueTabla-media-blue"/>`)
	mustContain(t, "la tabla", doc, `<w:tblLook w:val="0420" w:firstRow="1" w:lastRow="0" w:firstColumn="0" w:lastColumn="0" w:noHBand="0" w:noVBand="1"/></w:tblPr>`)
	for _, no := range []string{"tcBorders", "tblBorders", "w:shd", "<w:b/>", "FFFFFF"} {
		if strings.Contains(doc, no) {
			t.Errorf("la celda repite %s, que lo da el estilo", no)
		}
	}
	hoja := partes["word/styles.xml"]
	if n := strings.Count(hoja, `w:type="table"`); n != 1 {
		t.Errorf("hay %d estilos de tabla, no el que se usa", n)
	}
	mustContain(t, "el estilo", hoja, `<w:tblStylePr w:type="firstRow"><w:rPr><w:b/><w:bCs/><w:color w:val="FFFFFF"/></w:rPr><w:tcPr><w:tcBorders>`)
	mustContain(t, "el estilo", hoja, `<w:tblStylePr w:type="band1Horz"><w:tcPr><w:shd w:val="clear" w:color="auto" w:fill="EFF6FF"/></w:tcPr></w:tblStylePr></w:style></w:styles>`)

	caja, _ := json.Marshal(va)
	data, _, _, err := Export(KindPresentation, "x", stateWithContent(t, "doc:slides", `{"slides":[{"boxes":[{"x":10,"y":10,"w":50,"h":50,"html":`+string(caja)+`}]}]}`), FormatOOXML)
	if err != nil {
		t.Fatal(err)
	}
	partes = zipParts(t, data)
	diapo := partes["ppt/slides/slide1.xml"]
	mustContain(t, "la tabla", diapo, `<a:tblPr firstRow="1" bandRow="1"><a:tableStyleId>`+guidDeEstilo(e)+`</a:tableStyleId></a:tblPr>`)
	if strings.Contains(diapo, `b="1"`) || strings.Contains(diapo, "<a:lnL") || strings.Contains(diapo, "2563EB") {
		t.Error("la celda repite lo que da el estilo:\n", diapo)
	}
	mustContain(t, "los estilos", partes["ppt/tableStyles.xml"], `<a:tblStyle styleId="`+guidDeEstilo(e)+`" styleName="Sytue media-blue"><a:wholeTbl>`)
	mustContain(t, "los tipos", partes["[Content_Types].xml"], `<Override PartName="/ppt/tableStyles.xml"`)
	mustContain(t, "las relaciones", partes["ppt/_rels/presentation.xml.rels"], `Target="tableStyles.xml"`)
}

// TestLaRayaDelEncabezadoAjenoEsLaSuya: en un estilo de PowerPoint, la raya de abajo del encabezado es la
// de debajo de la primera fila, con su grosor.
func TestLaRayaDelEncabezadoAjenoEsLaSuya(t *testing.T) {
	t.Parallel()
	lados := bordesDePartePML("firstRow", 0, 0, 0, 3, 2)
	if !maps.Equal(lados, map[string]string{"lnL": "left", "lnR": "insideV", "lnT": "top", "lnB": "bottom"}) {
		t.Error(lados)
	}
	if lados = bordesDePartePML("wholeTbl", 1, 1, 1, 3, 2); !maps.Equal(lados, map[string]string{"lnL": "insideV", "lnR": "right", "lnT": "insideH", "lnB": "insideH"}) {
		t.Error(lados)
	}
	if got := (&pptxDec{wEMU: slideWEMU}).grosorDeLinea("38100"); got != 3 {
		t.Error(got)
	}
}
