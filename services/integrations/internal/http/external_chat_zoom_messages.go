// SPDX-License-Identifier: Apache-2.0
package integrationshttp

import (
	"cmp"
	"context"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	cuentaschat "git.sytue.eu/sytue/one/apps/nucleo/cuentas/chat"
	"git.sytue.eu/sytue/one/platform/pkg/httpx"
	"git.sytue.eu/sytue/one/services/integrations/internal/connector"
)

type zoomAttachment struct {
	ID   string `json:"file_id"`
	Name string `json:"file_name"`
	URL  string `json:"download_url"`
}
type zoomEntry struct {
	ID     string           `json:"id"`
	Text   string           `json:"message"`
	Member string           `json:"send_member_id"`
	Sender string           `json:"sender"`
	Name   string           `json:"sender_display_name"`
	Date   time.Time        `json:"date_time"`
	Status string           `json:"status"`
	Files  []zoomAttachment `json:"files"`
	zoomAttachment
}

func (e zoomEntry) attachments() []zoomAttachment {
	if len(e.Files) == 0 && e.zoomAttachment.ID != "" {
		return []zoomAttachment{e.zoomAttachment}
	}
	return e.Files
}

func (e zoomEntry) message(conn connector.Instance, remote string) externalMessage {
	owned := e.Sender != "" && zoomSender(e.Sender) == conn.Config[zoomEmailKey]
	m := externalMessage{RemoteID: remote, ID: e.ID, Text: e.Text, AuthorID: cmp.Or(e.Member, e.Sender), AuthorName: cmp.Or(e.Name, e.Sender), Owned: owned, CreatedAt: e.Date, Edited: e.Status == "Edited"}
	if owned {
		m.AuthorID = conn.Config["_external_user_id"]
	}
	for _, f := range e.attachments() {
		// One second around the message is sufficient to resolve a fresh URL.
		if zoomID.MatchString(f.ID) && !e.Date.IsZero() {
			m.addFile(strconv.FormatInt(e.Date.Unix(), 10)+"."+f.ID, f.Name)
		} else {
			m.addFile("", f.Name)
		}
	}
	return m
}

type zoomHistory struct {
	Items []zoomEntry `json:"messages"`
	Next  string      `json:"next_page_token"`
}

func zoomRead(ctx context.Context, rt connector.Runtime, remote string, q url.Values) (zoomHistory, error) {
	var out zoomHistory
	key, value, ok := zoomTarget(remote)
	if !ok {
		return out, cuentaschat.ErrEntrada
	}
	q.Set(key, value)
	err := zoomGET(ctx, rt, "messages?"+q.Encode(), &out)
	return out, err
}

func zoomMessages(ctx context.Context, conn connector.Instance, rt connector.Runtime, remote, cursor, thread string) (externalMessagePage, error) {
	page := externalMessagePage{Items: []externalMessage{}}
	p, err := zoomPage(cursor, true)
	if err != nil || thread != "" {
		return page, httpx.ErrBadRequest
	}
	q := zoomQuery(p.Messages, p.End)
	q.Set("page_size", "30")
	out, err := zoomRead(ctx, rt, remote, q)
	if err != nil {
		return page, roomsProviderError(err)
	}
	for _, e := range out.Items {
		if e.ID == "" || e.Status == "Deleted" || e.Date.IsZero() {
			continue
		}
		m := e.message(conn, remote)
		if m.Text != "" || len(m.Files) != 0 {
			page.Items = append(page.Items, m)
		}
	}
	p.Messages = out.Next
	page.NextCursor, err = p.next()
	return page, err
}

func zoomSend(ctx context.Context, conn connector.Instance, rt connector.Runtime, in externalWrite, files []externalUpload) (externalMessage, error) {
	var m externalMessage
	key, value, ok := zoomTarget(in.RemoteID)
	if !ok || in.ThreadID != "" || !zoomChatGranted(conn.Config) {
		return m, cuentaschat.ErrEntrada
	}
	body := map[string]any{key: value, "message": in.Text}
	if len(files) > 0 {
		ids := make([]string, 0, len(files))
		for _, f := range files {
			id, err := zoomUpload(ctx, rt, f)
			if err != nil {
				return m, err
			}
			ids = append(ids, id)
		}
		body["file_ids"] = ids
		if strings.TrimSpace(in.Text) == "" {
			body["message"] = files[0].name
		}
	}
	var posted struct {
		ID string `json:"id"`
	}
	if err := cuentaschat.PedirJSON(ctx, rt.HTTP, http.MethodPost, zoomChats+"messages", body, &posted, roomsProviderMax); err != nil {
		return m, err
	}
	if posted.ID == "" {
		return m, cuentaschat.ErrRespuesta
	}
	return externalMessage{ID: posted.ID, AuthorID: conn.Config["_external_user_id"], RemoteID: in.RemoteID, Owned: true, CreatedAt: time.Now().UTC(), Text: in.Text}, nil
}

func zoomActivity(ctx context.Context, conn connector.Instance, rt connector.Runtime, include func(string) bool, recent func(time.Time) bool, p externalActivity) (externalActivity, error) {
	if !zoomChatGranted(conn.Config) {
		return p, nil
	}
	end := time.UnixMilli(p.At).UTC()
	sessions, err := zoomSessions(ctx, rt, zoomCursor{End: end.Unix()})
	if err != nil {
		return p, err
	}
	checks := 0
	for _, s := range sessions.Sessions {
		remote := s.direct()
		if remote == "" || !include(remote) || !recent(s.Last) {
			continue
		}
		if checks >= 4 {
			break
		}
		checks++
		q := zoomQuery("", end.Unix())
		q.Set("page_size", "5")
		q.Set("from", end.Add(-5*time.Minute).Format(time.RFC3339))
		messages, err := zoomRead(ctx, rt, remote, q)
		if err != nil {
			return p, err
		}
		for _, e := range messages.Items {
			if !recent(e.Date) || e.Status == "Deleted" || e.Status == "Edited" || e.ID == "" {
				continue
			}
			// Avoid guessing the sender from the session when Zoom redacts the email.
			if e.Sender != "" && zoomSender(e.Sender) != conn.Config[zoomEmailKey] || e.Sender == "" && s.Member != "" && s.Member == e.Member {
				p.Incoming = true
				p.incomingAt = e.Date.UnixMilli()
				return p, nil
			}
		}
	}
	return p, nil
}
