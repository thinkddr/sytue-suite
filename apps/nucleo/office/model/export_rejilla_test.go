// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

func rejillaDe(t *testing.T, celdas map[string]string) ([][]string, error) {
	t.Helper()
	g, err := sheetGrids(&sheetModel{Sheets: []sheetData{{Cells: celdas}}})
	if err != nil {
		return nil, err
	}
	return g[0].rows, nil
}

// Los huecos de una hoja normal se pintan, como siempre.
func TestLaRejillaConservaLosHuecos(t *testing.T) {
	t.Parallel()
	filas, err := rejillaDe(t, map[string]string{"B2": "a", "D4": "b"})
	if quiero := [][]string{{"a", "", ""}, {"", "", ""}, {"", "", "b"}}; err != nil || !reflect.DeepEqual(filas, quiero) {
		t.Fatalf("%q, %v; quería %q", filas, err, quiero)
	}
}

// VISTO EN ROJO: reservaba el rectángulo entero. Con ZZZZZZZZZZ1 era un pánico
// («makeslice: len out of range») y con A3000000 más de 1 GB por dos celdas.
func TestDosCeldasLejanasNoReservanLaHojaEntera(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		lejos  string
		quiero [][]string
	}{
		{"XFD1048576", [][]string{{"1", ""}, {"", "2"}}}, // la última de la hoja: sin los huecos
		{"A1048576", [][]string{{"1"}, {"2"}}},
		{"ZZZZZZZZZZ1", [][]string{{"1"}}}, // fuera de la hoja: no se pinta
		{"A3000000", [][]string{{"1"}}},
	} {
		filas, err := rejillaDe(t, map[string]string{"A1": "1", c.lejos: "2"})
		if err != nil || !reflect.DeepEqual(filas, c.quiero) {
			t.Errorf("%s: %d filas, %v; quería %q", c.lejos, len(filas), err, c.quiero)
		}
	}
}

// Una diagonal no tiene filas ni columnas vacías que quitar: se dice que no cabe, en
// los cuatro formatos que pintan la hoja, en vez de recortarla.
func TestUnaHojaQueNoCabeSeDice(t *testing.T) {
	t.Parallel()
	celdas := map[string]string{}
	for i := 1; i <= 1100; i++ {
		celdas[A1Ref(i*900, i*14)] = "x"
	}
	if _, err := rejillaDe(t, celdas); !errors.Is(err, ErrDemasiadoGrande) {
		t.Fatalf("error %v; quería ErrDemasiadoGrande", err)
	}
	var b strings.Builder
	b.WriteString(`{"sheets":[{"name":"H","cells":{`)
	sep := ""
	for ref := range celdas {
		b.WriteString(sep + `"` + ref + `":"x"`)
		sep = ","
	}
	b.WriteString(`}}]}`)
	s := stateWithContent(t, "doc:sheet", b.String())
	for _, f := range []BlobFormat{FormatMarkdown, FormatHTML, FormatPDF} {
		if _, _, _, err := Export(KindSpreadsheet, "t", s, f); !errors.Is(err, ErrDemasiadoGrande) {
			t.Errorf("%s: error %v; quería ErrDemasiadoGrande", f, err)
		}
	}
	if _, _, err := ExportPDFAccesible(KindSpreadsheet, "t", "es", s); !errors.Is(err, ErrDemasiadoGrande) {
		t.Errorf("PDF accesible: error %v; quería ErrDemasiadoGrande", err)
	}
}
