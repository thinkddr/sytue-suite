// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package http

import (
	"errors"
	"net/http"

	"git.sytue.eu/sytue/one/platform/pkg/httpx"
	"git.sytue.eu/sytue/one/platform/pkg/log"
	"git.sytue.eu/sytue/one/services/docs/internal/domain"
)

// pdfValidacion atiende POST /api/v1/pdf/ltv: «Añadir validación a largo plazo»,
// como en Acrobat y en Foxit. Anexa a un PDF firmado lo que hace falta para
// comprobar sus firmas dentro de años sin red (/DSS y /VRI, PAdES B-LT): lo que
// las firmas traen dentro y, si el despliegue tiene encendida la revocación en
// línea (ADR 0093), la que falta, preguntada con la misma barrera SSRF que al
// verificar. Lo firmado no se toca.
//
//	sellar  1: además, un sello de tiempo de documento que lo cubre todo (B-LTA);
//	        solo con autoridad de sellado configurada.
//
// Las cabeceras X-Sytue-Ltv-* dicen qué se reunió (domain.LTVOperationHeaders).
func (h *Handler) pdfValidacion(w http.ResponseWriter, r *http.Request) {
	if !h.prepararFormularioPDF(w, r) {
		return
	}
	defer limpiarFormulario(r)

	doc, err := unDocumento(r)
	if err != nil {
		httpx.Fail(w, r, err)
		return
	}
	// Con la petición: si quien pide se va, la consulta se corta.
	o := domain.OpcionesLTV{EnLinea: h.revocacion.Consulta(r.Context())}
	if r.FormValue("sellar") == "1" {
		if o.Sello = h.selloDeTiempo(r.Context()); o.Sello == nil {
			httpx.Fail(w, r, errSelloNoConfigurado)
			return
		}
	}
	salida, informe, err := domain.ValidacionLargoPlazoPDF(doc, o)
	switch {
	case errors.Is(err, domain.ErrSelloNoDisponible):
		log.From(r.Context()).Warn("validación a largo plazo: la autoridad de sellado no dio el sello", "error", err)
		httpx.Fail(w, r, httpx.NewError(http.StatusBadGateway, "pdf_timestamp_unavailable",
			"The time-stamping authority did not answer. Try again, or add the validation without a time stamp."))
		return
	case err != nil:
		httpx.Fail(w, r, errorDeDominio(err))
		return
	}
	for name, value := range domain.LTVOperationHeaders(informe) {
		w.Header().Set(name, value)
	}
	responderPDF(w, doc, salida, "documento.pdf")
}
