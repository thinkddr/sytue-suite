// SPDX-License-Identifier: Apache-2.0
package integrationshttp

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	cuentaschat "git.sytue.eu/sytue/one/apps/nucleo/cuentas/chat"
	"git.sytue.eu/sytue/one/platform/pkg/authn"
	"git.sytue.eu/sytue/one/platform/pkg/httpx"
	"git.sytue.eu/sytue/one/services/integrations/internal/connector"
	"git.sytue.eu/sytue/one/services/integrations/internal/store"
)

// Personal activity is transient. No message content, senders, external URLs
// or tokens reach the background client. Times come from this server.
type externalActivity struct {
	incomingAt int64
	At         int64          `json:"at"`
	Incoming   bool           `json:"incoming"`
	Unread     map[string]int `json:"unread,omitempty"`
	Offset     int            `json:"offset,omitempty"`
}

func (h *Handlers) ExternalChatActivity(w http.ResponseWriter, r *http.Request) {
	conn, rt, err := h.externalChatConnection(r)
	if err != nil {
		httpx.Fail(w, r, err)
		return
	}
	actor, _ := authn.FromContext(r.Context())
	q := r.URL.Query()
	since, _ := strconv.ParseInt(q.Get("since"), 10, 64)
	w.Header().Set("Cache-Control", "no-store")
	if conn.Config["_external_alerts"] == "yes" {
		cp, err := h.store.LatestExternal(r.Context(), chi.URLParam(r, "instance"), actor.Subject, conn.Config["_external_user_id"])
		if err != nil {
			httpx.Fail(w, r, toAPIError(err))
			return
		}
		if page, ok := sharedDeviceActivity(cp, since, time.Now()); ok {
			httpx.JSON(w, r, http.StatusOK, page)
			return
		}
	}
	sel, err := h.store.ChannelSelection(r.Context(), chi.URLParam(r, "instance"), actor.Subject, conn.Config["_external_user_id"])
	if err != nil {
		httpx.Fail(w, r, toAPIError(err))
		return
	}
	offset, _ := strconv.Atoi(q.Get("offset"))
	out, err := personalActivity(r.Context(), conn, rt, sel, since, offset, time.Now())
	if err != nil {
		httpx.Fail(w, r, roomsProviderError(err))
		return
	}
	httpx.JSON(w, r, http.StatusOK, out)
}

// Never notify for activity preceding the moment the device began watching.
// Fall back to the provider when the shared poller is offline.
func sharedDeviceActivity(cp store.ExternalCheckpoint, since int64, now time.Time) (externalActivity, bool) {
	if since <= 0 || since > now.UnixMilli() || since < now.Add(-5*time.Minute).UnixMilli() {
		return externalActivity{At: now.UnixMilli()}, true
	}
	if cp.At < now.Add(-2*time.Minute).UnixMilli() || cp.At > now.UnixMilli() {
		// Respect a pending lease or provider-imposed backoff. An interactive
		// read remains available, but idle devices must not reissue the poll.
		if cp.NextCheck.After(now) {
			return externalActivity{At: since}, true
		}
		return externalActivity{}, false
	}
	return externalActivity{At: max(cp.At, since), Incoming: cp.LastIncoming > since && cp.LastIncoming <= cp.At}, true
}

func personalActivity(ctx context.Context, conn connector.Instance, rt connector.Runtime, sel store.ExternalChannelSelection, since int64, offset int, now time.Time) (externalActivity, error) {
	p := externalActivity{At: now.UnixMilli()}
	self := conn.Config["_external_user_id"]
	if self == "" || offset < 0 || offset > 100000 {
		return p, nil
	}
	ids := make(map[string]bool, len(sel.IDs))
	for _, id := range sel.IDs {
		ids[id] = true
	}
	include := func(id string) bool { return sel.All != ids[id] }
	// Don't announce history on startup, after sleep or after a long outage.
	if conn.TemplateKey != tmplSlackChat && (since <= 0 || since >= p.At || since < now.Add(-5*time.Minute).UnixMilli()) {
		return p, nil
	}
	recent := func(t time.Time) bool { return t.UnixMilli() > since && t.UnixMilli() <= p.At }
	switch conn.TemplateKey {
	case tmplZoomRooms:
		return zoomActivity(ctx, conn, rt, include, recent, p)
	case tmplSlackChat:
		return slackActivity(ctx, rt, include, self, since, offset, p)
	case tmplTeamsChat:
		return teamsActivity(ctx, rt, include, self, recent, p)
	case tmplGoogleConversations:
		if conn.Config[googleReadKey] != "yes" {
			return p, nil
		}
		return googleActivity(ctx, rt, include, self, recent, p)
	}
	return p, nil
}

