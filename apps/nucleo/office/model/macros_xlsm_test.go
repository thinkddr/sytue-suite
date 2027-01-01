// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/office/model/xlsmtest"
)

func exportarLibro(t *testing.T, m *sheetModel) []byte {
	t.Helper()
	mj, _ := json.Marshal(m)
	datos, _, _, err := Export(KindSpreadsheet, "Libro", stateWithContent(t, "doc:sheet", string(mj)), FormatOOXML)
	if err != nil {
		t.Fatal(err)
	}
	return datos
}

// TestLasMacrosVuelvenASuFichero: al guardar encima del .xlsm del que salió, su proyecto está byte a
// byte, con su firma, y cada hoja sigue atada a su código aunque se haya movido y renombrado.
func TestLasMacrosVuelvenASuFichero(t *testing.T) {
	t.Parallel()
	original := xlsmtest.Zip(xlsmtest.Partes())
	res, err := Import("ventas.xlsm", original)
	if err != nil {
		t.Fatal(err)
	}
	if !res.Macros || !slices.Equal(res.Lost, []string{"macros"}) || !strings.Contains(res.Content, `"lost":["macros"],`) {
		t.Fatalf("macros %v, perdidas %v: %s", res.Macros, res.Lost, res.Content)
	}
	m := parseSheetModelJSON(t, res.Content)
	if !m.Macros || m.CodeName != "EsteLibro" || m.Sheets[0].CodeName != "Hoja1" || m.Sheets[1].CodeName != "Hoja2" {
		t.Fatalf("los códigos: %+v", m)
	}
	m.Sheets[0].Name = "Movida"
	m.Sheets = []sheetData{m.Sheets[1], m.Sheets[0], {Name: "Nueva", Cells: map[string]string{}}, {Name: "Copia", CodeName: "Hoja1", Cells: map[string]string{}}}
	guardado, err := ConMacrosDe(original, exportarLibro(t, m))
	if err != nil {
		t.Fatal(err)
	}
	if !xlsmtest.ConSusMacros(guardado) {
		t.Error("el proyecto no está como estaba")
	}
	for parte, trozos := range map[string][]string{
		"[Content_Types].xml": {
			`<Override PartName="/xl/vbaProject.bin" ContentType="application/vnd.ms-office.vbaProject"/>`,
			`<Override PartName="/xl/vbaProjectSignature.bin" ContentType="application/vnd.ms-office.vbaProjectSignature"/>`,
		},
		"xl/workbook.xml":          {`<workbookPr codeName="EsteLibro"/>`, `<sheet name="Movida" sheetId="2"`},
		"xl/worksheets/sheet1.xml": {`<sheetPr codeName="Hoja2">`},
		"xl/worksheets/sheet2.xml": {`<sheetPr codeName="Hoja1"><tabColor rgb="FF112231"/></sheetPr>`, `<f>DOBLE(A1)</f>`},
	} {
		for _, trozo := range trozos {
			if s := unzipPart(t, guardado, parte); !strings.Contains(s, trozo) {
				t.Errorf("falta %s en %s: %s", trozo, parte, s)
			}
		}
	}
	// Una hoja nueva no tiene código, y dos no pueden llevar el mismo.
	for _, hoja := range []string{"3", "4"} {
		if s := unzipPart(t, guardado, "xl/worksheets/sheet"+hoja+".xml"); strings.Contains(s, "codeName") {
			t.Errorf("hoja %s: %s", hoja, s)
		}
	}
	// Y lo guardado se puede volver a abrir y a guardar.
	otra, err := Import("ventas.xlsm", guardado)
	if err != nil || !otra.Macros {
		t.Fatalf("al volver a abrirlo: %v, %v", otra, err)
	}
	if _, err := ConMacrosDe(guardado, exportarLibro(t, parseSheetModelJSON(t, otra.Content))); err != nil {
		t.Error(err)
	}
}

