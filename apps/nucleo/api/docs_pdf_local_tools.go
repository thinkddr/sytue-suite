// SPDX-License-Identifier: Apache-2.0
package api

import (
	"context"
	"strings"

	localpdf "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

func (p *PDF) localTools(ctx context.Context, fields map[string]string, docs ...PDFFichero) (PDFRespuesta, error) {
	switch strings.TrimSpace(fields["op"]) {
	case "imagenes-a-pdf":
		return p.localImagesToPDF(ctx, docs...)
	case "cartera":
		return p.localPortfolio(ctx, fields, docs...)
	}
	another := false
	response, err := p.localSinglePDFEdit(ctx, fields, func(doc *localpdf.PDFDoc) (PDFRespuesta, error) {
		result, err := localpdf.ApplyToolOperation(doc, fields)
		another = result.NewDocument
		response := localPDFResponse(result.ContentType, result.Data)
		for name, value := range localpdf.ToolOperationHeaders(result) {
			response.Cabecera.Set(name, value)
		}
		return response, err
	}, docs...)
	if another {
		response.Cabecera.Del("X-Sytue-PDFA")
	}
	return response, err
}

func (p *PDF) localImagesToPDF(ctx context.Context, docs ...PDFFichero) (PDFRespuesta, error) {
	if err := p.authorizeLocalPDF(ctx); err != nil {
		return PDFRespuesta{}, err
	}
	if err := validateLocalPDFInputs(docs); err != nil {
		return PDFRespuesta{}, err
	}
	images := make([]localpdf.ImagenAPagina, len(docs))
	for i, doc := range docs {
		if err := ctx.Err(); err != nil {
			return PDFRespuesta{}, err
		}
		images[i] = localpdf.ImagenAPagina{Datos: doc.Datos, Nombre: doc.Nombre}
	}
	out, err := localpdf.ImagenesAPDF(images)
	if err != nil {
		failure := localpdf.DescribeOperationError(err)
		return PDFRespuesta{}, localPDFError(failure.Status, failure.Code, failure.Message)
	}
	if err := p.authorizeLocalPDF(ctx); err != nil {
		clear(out)
		return PDFRespuesta{}, err
	}
	return localPDFResponse("application/pdf", out), nil
}

// localPortfolio arma una cartera con los ficheros tal cual llegan, de cualquier
// tipo: es la op=cartera del servicio.
func (p *PDF) localPortfolio(ctx context.Context, fields map[string]string, docs ...PDFFichero) (PDFRespuesta, error) {
	if err := p.authorizeLocalPDF(ctx); err != nil {
		return PDFRespuesta{}, err
	}
	if err := validateLocalPDFInputs(docs); err != nil {
		return PDFRespuesta{}, err
	}
	files := make([]localpdf.FicheroDeCartera, len(docs))
	for i, doc := range docs {
		files[i] = localpdf.FicheroDeCartera{Nombre: doc.Nombre, Datos: doc.Datos}
	}
	out, err := localpdf.CarteraDesdeCampos(files, fields)
	if err != nil {
		return PDFRespuesta{}, localFailure(localpdf.DescribeOperationError(err))
	}
	if err := p.authorizeLocalPDF(ctx); err != nil {
		clear(out)
		return PDFRespuesta{}, err
	}
	return localPDFResponse("application/pdf", out), nil
}
