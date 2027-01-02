// SPDX-License-Identifier: Apache-2.0
package integrationshttp

import (
	"context"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	cuentaschat "git.sytue.eu/sytue/one/apps/nucleo/cuentas/chat"
	"git.sytue.eu/sytue/one/platform/pkg/httpx"
	"git.sytue.eu/sytue/one/services/integrations/internal/connector"
)

type externalChannel struct {
	ID           string          `json:"id"`
	Name         string          `json:"name"`
	Kind         string          `json:"kind"`
	Capabilities map[string]bool `json:"capabilities"`
}
type externalChannelPage struct {
	Items      []externalChannel `json:"items"`
	NextCursor string            `json:"next_cursor,omitempty"`
}
type externalMessage struct {
	ID         string         `json:"id"`
	RemoteID   string         `json:"remote_id"`
	AuthorID   string         `json:"author_id"`
	AuthorName string         `json:"author_name,omitempty"`
	Text       string         `json:"text"`
	CreatedAt  time.Time      `json:"created_at"`
	ThreadID   string         `json:"thread_id,omitempty"`
	ReplyCount int            `json:"reply_count,omitempty"`
	Edited     bool           `json:"edited,omitempty"`
	Files      []externalFile `json:"files,omitempty"`
	Owned      bool           `json:"owned"`
}
type externalMessagePage struct {
	Items        []externalMessage `json:"items"`
	NextCursor   string            `json:"next_cursor,omitempty"`
	Capabilities map[string]bool   `json:"capabilities"`
}
type externalWrite struct {
	RemoteID string `json:"remote_id"`
	Text     string `json:"text"`
	ThreadID string `json:"thread_id,omitempty"`
}
type externalAction struct {
	Action    string `json:"action"`
	RemoteID  string `json:"remote_id"`
	MessageID string `json:"message_id"`
	ThreadID  string `json:"thread_id,omitempty"`
	Text      string `json:"text,omitempty"`
}

// Los identificadores de Slack y de Google Chat que se aceptan viven en el núcleo
// (`apps/nucleo/cuentas/chat`, RO-01), que también usa Sytue Office.
var (
	externalSlackID      = cuentaschat.IDCanalSlack
	externalSlackTS      = cuentaschat.TSSlack
	externalGoogleThread = cuentaschat.NombreHilo
)

func externalValidCursor(cursor string) bool {
	return len(cursor) <= 8192 && !strings.ContainsAny(cursor, "\r\n\x00")
}

func externalValidText(text string) bool {
	return strings.TrimSpace(text) != "" && utf8.ValidString(text) && utf8.RuneCountInString(text) <= 40000
}

func conversationCapabilities(conn connector.Instance, remote string) map[string]bool {
	caps := externalCapabilities(externalChatProvider(conn.TemplateKey), remote)
	if conn.TemplateKey == tmplGoogleConversations && conn.Config[googleReadKey] == "yes" {
		caps["read"] = true
	}
	if conn.TemplateKey == tmplTeamsChat && !strings.HasPrefix(remote, "chat/") && !teamsServiceEnabled(conn.Config, teamsChannelService) {
		caps["read"] = false
		caps["threads"] = false
	}
	switch conn.TemplateKey {
	case tmplZoomRooms:
		caps["attachments"] = zoomChatGranted(conn.Config)
	case tmplSlackChat:
		caps["attachments"] = conn.Config["_slack_upload"] == "yes"
	case tmplGoogleConversations:
		caps["attachments"] = true
	case tmplTeamsChat:
		caps["attachments"] = teamsServiceEnabled(conn.Config, teamsFilesService)
	}
	return caps
}

