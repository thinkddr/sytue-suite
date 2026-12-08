// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package drivehttp

import (
	"context"
	"net/http"

	"git.sytue.eu/sytue/one/platform/pkg/httpx"
	"git.sytue.eu/sytue/one/services/drive/internal/store"
)

// servidorPropioService lo cumple *service.Service. Va aparte de
// privateStorageService para no obligar a cada doble de la migración a fingirlo.
type servidorPropioService interface {
	ServerItems(context.Context) ([]store.ServerItem, error)
}

// ServerItems es GET /api/v1/private-storage/server-items: «Lo que sigue en el
// servidor» de quien ya está en la bóveda (ADR 0091, D7). Es la vista que le deja
// ver y dejar de compartir lo que comparte aunque no pueda abrir la bóveda (sin PRF,
// o tras soltar), así que NO lleva la cabecera de ámbito del transporte de la
// migración: es una lectura más de su Drive, con su RLS. Al ser GET, la puerta de
// escrituras no la mira.
func (h *Handlers) ServerItems(w http.ResponseWriter, r *http.Request) {
	source, ok := h.migration.(servidorPropioService)
	if !ok {
		httpx.Fail(w, r, httpx.ErrUnavailable)
		return
	}
	items, err := source.ServerItems(r.Context())
	if err != nil {
		httpx.Fail(w, r, toAPIError(err))
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	httpx.JSON(w, r, http.StatusOK, map[string]any{"items": items})
}
