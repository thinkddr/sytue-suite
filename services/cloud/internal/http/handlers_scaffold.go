// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cloudhttp

import (
	"context"
	"net/http"
	"strings"

	"git.sytue.eu/sytue/one/platform/pkg/httpx"
	"git.sytue.eu/sytue/one/services/cloud/internal/service"
)

// scaffolder es la parte de la aplicación que crea un repositorio nuevo en la
// forja y da de alta el proyecto sobre él.
type scaffolder interface {
	StartScaffold(ctx context.Context, in service.ScaffoldIntent) (string, error)
	FinishScaffold(ctx context.Context, state, code, actorSub string) (service.TemplateApplied, string, error)
	ForgeEnabled() bool
}

var _ scaffolder = (*service.Service)(nil)

// startScaffoldRequest es lo que el panel pide crear. Ni framework ni comandos:
// los pone la plantilla, igual que en el alta desde plantilla.
type startScaffoldRequest struct {
	TemplateID string `json:"template_id"`
	Slug       string `json:"slug"`
	Name       string `json:"name"`
	// RepoName es cómo se llamará el repositorio en la forja; vacío = el slug.
	RepoName string `json:"repo_name"`
}

// StartScaffold devuelve a dónde mandar al usuario a autorizar la creación de su
// repositorio en Sytue Git.
//
// Devuelve la URL en vez de redirigir (302) porque quien llama es una isla del
// panel por fetch, y un redirect ahí lo sigue el navegador POR DENTRO del fetch:
// la respuesta acabaría siendo el HTML de la pantalla de consentimiento en vez de
// una instrucción de navegar.
//
// requireScope no es adorno: al volver, esto encola un despliegue.
func (h *Handlers) StartScaffold(w http.ResponseWriter, r *http.Request) {
	svc, ok := h.svc.(scaffolder)
	if !ok {
		httpx.Fail(w, r, httpx.ErrInternal)
		return
	}
	var req startScaffoldRequest
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.Fail(w, r, err)
		return
	}
	url, err := svc.StartScaffold(r.Context(), service.ScaffoldIntent{
		ActorSub:   subFromCtx(r),
		TemplateID: strings.TrimSpace(req.TemplateID),
		Slug:       strings.TrimSpace(req.Slug),
		Name:       strings.TrimSpace(req.Name),
		RepoName:   strings.TrimSpace(req.RepoName),
	})
	if err != nil {
		httpx.Fail(w, r, toAPIError(err))
		return
	}
	httpx.JSON(w, r, http.StatusOK, map[string]any{"authorize_url": url})
}

type forgeReturnRequest struct {
	State string `json:"state"`
	Code  string `json:"code"`
}

// ForgeCallback recoge el consentimiento y deja el proyecto creado y desplegando.
//
// Lo llama el panel con lo que la forja le dio al navegador, y no el navegador: quien
// vuelve de otro sitio no trae Bearer, y esta ruta le contestaba 401. A dónde llevar a la
// persona es cosa del panel, que sabe bajo qué dirección y en qué organización está.
func (h *Handlers) ForgeCallback(w http.ResponseWriter, r *http.Request) {
	svc, ok := h.svc.(scaffolder)
	if !ok {
		httpx.Fail(w, r, httpx.ErrInternal)
		return
	}
	var req forgeReturnRequest
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.Fail(w, r, err)
		return
	}
	if req.State == "" || req.Code == "" {
		httpx.Fail(w, r, httpx.ErrBadRequest.WithMessage("The authorisation is missing."))
		return
	}
	out, _, err := svc.FinishScaffold(r.Context(), req.State, req.Code, subFromCtx(r))
	if err != nil {
		httpx.Fail(w, r, toAPIError(err))
		return
	}
	httpx.JSON(w, r, http.StatusOK, map[string]any{"project": out.Project.Slug})
}
