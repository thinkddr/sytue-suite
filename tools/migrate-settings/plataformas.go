// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package main

import (
	"net/http"
	"strings"

	"git.sytue.eu/sytue/one/tools/internal/comopython"
)

// Cuerpos de escritura. El orden de los campos es el que tenía el guion.

type checksGitHub struct {
	Strict   bool `json:"strict"`
	Contexts any  `json:"contexts"`
}

type revisionesGitHub struct {
	RequiredApprovingReviewCount any `json:"required_approving_review_count"`
	DismissStaleReviews          any `json:"dismiss_stale_reviews"`
}

type proteccionGitHub struct {
	RequiredStatusChecks       *checksGitHub     `json:"required_status_checks"`
	EnforceAdmins              bool              `json:"enforce_admins"`
	RequiredPullRequestReviews *revisionesGitHub `json:"required_pull_request_reviews"`
	Restrictions               any               `json:"restrictions"`
	AllowForcePushes           bool              `json:"allow_force_pushes"`
	AllowDeletions             bool              `json:"allow_deletions"`
}

type proteccionSytue struct {
	BranchName             any  `json:"branch_name"`
	EnablePush             bool `json:"enable_push"`
	RequiredApprovals      any  `json:"required_approvals"`
	DismissStaleApprovals  any  `json:"dismiss_stale_approvals"`
	EnableStatusCheck      any  `json:"enable_status_check"`
	StatusCheckContexts    any  `json:"status_check_contexts"`
	RequireSignedCommits   any  `json:"require_signed_commits"`
	BlockOnRejectedReviews bool `json:"block_on_rejected_reviews"`
}

type configWebhook struct {
	URL         any `json:"url"`
	ContentType any `json:"content_type"`
}

type webhookGitHub struct {
	Name   string        `json:"name"`
	Active any           `json:"active"`
	Events any           `json:"events"`
	Config configWebhook `json:"config"`
}

type webhookSytue struct {
	Type   string        `json:"type"`
	Active any           `json:"active"`
	Events any           `json:"events"`
	Config configWebhook `json:"config"`
}

type variableSytue struct {
	Value any `json:"value"`
}

// gitHub habla con la API REST de GitHub (token Bearer).
type gitHub struct{ token, org, api string }

func (*gitHub) nombre() string { return "GitHub" }

func (g *gitHub) url(repo, ruta string) string {
	return g.api + "/repos/" + g.org + "/" + repo + "/" + ruta
}

func (g *gitHub) pedir(url, metodo string, cuerpo any) (int, any, error) {
	return pedir(url, g.token, "Bearer", metodo, cuerpo)
}

func (g *gitHub) protecciones(repo string) ([]proteccion, error) {
	_, ramas, err := g.pedir(g.url(repo, "branches?protected=true"), http.MethodGet, nil)
	if err != nil || !esLista(ramas) {
		return nil, err
	}
	nombres, err := cada(lista(ramas), "name")
	if err != nil {
		return nil, err
	}
	var salida []proteccion
	for _, rama := range nombres {
		codigo, p, err := g.pedir(g.url(repo, "branches/"+comopython.Texto(rama)+"/protection"), http.MethodGet, nil)
		if err != nil {
			return nil, err
		}
		if codigo != http.StatusOK || !esDict(p) {
			continue
		}
		m := dict(p)
		revisiones := dict(obtener(m, "required_pull_request_reviews", nil))
		checks := dict(obtener(m, "required_status_checks", nil))
		salida = append(salida, proteccion{
			rama:               rama,
			revisiones:         obtener(revisiones, "required_approving_review_count", cero),
			descartarObsoletas: obtener(revisiones, "dismiss_stale_reviews", false),
			exigirEstados:      comopython.Verdadero(obtener(checks, "contexts", nil)),
			estados:            obtener(checks, "contexts", ninguna),
			bloquearForzado:    !comopython.Verdadero(obtener(dict(obtener(m, "allow_force_pushes", nil)), "enabled", false)),
			bloquearBorrado:    !comopython.Verdadero(obtener(dict(obtener(m, "allow_deletions", nil)), "enabled", false)),
			exigirFirma:        obtener(dict(obtener(m, "required_signatures", nil)), "enabled", false),
		})
	}
	return salida, nil
}

