// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package xlsmtest da a las pruebas un .xlsm con macros firmadas y un libro como los que exporta
// Calcus, para probar que las primeras vuelven a su fichero (model.ConMacrosDe).
package xlsmtest

import (
	"archive/zip"
	"bytes"
	"io"
	"strconv"
	"strings"
)

// Lo que tiene que quedar byte a byte: el proyecto de VBA (con la firma de un fichero compuesto), la
// firma digital y la relación entre los dos.
const (
	Proyecto      = "\xd0\xcf\x11\xe0\xa1\xb1\x1a\xe1 un proyecto \x00\xff\r\n que nadie lee"
	Firma         = "la firma \x00 del proyecto"
	RelsProyecto  = `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.microsoft.com/office/2006/relationships/vbaProjectSignature" Target="vbaProjectSignature.bin"/></Relationships>`
	RelacionMacro = `Type="http://schemas.microsoft.com/office/2006/relationships/vbaProject" Target="vbaProject.bin"/>`

	tipoLibro    = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"
	tipoConVBA   = "application/vnd.ms-excel.sheet.macroEnabled.main+xml"
	relDocumento = "http://schemas.openxmlformats.org/officeDocument/2006/relationships/"
)

// Partes son las de un .xlsm como los de Excel: las hojas «Datos» y «Informe», con el código Hoja1 y
// Hoja2, y el proyecto firmado. Cada prueba puede cambiar lo que quiera.
func Partes() map[string]string {
	p := partes("Hoja1", "Hoja2")
	p["[Content_Types].xml"] = strings.Replace(strings.Replace(p["[Content_Types].xml"], tipoLibro, tipoConVBA, 1), `</Types>`,
		`<Default Extension="bin" ContentType="application/vnd.ms-office.vbaProject"/>`+
			`<Override PartName="/xl/vbaProjectSignature.bin" ContentType="application/vnd.ms-office.vbaProjectSignature"/></Types>`, 1)
	p["xl/_rels/workbook.xml.rels"] = strings.Replace(p["xl/_rels/workbook.xml.rels"], `</Relationships>`,
		`<Relationship Id="rId9" `+RelacionMacro+`</Relationships>`, 1)
	p["xl/vbaProject.bin"], p["xl/vbaProjectSignature.bin"], p["xl/_rels/vbaProject.bin.rels"] = Proyecto, Firma, RelsProyecto
	return p
}

// Exportado es un .xlsx sin macros con una hoja por código, como los que exporta Calcus.
func Exportado(codigos ...string) []byte { return Zip(partes(codigos...)) }

func partes(codigos ...string) map[string]string {
	const sml = `xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"`
	nombres := []string{"Datos", "Informe", "Otra"}
	var hojas, rels strings.Builder
	p := map[string]string{
		"_rels/.rels": `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="` + relDocumento + `officeDocument" Target="xl/workbook.xml"/></Relationships>`,
		"[Content_Types].xml": `<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Default Extension="xml" ContentType="application/xml"/>` +
			`<Override PartName="/xl/workbook.xml" ContentType="` + tipoLibro + `"/></Types>`,
	}
	for i, c := range codigos {
		n := strconv.Itoa(i + 1)
		hojas.WriteString(`<sheet name="` + nombres[i] + `" sheetId="` + n + `" r:id="rId` + n + `"/>`)
		rels.WriteString(`<Relationship Id="rId` + n + `" Type="` + relDocumento + `worksheet" Target="worksheets/sheet` + n + `.xml"/>`)
		p["xl/worksheets/sheet"+n+".xml"] = `<worksheet ` + sml + `><sheetPr codeName="` + c + `"><tabColor rgb="FF11223` + n + `"/></sheetPr>` +
			`<sheetData><row r="1"><c r="A1"><v>42</v></c><c r="B1"><f>DOBLE(A1)</f><v>84</v></c></row></sheetData></worksheet>`
	}
	p["xl/workbook.xml"] = `<workbook ` + sml + `><workbookPr codeName="EsteLibro" defaultThemeVersion="166925"/><sheets>` + hojas.String() + `</sheets></workbook>`
	p["xl/_rels/workbook.xml.rels"] = `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` + rels.String() + `</Relationships>`
	return p
}

// Zip es el paquete con esas partes.
func Zip(partes map[string]string) []byte {
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	for nombre, datos := range partes {
		w, err := z.Create(nombre)
		if err == nil {
			_, err = io.WriteString(w, datos)
		}
		if err != nil {
			panic(err) // en memoria no falla
		}
	}
	if err := z.Close(); err != nil {
		panic(err)
	}
	return b.Bytes()
}

// Parte es una del paquete; "" si no está o el paquete no se puede leer.
func Parte(paquete []byte, nombre string) string {
	z, err := zip.NewReader(bytes.NewReader(paquete), int64(len(paquete)))
	if err != nil {
		return ""
	}
	f, err := z.Open(nombre)
	if err != nil {
		return ""
	}
	defer func() { _ = f.Close() }()
	datos, _ := io.ReadAll(f)
	return string(datos)
}

// ConSusMacros dice si el paquete lleva las de [Partes], tal cual.
func ConSusMacros(paquete []byte) bool {
	return Parte(paquete, "xl/vbaProject.bin") == Proyecto && Parte(paquete, "xl/vbaProjectSignature.bin") == Firma &&
		Parte(paquete, "xl/_rels/vbaProject.bin.rels") == RelsProyecto &&
		strings.Contains(Parte(paquete, "xl/_rels/workbook.xml.rels"), RelacionMacro) &&
		strings.Contains(Parte(paquete, "[Content_Types].xml"), tipoConVBA)
}
