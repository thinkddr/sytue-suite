// SPDX-License-Identifier: Apache-2.0
package integrationshttp

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	cuentaschat "git.sytue.eu/sytue/one/apps/nucleo/cuentas/chat"
	"git.sytue.eu/sytue/one/services/integrations/internal/connector"
	"git.sytue.eu/sytue/one/services/integrations/internal/store"
)

func TestExternalActivityKeepsMessagesPrivate(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 30, 0, time.UTC)
	for _, key := range []string{tmplSlackChat, tmplTeamsChat, tmplGoogleConversations} {
		t.Run(key, func(t *testing.T) {
			conn := connector.Instance{TemplateKey: key, Config: map[string]string{"_external_user_id": "users/1", googleReadKey: "yes"}}
			rt := roomsTestRuntime(func(r *http.Request) (*http.Response, error) {
				if r.Method != http.MethodGet {
					t.Fatal("only metadata reads allowed")
				}
				switch r.URL.Path {
				case "/api/conversations.list":
					return roomsTestResponse(200, `{"ok":true,"channels":[{"id":"D123","is_im":true},{"id":"D456","is_im":true,"unread_count_display":8},{"id":"C456","unread_count":7}]}`), nil
				case "/api/conversations.info":
					if r.URL.Query().Get("channel") != "D123" {
						t.Fatal("unexpected Slack DM")
					}
					return roomsTestResponse(200, `{"ok":true,"channel":{"id":"D123","unread_count_display":2}}`), nil
				case "/v1.0/me/chats":
					return roomsTestResponse(200, `{"value":[{"id":"19:one@thread.v2","lastMessagePreview":{"createdDateTime":"2026-01-01T00:00:20Z","from":{"user":{"id":"sender"}},"body":{"content":"private"}}}]}`), nil
				case "/v1/spaces":
					return roomsTestResponse(200, `{"spaces":[{"name":"spaces/sol","spaceType":"DIRECT_MESSAGE","lastActiveTime":"2026-01-01T00:00:20Z"}]}`), nil
				case "/v1/spaces/sol/messages":
					if strings.Contains(r.URL.Query().Get("fields"), "text") {
						t.Fatal("requested private text")
					}
					return roomsTestResponse(200, `{"messages":[{"sender":{"name":"sender"},"createTime":"2026-01-01T00:00:20Z","text":"private"}]}`), nil
				default:
					return unexpectedChatRequest(t, r)
				}
			})
			for _, enabled := range []bool{false, true} {
				sel := store.ExternalChannelSelection{All: enabled}
				if enabled {
					sel.IDs = []string{"D456"}
				}
				out, err := personalActivity(t.Context(), conn, rt, sel, now.Add(-time.Minute).UnixMilli(), 0, now)
				if err != nil {
					t.Fatal(err)
				}
				if key == tmplSlackChat {
					if (out.Unread["D123"] == 2) != enabled || out.Unread["D456"] != 0 || out.Unread["C456"] != 0 {
						t.Fatal("wrong Slack selection")
					}
				} else if out.Incoming != enabled {
					t.Fatal("wrong notification state")
				}
				data, err := json.Marshal(out)
				if err != nil || strings.Contains(string(data), "sender") || strings.Contains(string(data), "private") {
					t.Fatal("activity leaked message data")
				}
			}
		})
	}
}

func TestExternalActivityCheckpointTransitions(t *testing.T) {
	var state store.ExternalCheckpoint
	for _, tc := range []struct {
		id    string
		at    int64
		count int
		want  bool
	}{
		{"D123", 1, 3, false}, {"D456", 2, 4, false}, {"D123", 3, 4, true}, {"D123", 4, 4, false}, {"D123", 5, 0, false}, {"D123", 600000, 7, false},
	} {
		var changed bool
		state, changed = advanceExternalActivity(state, externalActivity{At: tc.at, Unread: map[string]int{tc.id: tc.count}})
		if changed != tc.want {
			t.Fatalf("at %d: changed=%v", tc.at, changed)
		}
	}
	if _, ok := advanceExternalActivity(store.ExternalCheckpoint{}, externalActivity{At: 1, Incoming: true}); ok {
		t.Fatal("alert for history")
	}
}

func TestExternalAlertsRequireChatConsent(t *testing.T) {
	for _, tc := range []struct {
		key     string
		cfg     map[string]string
		enabled bool
	}{
		{tmplZoomRooms, nil, false},
		{tmplTeamsChat, nil, false},
		{tmplTeamsChat, map[string]string{teamsServicesKey: `["meeting"]`}, false},
		{tmplTeamsChat, map[string]string{teamsServicesKey: `["chat","meeting"]`}, true},
		{tmplGoogleConversations, nil, false},
		{tmplGoogleConversations, map[string]string{googleReadKey: "yes"}, true},
		{tmplSlackChat, nil, true},
	} {
		if canPollPersonalChat(tc.key, tc.cfg) != tc.enabled {
			t.Errorf("%s %v", tc.key, tc.cfg)
		}
	}
}

func TestExternalActivityBackoffHonoursProvider(t *testing.T) {
	for _, tc := range []struct {
		code        int
		retry, want time.Duration
	}{
		{400, 0, time.Hour},
		{401, 0, time.Hour},
		{403, 2 * time.Hour, 2 * time.Hour},
		{429, 75 * time.Second, 75 * time.Second},
		{503, 0, time.Minute},
	} {
		if got := externalRetryDelay(&cuentaschat.ErrProveedor{Estado: tc.code, Reintentar: tc.retry}); got != tc.want {
			t.Errorf("%d: %s", tc.code, got)
		}
	}
}

