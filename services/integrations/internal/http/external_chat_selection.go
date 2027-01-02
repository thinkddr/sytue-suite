// SPDX-License-Identifier: Apache-2.0
package integrationshttp

import (
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"

	"git.sytue.eu/sytue/one/platform/pkg/authn"
	"git.sytue.eu/sytue/one/platform/pkg/httpx"
	"git.sytue.eu/sytue/one/services/integrations/internal/store"
)

func validSelection(key string, in store.ExternalChannelSelection) bool {
	if !externalChatTemplate(key) || !in.All && len(in.IDs) == 0 || len(in.IDs) > 10000 {
		return false
	}
	seen := make(map[string]bool, len(in.IDs))
	for _, id := range in.IDs {
		if id == "" || len(id) > 768 || strings.ContainsAny(id, "\x00\r\n") || seen[id] {
			return false
		}
		seen[id] = true
		switch key {
		case tmplSlackChat:
			if !externalSlackID.MatchString(id) {
				return false
			}
		case tmplTeamsChat:
			if _, err := externalTeamsPath(id, ""); err != nil {
				return false
			}
		case tmplZoomRooms:
			if _, _, ok := zoomTarget(id); !ok {
				return false
			}
		case tmplGoogleConversations:
			if !roomsSpaceName.MatchString(id) {
				return false
			}
		default:
			return false
		}
	}
	return true
}

// Refine the list in Rooms. This neither joins a channel nor sends any content.
func (h *Handlers) ExternalChatSelection(w http.ResponseWriter, r *http.Request) {
	var in store.ExternalChannelSelection
	if err := httpx.DecodeJSON(w, r, &in); err != nil {
		httpx.Fail(w, r, err)
		return
	}
	conn, _, err := h.externalChatConnection(r)
	if err != nil {
		httpx.Fail(w, r, err)
		return
	}
	if !validSelection(conn.TemplateKey, in) {
		httpx.Fail(w, r, httpx.ErrBadRequest)
		return
	}
	if in.IDs == nil {
		in.IDs = []string{}
	}
	actor, _ := authn.FromContext(r.Context())
	if err := h.store.SaveChannelSelection(r.Context(), chi.URLParam(r, "instance"), actor.Subject, conn.Config["_external_user_id"], in); err != nil {
		httpx.Fail(w, r, toAPIError(err))
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	httpx.JSON(w, r, http.StatusOK, in)
}