// TestLasMacrosQueNoSePuedenDevolver: con un botón, una hoja de macros antigua o una cinta propia, el
// libro se abre como copia aparte y no se escribe encima de su fichero.
func TestLasMacrosQueNoSePuedenDevolver(t *testing.T) {
	t.Parallel()
	limpio := xlsmtest.Partes()
	limpio["xl/drawings/drawing1.xml"] = `<xdr:wsDr xmlns:xdr="d"><xdr:sp macro="" textlink=""/></xdr:wsDr>`
	limpio["xl/drawings/vmlDrawing1.vml"] = `<xml><x:ClientData ObjectType="Note"></x:ClientData></xml>`
	exportado := exportarLibro(t, parseSheetModelJSON(t, importado(t, "x.xlsm", xlsmtest.Zip(limpio), true).Content))
	if _, err := ConMacrosDe(xlsmtest.Zip(limpio), exportado); err != nil {
		t.Fatalf("una nota y una forma sin macro no estorban: %v", err)
	}
	for nombre, x := range map[string][2]string{
		"una forma que llama a una macro": {"xl/drawings/drawing1.xml", `<xdr:wsDr xmlns:xdr="d"><xdr:sp macro="[0]!Pulsar"/></xdr:wsDr>`},
		"un botón de formulario":          {"xl/drawings/vmlDrawing1.vml", `<xml><x:ClientData ObjectType="Button"><x:FmlaMacro>[0]!Pulsar</x:FmlaMacro></x:ClientData></xml>`},
		"un control":                      {"xl/ctrlProps/ctrlProp1.xml", `<formControlPr objectType="Button"/>`},
		"un ActiveX":                      {"xl/activeX/activeX1.xml", `<ax/>`},
		"una cinta propia":                {"customUI/customUI14.xml", `<customUI/>`},
		"una hoja de macros de Excel 4":   {"xl/macrosheets/sheet1.xml", `<macrosheet/>`},
		"una hoja de gráfico":             {"xl/chartsheets/sheet1.xml", `<chartsheet/>`},
		"un atajo para una macro": {"xl/workbook.xml", strings.Replace(xlsmtest.Partes()["xl/workbook.xml"], `</workbook>`,
			`<definedNames><definedName name="Pulsar" vbProcedure="1" shortcutKey="p">#REF!</definedName></definedNames></workbook>`, 1)},
		"un proyecto que no lo es": {"xl/vbaProject.bin", "x"},
	} {
		partes := xlsmtest.Partes()
		partes[x[0]] = x[1]
		original := xlsmtest.Zip(partes)
		importado(t, "x.xlsm", original, false)
		if _, err := ConMacrosDe(original, exportado); !errors.Is(err, ErrMacros) {
			t.Errorf("%s: al guardar, %v", nombre, err)
		}
	}
	// Como .xlsx o como plantilla, tampoco: no hay fichero con macros al que volver.
	for _, f := range []string{"x.xlsx", "x"} {
		importado(t, f, xlsmtest.Zip(xlsmtest.Partes()), false)
	}
	// Sin la hoja que tenía código, el proyecto citaría una que no está.
	m := parseSheetModelJSON(t, importado(t, "x.xlsm", xlsmtest.Zip(xlsmtest.Partes()), true).Content)
	m.Sheets = m.Sheets[:1]
	if _, err := ConMacrosDe(xlsmtest.Zip(xlsmtest.Partes()), exportarLibro(t, m)); !errors.Is(err, ErrMacros) {
		t.Errorf("sin una de sus hojas: %v", err)
	}
	if _, err := ConMacrosDe(nil, exportado); !errors.Is(err, ErrMacros) {
		t.Errorf("sin el original: %v", err)
	}
}

func importado(t *testing.T, fichero string, datos []byte, macros bool) *ImportResult {
	t.Helper()
	res, err := Import(fichero, datos)
	if err != nil {
		t.Fatal(err)
	}
	if res.Macros != macros || !slices.Equal(res.Lost, []string{"macros"}) {
		t.Errorf("%s: macros %v, perdidas %v", fichero, res.Macros, res.Lost)
	}
	return res
}

// TestUnXlsmSinMacros sigue siendo un .xlsm: el tipo del libro es el suyo.
func TestUnXlsmSinMacros(t *testing.T) {
	t.Parallel()
	partes := xlsmtest.Partes()
	for _, p := range []string{"xl/vbaProject.bin", "xl/vbaProjectSignature.bin", "xl/_rels/vbaProject.bin.rels"} {
		delete(partes, p)
	}
	partes["xl/_rels/workbook.xml.rels"] = strings.Replace(partes["xl/_rels/workbook.xml.rels"], relVBA, "http://otra", 1)
	original := xlsmtest.Zip(partes)
	res, err := Import("x.xlsm", original)
	if err != nil || res.Macros || res.Lost != nil {
		t.Fatalf("%+v, %v", res, err)
	}
	guardado, err := ConMacrosDe(original, exportarLibro(t, parseSheetModelJSON(t, res.Content)))
	if err != nil {
		t.Fatal(err)
	}
	if s := unzipPart(t, guardado, "[Content_Types].xml"); !strings.Contains(s, ctLibroVBA) || strings.Contains(s, "vbaProject") {
		t.Error(s)
	}
}