func (g *gitHub) entornos(repo string) ([]any, error) {
	codigo, d, err := g.pedir(g.url(repo, "environments"), http.MethodGet, nil)
	if err != nil || codigo != http.StatusOK || !esDict(d) {
		return nil, err
	}
	return cada(lista(obtener(dict(d), "environments", ninguna)), "name")
}

func (g *gitHub) webhooks(repo string) ([]webhook, error) {
	codigo, d, err := g.pedir(g.url(repo, "hooks"), http.MethodGet, nil)
	if err != nil || codigo != http.StatusOK || !esLista(d) {
		return nil, err
	}
	// El secreto de firma no se puede leer: GitHub lo devuelve enmascarado.
	var salida []webhook
	for _, h := range lista(d) {
		config, err := exigir(h, "config")
		if err != nil {
			return nil, err
		}
		salida = append(salida, webhook{
			url:           obtener(dict(config), "url", nil),
			eventos:       obtener(dict(h), "events", ninguna),
			activo:        obtener(dict(h), "active", true),
			tipoContenido: obtener(dict(config), "content_type", "json"),
		})
	}
	return salida, nil
}

func (g *gitHub) nombresDeSecretos(repo string) ([]any, error) {
	codigo, d, err := g.pedir(g.url(repo, "actions/secrets"), http.MethodGet, nil)
	if err != nil || codigo != http.StatusOK || !esDict(d) {
		return nil, err
	}
	return cada(lista(obtener(dict(d), "secrets", ninguna)), "name")
}

func (g *gitHub) equipos() (int, error) {
	codigo, d, err := g.pedir(g.api+"/orgs/"+g.org+"/teams", http.MethodGet, nil)
	if err != nil || codigo != http.StatusOK || !esLista(d) {
		return 0, err
	}
	for _, k := range []string{"name", "slug"} {
		if _, err := cada(lista(d), k); err != nil {
			return 0, err
		}
	}
	return len(lista(d)), nil
}

func (g *gitHub) aplicarProteccion(repo string, p proteccion) (int, error) {
	cuerpo := proteccionGitHub{
		EnforceAdmins:    true,
		AllowForcePushes: !comopython.Verdadero(p.bloquearForzado),
		AllowDeletions:   !comopython.Verdadero(p.bloquearBorrado),
	}
	if comopython.Verdadero(p.exigirEstados) {
		cuerpo.RequiredStatusChecks = &checksGitHub{Strict: true, Contexts: p.estados}
	}
	if comopython.Verdadero(p.revisiones) {
		cuerpo.RequiredPullRequestReviews = &revisionesGitHub{p.revisiones, p.descartarObsoletas}
	}
	codigo, _, err := g.pedir(g.url(repo, "branches/"+comopython.Texto(p.rama)+"/protection"), http.MethodPut, cuerpo)
	return codigo, err
}

func (g *gitHub) aplicarEntorno(repo string, nombre any) (int, error) {
	codigo, _, err := g.pedir(g.url(repo, "environments/"+comopython.Citar(comopython.Texto(nombre), "/")), http.MethodPut, struct{}{})
	return codigo, err
}

func (g *gitHub) aplicarWebhook(repo string, w webhook) (int, error) {
	codigo, _, err := g.pedir(g.url(repo, "hooks"), http.MethodPost, webhookGitHub{
		Name: "web", Active: w.activo, Events: w.eventos,
		Config: configWebhook{URL: w.url, ContentType: w.tipoContenido},
	})
	return codigo, err
}

// sytueGit habla con la API de Forgejo de Sytue Git (cabecera «token»).
type sytueGit struct{ token, org, api string }

func (*sytueGit) nombre() string { return "Sytue Git" }

func (s *sytueGit) url(repo, ruta string) string {
	return s.api + "/repos/" + s.org + "/" + repo + "/" + ruta
}

func (s *sytueGit) pedir(url, metodo string, cuerpo any) (int, any, error) {
	return pedir(url, s.token, "token", metodo, cuerpo)
}

