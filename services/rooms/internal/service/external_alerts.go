// SPDX-License-Identifier: Apache-2.0
package service

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"time"

	"git.sytue.eu/sytue/one/platform/pkg/hubnotify"
	"git.sytue.eu/sytue/one/platform/pkg/log"
	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
	"git.sytue.eu/sytue/one/services/rooms/internal/domain"
)

// RunExternalAlerts uses the same private gateway and notification clients
// as messages. The gateway leases accounts across replicas. Neither service
// stores copies of the external conversation.
func (s *Service) RunExternalAlerts(ctx context.Context) {
	if s.hubNotifier == nil || s.roomsGateway == nil || s.roomsGateway.secret == "" || s.roomsGateway.baseURL == "" || s.pstore == nil {
		return
	}
	delay := 5 * time.Second
	for {
		select {
		case <-ctx.Done():
			return
		case <-time.After(delay):
		}
		var batch []hubnotify.RoomsAlert
		err := s.roomsGateway.call(ctx, http.MethodPost, hubnotify.RoomsAlertsPath, nil, &batch)
		if err != nil {
			if delay < time.Minute && ctx.Err() == nil {
				log.From(ctx).Warn("Rooms: pasarela de avisos externos no disponible")
			}
			delay = time.Minute
			continue
		}
		delay = 5 * time.Second
		for _, a := range batch {
			if ctx.Err() != nil {
				return
			}
			s.deliverExternalAlert(ctx, a)
		}
	}
}

func externalChatNotice(publicURL string, a hubnotify.RoomsAlert) (hubnotify.Notification, bool) {
	var provider string
	switch a.Provider {
	case "slack":
		provider = "Slack"
	case "microsoft-teams":
		provider = "Microsoft Teams"
	case "zoom":
		provider = "Zoom"
	case "google-chat":
		provider = "Google Chat"
	default:
		return hubnotify.Notification{}, false
	}
	if a.Subject == "" || a.Subject != strings.TrimSpace(a.Subject) || hubnotify.SoloParaLaSenal(a.Subject) || strings.HasPrefix(a.Subject, "email:") {
		return hubnotify.Notification{}, false
	}
	link := hubnotify.EnlaceConversacionesRooms(publicURL, a.Tenant, a.Provider)
	return hubnotify.Notification{Tenant: a.Tenant, Subject: a.Subject, Source: "rooms", Type: "rooms.message", Level: "info", Title: "Sytue Rooms · " + provider, Body: hubnotify.TextoAvisoRooms, URL: link, Params: map[string]string{"actor": provider}}, link != ""
}

func (s *Service) deliverExternalAlert(parent context.Context, a hubnotify.RoomsAlert) {
	t, err := tenancy.New(a.Tenant)
	if err != nil {
		return
	}
	n, ok := externalChatNotice(s.cfg.PublicURL, a)
	if !ok {
		return
	}
	ctx := tenancy.Into(parent, t)
	prefs, err := s.pstore.GetNotifyPrefs(ctx, a.Subject)
	if err != nil || prefs.PausedUntil != nil && prefs.PausedUntil.After(time.Now()) {
		return
	}
	// Muted recipients yield a zero receipt. Respect it for device delivery too.
	accepted, err := s.hubNotifier.SendAccepted(ctx, n)
	if err != nil || !accepted {
		return
	}
	s.hubNotifier.AvisarCambio(ctx, t.Slug, "rooms", a.Subject)
	if !s.PushEnabled() {
		return
	}
	targets, err := s.pstore.ExternalPushTargets(ctx, a.Subject)
	if err != nil {
		return
	}
	// Use the very same organisation and route as the accepted Hub notice.
	destination, err := url.Parse(n.URL)
	if err != nil {
		return
	}
	s.sendPushTargets(ctx, s.pushStore(), targets, externalPushJSON(a, prefs, destination.RequestURI()))
}

func externalPushJSON(a hubnotify.RoomsAlert, p domain.NotifyPrefs, path string) []byte {
	b, _ := json.Marshal(map[string]any{"title": "Sytue Rooms", "body": hubnotify.TextoAvisoRooms, "tag": "rooms-external-" + a.Provider + "-" + a.Tenant, "url": path, "dndStart": p.DNDStart, "dndEnd": p.DNDEnd})
	return b
}
