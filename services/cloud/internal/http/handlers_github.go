// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cloudhttp

import (
	"net/http"

	"git.sytue.eu/sytue/one/platform/pkg/httpx"
	"git.sytue.eu/sytue/one/services/cloud/internal/service"
)

// Conectar un repositorio de GitHub es una ida y una vuelta del NAVEGADOR, y las dos las
// lleva el panel: es quien tiene la sesión. Un navegador que vuelve de github.com no trae
// Bearer, así que la dirección de vuelta no puede ser de esta API (daba 401 siempre).

type githubReturnRequest struct {
	State string `json:"state"`
	// Code vacío = la persona ha dicho que no.
	Code string `json:"code"`
	// SetupAction es lo que GitHub añade al volver de instalar la App: `install`, `update`
	// o `request` (se ha pedido a quien administra la organización).
	SetupAction string `json:"setup_action"`
}

type githubReturnResponse struct {
	Status     service.GitHubStatus `json:"status"`
	Project    string               `json:"project"`
	InstallURL string               `json:"install_url,omitempty"`
}

// GitHubCallback termina de conectar el repositorio con lo que GitHub le dio al navegador.
//
// Auth: admin/owner. El `state` es opaco, de un solo uso y atado a la persona y a la
// organización que lo pidieron. Va en el cuerpo y no en la dirección para que ni él ni el
// `code` acaben en un registro de accesos.
func (h *Handlers) GitHubCallback(w http.ResponseWriter, r *http.Request) {
	var req githubReturnRequest
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.Fail(w, r, err)
		return
	}
	out, err := h.svc.FinishGitHubInstall(r.Context(), service.GitHubReturn{
		State: req.State, Code: req.Code, Requested: req.SetupAction == "request",
	}, subFromCtx(r))
	if err != nil {
		httpx.Fail(w, r, toAPIError(err))
		return
	}
	httpx.JSON(w, r, http.StatusOK, githubReturnResponse{
		Status: out.Status, Project: out.ProjectSlug, InstallURL: out.InstallURL,
	})
}

// StartGitHubInstall devuelve a dónde mandar a la persona para conectar el repositorio.
func (h *Handlers) StartGitHubInstall(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		httpx.Fail(w, r, err)
		return
	}
	url, err := h.svc.StartGitHubInstall(r.Context(), id, subFromCtx(r))
	if err != nil {
		httpx.Fail(w, r, toAPIError(err))
		return
	}
	httpx.JSON(w, r, http.StatusOK, map[string]any{"authorize_url": url})
}
