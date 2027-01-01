// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"encoding/json"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/formula/analisis"
	"git.sytue.eu/sytue/one/apps/nucleo/pdfdoc/uacheck"
)

// encabezadoDePrueba lleva de todo: campos, aspecto, dos renglones, primera en blanco y pares.
func encabezadoDePrueba() *analisis.EncabezadoHoja {
	return &analisis.EncabezadoHoja{
		CabeceraPie: analisis.CabeceraPie{
			Header: analisis.Zonas{"&BPérez && Hijos&B, S. L.\nMadrid", "&14&KB91C1C&A", "&D  &T"},
			Footer: analisis.Zonas{"&F", "&I&Uconfidencial&U y &Sviejo", "&P / &N"},
		},
		First: &analisis.CabeceraPie{Footer: analisis.Zonas{1: "portada"}},
		Even:  &analisis.CabeceraPie{Header: analisis.Zonas{"par &P+1", "", ""}},
	}
}

// TestElEncabezadoSaleEnCadaPagina: la primera de la hoja lleva el suyo, las pares el suyo y las
// demás el de todas; no son contenido del documento, y guardar dos veces no los repite.
func TestElEncabezadoSaleEnCadaPagina(t *testing.T) {
	t.Parallel()
	sd := tablaLarga(9, 3)
	sd.Print = &impresionHoja{analisis.Impresion{RowBreaks: []int{4, 7}, HeaderFooter: encabezadoDePrueba()}}
	otra := tablaLarga(2, 2)
	otra.Name = "Otra"
	otra.Print = &impresionHoja{analisis.Impresion{HeaderFooter: &analisis.EncabezadoHoja{CabeceraPie: analisis.CabeceraPie{Footer: analisis.Zonas{1: "&A: &P de &N"}}}}}
	pdf := impresoLibro(t, sd, otra)
	capturar(t, pdf, "encabezado", 4)
	p := textoDePDF(t, pdf)
	if len(p) != 4 {
		t.Fatalf("%d páginas, quiero 4", len(p))
	}
	for i, c := range []struct{ si, no []string }{
		{[]string{"portada"}, []string{"Pérez", "par", "/ 4"}},
		{[]string{"par 3"}, []string{"Pérez", "portada", "confidencial"}},
		{[]string{"Pérez & Hijos, S. L.", "Madrid", "Datos", "Libro", "confidencial y viejo", "3 / 4"}, []string{"portada", "par "}},
		{[]string{"Otra: 4 de 4"}, []string{"Pérez", "portada", "par "}},
	} {
		for _, x := range c.si {
			if !strings.Contains(p[i], x) {
				t.Errorf("la página %d no lleva %q: %q", i+1, x, p[i])
			}
		}
		for _, x := range c.no {
			if strings.Contains(p[i], x) {
				t.Errorf("la página %d lleva %q: %q", i+1, x, p[i])
			}
		}
	}
	if !regexp.MustCompile(`\d{1,2} \S+ \d{4}\s+\d{1,2}:\d{2}`).MatchString(p[2]) {
		t.Errorf("la fecha y la hora: %q", p[2])
	}
	if errs := uacheck.Verificar(pdf); len(errs) > 0 {
		t.Errorf("no es accesible: %v", errs)
	}
}

