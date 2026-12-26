// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package drivehttp

import (
	"context"
	"net/http"

	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/platform/pkg/httpx"
	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
	"git.sytue.eu/sytue/one/services/drive/internal/service"
	"git.sytue.eu/sytue/one/services/drive/internal/store"
)

// RutaEstadoBoveda es la puerta por la que Sytue Mail pregunta por la bóveda del correo
// de una persona antes de retirar su copia antigua (ADR 0097). Solo desde dentro y con
// el secreto interno de la suite. No devuelve nada de lo guardado.
const RutaEstadoBoveda = "/internal/pq-vault/state"

type estadoDeBoveda interface {
	EstadoParaMail(context.Context, storage.Scope) (service.EstadoParaMail, error)
}

// estadoBoveda — POST /internal/pq-vault/state {scope} → {vault_id, copying, held}.
func estadoBoveda(svc estadoDeBoveda) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		var req struct {
			Scope storage.Scope `json:"scope"`
		}
		if httpx.DecodeJSONLimit(w, r, &req, 4096) != nil || !req.Scope.Valid() || req.Scope.Product != "mail" {
			httpx.Fail(w, r, httpx.ErrBadRequest)
			return
		}
		tn, err := tenancy.New(req.Scope.Tenant)
		if err != nil {
			httpx.Fail(w, r, httpx.ErrBadRequest)
			return
		}
		// La transacción va como la persona del ámbito: RLS no deja ver otra bóveda.
		v, err := svc.EstadoParaMail(store.WithOwner(tenancy.Into(r.Context(), tn), req.Scope.Subject), req.Scope)
		if err != nil {
			httpx.Fail(w, r, httpx.ErrUnavailable.Wrap(err))
			return
		}
		httpx.JSON(w, r, http.StatusOK, v)
	}
}
