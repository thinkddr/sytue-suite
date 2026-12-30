// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/office/tablas"
)

// Los estilos de tabla en PowerPoint: un `a:tblStyle` (§20.1.4.2.26) en ppt/tableStyles.xml por cada uno
// que use la presentación. PowerPoint los cita por un GUID, así que el de cada uno es siempre el mismo.

// guidEstiloTabla es el de los nuestros; las dos cifras que faltan son su familia y su color.
const guidEstiloTabla = "{7C1E5B0A-93D4-4F6E-8A27-51C0D9E4B6%d%d}"

func guidDeEstilo(e tablas.Estilo) string {
	return fmt.Sprintf(guidEstiloTabla, slices.Index(tablas.Familias, e.Familia), slices.Index(tablas.Colores, e.Color))
}

// partesPptx son los atributos de `a:tblPr` que encienden cada parte.
var partesPptx = [][2]string{
	{"firstRow", tablas.Encabezado},
	{"firstCol", tablas.Primera},
	{"lastRow", tablas.Total},
	{"lastCol", tablas.Ultima},
	{"bandRow", tablas.Filas},
	{"bandCol", tablas.Columnas},
}

// tblPrPptx es el `a:tblPr` de una tabla con ese estilo.
func tblPrPptx(e tablas.Estilo) string {
	var b strings.Builder
	b.WriteString(`<a:tblPr`)
	for _, p := range partesPptx {
		if e.Con(p[1]) {
			b.WriteString(` ` + p[0] + `="1"`)
		}
	}
	return b.String() + `><a:tableStyleId>` + guidDeEstilo(e) + `</a:tableStyleId></a:tblPr>`
}

// estiloNuestro es el de la tabla si apunta a uno de los nuestros; el valor cero, si no.
func (t tablaPptx) estiloNuestro() tablas.Estilo {
	for _, familia := range tablas.Familias {
		for _, color := range tablas.Colores {
			e := tablas.Estilo{Familia: familia, Color: color}
			if !strings.EqualFold(guidDeEstilo(e), t.estilo) {
				continue
			}
			for _, p := range partesPptx {
				if t.partes[p[0]] {
					e.Partes = append(e.Partes, p[1])
				}
			}
			return tablas.PorID(e.ID(), e.Partes...) // las partes, en su orden
		}
	}
	return tablas.Estilo{}
}

// parteDeEstilos añade al paquete ppt/tableStyles.xml, si alguna tabla lleva estilo.
func (pb *pptxBuild) parteDeEstilos(presRels *relSet) {
	if len(pb.estilosTabla) == 0 {
		return
	}
	const nombre = "ppt/tableStyles.xml"
	var b strings.Builder
	// `def` es el que pone PowerPoint a una tabla nueva: su «Estilo medio 2 - Énfasis 1».
	b.WriteString(xmlHeader + `<a:tblStyleLst xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main" def="{5C22544A-7EE6-4342-B048-85BDC9FD1C3A}">`)
	for _, id := range slices.Sorted(maps.Keys(pb.estilosTabla)) {
		b.WriteString(estiloDeTablaPptx(tablas.PorID(id)))
	}
	b.WriteString(`</a:tblStyleLst>`)
	if pb.partes == nil {
		pb.partes = map[string]string{}
	}
	pb.partes[nombre] = "application/vnd.openxmlformats-officedocument.presentationml.tableStyles+xml"
	pb.media[nombre] = []byte(b.String())
	presRels.add("http://schemas.openxmlformats.org/officeDocument/2006/relationships/tableStyles", "tableStyles.xml", "")
}

// estiloDeTablaPptx es el `a:tblStyle` de uno, con sus partes en el orden del esquema.
func estiloDeTablaPptx(e tablas.Estilo) string {
	d := e.Definicion()
	var b strings.Builder
	b.WriteString(`<a:tblStyle styleId="` + guidDeEstilo(e) + `" styleName="Sytue ` + e.ID() + `">`)
	const nada = `<a:noFill/>`
	// sinRaya y sinFondo son lo que va donde la parte no los dice: en la tabla entera, que no los hay.
	parte := func(nombre string, p tablas.Parte, sinRaya, sinFondo string) {
		b.WriteString(`<a:` + nombre + `>`)
		if p.Negrita {
			b.WriteString(`<a:tcTxStyle b="on">`)
			if p.Tinta != "" {
				b.WriteString(`<a:srgbClr val="` + p.Tinta + `"/>`)
			}
			b.WriteString(`</a:tcTxStyle>`)
		}
		b.WriteString(`<a:tcStyle><a:tcBdr>` + bordesDePartePptx(p, sinRaya) + `</a:tcBdr>`)
		if p.Fondo != "" {
			b.WriteString(`<a:fill>` + lisoDML(p.Fondo) + `</a:fill>`)
		} else if sinFondo != "" {
			b.WriteString(`<a:fill>` + sinFondo + `</a:fill>`)
		}
		b.WriteString(`</a:tcStyle></a:` + nombre + `>`)
	}
	parte("wholeTbl", d.Toda, `<a:ln>`+nada+`</a:ln>`, nada)
	parte("band1H", d.Banda, "", "")
	parte("band1V", d.Banda, "", "")
	parte("lastCol", d.Extremo, "", "")
	parte("firstCol", d.Extremo, "", "")
	parte("lastRow", d.Total, "", nada) // las columnas alternas no entran en los totales ni en el encabezado
	parte("firstRow", d.Encabezado, "", nada)
	return b.String() + `</a:tblStyle>`
}

func lisoDML(color string) string {
	return `<a:solidFill><a:srgbClr val="` + color + `"/></a:solidFill>`
}

// bordesDePartePptx son los hijos del `a:tcBdr` de una parte; sinRaya es lo que va donde no dice ninguna.
func bordesDePartePptx(p tablas.Parte, sinRaya string) string {
	var b strings.Builder
	for _, l := range []struct {
		lado string
		raya tablas.Raya
	}{
		{"left", p.Lados},
		{"right", p.Lados},
		{"top", p.Arriba},
		{"bottom", p.Abajo},
		{"insideH", p.EntreFilas},
		{"insideV", p.EntreColumnas},
	} {
		linea := sinRaya
		if l.raya.Px > 0 {
			linea = `<a:ln w="` + emuPx(float64(l.raya.Px)) + `" cmpd="sng">` + lisoDML(l.raya.Color) + `</a:ln>`
		}
		if linea != "" {
			b.WriteString(`<a:` + l.lado + `>` + linea + `</a:` + l.lado + `>`)
		}
	}
	return b.String()
}

// bordePptx es la raya de un lado de una celda leída: su pintura y su grosor, en px del escenario.
type bordePptx struct {
	pinturaDML
	px float64
}

// grosorDeLinea es el de un `a:ln` (o un `a:lnL`…) en px; sin decirlo, 1, que es el de siempre.
func (p *pptxDec) grosorDeLinea(w string) float64 {
	emus := coordenada(w)
	if emus <= 0 {
		return 1
	}
	return cmp.Or(redondeo(emus/p.wEMU*960, 2), 1)
}
