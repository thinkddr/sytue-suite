// SPDX-License-Identifier: Apache-2.0
package integrationshttp

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"slices"
	"strings"

	"git.sytue.eu/sytue/one/platform/pkg/httpx"
	"git.sytue.eu/sytue/one/platform/pkg/log"
	"git.sytue.eu/sytue/one/services/integrations/internal/connector"
	"git.sytue.eu/sytue/one/services/integrations/internal/consent"
)

const (
	zoomChatKey  = "_zoom_chat"
	zoomEmailKey = "_zoom_sender"
)

// Meeting-only clients keep the two original manifest scopes. Going to
// Team Chat explicitly extends the same account and preserves its meetings.
var zoomChatScopes = []string{"user:read:user", "team_chat:read:list_user_channels", "team_chat:read:list_user_sessions", "team_chat:read:list_user_messages", "team_chat:write:user_message", "team_chat:write:files"}

func zoomChatGranted(cfg map[string]string) bool {
	return cfg[zoomChatKey] == "yes" && cfg["_external_user_id"] != "" && cfg[zoomEmailKey] != ""
}

func includesZoomChat(scopes []string) bool {
	for _, s := range zoomChatScopes {
		if !slices.Contains(scopes, s) {
			return false
		}
	}
	return true
}

func zoomScopesGranted(raw json.RawMessage) bool {
	scopes, err := consent.ParseScopes(raw)
	return err == nil && (scopes == nil || includesZoomChat(scopes))
}

// Zoom exposes a member ID for senders but a user ID on /users/me.
// Compare the account's normalized email without persisting its clear text.
func zoomSender(email string) string {
	digest := sha256.Sum256([]byte(strings.ToLower(strings.TrimSpace(email))))
	return hex.EncodeToString(digest[:])
}

func (h *Handlers) zoomConsent(ctx context.Context, conn connector.Instance, raw json.RawMessage, cfg map[string]string, requested []string) error {
	delete(cfg, zoomChatKey)
	delete(cfg, zoomEmailKey)
	delete(cfg, roomsTeamName)
	delete(cfg, "_external_user_id")
	if !includesZoomChat(requested) {
		return nil
	}
	if !zoomScopesGranted(raw) {
		return httpx.ErrForbidden.WithCode("external_scope_denied")
	}
	var who struct {
		Display string `json:"display_name"`
		ID      string `json:"id"`
		Email   string `json:"email"`
	}
	if err := roomsProviderJSON(ctx, h.egressRuntime(conn, log.From(ctx)), http.MethodGet, zoomBase+"/users/me", nil, &who); err != nil {
		return err
	}
	if !zoomID.MatchString(who.ID) || contactEmail(who.Email) == "" {
		return httpx.ErrUnavailable.WithCode("external_provider_identity")
	}
	cfg["_external_user_id"] = who.ID
	cfg[zoomEmailKey] = zoomSender(who.Email)
	cfg[roomsTeamName] = strings.TrimSpace(who.Display)
	cfg[zoomChatKey] = "yes"
	return nil
}
