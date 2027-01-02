// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package model

import (
	"encoding/json"
	"maps"
	"slices"
	"strconv"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/formula"
)

// mascarasDeOficina son formatos de los que traen los libros de verdad.
var mascarasDeOficina = []string{
	"dd/mm/yyyy h:mm", "yyyy-mm-dd", "mmm-yy", "dddd", "d \"de\" mmmm \"de\" yyyy", "h:mm:ss", "[h]:mm", "mm:ss.0", "h:mm AM/PM",
	"0.00E+00", "# ?/?", "# ??/??", "000000", "00000-000", "0 \"kg\"", "[Red]-0.0;[Blue]0.0", "@", "#,##0.0,,\" M\"", "0.0##",
	"\"$\"#,##0.00", "#,##0.00 \"€\";[Red]-#,##0.00 \"€\"", "0.0%;[Red]-0.0%", "[>=1000]0.0,\" k\";0", "#,##0;-#,##0;\"-\"", "\"N.º \"0",
	"0;-0;0;@", "0\"%\"", "#,##0_);(#,##0)",
}

// numerosDeMascara son los que enseñan cada sección.
var numerosDeMascara = []float64{0, 1, -1, 0.5, 1234.5678, -1234.5678, 45366.75, 1500000}

func enseñaLoMismo(t *testing.T, donde, a, b string) {
	t.Helper()
	for _, n := range numerosDeMascara {
		x, cx := formula.ConMascara(a, n, formula.RegionCanonica)
		y, cy := formula.ConMascara(b, n, formula.RegionCanonica)
		if x != y || cx != cy {
			t.Errorf("%s: «%s» volvió como «%s», y %v se ve %q (%s) y no %q (%s)", donde, a, b, n, y, cy, x, cx)
			return
		}
	}
}

func libroConMascaras(t *testing.T) string {
	t.Helper()
	cells, formats := map[string]string{}, map[string]any{}
	for i, m := range mascarasDeOficina {
		ref := "A" + strconv.Itoa(i+1)
		cells[ref], formats[ref] = "45366.75", map[string]string{"id": "custom", "mask": m}
	}
	b, err := json.Marshal(map[string]any{"active": 0, "sheets": []any{map[string]any{"name": "H", "cells": cells, "formats": formats}}})
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// Un formato personalizado va y vuelve enseñando lo mismo, en los dos formatos.
func TestLosFormatosPersonalizadosVanYVuelven(t *testing.T) {
	t.Parallel()
	modelo := libroConMascaras(t)
	for _, f := range []BlobFormat{FormatOOXML, FormatODF} {
		data, ext := exportarHoja(t, modelo, f)
		vuelta := importarHoja(t, "m."+ext, data)
		for i, m := range mascarasDeOficina {
			tengo := vuelta.Formats["A"+strconv.Itoa(i+1)]
			if tengo.ID != "custom" {
				t.Errorf("%s: «%s» volvió como %+v", ext, m, tengo)
				continue
			}
			enseñaLoMismo(t, ext, m, tengo.Mask)
		}
	}
}

// Y Calc entiende lo que se le escribe: al pasar el .ods por él y salir en .xlsx, dice lo mismo.
func TestLosFormatosPersonalizadosPorLibreOffice(t *testing.T) {
	t.Parallel()
	data, ext := exportarHoja(t, libroConMascaras(t), FormatODF)
	vuelta := importarHoja(t, "m.xlsx", sofficeConvertir(t, data, ext, "xlsx:Calc MS Excel 2007 XML"))
	for i, m := range mascarasDeOficina {
		tengo := vuelta.Formats["A"+strconv.Itoa(i+1)]
		if tengo.ID != "custom" {
			t.Errorf("«%s» volvió como %+v", m, tengo)
			continue
		}
		enseñaLoMismo(t, "Calc", m, tengo.Mask)
	}
}

// Del código de Excel al menú solo pasa lo que el menú dice igual.
func TestElCodigoDeExcelEnElEditor(t *testing.T) {
	t.Parallel()
	casos := map[string]string{
		"0": "number:0", "0.000": "number:3", "#,##0": "thousands:0", "#,##0.00": "thousands:2", "0%": "percent:0", "0.0%": "percent:1",
		`#,##0.00 "€"`: "currency:2", `#,##0.00\ "€"`: "currency:2", `#,##0\ [$€-C0A];\-#,##0\ [$€-C0A]`: "currency:0", `#,##0.00" €"`: "currency:2",
		"dd/mm/yyyy": "date", "d/m/yyyy;@": "date", "General": "", "GENERAL": "", "": "",
		"$#,##0.00": "custom", "mm/dd/yyyy": "custom", "yyyy-mm-dd": "custom", "[Red]0": "custom", "0.0;-0.0": "number:1",
		`"d"0`: "custom", `0"%"`: "custom", `0\%`: "custom", strings.Repeat("0", 300): "",
	}
	for _, code := range slices.Sorted(maps.Keys(casos)) {
		tengo := ""
		if s := codeToNumFmtSpec(code); s != nil {
			if tengo = s.ID; s.Decimals != nil {
				tengo += ":" + strconv.Itoa(*s.Decimals)
			}
		}
		if tengo != casos[code] {
			t.Errorf("%q: %q y no %q", code, tengo, casos[code])
		}
	}
	// Los estándar, por su número: el 22 lleva la hora y el 11 es científico.
	for id, quiero := range map[string]string{"22": "dd/mm/yyyy h:mm", "11": "0.00E+00", "46": "[h]:mm:ss", "49": "@"} {
		if s := numFmtSpecFor(id, ""); s == nil || s.Mask != quiero {
			t.Errorf("numFmtId %s: %+v", id, s)
		}
	}
}