func TestExternalSharedActivityDoesNotRepeatOrAnnounceHistory(t *testing.T) {
	now := time.Now()
	cp := store.ExternalCheckpoint{At: now.Add(-5 * time.Second).UnixMilli(), LastIncoming: now.Add(-8 * time.Second).UnixMilli()}
	if page, ok := sharedDeviceActivity(cp, 0, now); !ok || page.Incoming || page.At != now.UnixMilli() {
		t.Fatal("announced old message")
	}
	p, ok := sharedDeviceActivity(cp, now.Add(-35*time.Second).UnixMilli(), now)
	if !ok || !p.Incoming || p.At != cp.At {
		t.Fatal("missed new message")
	}
	if page, ok := sharedDeviceActivity(cp, p.At, now); !ok || page.Incoming {
		t.Fatal("repeated notice")
	}
	if _, ok := sharedDeviceActivity(cp, p.At, now.Add(3*time.Minute)); ok {
		t.Fatal("stale data")
	}
}

func TestExternalActivitySharedAcrossDevicesAndProviderBackoff(t *testing.T) {
	now := time.Now().Truncate(time.Millisecond)
	before := now.Add(-40 * time.Second).UnixMilli()
	activity := now.Add(-20 * time.Second).UnixMilli()
	for _, tc := range []struct {
		name  string
		event externalActivity
		want  int64
	}{
		{"unread", externalActivity{At: now.UnixMilli(), Unread: map[string]int{"DABC": 2}}, now.UnixMilli()},
		{"message", externalActivity{At: now.UnixMilli(), Incoming: true, incomingAt: activity}, activity},
	} {
		t.Run(tc.name, func(t *testing.T) {
			prev := store.ExternalCheckpoint{At: before, Unread: map[string]int{"DABC": 1}}
			cp, changed := advanceExternalActivity(prev, tc.event)
			if !changed || cp.LastIncoming != tc.want {
				t.Fatal("missing timestamp")
			}
			quiet, changed := advanceExternalActivity(cp, externalActivity{At: now.Add(time.Second).UnixMilli()})
			if changed || quiet.LastIncoming != tc.want {
				t.Fatal("lost activity before a slower device checked")
			}
			for range 2 {
				page, ok := sharedDeviceActivity(quiet, before, now.Add(2*time.Second))
				if !ok || !page.Incoming || len(page.Unread) > 0 {
					t.Fatal("activity missing or counts disclosed")
				}
				if again, ok := sharedDeviceActivity(quiet, page.At, now.Add(3*time.Second)); !ok || again.Incoming {
					t.Fatal("duplicate announcement")
				}
			}
		})
	}
	stale := store.ExternalCheckpoint{At: now.Add(-10 * time.Minute).UnixMilli(), NextCheck: now.Add(time.Hour)}
	if page, ok := sharedDeviceActivity(stale, before, now); !ok || page.Incoming || page.At != before {
		t.Fatal("overrode the provider backoff")
	}
	stale.NextCheck = now.Add(-time.Second)
	if _, ok := sharedDeviceActivity(stale, before, now); ok {
		t.Fatal("device cannot recover from an offline sweep")
	}
}

func TestSlackActivityFirstUnreadInANewConversation(t *testing.T) {
	now := time.Unix(1800000060, 0)
	conn := connector.Instance{TemplateKey: tmplSlackChat, Config: map[string]string{"_external_user_id": "U123"}}
	for _, tc := range []struct {
		name, data string
		want       bool
	}{
		{"first", `{"id":"DABC","user":"U456","created":1800000040,"is_im":true,"unread_count_display":1}`, true},
		{"empty", `{"id":"DABC","user":"U456","created":1800000040,"is_im":true,"unread_count_display":0}`, false},
		{"history", `{"id":"DABC","user":"U456","created":1799990000,"is_im":true,"unread_count_display":1}`, false},
		{"self", `{"id":"DABC","user":"U123","created":1800000040,"is_im":true,"unread_count_display":1}`, false},
		{"missing-count", `{"id":"DABC","user":"U456","created":1800000040,"is_im":true}`, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rt := roomsTestRuntime(func(r *http.Request) (*http.Response, error) {
				if r.Method == http.MethodGet && r.URL.Path == "/api/conversations.list" {
					return roomsTestResponse(200, `{"ok":true,"channels":[`+tc.data+`]}`), nil
				}
				if r.Method == http.MethodGet && r.URL.Path == "/api/conversations.info" {
					return roomsTestResponse(200, `{"ok":true,"channel":{"id":"DABC","unread_count_display":1}}`), nil
				}
				return unexpectedChatRequest(t, r)
			})
			for _, since := range []int64{0, now.Add(-time.Minute).UnixMilli()} {
				out, err := personalActivity(t.Context(), conn, rt, store.ExternalChannelSelection{All: true}, since, 0, now)
				if err != nil || out.Incoming != (tc.want && since > 0) {
					t.Fatalf("at %d: unexpected activity %v, %v", since, out.Incoming, err)
				}
			}
		})
	}
}
