// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"encoding/json"
	"testing"
)

// Una figura vuelve una sola vez y donde estaba, caiga sobre lo que caiga: una celda combinada o con
// formato y sin texto, filas que esconde el filtro o una hoja sin encabezados. Y con opacidad, con el color
// de su letra sin aclarar.
func TestLasFigurasVuelvenDondeEstaban(t *testing.T) {
	t.Parallel()
	const figura = `"figures":[{"id":"f1","kind":"shape","shape":"ellipse","x":300,"y":200,"w":120,"h":80,"fill":"#FFEE00","opacity":0.5,"text":"hola","color":"#FF0000"}]`
	for caso, resto := range map[string]string{
		"sola":           ``,
		"combinada":      `,"merges":["A8:C9"]`,
		"con formato":    `,"styles":{"C8":{"fill":"#00FF00"},"D8":{"fill":"#00FF00"},"D9":{"fill":"#00FF00"}}`,
		"con filtro":     `,"autofilter":{"row":0,"c1":0,"c2":1,"excl":{"0":["x"]}}`,
		"sin cabeceras":  `,"hideHeadings":true`,
		"filas ocultas":  `,"hiddenRows":[{"start":1,"end":2}]`,
		"con validación": `,"validations":[{"range":"D8:D9","type":"list","values":["a"]}]`,
	} {
		for _, f := range []BlobFormat{FormatOOXML, FormatODF} {
			libro := `{"active":0,"sheets":[{"id":"h1","name":"Datos","cells":{"A1":"a","B1":"b","A2":"x","B2":"1","A3":"y","B3":"3","A4":"x"},` + figura + resto + `}]}`
			data, _, ext, err := Export(KindSpreadsheet, "x", stateWithContent(t, "doc:sheet", libro), f)
			if err != nil {
				t.Fatal(err)
			}
			r, err := Import("x."+ext, data)
			if err != nil {
				t.Fatal(err)
			}
			var m sheetModel
			if err := json.Unmarshal([]byte(r.Content), &m); err != nil {
				t.Fatal(err)
			}
			fs := m.Sheets[0].Figures
			if len(fs) != 1 || fs[0].X != 300 || fs[0].Y != 200 || fs[0].Color != "#FF0000" || fs[0].Opacity == nil {
				t.Errorf("%s, %s: %+v", ext, caso, fs)
			}
		}
	}
}
