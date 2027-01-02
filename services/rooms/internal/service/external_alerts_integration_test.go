// SPDX-License-Identifier: Apache-2.0
//go:build integration

package service

import (
	"context"
	"crypto/ecdh"
	"crypto/rand"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/platform/pkg/hubnotify"
	"git.sytue.eu/sytue/one/platform/pkg/pgtest"
	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
	"git.sytue.eu/sytue/one/services/rooms/db"
	"git.sytue.eu/sytue/one/services/rooms/internal/config"
	"git.sytue.eu/sytue/one/services/rooms/internal/domain"
	"git.sytue.eu/sytue/one/services/rooms/internal/store"
)

type externalBrowser func(*http.Request) (*http.Response, error)

func (f externalBrowser) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// Real runner, preferences, isolation and Web Push delivery. Only the gateway,
// Hub and browser are simulated. No requests can reach a push provider.
func TestExternalAlertsWebPush(t *testing.T) {
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	st := store.New(h.Pool, nil)
	key := func() *ecdh.PrivateKey {
		k, err := ecdh.P256().GenerateKey(rand.Reader)
		if err != nil {
			t.Fatal(err)
		}
		return k
	}
	browser, vapid := key(), key()
	auth := make([]byte, 16)
	rand.Read(auth)
	sender, err := NewPushSender(config.Config{VAPIDPublic: b64urlEncode(vapid.PublicKey().Bytes()), VAPIDPrivate: b64urlEncode(vapid.Bytes()), VAPIDSubject: "mailto:test@example.org"})
	if err != nil {
		t.Fatal(err)
	}

	providers := []string{"slack", "microsoft-teams", "zoom", "google-chat"}
	excluded := []hubnotify.RoomsAlert{
		{Tenant: "acme", Subject: "paused", Provider: "slack"},
		{Tenant: "acme", Subject: "muted", Provider: "zoom"},
		{Tenant: "acme", Subject: "disabled", Provider: "other"},
		{Tenant: "acme", Subject: "organizacion:*", Provider: "google-chat"},
	}
	batch := make([]hubnotify.RoomsAlert, 0, len(excluded)+len(providers))
	batch = append(batch, excluded...)
	owners := map[string]string{}
	for _, p := range providers {
		sub := "owner-" + p
		owners[sub] = p
		batch = append(batch, hubnotify.RoomsAlert{Tenant: "acme", Subject: sub, Provider: p})
	}
	ctx := tenancy.Into(t.Context(), tenancy.Tenant{Slug: "acme"})
	for _, a := range batch {
		for _, org := range []string{"acme", "other"} {
			scope := tenancy.Into(t.Context(), tenancy.Tenant{Slug: org})
			sub := domain.PushSubscription{Endpoint: "https://192.0.2.1/" + org + "/" + a.Subject, P256dh: b64urlEncode(browser.PublicKey().Bytes()), Auth: b64urlEncode(auth)}
			if err := st.SavePushSubscription(scope, a.Subject, sub); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := st.PutNotifyPrefs(ctx, a.Subject, domain.NotifyPrefs{DNDStart: 1320, DNDEnd: 480}); err != nil {
			t.Fatal(err)
		}
	}
	until := time.Now().Add(time.Hour)
	if _, err := st.SetNotifyPause(ctx, "paused", &until); err != nil {
		t.Fatal(err)
	}
	gateway := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.RequestURI() != hubnotify.RoomsAlertsPath || r.Header.Get("X-Sytue-Internal") != "internal-test" || r.ContentLength != 0 {
			t.Error("unexpected gateway request")
		}
		if err := json.NewEncoder(w).Encode(batch); err != nil {
			t.Error(err)
		}
	}))
	defer gateway.Close()

	path := func(p string) string { return "/rooms/acme/?connect-external=1&service=" + p }
	notices, changes, pushes := make(chan string, 32), make(chan string, 32), make(chan string, 32)
	hub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.Header.Get("Authorization") != "Bearer hub-test" {
			t.Error("wrong Hub request")
		}
		switch r.URL.RequestURI() {
		case "/internal/notifications":
			var n hubnotify.Notification
			if err := json.NewDecoder(r.Body).Decode(&n); err != nil {
				t.Error(err)
				return
			}
			id := uuid.New()
			p := owners[n.Subject]
			if n.Subject == "muted" {
				id = uuid.Nil
				p = "zoom"
			}
			if p == "" || n.Tenant != "acme" || n.Source != "rooms" || n.Type != "rooms.message" || n.URL != "https://rooms.example"+path(p) || n.Body != hubnotify.TextoAvisoRooms {
				t.Error("wrong inbox or destination")
			}
			notices <- n.Subject
			if err := json.NewEncoder(w).Encode(map[string]string{"id": id.String()}); err != nil {
				t.Error(err)
			}
		case "/internal/events":
			var e hubnotify.Evento
			if err := json.NewDecoder(r.Body).Decode(&e); err != nil {
				t.Error(err)
				return
			}
			if e.Tenant != "acme" || e.Event != hubnotify.EventoDatos || owners[e.Subject] == "" {
				t.Error("wrong change event")
			}
			changes <- e.Subject
			w.WriteHeader(http.StatusNoContent)
		default:
			t.Error("unexpected Hub endpoint")
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer hub.Close()

	sender.client = &http.Client{Transport: externalBrowser(func(r *http.Request) (*http.Response, error) {
		defer r.Body.Close()
		sub := strings.TrimPrefix(r.URL.Path, "/acme/")
		p := owners[sub]
		if p == "" || r.Method != http.MethodPost || r.Header.Get("Content-Encoding") != "aes128gcm" || !strings.HasPrefix(r.Header.Get("Authorization"), "vapid ") {
			t.Error("wrong push target or headers")
		}
		data, err := io.ReadAll(r.Body)
		if err != nil {
			t.Error(err)
			return nil, err
		}
		raw, err := decryptPushForTest(browser, auth, data)
		if err != nil {
			t.Error(err)
			return nil, err
		}
		var v struct {
			Title, Body, URL, Tag string
			DNDStart, DNDEnd      int
		}
		if json.Unmarshal(raw, &v) != nil || strings.Contains(string(raw), sub) || v.Title != "Sytue Rooms" || v.Body != hubnotify.TextoAvisoRooms || v.URL != path(p) || v.Tag != "rooms-external-"+p+"-acme" || v.DNDStart != 1320 || v.DNDEnd != 480 {
			t.Errorf("wrong browser payload for %s", p)
		}
		pushes <- sub
		return &http.Response{StatusCode: http.StatusCreated, Body: http.NoBody}, nil
	})}
	svc := New(config.Config{PublicURL: "https://rooms.example", IntegrationsURL: gateway.URL, IntegrationsInternalSecret: "internal-test", HubBaseURL: hub.URL, HubInternalSecret: "hub-test"}, st, nil, nil)
	svc.SetPushSender(sender)
	run, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	done := make(chan struct{})
	go func() { defer close(done); svc.RunExternalAlerts(run) }()
	defer func() { cancel(); <-done }()
	for label, received := range map[string]chan string{"inbox": notices, "event": changes, "browser": pushes} {
		remaining := map[string]bool{}
		for sub := range owners {
			remaining[sub] = true
		}
		if label == "inbox" {
			remaining["muted"] = true
		}
		for len(remaining) > 0 {
			select {
			case sub := <-received:
				if !remaining[sub] {
					t.Fatalf("%s: unexpected recipient or duplicate", label)
				}
				delete(remaining, sub)
			case <-run.Done():
				t.Fatalf("%s: %d missing deliveries", label, len(remaining))
			}
		}
	}
}
