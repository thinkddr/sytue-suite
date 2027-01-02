// SPDX-License-Identifier: Apache-2.0
package integrationshttp

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/platform/pkg/authn"
	"git.sytue.eu/sytue/one/platform/pkg/httpx"
	"git.sytue.eu/sytue/one/platform/pkg/log"
	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
	"git.sytue.eu/sytue/one/services/integrations/internal/connector"
	"git.sytue.eu/sytue/one/services/integrations/internal/consent"
	"git.sytue.eu/sytue/one/services/integrations/internal/domain"
	"git.sytue.eu/sytue/one/services/integrations/internal/manifest"
	"git.sytue.eu/sytue/one/services/integrations/internal/store"
)

const (
	tmplSlackChat           = "slack-chat"
	tmplZoomRooms           = "zoom-rooms"
	tmplTeamsChat           = "microsoft-teams-chat"
	tmplGoogleConversations = "google-chat-conversations"
)

func externalChatTemplate(key string) bool {
	return key == tmplSlackChat || key == tmplTeamsChat || key == tmplGoogleConversations || key == tmplZoomRooms
}

func externalChatProvider(key string) string {
	switch key {
	case tmplZoomRooms:
		return "zoom"
	case tmplSlackChat:
		return "slack"
	case tmplTeamsChat:
		return "microsoft-teams"
	case tmplGoogleConversations:
		return "google-chat"
	default:
		return ""
	}
}

func externalChatKey(provider string) string {
	switch provider {
	case "zoom":
		return tmplZoomRooms
	case "slack":
		return tmplSlackChat
	case "microsoft-teams":
		return tmplTeamsChat
	case "google-chat":
		return tmplGoogleConversations
	default:
		return ""
	}
}

func (h *Handlers) authorizeOAuthFinish(ctx context.Context, id string) error {
	inst, err := h.store.GetInstance(ctx, id)
	if err != nil {
		return err
	}
	claims, _ := authn.FromContext(ctx)
	// Las conexiones PERSONALES (chats externos, nubes, reuniones) las termina quien
	// las empezó, tenga o no rol de admin; las de la organización, solo un admin.
	if h.store.RequireExternalChatActor(ctx, id, claims.Subject) == nil {
		return nil
	}
	if externalChatTemplate(inst.TemplateKey) {
		return httpx.ErrForbidden
	}
	if !esAdmin(claims) {
		return httpx.ErrForbidden
	}
	return nil
}

func (h *Handlers) externalChatConnection(r *http.Request) (connector.Instance, connector.Runtime, error) {
	actor, _ := authn.FromContext(r.Context())
	return h.personalChatConnection(r.Context(), chi.URLParam(r, "instance"), actor.Subject)
}

func (h *Handlers) personalChatConnection(ctx context.Context, id, subject string) (connector.Instance, connector.Runtime, error) {
	if _, err := uuid.Parse(id); err != nil {
		return connector.Instance{}, connector.Runtime{}, httpx.ErrBadRequest
	}
	if err := h.store.RequireExternalChatActor(ctx, id, subject); err != nil {
		return connector.Instance{}, connector.Runtime{}, toAPIError(err)
	}
	conn, _, err := h.oauthConnection(ctx, id, externalChatTemplate)
	if err != nil {
		return connector.Instance{}, connector.Runtime{}, err
	}
	if (conn.TemplateKey == tmplTeamsChat && !teamsServiceEnabled(conn.Config, teamsChatService)) || (conn.TemplateKey == tmplZoomRooms && !zoomChatGranted(conn.Config)) {
		return connector.Instance{}, connector.Runtime{}, httpx.ErrConflict.WithCode("external_chat_not_granted")
	}
	if err := h.integracionEncendida(ctx, externalChatProvider(conn.TemplateKey)); err != nil {
		return connector.Instance{}, connector.Runtime{}, err
	}
	return conn, h.egressRuntime(conn, log.From(ctx)), nil
}

