// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package jmap

import (
	"net/http"

	"git.sytue.eu/sytue/one/platform/pkg/httpx"
	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
)

// RutaRetencion dice si una retención legal activa puesta en Mail —de la persona o de
// toda la organización— alcanza a alguien. La pregunta Sytue Drive antes de borrar algo
// de su bóveda de correo, que es donde está ahora ese correo: una retención puesta solo
// aquí no le constaba. Con el secreto de la suite y solo desde dentro.
const RutaRetencion = "/internal/legal-hold"

// retencionDeSujeto — POST /internal/legal-hold {tenant, subject} → {held}.
func (a *API) retencionDeSujeto(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	var req struct {
		Tenant  string `json:"tenant"`
		Subject string `json:"subject"`
	}
	if httpx.DecodeJSONLimit(w, r, &req, 2048) != nil || req.Subject == "" {
		httpx.Fail(w, r, httpx.ErrBadRequest)
		return
	}
	tn, err := tenancy.New(req.Tenant)
	if err != nil {
		httpx.Fail(w, r, httpx.ErrBadRequest)
		return
	}
	held, err := a.compliance.SujetoRetenido(tenancy.Into(r.Context(), tn), req.Subject)
	if err != nil {
		httpx.Fail(w, r, httpx.ErrUnavailable.Wrap(err))
		return
	}
	httpx.JSON(w, r, http.StatusOK, map[string]bool{"held": held})
}
