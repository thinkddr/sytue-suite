// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"strconv"
	"strings"
)

// LA MISMA HOJA EN .xlsx (ECMA-376), para que un código postal conserve su cero y un número
// largo sus cifras: al abrir un CSV los decide la hoja de cálculo.
//
// La suite ya exporta sus hojas (office/model), pero ese paquete importa este y trae la
// ofimática entera, que no puede viajar en el motor de PDF del navegador. Esto es una tabla de
// textos y números, y nada más. Las celdas son texto en línea: ninguna es una fórmula.

const (
	espacioOOXML  = "http://schemas.openxmlformats.org/spreadsheetml/2006/main"
	relacionOOXML = "http://schemas.openxmlformats.org/officeDocument/2006/relationships"
	// Lo que admite Excel: letras en una celda y columnas en una hoja.
	maxLetrasDeHoja   = 32767
	maxColumnasDeHoja = 16384
)

// partesXLSX son las que no dependen de la tabla. El estilo 1 es la negrita de los títulos.
var partesXLSX = [][2]string{
	{"[Content_Types].xml", `<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">` +
		`<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>` +
		`<Default Extension="xml" ContentType="application/xml"/>` +
		`<Override PartName="/xl/workbook.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"/>` +
		`<Override PartName="/xl/worksheets/sheet1.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/>` +
		`<Override PartName="/xl/styles.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.styles+xml"/></Types>`},
	{"_rels/.rels", `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` +
		`<Relationship Id="rId1" Type="` + relacionOOXML + `/officeDocument" Target="xl/workbook.xml"/></Relationships>`},
	{"xl/workbook.xml", `<workbook xmlns="` + espacioOOXML + `" xmlns:r="` + relacionOOXML + `">` +
		`<sheets><sheet name="1" sheetId="1" r:id="rId1"/></sheets></workbook>`},
	{"xl/_rels/workbook.xml.rels", `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` +
		`<Relationship Id="rId1" Type="` + relacionOOXML + `/worksheet" Target="worksheets/sheet1.xml"/>` +
		`<Relationship Id="rId2" Type="` + relacionOOXML + `/styles" Target="styles.xml"/></Relationships>`},
	{"xl/styles.xml", `<styleSheet xmlns="` + espacioOOXML + `">` +
		`<fonts count="2"><font><sz val="11"/><name val="Calibri"/></font><font><b/><sz val="11"/><name val="Calibri"/></font></fonts>` +
		`<fills count="2"><fill><patternFill patternType="none"/></fill><fill><patternFill patternType="gray125"/></fill></fills>` +
		`<borders count="1"><border><left/><right/><top/><bottom/><diagonal/></border></borders>` +
		`<cellStyleXfs count="1"><xf numFmtId="0" fontId="0" fillId="0" borderId="0"/></cellStyleXfs>` +
		`<cellXfs count="2"><xf numFmtId="0" fontId="0" fillId="0" borderId="0" xfId="0"/>` +
		`<xf numFmtId="0" fontId="1" fillId="0" borderId="0" xfId="0" applyFont="1"/></cellXfs></styleSheet>`},
}

func hojaXLSX(titulos []string, filas [][]celdaDeHoja) ([]byte, error) {
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	parte := func(nombre, xml string) error {
		w, err := z.Create(nombre)
		if err == nil {
			_, err = w.Write([]byte(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` + "\n" + xml))
		}
		return err
	}
	for _, p := range partesXLSX {
		if err := parte(p[0], p[1]); err != nil {
			return nil, err
		}
	}
	// La fila de los títulos y la columna de los nombres no se van al desplazarse.
	hoja := bytes.NewBufferString(`<worksheet xmlns="` + espacioOOXML + `"><sheetViews><sheetView workbookViewId="0">` +
		`<pane xSplit="1" ySplit="1" topLeftCell="B2" activePane="bottomRight" state="frozen"/></sheetView></sheetViews>` +
		`<cols><col min="1" max="` + strconv.Itoa(len(titulos)) + `" width="22" customWidth="1"/></cols><sheetData>`)
	cabecera := make([]celdaDeHoja, len(titulos))
	for i, t := range titulos {
		cabecera[i].texto = t
	}
	filaXLSX(hoja, 1, cabecera, ` s="1"`)
	for i, fila := range filas {
		filaXLSX(hoja, i+2, fila, "")
	}
	hoja.WriteString(`</sheetData></worksheet>`)
	if err := parte("xl/worksheets/sheet1.xml", hoja.String()); err != nil {
		return nil, err
	}
	err := z.Close()
	return b.Bytes(), err
}

func filaXLSX(b *bytes.Buffer, n int, fila []celdaDeHoja, estilo string) {
	num := strconv.Itoa(n)
	b.WriteString(`<row r="` + num + `">`)
	for i, c := range fila {
		if c.texto == "" {
			continue
		}
		b.WriteString(`<c r="` + letraDeColumna(i) + num + `"` + estilo)
		if c.esNumero {
			b.WriteString(`><v>` + c.texto + `</v></c>`)
			continue
		}
		texto := c.texto
		if letras := []rune(texto); len(letras) > maxLetrasDeHoja {
			texto = string(letras[:maxLetrasDeHoja])
		}
		b.WriteString(` t="inlineStr"><is><t xml:space="preserve">`)
		_ = xml.EscapeText(b, []byte(strings.ReplaceAll(texto, "\r\n", "\n")))
		b.WriteString(`</t></is></c>`)
	}
	b.WriteString(`</row>`)
}

// letraDeColumna es el nombre de la columna 0-based: A… Z, AA y siguientes.
func letraDeColumna(i int) string {
	s := ""
	for i++; i > 0; i = (i - 1) / 26 {
		s = string(rune('A'+(i-1)%26)) + s
	}
	return s
}
