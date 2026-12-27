// SPDX-License-Identifier: Apache-2.0
package api

import (
	"context"
	"maps"
	"net/http"
	"strings"

	localpdf "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

// localSinglePDFEdit shares the admission, signature confirmation and final
// authorization check of single-document operations. The edit only runs locally.
func (p *PDF) localSinglePDFEdit(ctx context.Context, fields map[string]string, edit func(*localpdf.PDFDoc) (PDFRespuesta, error), docs ...PDFFichero) (PDFRespuesta, error) {
	if len(docs) != 1 {
		return PDFRespuesta{}, localPDFError(http.StatusBadRequest, "bad_request", "Send a single PDF.")
	}
	parsed, err := p.readLocalPDFs(ctx, fields["clave"], docs...)
	if err != nil {
		return PDFRespuesta{}, err
	}
	if fields["invalidar_firmas"] == "1" || fields["invalidar_firmas"] == "true" {
		parsed[0].PermitirInvalidarFirmas()
	}
	response, err := edit(parsed[0])
	if err != nil {
		clear(response.Datos)
		// Con sus params: el requisito que un campo de firma no ve cumplido, por ejemplo.
		return PDFRespuesta{}, localFailure(localpdf.DescribeOperationError(err))
	}
	if response.Cabecera.Get("Content-Type") == "application/pdf" {
		if change := localpdf.ArchivalChange(parsed[0], response.Datos); change != "" {
			response.Cabecera.Set("X-Sytue-PDFA", change)
		}
	}
	if err := p.authorizeLocalPDF(ctx); err != nil {
		clear(response.Datos)
		return PDFRespuesta{}, err
	}
	return response, nil
}

func (p *PDF) localProtection(ctx context.Context, fields map[string]string, parts []PDFParte, docs ...PDFFichero) (PDFRespuesta, error) {
	con := maps.Clone(fields)
	if con == nil {
		con = map[string]string{}
	}
	if len(parts) > 0 {
		var pems []string
		if ya := strings.TrimSpace(con["certificados"]); ya != "" {
			pems = append(pems, ya)
		}
		total := 0
		for _, part := range parts {
			if part.Campo != "certificado" && part.Campo != "certificados" {
				return PDFRespuesta{}, localPDFError(http.StatusBadRequest, "bad_request", "Send only recipient certificates.")
			}
			total += len(part.Datos)
			if total > localpdf.MaxOperationFileBytes {
				return PDFRespuesta{}, localPDFError(http.StatusBadRequest, "bad_request", `The "certificados" file is too large.`)
			}
			if s := strings.TrimSpace(string(part.Datos)); s != "" {
				pems = append(pems, s)
			}
		}
		if len(pems) > 0 {
			con["certificados"] = strings.Join(pems, "\n")
		}
	}
	return p.localSinglePDFEdit(ctx, con, func(doc *localpdf.PDFDoc) (PDFRespuesta, error) {
		result, err := localpdf.ApplyProtectionOperation(doc, con)
		response := localPDFResponse("application/pdf", result.Data)
		for name, value := range localpdf.ProtectionOperationHeaders(result) {
			response.Cabecera.Set(name, value)
		}
		return response, err
	}, docs...)
}
