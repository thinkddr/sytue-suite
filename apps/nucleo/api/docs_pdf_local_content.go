// SPDX-License-Identifier: Apache-2.0
package api

import (
	"context"
	"fmt"

	localpdf "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

func (p *PDF) localContentEdit(ctx context.Context, fields map[string]string, parts []PDFParte, docs ...PDFFichero) (PDFRespuesta, error) {
	input := localpdf.EditOperationInput{Fields: fields}
	if len(parts) > 0 {
		campo, tope := localpdf.EditOperationFile(fields["op"])
		if campo == "" || len(parts) != 1 || parts[0].Campo != campo {
			return PDFRespuesta{}, localPDFError(400, "bad_request", "Send only the file this operation takes.")
		}
		if len(parts[0].Datos) > tope {
			return PDFRespuesta{}, localPDFError(400, "bad_request", fmt.Sprintf("The %q file is too large.", campo))
		}
		input.SetFile(parts[0].Datos)
		remaining := PDFMaxBytes - len(parts[0].Datos)
		for _, doc := range docs {
			if len(doc.Datos) > remaining {
				return PDFRespuesta{}, ErrPDFGrande
			}
			remaining -= len(doc.Datos)
		}
	}
	return p.localSinglePDFEdit(ctx, fields, func(doc *localpdf.PDFDoc) (PDFRespuesta, error) {
		result, err := localpdf.ApplyEditOperation(doc, input)
		response := localPDFResponse(result.ContentType, result.Data)
		for name, value := range localpdf.EditOperationHeaders(result) {
			response.Cabecera.Set(name, value)
		}
		return response, err
	}, docs...)
}