func externalListChannels(ctx context.Context, conn connector.Instance, rt connector.Runtime, cursor string) (externalChannelPage, error) {
	if !externalValidCursor(cursor) {
		return externalChannelPage{}, httpx.ErrBadRequest
	}
	var page externalChannelPage
	var err error
	switch conn.TemplateKey {
	case tmplZoomRooms:
		page, err = zoomChannels(ctx, rt, cursor)
	case tmplSlackChat:
		page, err = externalSlackChannels(ctx, rt, cursor)
		if err == nil && conn.Config["_slack_directory"] == "yes" {
			labelSlackDirects(ctx, rt, page.Items)
		}
	case tmplTeamsChat:
		page, err = externalTeamsChannels(ctx, rt, conn.Config["_external_user_id"], cursor)
	case tmplGoogleConversations:
		page, err = externalGoogleChannels(ctx, rt, cursor)
	default:
		return externalChannelPage{}, httpx.ErrNotFound
	}
	for i := range page.Items {
		page.Items[i].Capabilities = conversationCapabilities(conn, page.Items[i].ID)
	}
	return page, err
}

func externalListMessages(ctx context.Context, conn connector.Instance, rt connector.Runtime, remote, cursor, thread string) (externalMessagePage, error) {
	if !externalValidCursor(cursor) {
		return externalMessagePage{}, httpx.ErrBadRequest
	}
	var page externalMessagePage
	var err error
	switch conn.TemplateKey {
	case tmplZoomRooms:
		page, err = zoomMessages(ctx, conn, rt, remote, cursor, thread)
	case tmplSlackChat:
		page, err = externalSlackMessages(ctx, conn, rt, remote, cursor, thread)
	case tmplTeamsChat:
		page, err = externalTeamsMessages(ctx, conn, rt, remote, cursor, thread)
	case tmplGoogleConversations:
		page, err = externalGoogleMessages(ctx, conn, rt, remote, cursor, thread)
	default:
		err = httpx.ErrNotFound
	}
	page.Capabilities = conversationCapabilities(conn, remote)
	return page, err
}

func externalSend(ctx context.Context, conn connector.Instance, rt connector.Runtime, in externalWrite) (externalMessage, error) {
	if !externalValidText(in.Text) {
		return externalMessage{}, httpx.ErrBadRequest.WithMessage("Write a message between 1 and 40000 characters.")
	}
	switch conn.TemplateKey {
	case tmplZoomRooms:
		m, err := zoomSend(ctx, conn, rt, in, nil)
		return m, roomsProviderError(err)
	case tmplSlackChat:
		return externalSlackSend(ctx, conn, rt, in)
	case tmplTeamsChat:
		return externalTeamsSend(ctx, conn, rt, in)
	case tmplGoogleConversations:
		return externalGoogleSend(ctx, conn, rt, in)
	default:
		return externalMessage{}, httpx.ErrNotFound
	}
}

func externalApplyAction(ctx context.Context, conn connector.Instance, rt connector.Runtime, in externalAction) error {
	if in.Action != "edit" && in.Action != "delete" || in.Action == "edit" && !externalValidText(in.Text) {
		return httpx.ErrBadRequest
	}
	if !externalCapabilities(externalChatProvider(conn.TemplateKey), in.RemoteID)[in.Action] {
		return httpx.ErrBadRequest.WithCode("external_action_unavailable").WithMessage("This action is not available for this conversation.")
	}
	switch conn.TemplateKey {
	case tmplSlackChat:
		return externalSlackAction(ctx, rt, in)
	case tmplTeamsChat:
		return externalTeamsAction(ctx, conn, rt, in)
	default:
		return httpx.ErrNotFound
	}
}

// Graph cursors contain only its opaque skip token. Never accept a client URL or
// copy an upstream continuation URL to the next request without checking its path.
func externalGraphNext(raw, path string) (string, error) {
	if raw == "" {
		return "", nil
	}
	u, err := url.Parse(raw)
	if err != nil || !validRoomsGraphURL(raw) || u.Path != externalDecodedPath(path) || u.Fragment != "" {
		return "", httpx.ErrUnavailable.WithCode("external_provider_response")
	}
	cursor := u.Query().Get("$skiptoken")
	if !externalValidCursor(cursor) || cursor == "" {
		return "", httpx.ErrUnavailable.WithCode("external_provider_response")
	}
	return cursor, nil
}

// externalGraphPage es cuántos mensajes da cada página de Graph.
const externalGraphPage = 20

func externalDecodedPath(path string) string {
	decoded, err := url.PathUnescape(path)
	if err != nil {
		return ""
	}
	return decoded
}