func teamsActivity(ctx context.Context, rt connector.Runtime, include func(string) bool, self string, recent func(time.Time) bool, p externalActivity) (externalActivity, error) {
	chats, err := roomsGraph(rt).ChatsRecientes(ctx)
	if err != nil {
		return p, err
	}
	for _, chat := range chats {
		m := chat.Ultimo
		if m == nil || !externalTeamsChatID(chat.ID) || !include("chat/"+chat.ID) || m.Borrado() || m.Edited != nil || !recent(m.Created) {
			continue
		}
		if m.From.User.ID != "" && !strings.EqualFold(m.From.User.ID, self) {
			p.Incoming = true
			p.incomingAt = m.Created.UnixMilli()
			break
		}
	}
	return p, nil
}

func googleActivity(ctx context.Context, rt connector.Runtime, include func(string) bool, self string, recent func(time.Time) bool, p externalActivity) (externalActivity, error) {
	g := roomsGoogleChat(rt)
	var list struct {
		Spaces []cuentaschat.EspacioChat `json:"spaces"`
	}
	q := url.Values{"pageSize": {"500"}, "fields": {"spaces(name,spaceType,lastActiveTime)"}}
	if err := g.Pedir(ctx, http.MethodGet, "spaces?"+q.Encode(), nil, &list); err != nil {
		return p, err
	}
	checks := 0
	for _, s := range list.Spaces {
		if !s.Directo() || s.LastActiveTime == nil || !recent(*s.LastActiveTime) || !roomsSpaceName.MatchString(s.Name) || !include(s.Name) {
			continue
		}
		// lastActiveTime can also be the user's own message. Ask only for
		// sender and timestamp, and bound work for very busy accounts.
		if checks >= 4 {
			break
		}
		checks++
		var page struct {
			Messages []googleExternalMessage `json:"messages"`
		}
		query := url.Values{"pageSize": {"5"}, "orderBy": {"createTime desc"}, "fields": {"messages(sender(name),createTime)"}}
		if err := g.Pedir(ctx, http.MethodGet, s.Name+"/messages?"+query.Encode(), nil, &page); err != nil {
			return p, err
		}
		for _, m := range page.Messages {
			if recent(m.CreateTime) && m.Sender.Name != "" && m.Sender.Name != self {
				p.Incoming = true
				p.incomingAt = m.CreateTime.UnixMilli()
				return p, nil
			}
		}
	}
	return p, nil
}

type slackDirectCount struct {
	cuentaschat.CanalSlack
	Unread *int `json:"unread_count_display"`
	Count  *int `json:"unread_count"`
}

func (d slackDirectCount) count() *int {
	if d.Unread != nil {
		return d.Unread
	}
	return d.Count
}

// Slack restricts conversations.history for distributed apps. Read unread
// counters instead. Some workspaces omit them in conversations.list. Rotate
// a small batch of info lookups and never mark any conversation read.
func (d slackDirectCount) eligible(self string, include func(string) bool) bool {
	return (d.IM || d.Mpim) && !d.Archived && d.User != self && externalSlackID.MatchString(d.ID) && include(d.ID)
}

func slackActivity(ctx context.Context, rt connector.Runtime, include func(string) bool, self string, since int64, offset int, p externalActivity) (externalActivity, error) {
	var list struct {
		Channels []slackDirectCount `json:"channels"`
	}
	s := roomsSlack(rt)
	q := url.Values{"types": {"im,mpim"}, "exclude_archived": {"true"}, "limit": {"200"}}
	if err := s.Consultar(ctx, "conversations.list", q, &list); err != nil {
		return p, err
	}
	p.Unread = map[string]int{}
	// A newly created DM has no previous unread counter. Only announce its
	// first message if the conversation itself is newer than our baseline.
	var missing []string
	created := map[string]int64{}
	record := func(id string, n int) {
		p.Unread[id] = n
		if n > 0 && since > 0 && p.At-since <= int64(5*time.Minute/time.Millisecond) && created[id] > since && created[id] <= p.At {
			p.Incoming = true
		}
	}
	for _, d := range list.Channels {
		if !d.eligible(self, include) {
			continue
		}
		created[d.ID] = time.Unix(d.Created, 0).UnixMilli()
		if n := d.count(); n != nil {
			record(d.ID, *n)
		} else {
			missing = append(missing, d.ID)
		}
	}
	for i := 0; i < min(5, len(missing)); i++ {
		id := missing[(offset+i)%len(missing)]
		var info struct {
			Channel slackDirectCount `json:"channel"`
		}
		if err := s.Consultar(ctx, "conversations.info", url.Values{"channel": {id}}, &info); err != nil {
			if cuentaschat.Estado(err) == http.StatusTooManyRequests {
				return p, err
			}
			continue
		}
		if n := info.Channel.count(); n != nil && info.Channel.ID == id {
			record(id, *n)
		}
	}
	if len(missing) > 5 {
		p.Offset = (offset + 5) % len(missing)
	}
	return p, nil
}