// TestElEncabezadoEnLosFicheros: los elementos de Excel y de ODF, con sus campos y sus estilos.
func TestElEncabezadoEnLosFicheros(t *testing.T) {
	t.Parallel()
	sd := tablaLarga(3, 3)
	sd.Print = &impresionHoja{analisis.Impresion{RowBreaks: []int{3}, HeaderFooter: encabezadoDePrueba()}}
	raw, _ := json.Marshal(sheetModel{Sheets: []sheetData{sd}})
	exportado := func(f BlobFormat, parte string) string {
		data, _, _, err := Export(KindSpreadsheet, "Libro", stateWithContent(t, "doc:sheet", string(raw)), f)
		if err != nil {
			t.Fatal(err)
		}
		return parteDeZip(t, data, parte)
	}
	mustContain(t, "xlsx", exportado(FormatOOXML, "xl/worksheets/sheet1.xml"), `/><headerFooter differentOddEven="1" differentFirst="1" scaleWithDoc="0">`+
		"<oddHeader>&amp;L&amp;BPérez &amp;&amp; Hijos&amp;B, S. L.\nMadrid&amp;C&amp;14&amp;KB91C1C&amp;A&amp;R&amp;D  &amp;T</oddHeader>"+
		`<oddFooter>&amp;L&amp;F&amp;C&amp;I&amp;Uconfidencial&amp;U y &amp;Sviejo&amp;R&amp;P / &amp;N</oddFooter>`+
		`<evenHeader>&amp;Lpar &amp;P+1</evenHeader><evenFooter></evenFooter><firstHeader></firstHeader><firstFooter>&amp;Cportada</firstFooter></headerFooter><rowBreaks `)
	ods := exportado(FormatODF, "styles.xml")
	for _, x := range []string{
		`fo:margin-top="7.6mm"`, `<style:header-style><style:header-footer-properties fo:min-height="11.4mm" fo:margin-left="0mm" fo:margin-right="0mm" fo:margin-bottom="0mm"/></style:header-style>`,
		`<style:header><style:region-left><text:p><text:span text:style-name="Marginal`, `</text:span>, S. L.</text:p><text:p>Madrid</text:p></style:region-left>`,
		`<text:date/><text:s text:c="2"/><text:time/>`, `<style:header-left><style:region-left><text:p>par<text:s text:c="1"/><text:page-number text:page-adjust="1">1</text:page-number></text:p>`,
		`<style:footer-first><style:region-left><text:p></text:p></style:region-left><style:region-center><text:p>portada</text:p>`,
		`style:family="text"><style:text-properties fo:font-size="14pt" fo:color="#b91c1c"/>`,
	} {
		mustContain(t, "ods", ods, x)
	}
}

