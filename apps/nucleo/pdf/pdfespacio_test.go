// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

// Cada flujo cuenta una vez, en lo suyo: las medidas son una potencia de dos cada una, y la
// suma dice cuáles hay.
func TestEnQueSeVaElEspacio(t *testing.T) {
	t.Parallel()
	flujo := func(dict string, n int) string { return flujoPDF(dict, make([]byte, n)) }
	objs := []string{
		"<< /Type /Catalog /Pages 2 0 R /Names << /EmbeddedFiles << /Names [(a) 14 0 R] >> >> /Metadata 20 0 R >>",
		"<< /Type /Pages /Kids [3 0 R 4 0 R] /Count 2 /MediaBox [0 0 100 100] >>",
		"<< /Type /Page /Parent 2 0 R /Contents [5 0 R 6 0 R] >>",
		"<< /Type /Page /Parent 2 0 R /Contents 6 0 R >>",
		flujo("", 1), flujo("", 2),
		flujo("/Subtype /Form /BBox [0 0 1 1]", 4),
		flujo("/PatternType 1 /BBox [0 0 1 1]", 8),
		"<< /Type /Font /Subtype /Type3 /CharProcs << /a 10 0 R >> /Encoding 11 0 R /ToUnicode 12 0 R /FontDescriptor 21 0 R >>",
		flujo("", 16), flujo("", 32), flujo("", 64), flujo("", 128),
		"<< /Type /Filespec /F (a) /EF << /F 15 0 R /UF 15 0 R >> >>",
		flujo("", 256),
		flujo("/Type /EmbeddedFile", 512),
		flujo("/Subtype /Image /Width 1 /Height 1 /DecodeParms << /JBIG2Globals 18 0 R >>", 1024),
		flujo("", 2048),
		flujo("/Subtype /Image /Width 1 /Height 1", 4096),
		flujo("/Type /Metadata /Subtype /XML", 8192),
		"<< /Type /FontDescriptor /FontFile2 13 0 R >>",
	}
	d := reabrir(t, pdfMinimo(t, fmt.Sprintf("<< /Size %d /Root 1 0 R >>", len(objs)+1), objs))
	hay := d.EspacioPDF()
	quiero := EspacioDelDocumento{Total: len(d.buf), Contenido: 1 + 2 + 4 + 8, Fuentes: 16 + 32 + 64 + 128, Adjuntos: 256 + 512, Imagenes: 1024 + 2048 + 4096}
	quiero.Otros = quiero.Total - quiero.Contenido - quiero.Fuentes - quiero.Adjuntos - quiero.Imagenes
	if hay != quiero {
		t.Errorf("da\n%+v\ny quería\n%+v", hay, quiero)
	}

	res, err := ApplyEditOperation(d, EditOperationInput{Fields: map[string]string{"op": "espacio"}})
	if err != nil {
		t.Fatal(err)
	}
	var leido EspacioDelDocumento
	if err := json.Unmarshal(res.Data, &leido); err != nil || leido != quiero {
		t.Errorf("la operación da %s", res.Data)
	}
}

// Mirar un documento firmado no pregunta nada.
func TestLeerParaProponerNoPregunta(t *testing.T) {
	t.Parallel()
	d := reabrir(t, firmadoConFormulario(t))
	for op, quiero := range map[string]string{"espacio": `"imagenes":0`, "proponer-indice": `"marcadores":[]`} {
		res, err := ApplyEditOperation(d, EditOperationInput{Fields: map[string]string{"op": op}})
		if err != nil || res.ContentType != "application/json" || !strings.Contains(string(res.Data), quiero) {
			t.Errorf("%s: %v %s", op, err, res.Data)
		}
	}
}
