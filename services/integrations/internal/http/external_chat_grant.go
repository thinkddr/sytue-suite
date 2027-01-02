// SPDX-License-Identifier: Apache-2.0
package integrationshttp

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strings"

	"git.sytue.eu/sytue/one/services/integrations/internal/consent"

	"github.com/google/uuid"

	cuentaschat "git.sytue.eu/sytue/one/apps/nucleo/cuentas/chat"
	"git.sytue.eu/sytue/one/platform/pkg/httpx"
	"git.sytue.eu/sytue/one/platform/pkg/log"
	"git.sytue.eu/sytue/one/services/integrations/internal/connector"
)

func (h *Handlers) applyPersonalChatConsent(ctx context.Context, conn connector.Instance, tok tokenResponse, cfg map[string]string, requested, legacy []string) error {
	if conn.TemplateKey == tmplZoomRooms {
		if err := h.zoomConsent(ctx, conn, tok.Scope, cfg, requested); err != nil {
			return err
		}
	}
	if conn.TemplateKey == tmplTeamsChat {
		if err := applyTeamsGrant(cfg, tok.Scope, requested, legacy); err != nil {
			return err
		}
	}
	if conn.TemplateKey == tmplGoogleConversations {
		granted, err := consent.ParseScopes(tok.Scope)
		if err != nil {
			return httpx.ErrForbidden.WithCode("external_scope_denied")
		}
		if granted == nil {
			granted = requested
		}
		delete(cfg, googleReadKey)
		if slices.Contains(granted, googleReadScope) && slices.Contains(requested, googleReadScope) {
			cfg[googleReadKey] = "yes"
		}
	}
	if err := h.applyExternalConsentMetadata(ctx, conn, tok, cfg); err != nil {
		return err
	}
	// Only fresh personal chat consent enrolls a background check. An older
	// send-only account or a meeting-only grant never enters the sweep.
	delete(cfg, "_external_alerts")
	if canPollPersonalChat(conn.TemplateKey, cfg) {
		cfg["_external_alerts"] = "yes"
	}
	return nil
}

func canPollPersonalChat(key string, cfg map[string]string) bool {
	switch key {
	case tmplZoomRooms:
		return zoomChatGranted(cfg)
	case tmplSlackChat:
		// externalSlackUserToken has already required the IM read permissions.
		return true
	case tmplGoogleConversations:
		return cfg[googleReadKey] == "yes"
	case tmplTeamsChat:
		return cfg[teamsServicesKey] != "" && teamsServiceEnabled(cfg, teamsChatService)
	}
	return false
}

// These identity fields are obtained with the freshly consented user token. No
// ID token is decoded without verification and no guessed /users/me API is used.
func (h *Handlers) applyExternalConsentMetadata(ctx context.Context, conn connector.Instance, tok tokenResponse, cfg map[string]string) error {
	rt := h.egressRuntime(conn, log.From(ctx))
	switch conn.TemplateKey {
	case tmplSlackChat:
		if tok.AuthedUser == nil {
			return httpx.ErrForbidden
		}
		cfg["_external_user_id"] = tok.AuthedUser.ID
		delete(cfg, "_slack_upload")
		if slices.Contains(strings.Split(tok.AuthedUser.Scope, ","), "files:write") {
			cfg["_slack_upload"] = "yes"
		}
		delete(cfg, "_slack_directory")
		if slices.Contains(strings.Split(tok.AuthedUser.Scope, ","), "users:read") {
			cfg["_slack_directory"] = "yes"
		}
		if tok.Team != nil {
			cfg[roomsTeamID], cfg[roomsTeamName] = tok.Team.ID, tok.Team.Name
		}
	case tmplTeamsChat:
		var who cuentaschat.UsuarioGraph
		if err := roomsGraph(rt).Pedir(ctx, http.MethodGet, "/me?$select=id,displayName", nil, &who); err != nil {
			return roomsProviderError(err)
		}
		if _, err := uuid.Parse(who.ID); err != nil {
			return httpx.ErrUnavailable.WithCode("external_provider_identity")
		}
		cfg["_external_user_id"] = who.ID
		cfg[roomsTeamName] = strings.TrimSpace(who.Nombre)
	case tmplGoogleConversations:
		who, err := cuentaschat.Usuario(ctx, rt.HTTP, nil, "https://openidconnect.googleapis.com/v1/userinfo")
		if errors.Is(err, cuentaschat.ErrIdentidad) {
			return httpx.ErrUnavailable.WithCode("external_provider_identity")
		}
		if err != nil {
			return roomsProviderError(err)
		}
		cfg["_external_user_id"] = who.Recurso()
		cfg[roomsTeamName] = strings.TrimSpace(who.Nombre)
	}
	return nil
}
