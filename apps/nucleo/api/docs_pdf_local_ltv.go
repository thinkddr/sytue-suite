// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package api

import (
	"context"
	"net/http"

	localpdf "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

// errLocalSinSello: sellar el documento sin autoridad de sellado elegida en Ajustes.
var errLocalSinSello = localPDFError(http.StatusNotFound, "pdf_timestamp_unconfigured",
	"No time-stamping authority is configured.")

// localLTV es «Añadir validación a largo plazo» en el dispositivo (`/pdf/ltv`), como
// la ruta del servicio: lo que las firmas traen dentro y, si la persona encendió la
// revocación en línea (ADR 0093), la que falta, por el permiso puntual del portero.
// Con `sellar=1`, además el sello de documento de la autoridad que eligió (P-05).
func (p *PDF) localLTV(ctx context.Context, fields map[string]string, docs ...PDFFichero) (PDFRespuesta, error) {
	o := localpdf.OpcionesLTV{EnLinea: p.revocacionLocal().Consulta(ctx)}
	if fields["sellar"] == "1" {
		sello := p.selloLocal()
		if sello.URL == "" {
			return PDFRespuesta{}, errLocalSinSello
		}
		// Dentro de la petición: si la persona corta, se corta.
		o.Sello = func(resumen []byte) ([]byte, error) { return localpdf.PedirSello(ctx, resumen, sello) }
	}
	return p.localSinglePDFEdit(ctx, fields, func(doc *localpdf.PDFDoc) (PDFRespuesta, error) {
		out, informe, err := localpdf.ValidacionLargoPlazoPDF(doc, o)
		response := localPDFResponse("application/pdf", out)
		for name, value := range localpdf.LTVOperationHeaders(informe) {
			response.Cabecera.Set(name, value)
		}
		return response, err
	}, docs...)
}