// TestLosEncabezadosDeOtrosProgramas: lo que escriben Excel y Calc, con lo que no se lleva fuera; y
// los que Calc pone solo en una hoja nueva son los de serie.
func TestLosEncabezadosDeOtrosProgramas(t *testing.T) {
	t.Parallel()
	const xmlns = `xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"`
	xlsx := func(hf string) []byte {
		return zipStore(t, map[string]string{
			"[Content_Types].xml":        `<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"/>`,
			"xl/workbook.xml":            `<workbook ` + xmlns + ` xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><sheets><sheet name="H" sheetId="1" r:id="rId1"/></sheets></workbook>`,
			"xl/_rels/workbook.xml.rels": `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet1.xml"/></Relationships>`,
			"xl/worksheets/sheet1.xml":   `<worksheet ` + xmlns + `><sheetData><row r="1"><c r="A1"><v>1</v></c></row></sheetData>` + hf + `</worksheet>`,
		})
	}
	ods := func(margen, maestra string) []byte {
		return zipStore(t, map[string]string{
			"mimetype": "application/vnd.oasis.opendocument.spreadsheet",
			"styles.xml": `<office:document-styles xmlns:office="urn:oasis:names:tc:opendocument:xmlns:office:1.0" xmlns:style="urn:oasis:names:tc:opendocument:xmlns:style:1.0" xmlns:fo="urn:oasis:names:tc:opendocument:xmlns:xsl-fo-compatible:1.0" xmlns:text="urn:oasis:names:tc:opendocument:xmlns:text:1.0"><office:automatic-styles>` +
				`<style:page-layout style:name="Mpm1"><style:page-layout-properties fo:margin-top="` + margen + `" fo:margin-bottom="` + margen + `" fo:margin-left="20mm" fo:margin-right="20mm"/>` +
				`<style:header-style><style:header-footer-properties fo:min-height="7.5mm" fo:margin-bottom="2.5mm"/></style:header-style><style:footer-style><style:header-footer-properties fo:min-height="7.5mm" fo:margin-top="2.5mm"/></style:footer-style></style:page-layout>` +
				`<style:style style:name="MT1" style:family="text"><style:text-properties fo:font-weight="bold" style:font-weight-asian="bold"/></style:style>` +
				`<style:style style:name="MT2" style:family="text"><style:text-properties fo:font-weight="normal" fo:color="#0000ff"/></style:style></office:automatic-styles>` +
				`<office:master-styles><style:master-page style:name="Default" style:page-layout-name="Mpm1">` + maestra + `</style:master-page></office:master-styles></office:document-styles>`,
			"content.xml": `<office:document-content xmlns:office="urn:oasis:names:tc:opendocument:xmlns:office:1.0" xmlns:table="urn:oasis:names:tc:opendocument:xmlns:table:1.0" xmlns:style="urn:oasis:names:tc:opendocument:xmlns:style:1.0" xmlns:text="urn:oasis:names:tc:opendocument:xmlns:text:1.0"><office:automatic-styles>` +
				`<style:style style:name="ta1" style:family="table" style:master-page-name="Default"/></office:automatic-styles><office:body><office:spreadsheet><table:table table:name="H" table:style-name="ta1">` +
				`<table:table-row><table:table-cell office:value-type="string"><text:p>x</text:p></table:table-cell></table:table-row></table:table></office:spreadsheet></office:body></office:document-content>`,
		})
	}
	const (
		deHoja   = `<style:header><text:p><text:sheet-name>???</text:sheet-name></text:p></style:header><style:header-left style:display="false"><text:p>no</text:p></style:header-left>`
		dePagina = `<style:footer><text:p>Página <text:page-number>1</text:page-number></text:p></style:footer><style:footer-first style:display="false"/>`
	)
	propios := func(h, f analisis.Zonas) *analisis.EncabezadoHoja {
		return &analisis.EncabezadoHoja{CabeceraPie: analisis.CabeceraPie{Header: h, Footer: f}}
	}
	for _, c := range []struct {
		nota, fichero string
		data          []byte
		quiero        *analisis.EncabezadoHoja
		margenes      []float64
	}{
		{"Excel, con una fuente, una imagen y sin decir zona", "x.xlsx", xlsx(`<headerFooter alignWithMargins="0"><oddHeader>medio&amp;L&amp;"Arial,Negrita"Izq&amp;"Arial,Normal" &amp;&amp; co&amp;R&amp;G</oddHeader><evenFooter>&amp;Cno</evenFooter></headerFooter>`), propios(analisis.Zonas{"&BIzq&B && co", "medio", ""}, analisis.Zonas{}), nil},
		{"Excel, sin nada dentro", "x.xlsx", xlsx(`<headerFooter alignWithMargins="0"/>`), nil, nil},
		{"Excel, con la primera en blanco", "x.xlsx", xlsx(`<headerFooter differentFirst="1"><oddFooter>&amp;C&amp;P</oddFooter></headerFooter>`), &analisis.EncabezadoHoja{CabeceraPie: analisis.CabeceraPie{Footer: analisis.Zonas{1: "&P"}}, First: &analisis.CabeceraPie{}}, nil},
		{"Calc, los suyos de serie", "x.ods", ods("20mm", deHoja+dePagina), nil, nil},
		{"Calc, propios", "x.ods", ods("10mm", `<style:header><style:region-left><text:p><text:span text:style-name="MT1">Uno<text:span text:style-name="MT2"> dos </text:span></text:span></text:p><text:p><text:title>t</text:title></text:p></style:region-left><style:region-right><text:p>De<text:s text:c="2"/><text:date style:data-style-name="N2" text:date-value="2026-01-01">01/01/2026</text:date></text:p></style:region-right></style:header>`+dePagina), propios(analisis.Zonas{"&BUno&K0000FF&B dos &K000000\n&F", "", "De  &D"}, analisis.Zonas{1: "Página &P"}), []float64{20, 20, 20, 20}},
	} {
		res, err := Import(c.fichero, c.data)
		if err != nil {
			t.Fatal(c.nota, err)
		}
		p := parseSheetModelJSON(t, res.Content).Sheets[0].Print
		if c.quiero == nil {
			if p != nil {
				t.Errorf("%s: %+v, y son los de serie", c.nota, p)
			}
			continue
		}
		if p == nil || !reflect.DeepEqual(p.HeaderFooter, c.quiero) {
			t.Errorf("%s: %+v, quiero %+v", c.nota, p, c.quiero)
			if p != nil {
				t.Logf("%+v", p.HeaderFooter)
			}
		}
		if p != nil && !reflect.DeepEqual(p.Margins, margenesLeidos(c.margenes...)) {
			t.Errorf("%s: márgenes %v", c.nota, p.Margins)
		}
	}
}