func (s *sytueGit) protecciones(repo string) ([]proteccion, error) {
	codigo, d, err := s.pedir(s.url(repo, "branch_protections"), http.MethodGet, nil)
	if err != nil || codigo != http.StatusOK || !esLista(d) {
		return nil, err
	}
	salida := make([]proteccion, 0, len(lista(d)))
	for _, e := range lista(d) {
		p := dict(e)
		salida = append(salida, proteccion{
			rama:               o(obtener(p, "branch_name", nil), obtener(p, "rule_name", nil)),
			revisiones:         obtener(p, "required_approvals", cero),
			descartarObsoletas: obtener(p, "dismiss_stale_approvals", false),
			exigirEstados:      obtener(p, "enable_status_check", false),
			estados:            obtener(p, "status_check_contexts", ninguna),
			bloquearForzado:    !comopython.Verdadero(obtener(p, "can_push", false)),
			bloquearBorrado:    true,
			exigirFirma:        obtener(p, "require_signed_commits", false),
		})
	}
	return salida, nil
}

// entornos: la forja no tiene entornos de despliegue; al aplicar se reflejan
// como variables de repositorio para no perder el inventario.
func (*sytueGit) entornos(string) ([]any, error) { return nil, nil }

func (s *sytueGit) webhooks(repo string) ([]webhook, error) {
	codigo, d, err := s.pedir(s.url(repo, "hooks"), http.MethodGet, nil)
	if err != nil || codigo != http.StatusOK || !esLista(d) {
		return nil, err
	}
	salida := make([]webhook, 0, len(lista(d)))
	for _, e := range lista(d) {
		h := dict(e)
		config := dict(obtener(h, "config", nil))
		salida = append(salida, webhook{
			url:           obtener(config, "url", nil),
			eventos:       obtener(h, "events", ninguna),
			activo:        obtener(h, "active", true),
			tipoContenido: obtener(config, "content_type", "json"),
		})
	}
	return salida, nil
}

func (s *sytueGit) nombresDeSecretos(repo string) ([]any, error) {
	codigo, d, err := s.pedir(s.url(repo, "actions/secrets"), http.MethodGet, nil)
	if err != nil || codigo != http.StatusOK || !esLista(d) {
		return nil, err
	}
	return cada(lista(d), "name")
}

func (s *sytueGit) equipos() (int, error) {
	codigo, d, err := s.pedir(s.api+"/orgs/"+s.org+"/teams", http.MethodGet, nil)
	if err != nil || codigo != http.StatusOK || !esLista(d) {
		return 0, err
	}
	if _, err := cada(lista(d), "name"); err != nil {
		return 0, err
	}
	return len(lista(d)), nil
}

func (s *sytueGit) aplicarProteccion(repo string, p proteccion) (int, error) {
	cuerpo := proteccionSytue{
		BranchName:             p.rama,
		EnablePush:             !comopython.Verdadero(p.bloquearForzado),
		RequiredApprovals:      p.revisiones,
		DismissStaleApprovals:  p.descartarObsoletas,
		EnableStatusCheck:      p.exigirEstados,
		StatusCheckContexts:    p.estados,
		RequireSignedCommits:   p.exigirFirma,
		BlockOnRejectedReviews: true,
	}
	codigo, _, err := s.pedir(s.url(repo, "branch_protections"), http.MethodPost, cuerpo)
	if err == nil && codigo == http.StatusConflict { // ya existía: se actualiza
		ruta := "branch_protections/" + comopython.Citar(comopython.Texto(p.rama), "/")
		codigo, _, err = s.pedir(s.url(repo, ruta), http.MethodPatch, cuerpo)
	}
	return codigo, err
}

func (s *sytueGit) aplicarEntorno(repo string, nombre any) (int, error) {
	// Sin entornos nativos: queda como variable, que preserva el inventario
	// sin fingir una función que la forja no tiene.
	n := comopython.Texto(nombre)
	variable := "ENTORNO_" + strings.ReplaceAll(strings.ToUpper(n), "-", "_")
	codigo, _, err := s.pedir(s.url(repo, "actions/variables/"+variable), http.MethodPost, variableSytue{Value: nombre})
	return codigo, err
}

func (s *sytueGit) aplicarWebhook(repo string, w webhook) (int, error) {
	codigo, _, err := s.pedir(s.url(repo, "hooks"), http.MethodPost, webhookSytue{
		Type: "gitea", Active: w.activo, Events: w.eventos,
		Config: configWebhook{URL: w.url, ContentType: w.tipoContenido},
	})
	return codigo, err
}
