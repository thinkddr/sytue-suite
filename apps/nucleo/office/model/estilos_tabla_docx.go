// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"cmp"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/office/tablas"
)

// Los estilos de tabla en Word: un w:style de tipo tabla (§17.7.6) por cada uno que use el documento.

// prefijoEstiloTabla es con lo que empieza el styleId de los nuestros.
const prefijoEstiloTabla = "SytueTabla-"

// partesDeLook son los bits de tblLook, con su atributo, de cada parte. Los de las bandas dicen que NO
// las hay.
var partesDeLook = []struct {
	parte, atributo string
	bit             int
	alReves         bool
}{
	{tablas.Encabezado, "firstRow", lookPrimeraFila, false},
	{tablas.Total, "lastRow", lookUltimaFila, false},
	{tablas.Primera, "firstColumn", lookPrimeraCol, false},
	{tablas.Ultima, "lastColumn", lookUltimaCol, false},
	{tablas.Filas, "noHBand", lookSinBandasF, true},
	{tablas.Columnas, "noVBand", lookSinBandasC, true},
}

// lookDocx es el tblLook de una tabla con ese estilo.
func lookDocx(e tablas.Estilo) string {
	val := 0x10000 // para que salga con sus cuatro cifras
	var atributos strings.Builder
	for _, p := range partesDeLook {
		n := "0"
		if e.Con(p.parte) != p.alReves {
			val |= p.bit
			n = "1"
		}
		atributos.WriteString(` w:` + p.atributo + `="` + n + `"`)
	}
	return `<w:tblLook w:val="` + strings.ToUpper(strconv.FormatInt(int64(val), 16))[1:] + `"` + atributos.String() + `/>`
}

// estiloDeTablaDocx es el estilo de una tabla de Word que apunta a uno nuestro; el valor cero, si no.
func estiloDeTablaDocx(id string, look *int) tablas.Estilo {
	suyo, ok := strings.CutPrefix(id, prefijoEstiloTabla)
	if !ok {
		return tablas.Estilo{}
	}
	l := lookPorDefecto
	if look != nil {
		l = *look
	}
	var partes []string
	for _, p := range partesDeLook {
		if (l&p.bit != 0) != p.alReves {
			partes = append(partes, p.parte)
		}
	}
	return tablas.PorID(suyo, partes...)
}

// sinPintura quita los bordes y el fondo.
func (c *docxCeldaPr) sinPintura() {
	c.bordes, c.shd = docxCeldaPr{}.bordes, nil
}

var reEstiloTabla = regexp.MustCompile(`<w:tblStyle w:val="` + prefijoEstiloTabla + `([a-z]+-[a-z]+)"/>`)

// conEstilosDeTabla es styles.xml con los estilos de tabla que usan las partes del paquete.
func conEstilosDeTabla(hoja string, partes map[string]string) string {
	usados := map[string]bool{}
	for _, xml := range partes {
		for _, m := range reEstiloTabla.FindAllStringSubmatch(xml, -1) {
			usados[m[1]] = true
		}
	}
	var b strings.Builder
	for _, id := range slices.Sorted(maps.Keys(usados)) {
		b.WriteString(estiloDeTablaXML(tablas.PorID(id)))
	}
	return strings.Replace(hoja, finEstilosDocx, b.String()+finEstilosDocx, 1)
}

// estiloDeTablaXML es el w:style de uno.
func estiloDeTablaXML(e tablas.Estilo) string {
	const sinFondo = `<w:shd w:val="clear" w:color="auto" w:fill="auto"/>`
	d := e.Definicion()
	fondo := func(p tablas.Parte) string {
		if p.Fondo == "" {
			return ""
		}
		return `<w:shd w:val="clear" w:color="auto" w:fill="` + p.Fondo + `"/>`
	}
	var b strings.Builder
	b.WriteString(`<w:style w:type="table" w:customStyle="1" w:styleId="` + prefijoEstiloTabla + e.ID() + `"><w:name w:val="Sytue ` + e.ID() + `"/><w:uiPriority w:val="99"/>` +
		`<w:tblPr><w:tblStyleRowBandSize w:val="1"/><w:tblStyleColBandSize w:val="1"/>` + bordesDeParteDocx("tblBorders", d.Toda) + `</w:tblPr>`)
	if f := fondo(d.Toda); f != "" {
		b.WriteString(`<w:tcPr>` + f + `</w:tcPr>`)
	}
	parte := func(tipo string, p tablas.Parte, sinDecir string) {
		b.WriteString(`<w:tblStylePr w:type="` + tipo + `">`)
		if p.Negrita {
			tinta := ""
			if p.Tinta != "" {
				tinta = `<w:color w:val="` + p.Tinta + `"/>`
			}
			b.WriteString(`<w:rPr><w:b/><w:bCs/>` + tinta + `</w:rPr>`)
		}
		if celda := bordesDeParteDocx("tcBorders", p) + cmp.Or(fondo(p), sinDecir); celda != "" {
			b.WriteString(`<w:tcPr>` + celda + `</w:tcPr>`)
		}
		b.WriteString(`</w:tblStylePr>`)
	}
	// Las columnas alternas no entran en el encabezado ni en los totales: sin fondo suyo, lo dicen.
	parte("firstRow", d.Encabezado, sinFondo)
	parte("lastRow", d.Total, sinFondo)
	parte("firstCol", d.Extremo, "")
	parte("lastCol", d.Extremo, "")
	parte("band1Vert", d.Banda, "")
	parte("band1Horz", d.Banda, "")
	return b.String() + `</w:style>`
}

// bordesDeParteDocx son las rayas de una parte en `tblBorders` o `tcBorders`; "" si no dice ninguna.
func bordesDeParteDocx(nombre string, p tablas.Parte) string {
	var b strings.Builder
	for _, l := range []struct {
		lado string
		raya tablas.Raya
	}{
		{"top", p.Arriba},
		{"left", p.Lados},
		{"bottom", p.Abajo},
		{"right", p.Lados},
		{"insideH", p.EntreFilas},
		{"insideV", p.EntreColumnas},
	} {
		if l.raya.Px > 0 {
			b.WriteString(bordeDocx(l.lado, l.raya.CSS()))
		}
	}
	if b.Len() == 0 {
		return ""
	}
	return `<w:` + nombre + `>` + b.String() + `</w:` + nombre + `>`
}
