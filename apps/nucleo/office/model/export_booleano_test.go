// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"strings"
	"testing"
)

// El booleano de ODF es «true» o «false» y nada más. La celda se clasifica sin mirar
// mayúsculas, y para eso la «ſ» larga es una «s»: escribir el texto daba «falſe».
func TestElBooleanoDeODSEsSiempreElDeODF(t *testing.T) {
	t.Parallel()
	for texto, quiero := range map[string]string{"TRUE": "true", "true": "true", "FALSE": "false", "FALſE": "false"} {
		got := odsCell(sheetData{}, classifyCell("A1", texto, nil), newOdsStyles())
		if !strings.Contains(got, `office:boolean-value="`+quiero+`"><text:p>`+strings.ToUpper(quiero)+`<`) {
			t.Errorf("%q sale como %s", texto, got)
		}
	}
}