func externalCapabilities(provider, remote string) map[string]bool {
	// Los consentimientos antiguos de Google solo permiten enviar. La capacidad
	// de lectura se calcula para la cuenta concreta en conversationCapabilities.
	if provider == "zoom" {
		return map[string]bool{"read": true, "send": true, "edit": false, "delete": false, "attachments": false, "threads": false, "e2ee": false}
	}
	readable := provider != "google-chat"
	editable := readable && (provider != "microsoft-teams" || strings.HasPrefix(remote, "chat/"))
	return map[string]bool{"read": readable, "send": true, "threads": provider != "microsoft-teams" || !strings.HasPrefix(remote, "chat/"), "edit": editable, "delete": editable, "attachments": false, "e2ee": false}
}

func (h *Handlers) ExternalChatAccounts(w http.ResponseWriter, r *http.Request) {
	claims, _ := authn.FromContext(r.Context())
	instances, err := h.store.ListExternalChatInstances(r.Context(), claims.Subject)
	if err != nil {
		httpx.Fail(w, r, toAPIError(err))
		return
	}
	items := externalChatAccountSummaries(instances)
	off, err := h.store.DisabledIntegrations(r.Context())
	if err != nil {
		httpx.Fail(w, r, toAPIError(err))
		return
	}
	providers := []map[string]any{}
	for _, key := range []string{tmplSlackChat, tmplTeamsChat, tmplGoogleConversations, tmplZoomRooms} {
		template, err := h.store.GetTemplate(r.Context(), key)
		available := false
		if err == nil && template.Enabled {
			if m, err := manifest.Parse(template.Manifest); err == nil && m.OAuth != nil {
				client := h.clienteDePlataforma(r.Context(), key, m.OAuth.TokenURL)
				available = client.ClientID != "" && client.ClientSecret != "" && h.oauthCipher.Enabled()
			}
		}
		providers = append(providers, map[string]any{"provider": externalChatProvider(key), "available": available && !off[externalChatProvider(key)], "disabled_by_org": off[externalChatProvider(key)], "capabilities": externalCapabilities(externalChatProvider(key), "")})
	}
	meetings := h.externalMeetingAccounts(r.Context(), instances, off)
	w.Header().Set("Cache-Control", "no-store")
	httpx.JSON(w, r, http.StatusOK, map[string]any{"items": items, "providers": providers, "meetings": meetings})
}

// OAuth starts by creating an instance. A cancelled flow must remain
// identifiable on return, but it is not an account that can be disconnected.
// A Teams chat or Zoom meeting grant is a real account even before adding scopes.
func pendingExternalConsent(inst domain.AppInstance) bool {
	return inst.Status == domain.StatusDraft && !inst.HasSecrets
}

func externalChatAccountSummaries(instances []domain.AppInstance) []map[string]any {
	items := []map[string]any{}
	for _, inst := range instances {
		if externalChatTemplate(inst.TemplateKey) {
			var cfg map[string]string
			_ = json.Unmarshal(inst.Config, &cfg)
			if inst.TemplateKey == tmplTeamsChat && !teamsServiceEnabled(cfg, teamsChatService) {
				continue
			}
			items = append(items, map[string]any{
				"instance_id": inst.ID, "provider": externalChatProvider(inst.TemplateKey), "name": inst.Name,
				"connected":       inst.Status == domain.StatusActive && inst.HasSecrets && (inst.TemplateKey != tmplZoomRooms || zoomChatGranted(cfg)),
				"pending_consent": pendingExternalConsent(inst),
				"mode":            "external-chat", "workspace_name": cfg[roomsTeamName], "account_id": cfg["_external_user_id"],
			})
		}
	}
	return items
}

func keyMeetingProvider(key string) string {
	switch key {
	case tmplGoogleMeet:
		return "google-meet"
	case tmplZoomRooms:
		return "zoom"
	}
	return ""
}

