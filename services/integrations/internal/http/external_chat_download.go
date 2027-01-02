// SPDX-License-Identifier: Apache-2.0
package integrationshttp

import (
	"context"
	"io"
	"mime"
	"net/http"
	"net/url"
	"path"
	"strings"
	"unicode"

	cuentaschat "git.sytue.eu/sytue/one/apps/nucleo/cuentas/chat"
	"git.sytue.eu/sytue/one/platform/pkg/httpx"
	"git.sytue.eu/sytue/one/services/integrations/internal/connector"
	"git.sytue.eu/sytue/one/services/integrations/internal/policy"
)

// Only opaque identifiers cross the API. Resolve the file again under the
// current grant on every download. Never send provider download URLs to Rooms.
func (h *Handlers) ExternalChatDownload(w http.ResponseWriter, r *http.Request) {
	conn, rt, err := h.externalChatConnection(r)
	if err != nil {
		httpx.Fail(w, r, err)
		return
	}
	q := r.URL.Query()
	remote, message, file, thread := q.Get("remote_id"), q.Get("message_id"), q.Get("file_id"), q.Get("thread_id")
	if file == "" || len(file) > 768 || message == "" || len(message) > 768 || remote == "" || len(remote) > 768 || len(thread) > 768 {
		httpx.Fail(w, r, httpx.ErrBadRequest)
		return
	}
	if !conversationCapabilities(conn, remote)["read"] {
		httpx.Fail(w, r, httpx.ErrForbidden)
		return
	}
	name, body, err := externalFileBody(r.Context(), conn.TemplateKey, rt, remote, message, file, thread)
	if err != nil {
		httpx.Fail(w, r, roomsProviderError(err))
		return
	}
	defer func() { _ = body.Close() }()
	name = path.Base(strings.ReplaceAll(name, "\\", "/"))
	if name == "" || name == "." || name == ".." || name == "/" || len(name) > 512 || strings.IndexFunc(name, unicode.IsControl) >= 0 {
		name = "file"
	}
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": name}))
	if _, err := io.Copy(w, body); err != nil {
		panic(http.ErrAbortHandler)
	}
}

func externalFileBody(ctx context.Context, key string, rt connector.Runtime, remote, message, file, thread string) (string, io.ReadCloser, error) {
	switch key {
	case tmplZoomRooms:
		return zoomFileBody(ctx, rt, remote, message, file, thread)
	case tmplSlackChat:
		return slackFileBody(ctx, rt, remote, message, file, thread)
	case tmplGoogleConversations:
		if !roomsSpaceName.MatchString(remote) || !strings.HasPrefix(message, remote+"/messages/") {
			return "", nil, cuentaschat.ErrEntrada
		}
		g := roomsGoogleChat(rt)
		m, err := g.Mensaje(ctx, message)
		if err != nil {
			return "", nil, err
		}
		if m.Name != message || m.DeleteTime != nil {
			return "", nil, cuentaschat.ErrEntrada
		}
		for _, a := range m.Attachment {
			if a.Name == file && a.Datos != nil {
				body, err := g.Bajar(ctx, a.Datos.Recurso)
				return a.ContentName, body.ReadCloser, err
			}
		}
	case tmplTeamsChat:
		return teamsFileBody(ctx, rt, remote, message, file, thread)
	}
	return "", nil, cuentaschat.ErrEntrada
}

func slackFileBody(ctx context.Context, rt connector.Runtime, remote, message, file, thread string) (string, io.ReadCloser, error) {
	if !externalSlackID.MatchString(remote) || !externalSlackTS.MatchString(message) || thread != "" && !externalSlackTS.MatchString(thread) {
		return "", nil, cuentaschat.ErrEntrada
	}
	method := "conversations.history"
	q := url.Values{"channel": {remote}, "oldest": {message}, "latest": {message}, "inclusive": {"true"}, "limit": {"1"}}
	if thread != "" {
		method = "conversations.replies"
		q.Set("ts", thread)
		q.Set("limit", "2")
	}
	var page struct {
		Messages []slackMessage `json:"messages"`
	}
	if err := roomsSlack(rt).Consultar(ctx, method, q, &page); err != nil {
		return "", nil, err
	}
	for _, m := range page.Messages {
		if m.TS != message {
			continue
		}
		for _, a := range m.Files {
			if a.ID != file {
				continue
			}
			raw := a.URLDescarga
			if raw == "" {
				raw = a.URLPrivada
			}
			u, err := url.Parse(raw)
			if err != nil || u.Host != "files.slack.com" || u.Scheme != "https" || u.User != nil || !strings.HasPrefix(u.Path, "/files-pri/") {
				return "", nil, cuentaschat.ErrEntrada
			}
			body, err := downloadProviderFile(ctx, rt, raw)
			return a.Name, body, err
		}
	}
	return "", nil, cuentaschat.ErrEntrada
}

func teamsFileBody(ctx context.Context, rt connector.Runtime, remote, message, file, thread string) (string, io.ReadCloser, error) {
	route, err := cuentaschat.RutaMensajesTeams(remote, thread)
	if err != nil || !externalTeamsMessageID(message) || message == "." || message == ".." {
		return "", nil, cuentaschat.ErrEntrada
	}
	g := roomsGraph(rt)
	var m cuentaschat.MensajeGraph
	if err := g.Pedir(ctx, http.MethodGet, route+"/"+url.PathEscape(message), nil, &m); err != nil {
		return "", nil, err
	}
	if m.ID != message || m.Deleted != nil {
		return "", nil, cuentaschat.ErrEntrada
	}
	for _, a := range m.Attachments {
		if a.ID != file || !a.Referencia() {
			continue
		}
		if !sharePointFile(a.Enlace) {
			return "", nil, cuentaschat.ErrEntrada
		}
		var meta struct {
			URL string `json:"@microsoft.graph.downloadUrl"` //nolint:tagliatelle // contrato de Microsoft Graph
		}
		if err := g.Pedir(ctx, http.MethodGet, "/shares/"+cuentaschat.IDCompartido(a.Enlace)+"/driveItem?$select=id,@microsoft.graph.downloadUrl", nil, &meta); err != nil {
			return "", nil, err
		}
		if !sharePointFile(meta.URL) {
			return "", nil, cuentaschat.ErrRespuesta
		}
		body, err := downloadProviderFile(policy.SinCredencial(ctx), rt, meta.URL)
		return a.Nombre, body, err
	}
	return "", nil, cuentaschat.ErrEntrada
}

func sharePointFile(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && u.Scheme == "https" && u.User == nil && strings.HasSuffix(strings.ToLower(u.Host), ".sharepoint.com")
}

func downloadProviderFile(ctx context.Context, rt connector.Runtime, raw string) (io.ReadCloser, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, raw, http.NoBody)
	if err != nil {
		return nil, cuentaschat.ErrEntrada
	}
	resp, err := rt.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK || strings.HasPrefix(resp.Header.Get("Content-Type"), "text/html") {
		_ = resp.Body.Close()
		return nil, cuentaschat.ErrRespuesta
	}
	return resp.Body, nil
}
