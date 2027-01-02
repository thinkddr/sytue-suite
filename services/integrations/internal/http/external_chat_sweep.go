// SPDX-License-Identifier: Apache-2.0
package integrationshttp

import (
	"context"
	"net/http"
	"sync"
	"time"

	cuentaschat "git.sytue.eu/sytue/one/apps/nucleo/cuentas/chat"
	"git.sytue.eu/sytue/one/platform/pkg/authn"
	"git.sytue.eu/sytue/one/platform/pkg/httpx"
	"git.sytue.eu/sytue/one/platform/pkg/hubnotify"
	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
	"git.sytue.eu/sytue/one/services/integrations/internal/store"
)

// InternalExternalAlerts has no caller-supplied tenant, actor or remote ID.
// It runs only on the internal service route. Each provider check uses the
// owner recorded at consent, and is finished under that tenant's RLS.
func (h *Handlers) InternalExternalAlerts(w http.ResponseWriter, r *http.Request) {
	if r.ContentLength != 0 || r.URL.RawQuery != "" {
		httpx.Fail(w, r, httpx.ErrBadRequest)
		return
	}
	list, err := h.store.ExternalCandidates(r.Context())
	if err != nil {
		httpx.Fail(w, r, toAPIError(err))
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 11*time.Second)
	defer cancel()
	var wg sync.WaitGroup
	alerts := make(chan hubnotify.RoomsAlert, len(list))
	for _, candidate := range list {
		wg.Go(func() {
			if notice, ok := h.checkExternalAccount(ctx, candidate); ok {
				alerts <- notice
			}
		})
	}
	wg.Wait()
	close(alerts)
	out := make([]hubnotify.RoomsAlert, 0, len(alerts))
	seen := map[hubnotify.RoomsAlert]bool{}
	for a := range alerts {
		if !seen[a] {
			seen[a] = true
			out = append(out, a)
		}
	}
	w.Header().Set("Cache-Control", "no-store")
	httpx.JSON(w, r, http.StatusOK, out)
}

func (h *Handlers) checkExternalAccount(parent context.Context, candidate store.SyncCandidate) (hubnotify.RoomsAlert, bool) {
	var notice hubnotify.RoomsAlert
	tenant, err := tenancy.New(candidate.OrgID)
	if err != nil {
		return notice, false
	}
	ctx := tenancy.Into(parent, tenant)
	lease, err := h.store.ClaimExternal(ctx, candidate.ID)
	if err != nil {
		return notice, false
	}
	// The owner always comes from the claimed row, never from a request.
	// Refresh is subject to the same ownership and CAS checks as the reader.
	ctx = authn.Into(ctx, authn.Claims{Tenant: tenant.Slug, Subject: lease.Actor})
	conn, rt, err := h.personalChatConnection(ctx, lease.ID, lease.Actor)
	if err != nil || conn.Config["_external_user_id"] != lease.Account || conn.Config["_external_alerts"] != "yes" {
		return notice, false
	}
	sel, err := h.store.ChannelSelection(ctx, lease.ID, lease.Actor, lease.Account)
	if err != nil {
		return notice, false
	}
	old := lease.Previous
	page, err := personalActivity(ctx, conn, rt, sel, old.At, old.Offset, time.Now())
	if err != nil {
		_, _ = h.store.FinishExternal(ctx, lease, nil, externalRetryDelay(err))
		return notice, false
	}
	next, changed := advanceExternalActivity(old, page)
	delay := 45 * time.Second
	if conn.TemplateKey == tmplZoomRooms {
		// Leave room for interactive calls within the shared Zoom quota.
		delay = 75 * time.Second
	}
	ok, err := h.store.FinishExternal(ctx, lease, &next, delay)
	if err != nil || !ok || !changed {
		return notice, false
	}
	return hubnotify.RoomsAlert{Tenant: tenant.Slug, Subject: lease.Actor, Provider: externalChatProvider(conn.TemplateKey)}, true
}

// Automatic checks should not keep hitting a rejected subscription or
// permission every minute. Interactive reads bypass this timer. A renewed
// consent cancels the delay and starts a fresh checkpoint.
func externalRetryDelay(err error) time.Duration {
	floor := time.Minute
	switch cuentaschat.Estado(err) {
	case http.StatusBadRequest, http.StatusUnauthorized, http.StatusForbidden:
		floor = time.Hour
	}
	return max(floor, cuentaschat.Espera(err))
}

func advanceExternalActivity(old store.ExternalCheckpoint, page externalActivity) (store.ExternalCheckpoint, bool) {
	fresh := old.At > 0 && page.At > old.At && page.At-old.At <= int64(5*time.Minute/time.Millisecond)
	if !fresh || len(old.Unread) > 500 {
		old.Unread = nil
	}
	next := store.ExternalCheckpoint{At: page.At, Offset: page.Offset, Unread: old.Unread}
	incoming := page.Incoming
	if len(page.Unread) > 0 && next.Unread == nil {
		next.Unread = make(map[string]int, len(page.Unread))
	}
	for id, n := range page.Unread {
		if prev, seen := next.Unread[id]; seen && n > prev {
			incoming = true
		}
		next.Unread[id] = n
	}
	if fresh {
		next.LastIncoming = old.LastIncoming
		if incoming {
			// Slack reports changes in counts, not the timestamp of a sender.
			// For the other providers keep the time of the actual message.
			next.LastIncoming = page.incomingAt
			if next.LastIncoming <= old.At || next.LastIncoming > page.At {
				next.LastIncoming = page.At
			}
		}
	}
	return next, fresh && incoming
}