func (h *Handlers) externalMeetingAccounts(ctx context.Context, instances []domain.AppInstance, off map[string]bool) []map[string]any {
	meetings := []map[string]any{}
	for _, key := range []string{tmplGoogleMeet, tmplZoomRooms} {
		provider := keyMeetingProvider(key)
		_, _, flowErr := h.externalChatFlow(ctx, key)
		available := flowErr == nil && h.oauthCipher.Enabled() && !off[provider]
		before := len(meetings)
		for _, inst := range instances {
			if inst.TemplateKey == key {
				meetings = append(meetings, map[string]any{
					"provider": provider, "disabled_by_org": off[provider], "available": available,
					"instance_id": inst.ID, "name": inst.Name, "connected": inst.Status == domain.StatusActive && inst.HasSecrets,
					"pending_consent": pendingExternalConsent(inst),
				})
			}
		}
		if len(meetings) == before {
			meetings = append(meetings, map[string]any{"provider": provider, "disabled_by_org": off[provider], "available": available})
		}
	}
	_, _, teamsFlowErr := h.externalChatFlow(ctx, tmplTeamsChat)
	teamsAvailable := teamsFlowErr == nil && h.oauthCipher.Enabled() && !off["microsoft-teams"]
	meetings = append(meetings, teamsMeetingAccounts(instances, teamsAvailable, off["microsoft-teams"])...)
	return meetings
}

func teamsMeetingAccounts(instances []domain.AppInstance, available, disabled bool) []map[string]any {
	meetings := []map[string]any{}
	for _, inst := range instances {
		if inst.TemplateKey != tmplTeamsChat {
			continue
		}
		var cfg map[string]string
		_ = json.Unmarshal(inst.Config, &cfg)
		meetings = append(meetings, map[string]any{
			"provider": "microsoft-teams", "disabled_by_org": disabled, "available": available,
			"instance_id": inst.ID, "name": inst.Name, "account_id": cfg["_external_user_id"], "e2ee_required": true,
			"connected":       inst.Status == domain.StatusActive && inst.HasSecrets && teamsServiceEnabled(cfg, teamsMeetService),
			"pending_consent": pendingExternalConsent(inst),
		})
	}
	if len(meetings) == 0 {
		meetings = append(meetings, map[string]any{
			"provider": "microsoft-teams", "available": available,
			"disabled_by_org": disabled, "e2ee_required": true,
		})
	}
	return meetings
}

