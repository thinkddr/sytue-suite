// SPDX-License-Identifier: Apache-2.0
package integrationshttp

import (
	"cmp"
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"time"

	cuentaschat "git.sytue.eu/sytue/one/apps/nucleo/cuentas/chat"
	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
	"git.sytue.eu/sytue/one/platform/pkg/httpx"
	"git.sytue.eu/sytue/one/services/integrations/internal/connector"
)

const zoomChats = zoomBase + "/chat/users/me/"

var zoomID = expresion.Perezosa("^[a-zA-Z0-9_-]{1,256}$")

func zoomContact(id string) bool {
	return zoomID.MatchString(id) || id != "" && contactEmail(id) == id
}

func zoomTarget(remote string) (string, string, bool) {
	kind, id, _ := strings.Cut(remote, "/")
	switch kind {
	case "channel":
		return "to_channel", id, zoomID.MatchString(id)
	case "contact":
		return "to_contact", id, zoomContact(id)
	}
	return "", "", false
}

// Each stream paginates independently. Keep the date window fixed across
// pages. Only opaque tokens, never upstream URLs, enter subsequent queries.
type zoomCursor struct {
	End      int64  `json:"end"`
	Channels string `json:"c,omitempty"`
	Sessions string `json:"s,omitempty"`
	Pending  bool   `json:"p,omitempty"`
	Messages string `json:"m,omitempty"`
}

func zoomPage(raw string, history bool) (zoomCursor, error) {
	now := time.Now()
	if raw == "" {
		return zoomCursor{End: now.Unix()}, nil
	}
	var page zoomCursor
	b, err := base64.RawURLEncoding.DecodeString(raw)
	if err != nil || json.Unmarshal(b, &page) != nil || page.End > now.Add(time.Minute).Unix() || page.End < now.Add(-time.Hour).Unix() || (page.Messages != "") != history || (page.Sessions != "" || page.Channels != "" || page.Pending) == history || !externalValidCursor(page.Channels+page.Sessions+page.Messages) {
		return zoomCursor{}, httpx.ErrBadRequest
	}
	return page, nil
}

func (p zoomCursor) next() (string, error) {
	if p.Channels == "" && p.Sessions == "" && p.Messages == "" && !p.Pending {
		return "", nil
	}
	b, _ := json.Marshal(p)
	token := base64.RawURLEncoding.EncodeToString(b)
	if !externalValidCursor(token) {
		return "", httpx.ErrUnavailable.WithCode("external_provider_response")
	}
	return token, nil
}

func zoomQuery(token string, end int64) url.Values {
	q := url.Values{"page_size": {"100"}}
	if token != "" {
		q.Set("next_page_token", token)
	}
	if end > 0 {
		t := time.Unix(end, 0).UTC()
		q.Set("from", t.AddDate(0, 0, -28).Format(time.RFC3339))
		q.Set("to", t.Format(time.RFC3339))
	}
	return q
}

type zoomSession struct {
	Name   string    `json:"name"`
	Member string    `json:"peer_contact_member_id"`
	User   string    `json:"peer_contact_user_id"`
	Email  string    `json:"peer_contact_email"`
	Last   time.Time `json:"last_message_sent_time"`
}

func (s zoomSession) direct() string {
	for _, id := range []string{s.Member, s.Email, s.User, contactEmail(s.Name)} {
		if zoomContact(id) {
			return "contact/" + id
		}
	}
	return ""
}

type zoomSessionPage struct {
	Sessions []zoomSession `json:"sessions"`
	Next     string        `json:"next_page_token"`
}

// Only GETs are replayable. Respect longer Retry-After values by returning
// control to the caller. A write, including a file upload, is never replayed.
func zoomGET(ctx context.Context, rt connector.Runtime, path string, out any) error {
	get := func() error {
		return cuentaschat.PedirJSON(ctx, rt.HTTP, http.MethodGet, zoomChats+path, nil, out, roomsProviderMax)
	}
	err := get()
	if cuentaschat.Estado(err) != http.StatusTooManyRequests || cuentaschat.Espera(err) > 2*time.Second {
		return err
	}
	if wait := zoomPause(ctx, max(zoomSpacing, cuentaschat.Espera(err))); wait != nil {
		return wait
	}
	return get()
}

// Zoom rejected back-to-back channel and session reads with HTTP 429 on
// the pilot even though each request succeeded separately.
const zoomSpacing = 1100 * time.Millisecond

func zoomPause(ctx context.Context, d time.Duration) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(d):
		return nil
	}
}

func zoomSessions(ctx context.Context, rt connector.Runtime, p zoomCursor) (zoomSessionPage, error) {
	var out zoomSessionPage
	q := zoomQuery(p.Sessions, p.End)
	q.Set("type", "1:1")
	err := zoomGET(ctx, rt, "sessions?"+q.Encode(), &out)
	return out, err
}

func zoomChannels(ctx context.Context, rt connector.Runtime, cursor string) (externalChannelPage, error) {
	page := externalChannelPage{Items: []externalChannel{}}
	cur, err := zoomPage(cursor, false)
	if err != nil {
		return page, err
	}
	readChannels := cursor == "" || cur.Channels != ""
	if readChannels {
		var ch struct {
			Items []struct {
				ID   string `json:"id"`
				Name string `json:"name"`
			} `json:"channels"`
			Next string `json:"next_page_token"`
		}
		if err := zoomGET(ctx, rt, "channels?"+zoomQuery(cur.Channels, 0).Encode(), &ch); err != nil {
			return page, roomsProviderError(err)
		}
		for _, c := range ch.Items {
			if zoomID.MatchString(c.ID) && strings.TrimSpace(c.Name) != "" {
				page.Items = append(page.Items, externalChannel{ID: "channel/" + c.ID, Kind: "channel", Name: c.Name})
			}
		}
		cur.Channels = ch.Next
	}
	if cursor == "" || cur.Sessions != "" || cur.Pending {
		if readChannels {
			if err := zoomPause(ctx, zoomSpacing); err != nil {
				return page, err
			}
		}
		out, readErr := zoomSessions(ctx, rt, cur)
		if readErr != nil && len(page.Items) > 0 && cuentaschat.Estado(readErr) == http.StatusTooManyRequests {
			// Keep the channels already obtained. Resume at the missing session
			// page with the original dates rather than duplicating the channels.
			cur.Pending = true
			page.NextCursor, err = cur.next()
			return page, err
		}
		if readErr != nil {
			return page, roomsProviderError(readErr)
		}
		for _, s := range out.Sessions {
			id, name := s.direct(), cmp.Or(strings.TrimSpace(s.Name), s.Email)
			if id != "" && name != "" {
				page.Items = append(page.Items, externalChannel{ID: id, Kind: "direct", Name: name})
			}
		}
		cur.Pending = false
		cur.Sessions = out.Next
	}
	page.NextCursor, err = cur.next()
	return page, err
}
