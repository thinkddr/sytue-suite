// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package model

import (
	"html"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// Una fórmula posterior a Excel 2007 lleva su prefijo, una de matriz su marca y sus celdas, y
// todas lo que dan: sin eso, Excel abre #NAME? o un solo valor, y quien no calcula, nada.
func TestLasFormulasDeUnXlsx(t *testing.T) {
	t.Parallel()
	const libro = `{"sheets":[{"name":"T1","cells":{"A1":"1","A2":"2","A3":"3","B1":"x","B2":"y","B3":"z",
		"D1":"=IFS(A1=1,\"uno\",TRUE,\"otro\")","D2":"=XLOOKUP(2,A1:A3,B1:B3)","D3":"=1/0","D4":"=A1=1","D5":"=SUM(A1:A3)",
		"E1":"=A1:A3*2","F1":"=SUM(LEN(B1:B3))","G1":"=SUM(E1#)","H1":"=@A1:A3*2","I1":"{=A1:A2+1}","J1":"=T1!A2"}}]}`
	data, _ := exportarHoja(t, libro, FormatOOXML)
	hoja := parteDeZip(t, data, "xl/worksheets/sheet1.xml")
	for ref, quiero := range map[string]string{
		"D1": `<c r="D1" t="str"><f>_xlfn.IFS(A1=1,"uno",TRUE,"otro")</f><v>uno</v></c>`,
		"D2": `<c r="D2" t="str"><f>_xlfn.XLOOKUP(2,A1:A3,B1:B3)</f><v>y</v></c>`,
		"D3": `<c r="D3" t="e"><f>1/0</f><v>#DIV/0!</v></c>`,
		"D4": `<c r="D4" t="b"><f>A1=1</f><v>1</v></c>`,
		"D5": `<c r="D5"><f>SUM(A1:A3)</f><v>6</v></c>`,
		"E1": `<c r="E1" cm="1"><f t="array" ref="E1:E3">A1:A3*2</f><v>2</v></c>`,
		"E3": `<c r="E3"><v>6</v></c>`,
		"F1": `<c r="F1" cm="1"><f t="array" ref="F1">SUM(LEN(B1:B3))</f><v>3</v></c>`,
		"G1": `<c r="G1"><f>SUM(_xlfn.ANCHORARRAY(E1))</f><v>12</v></c>`,
		"H1": `<c r="H1"><f>A1:A3*2</f><v>2</v></c>`,
		"I1": `<c r="I1"><f t="array" ref="I1:I2">A1:A2+1</f><v>2</v></c>`,
		"J1": `<c r="J1"><f>'T1'!A2</f><v>2</v></c>`,
	} {
		tiene := regexp.MustCompile(`<c r="` + ref + `"[^>]*>.*?</c>`).FindString(hoja)
		if html.UnescapeString(tiene) != quiero {
			t.Errorf("%s:\n tengo  %s\n quiero %s", ref, tiene, quiero)
		}
	}
	if !strings.Contains(parteDeZip(t, data, "xl/metadata.xml"), "XLDAPR") || !strings.Contains(parteDeZip(t, data, "[Content_Types].xml"), "/xl/metadata.xml") {
		t.Error("faltan los metadatos de las matrices dinámicas")
	}
}

// Lo que se escribe se vuelve a leer igual, en .xlsx y en .ods, y las celdas que cubre una
// matriz no vuelven como datos (que le cerrarían el paso).
func TestLasFormulasVanYVuelven(t *testing.T) {
	t.Parallel()
	formulas := map[string]string{
		"D1": "=IFS(A1=1,B1,TRUE,B2)", "D2": "=SORT(FILTER(A1:A3,A1:A3>1),1,-1)", "D5": "=F.DIST(1,2,3,TRUE)+FDIST(1,2,3)",
		"D6": "=SUM(Ene:Feb!A1)", "D7": "=SUM((A1:A2,A3))", "D8": "=SUM(A1:B3 A2:C2)", "D9": "=SUM(A:A)+SUM(1:1)", "D10": "=SUM(España!A1:A2)+'Mi hoja'!A1",
		"E1": "=A1:A3*{1,2}", "G1": "=LET(x,A1,x*2)+SUM(MAP(A1:A3,LAMBDA(y,y+1)))", "G2": "=@A1:A3*2", "G3": "=SUM(@A1:A3)", "G4": "=NETWORKDAYS.INTL(1,30)",
		"G5": "=CHIDIST(1,2)&\"[.A1];~!|\"", "G6": "=IFERROR(#N/A,\"it's\")",
	}
	var celdas strings.Builder
	for ref, f := range formulas {
		celdas.WriteString(`,"` + ref + `":` + strconv.Quote(f))
	}
	libro := `{"sheets":[{"name":"Hoja1","cells":{"A1":"1","A2":"2","A3":"3"` + celdas.String() + `}},{"name":"Ene","cells":{"A1":"1"}},{"name":"Feb","cells":{"A1":"1"}},` +
		`{"name":"España","cells":{"A1":"5"}},{"name":"Mi hoja","cells":{"A1":"7"}}]}`
	for _, formato := range []BlobFormat{FormatOOXML, FormatODF} {
		data, ext := exportarHoja(t, libro, formato)
		sd := importarHoja(t, "x."+ext, data)
		for ref, f := range formulas {
			sinEspacios := strings.NewReplacer(";", ",", "'España'", "España", "'Ene:Feb'", "Ene:Feb").Replace(cellRaw(sd.Cells[ref]))
			if quiero := strings.ReplaceAll(f, ";", ","); sinEspacios != quiero {
				t.Errorf("%s %s: vuelve %s, era %s", ext, ref, sinEspacios, quiero)
			}
		}
		for _, ref := range []string{"D3", "E2", "F1", "F3"} {
			if c := sd.Cells[ref]; c != "" {
				t.Errorf("%s: %s la cubre una matriz y vuelve como %q", ext, ref, c)
			}
		}
	}
}

// Una fórmula que en su fichero lee un solo valor de cada rango no derrama aquí, y lo que una
// matriz clásica repite en sus celdas no se pierde.
func TestUnaFormulaDeUnFicheroDaLasMismasCeldas(t *testing.T) {
	t.Parallel()
	hoja := `<sheetData><row r="1"><c r="A1"><v>1</v></c><c r="B1"><f>A1:A3*2</f><v>2</v></c><c r="C1"><f t="array" ref="C1:C3">SUM(A1:A3)</f><v>6</v></c><c r="D1"><f t="array" ref="D1:D3">A1:A3*2</f><v>2</v></c><c r="E1"><f>A1:A3*2</f></c></row>` +
		`<row r="2"><c r="A2"><v>2</v></c><c r="C2"><v>6</v></c><c r="D2"><v>4</v></c></row><row r="3"><c r="A3"><v>3</v></c><c r="C3"><v>6</v></c><c r="D3"><v>6</v></c></row></sheetData>`
	sd := importarHoja(t, "x.xlsx", libroXlsxDe(t, hoja, "", nil))
	for ref, quiero := range map[string]string{"B1": "=@A1:A3*2", "C1": "=SUM(A1:A3)", "C2": "6", "C3": "6", "D1": "=A1:A3*2", "D2": "", "D3": "", "E1": "=A1:A3*2"} {
		if c := cellRaw(sd.Cells[ref]); c != quiero {
			t.Errorf("%s = %q, quiero %q", ref, c, quiero)
		}
	}
}