// ExternalChatMeeting — POST /api/v1/external-conversations/meeting — crea una reunión
// con la cuenta PERSONAL de quien la pide, sin pasar por Admin. Devuelve
// el enlace; Rooms no lo mete en ninguna conversación por su cuenta.
func (h *Handlers) ExternalChatMeeting(w http.ResponseWriter, r *http.Request) {
	var req externalMeetingRequest
	// Older clients sent no account. They remain valid when exactly one personal
	// account is connected; selecting the first of several would use the wrong one.
	if r.Body != nil && r.Body != http.NoBody && r.ContentLength != 0 {
		if err := httpx.DecodeJSON(w, r, &req); err != nil {
			httpx.Fail(w, r, err)
			return
		}
	}
	if req.Provider == "microsoft-teams" {
		h.externalTeamsMeeting(w, r, req)
		return
	}
	key, err := personalMeetingTemplate(req)
	if err != nil {
		httpx.Fail(w, r, err)
		return
	}
	if r.Method != http.MethodPost || req.ID != "" || req.E2EE != nil && *req.E2EE {
		httpx.Fail(w, r, httpx.ErrBadRequest)
		return
	}
	if req.Instance != "" {
		if _, err := uuid.Parse(req.Instance); err != nil {
			httpx.Fail(w, r, httpx.ErrBadRequest)
			return
		}
	}
	if err := h.plantillaEncendida(r.Context(), key); err != nil {
		httpx.Fail(w, r, err)
		return
	}
	actor, _ := authn.FromContext(r.Context())
	instances, err := h.store.ListExternalChatInstances(r.Context(), actor.Subject)
	if err != nil {
		httpx.Fail(w, r, toAPIError(err))
		return
	}
	id, err := personalMeetAccount(instances, key, req.Instance)
	if err != nil {
		httpx.Fail(w, r, err)
		return
	}
	conn, _, err := h.oauthConnection(r.Context(), id, func(k string) bool { return k == key })
	if err != nil {
		httpx.Fail(w, r, err)
		return
	}
	rt := h.egressRuntime(conn, log.From(r.Context()))
	var u string
	if key == tmplZoomRooms {
		u, err = createZoomMeeting(r.Context(), rt)
	} else {
		u, err = createRoomsMeeting(r.Context(), rt)
	}
	if err != nil {
		httpx.Fail(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	httpx.JSON(w, r, http.StatusCreated, map[string]string{"url": u})
}

func personalMeetingTemplate(req externalMeetingRequest) (string, error) {
	switch req.Provider {
	case "", "google-meet":
		return tmplGoogleMeet, nil
	case "zoom":
		if req.Instance != "" {
			return tmplZoomRooms, nil
		}
	}
	return "", httpx.ErrBadRequest
}

func (h *Handlers) externalTeamsMeeting(w http.ResponseWriter, r *http.Request, req externalMeetingRequest) {
	if req.Instance == "" || (r.Method == http.MethodPatch) != (req.ID != "") {
		httpx.Fail(w, r, httpx.ErrBadRequest)
		return
	}
	if _, err := uuid.Parse(req.Instance); err != nil {
		httpx.Fail(w, r, httpx.ErrBadRequest)
		return
	}
	if err := h.integracionEncendida(r.Context(), "microsoft-teams"); err != nil {
		httpx.Fail(w, r, err)
		return
	}
	actor, _ := authn.FromContext(r.Context())
	if err := h.store.RequireExternalChatActor(r.Context(), req.Instance, actor.Subject); err != nil {
		httpx.Fail(w, r, toAPIError(err))
		return
	}
	conn, _, err := h.oauthConnection(r.Context(), req.Instance, func(k string) bool { return k == tmplTeamsChat })
	if err != nil {
		httpx.Fail(w, r, err)
		return
	}
	if !teamsServiceEnabled(conn.Config, teamsMeetService) || conn.Config["_external_user_id"] != req.Account {
		httpx.Fail(w, r, httpx.ErrConflict.WithCode("external_meeting_not_granted"))
		return
	}
	result, err := protectedTeamsMeeting(r.Context(), h.egressRuntime(conn, log.From(r.Context())), req, time.Now())
	if err != nil {
		httpx.Fail(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	status := http.StatusCreated
	if r.Method == http.MethodPatch {
		status = http.StatusOK
	}
	httpx.JSON(w, r, status, result)
}

// instances has already been filtered by tenant and the authenticated owner.
func personalMeetAccount(instances []domain.AppInstance, key, requested string) (string, error) {
	id := ""
	for _, inst := range instances {
		if inst.TemplateKey != key || (requested != "" && inst.ID != requested) {
			continue
		}
		if inst.Status != domain.StatusActive || !inst.HasSecrets {
			if requested != "" {
				return "", httpx.ErrConflict.WithCode("meeting_not_connected").WithMessage("Connect your meeting account first.")
			}
			continue
		}
		if id != "" {
			return "", httpx.ErrConflict.WithCode("meeting_account_required").WithMessage("Choose the account for this meeting.")
		}
		id = inst.ID
	}
	if id != "" {
		return id, nil
	}
	if requested != "" {
		return "", httpx.ErrForbidden
	}
	return "", httpx.ErrConflict.WithCode("meeting_not_connected").WithMessage("Connect your meeting account first.")
}

func externalChatSection(key, purpose, returnTo string) string {
	if returnTo != "" && returnTo != "rooms" {
		return returnTo
	}
	if key == tmplTeamsChat && purpose == teamsMeetService || key == tmplZoomRooms && purpose == "" {
		return teamsMeetingSection
	}
	return "external-chat"
}

func (h *Handlers) ExternalChatConnect(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Provider string `json:"provider"`
		Instance string `json:"instance_id,omitempty"`
		ReturnTo string `json:"return_to,omitempty"`
		Purpose  string `json:"purpose,omitempty"`
	}
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.Fail(w, r, err)
		return
	}
	key := externalChatKey(req.Provider)
	if req.Provider == "google-meet" {
		key = tmplGoogleMeet
	}
	if !validExternalChatRequest(key, req.Purpose, req.ReturnTo) {
		httpx.Fail(w, r, httpx.ErrBadRequest)
		return
	}
	if err := h.integracionEncendida(r.Context(), req.Provider); err != nil {
		httpx.Fail(w, r, err)
		return
	}
	name, flow, err := h.externalChatFlow(r.Context(), key)
	if err != nil {
		httpx.Fail(w, r, err)
		return
	}
	cipher, err := h.cipher()
	if err != nil {
		httpx.Fail(w, r, err)
		return
	}
	actor, _ := authn.FromContext(r.Context())
	inst, err := h.externalChatInstance(r.Context(), key, name, req.Instance, actor.Subject)
	if err != nil {
		httpx.Fail(w, r, toAPIError(err))
		return
	}
	if key == tmplTeamsChat {
		var cfg map[string]string
		_ = json.Unmarshal(inst.Config, &cfg)
		flow.Scopes, err = teamsConsentScopes(req.Purpose, cfg, inst.Status == domain.StatusActive && inst.HasSecrets)
		if err != nil {
			httpx.Fail(w, r, err)
			return
		}
	}
	if key == tmplZoomRooms {
		var cfg map[string]string
		_ = json.Unmarshal(inst.Config, &cfg)
		if req.Purpose == teamsChatService || (inst.Status == domain.StatusActive && inst.HasSecrets && zoomChatGranted(cfg)) {
			flow.Scopes = append(flow.Scopes, zoomChatScopes...)
		}
	}
	section := externalChatSection(key, req.Purpose, req.ReturnTo)
	tenant := tenancy.MustFrom(r.Context())
	start, err := consent.Begin(cipher, flow, tenant.Slug, actor.Subject, inst.ID, h.oauthRedirectURI(), section, time.Now())
	if err != nil {
		httpx.Fail(w, r, httpx.ErrInternal)
		return
	}
	if err := h.store.MarcarConsentimiento(r.Context(), inst.ID, start.Challenge); err != nil {
		httpx.Fail(w, r, toAPIError(err))
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	httpx.JSON(w, r, http.StatusOK, map[string]any{"instance_id": inst.ID, "authorize_url": start.AuthorizeURL, "scopes": start.Scopes})
}

func (h *Handlers) externalChatFlow(ctx context.Context, key string) (string, consent.Flow, error) {
	template, err := h.store.GetTemplate(ctx, key)
	if err != nil || !template.Enabled {
		return "", consent.Flow{}, httpx.ErrNotFound
	}
	catalog, err := manifest.Parse(template.Manifest)
	if err != nil || catalog.OAuth == nil {
		return "", consent.Flow{}, httpx.ErrInternal
	}
	client := h.clienteDePlataforma(ctx, key, catalog.OAuth.TokenURL)
	if client.ClientID == "" || client.ClientSecret == "" {
		return "", consent.Flow{}, httpx.ErrUnavailable.WithCode("external_provider_unavailable").WithMessage("This provider is not configured yet.")
	}
	flow, err := h.resolveFlow(ctx, catalog, key, map[string]string{})
	return catalog.Name, flow, err
}

func (h *Handlers) externalChatInstance(ctx context.Context, key, name, id, actor string) (*domain.AppInstance, error) {
	var inst *domain.AppInstance
	var err error
	if id == "" {
		inst, err = h.store.CreateInstance(ctx, key, name, json.RawMessage(`{}`), nil)
	} else {
		if _, err := uuid.Parse(id); err != nil {
			return nil, domain.ErrInvalidInput
		}
		inst, err = h.store.GetInstance(ctx, id)
		if err == nil && inst.TemplateKey != key {
			return nil, domain.ErrForbidden
		}
	}
	if err != nil {
		return nil, err
	}
	if err := h.store.BindExternalChatActor(ctx, inst.ID, actor); err != nil {
		return nil, err
	}
	return inst, nil
}

func (h *Handlers) ExternalChatChannels(w http.ResponseWriter, r *http.Request) {
	conn, rt, err := h.externalChatConnection(r)
	if err != nil {
		httpx.Fail(w, r, err)
		return
	}
	result, err := externalListChannels(r.Context(), conn, rt, r.URL.Query().Get("cursor"))
	if err != nil {
		httpx.Fail(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	actor, _ := authn.FromContext(r.Context())
	selection, err := h.store.ChannelSelection(r.Context(), chi.URLParam(r, "instance"), actor.Subject, conn.Config["_external_user_id"])
	if err != nil {
		httpx.Fail(w, r, toAPIError(err))
		return
	}
	httpx.JSON(w, r, http.StatusOK, struct {
		externalChannelPage
		Selection store.ExternalChannelSelection `json:"selection"`
	}{result, selection})
}

func (h *Handlers) ExternalChatMessages(w http.ResponseWriter, r *http.Request) {
	conn, rt, err := h.externalChatConnection(r)
	if err != nil {
		httpx.Fail(w, r, err)
		return
	}
	result, err := externalListMessages(r.Context(), conn, rt, r.URL.Query().Get("remote_id"), r.URL.Query().Get("cursor"), r.URL.Query().Get("thread_id"))
	if err != nil {
		httpx.Fail(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	httpx.JSON(w, r, http.StatusOK, result)
}

func (h *Handlers) ExternalChatSend(w http.ResponseWriter, r *http.Request) {
	var req externalWrite
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.Fail(w, r, err)
		return
	}
	conn, rt, err := h.externalChatConnection(r)
	if err != nil {
		httpx.Fail(w, r, err)
		return
	}
	result, err := externalSend(r.Context(), conn, rt, req)
	if err != nil {
		httpx.Fail(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	httpx.JSON(w, r, http.StatusCreated, result)
}

func (h *Handlers) ExternalChatAction(w http.ResponseWriter, r *http.Request) {
	var req externalAction
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.Fail(w, r, err)
		return
	}
	conn, rt, err := h.externalChatConnection(r)
	if err != nil {
		httpx.Fail(w, r, err)
		return
	}
	if err := externalApplyAction(r.Context(), conn, rt, req); err != nil {
		httpx.Fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handlers) ExternalChatDisconnect(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "instance")
	if _, err := uuid.Parse(id); err != nil {
		httpx.Fail(w, r, httpx.ErrBadRequest)
		return
	}
	actor, _ := authn.FromContext(r.Context())
	if err := h.store.RequireExternalChatActor(r.Context(), id, actor.Subject); err != nil {
		httpx.Fail(w, r, toAPIError(err))
		return
	}
	inst, m, cfg, err := h.loadInstanceManifest(r.Context(), id)
	if err != nil {
		httpx.Fail(w, r, err)
		return
	}
	if !externalChatTemplate(inst.TemplateKey) && keyMeetingProvider(inst.TemplateKey) == "" {
		httpx.Fail(w, r, httpx.ErrNotFound)
		return
	}
	h.revokeAtProvider(r.Context(), id, inst.TemplateKey, m, cfg)
	if err := h.store.DeleteInstance(r.Context(), id); err != nil {
		httpx.Fail(w, r, toAPIError(err))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
