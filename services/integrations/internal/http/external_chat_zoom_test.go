// SPDX-License-Identifier: Apache-2.0
package integrationshttp

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	cuentaschat "git.sytue.eu/sytue/one/apps/nucleo/cuentas/chat"
	"git.sytue.eu/sytue/one/services/integrations/internal/connector"
	"git.sytue.eu/sytue/one/services/integrations/internal/domain"
	"git.sytue.eu/sytue/one/services/integrations/internal/store"
)

func zoomTestAccount() connector.Instance {
	return connector.Instance{TemplateKey: tmplZoomRooms, Config: map[string]string{zoomChatKey: "yes", zoomEmailKey: zoomSender("me@example.org"), "_external_user_id": "owner"}}
}

func TestZoomSeparateChatGrant(t *testing.T) {
	c := zoomTestAccount()
	raw, _ := json.Marshal(zoomChatScopes)
	if !zoomScopesGranted(raw) || !zoomScopesGranted(nil) || zoomScopesGranted(json.RawMessage(`"meeting:write:meeting"`)) || zoomScopesGranted(json.RawMessage(`[]`)) || !canPollPersonalChat(c.TemplateKey, c.Config) {
		t.Fatal("unexpected permission check")
	}
	if !validExternalChatRequest(tmplZoomRooms, "chat", "rooms") || validExternalChatRequest(tmplZoomRooms, "channels", "rooms") {
		t.Fatal("invalid purpose")
	}
	// A meeting-only request never starts background chat even if the server
	// returned additional scopes from an earlier grant.
	if err := (&Handlers{}).zoomConsent(t.Context(), c, raw, c.Config, []string{"meeting:write:meeting"}); err != nil || canPollPersonalChat(c.TemplateKey, c.Config) {
		t.Fatal("meeting requested chat")
	}
	summaries := externalChatAccountSummaries([]domain.AppInstance{{ID: "mine", TemplateKey: tmplZoomRooms, Status: domain.StatusActive, HasSecrets: true}})
	if len(summaries) != 1 || summaries[0]["connected"] != false || summaries[0]["provider"] != "zoom" {
		t.Fatal("meeting represented as chat")
	}
	if _, err := openExternalDirect(t.Context(), c, connector.Runtime{}, "peer"); err == nil {
		t.Fatal("meeting accesses chat")
	}
}

func TestZoomSelectionAndPageBoundaries(t *testing.T) {
	c := zoomTestAccount()
	calls := 0
	rt := roomsTestRuntime(func(r *http.Request) (*http.Response, error) {
		calls++
		if r.Method != http.MethodGet || r.URL.Host != "api.zoom.us" {
			t.Fatal("unexpected request")
		}
		q := r.URL.Query()
		switch r.URL.Path {
		case "/v2/chat/users/me/channels":
			if q.Get("next_page_token") == "c+" {
				return roomsTestResponse(200, `{"channels":[{"id":"c2","name":"Beta"}]}`), nil
			}
			return roomsTestResponse(200, `{"channels":[{"id":"c1","name":"Alpha"},{"id":"../path","name":"bad"}],"next_page_token":"c+"}`), nil
		case "/v2/chat/users/me/sessions":
			if q.Get("type") != "1:1" || q.Get("from") == "" || q.Get("to") == "" {
				t.Fatal("session window")
			}
			return roomsTestResponse(200, `{"sessions":[{"peer_contact_member_id":"peer","name":"Sol"}]}`), nil
		}
		return unexpectedChatRequest(t, r)
	})
	id, err := openExternalDirect(t.Context(), c, rt, "peer")
	if err != nil || id != "contact/peer" || calls != 0 {
		t.Fatal("opening sent a message")
	}
	page, err := externalListChannels(t.Context(), c, rt, "")
	if err != nil || len(page.Items) != 2 || page.Items[1].ID != id || page.Items[1].Kind != "direct" || page.Items[0].ID != "channel/c1" || !page.Items[0].Capabilities["attachments"] || page.Items[1].Capabilities["threads"] || page.NextCursor == "" {
		t.Fatalf("first page %+v %v", page, err)
	}
	next, err := externalListChannels(t.Context(), c, rt, page.NextCursor)
	if err != nil || len(next.Items) != 1 || next.Items[0].ID != "channel/c2" || calls != 3 || next.NextCursor != "" {
		t.Fatal("page boundary")
	}
	if _, err := externalListChannels(t.Context(), c, rt, "https://rooms.example/"); err == nil || calls != 3 {
		t.Fatal("invalid cursor")
	}
}

func TestZoomHistoryAndPrivateFile(t *testing.T) {
	c := zoomTestAccount()
	host := "zoom.us"
	downloads := 0
	rt := roomsTestRuntime(func(r *http.Request) (*http.Response, error) {
		if r.URL.Host == "zoom.us" && r.URL.Path == "/file/download/private" {
			downloads++
			return roomsTestResponse(200, "abc"), nil
		}
		if r.URL.Path != "/v2/chat/users/me/messages" || r.URL.Query().Get("to_contact") != "peer" || r.URL.Query().Has("to_channel") {
			t.Fatal("wrong message destination")
		}
		return roomsTestResponse(200, fmt.Sprintf(`{"messages":[{"id":"{m}","message":"hi","date_time":"2026-03-01T10:00:00Z","sender":"Me@example.org","files":[{"file_id":"f123","file_name":"a.txt","download_url":"https://%s/file/download/private?opaque=test"}]},{"id":"gone","status":"Deleted","date_time":"2026-03-01T10:01:00Z","message":"old"}]}`, host)), nil
	})
	page, err := externalListMessages(t.Context(), c, rt, "contact/peer", "", "")
	raw, _ := json.Marshal(page)
	if err != nil || len(page.Items) != 1 || len(page.Items[0].Files) != 1 || !page.Items[0].Owned || strings.Contains(string(raw), "opaque") {
		t.Fatal("history", err)
	}
	f := page.Items[0].Files[0]
	open := func(message string) (string, io.ReadCloser, error) {
		return externalFileBody(t.Context(), c.TemplateKey, rt, "contact/peer", message, f.ID, "")
	}
	if _, _, err = open("wrong"); err == nil || downloads != 0 {
		t.Fatal("message mismatch")
	}
	name, b, err := open("{m}")
	if err != nil || name != "a.txt" || downloads != 1 {
		t.Fatal("expected download", err)
	}
	_ = b.Close()
	host = "zoom.us.example.org"
	if _, _, err = open("{m}"); err == nil || downloads != 1 {
		t.Fatal("invalid host")
	}
}

func TestZoomPostOnceToSelectedDestination(t *testing.T) {
	c := zoomTestAccount()
	uploads, posts := 0, 0
	rt := roomsTestRuntime(func(r *http.Request) (*http.Response, error) {
		if r.Method != http.MethodPost {
			t.Fatal("unexpected request")
		}
		if r.URL.Host == "file.zoom.us" {
			uploads++
			if r.URL.Query().Get("postToPersonalChat") != "false" || r.URL.Path != "/v2/chat/users/me/files" {
				t.Fatal("unintended file post")
			}
			f, h, err := r.FormFile("file")
			if err != nil {
				t.Fatal(err)
			}
			defer f.Close()
			data, _ := io.ReadAll(f)
			if h.Filename != "a.txt" || string(data) != "abc" {
				t.Fatal("damaged bytes")
			}
			return roomsTestResponse(201, `{"id":"file1"}`), nil
		}
		posts++
		var payload map[string]any
		if r.URL.Host != "api.zoom.us" || r.URL.Path != "/v2/chat/users/me/messages" || json.NewDecoder(r.Body).Decode(&payload) != nil || payload["message"] != "hello" {
			t.Fatal("wrong message")
		}
		if posts == 1 && (payload["to_channel"] != "abc" || payload["to_contact"] != nil || fmt.Sprint(payload["file_ids"]) != "[file1]") {
			t.Fatal("wrong channel destination")
		}
		if posts == 2 && (payload["to_contact"] != "peer" || payload["to_channel"] != nil || payload["file_ids"] != nil) {
			t.Fatal("wrong DM destination")
		}
		return roomsTestResponse(201, `{"id":"posted"}`), nil
	})
	files := []externalUpload{{name: "a.txt", content: cuentaschat.Fichero{Tamano: 3, Abrir: func() (io.ReadCloser, error) { return io.NopCloser(strings.NewReader("abc")), nil }}}}
	in := externalWrite{RemoteID: "channel/../me", Text: "hello"}
	if _, err := sendExternalFiles(t.Context(), c, rt, in, files); err == nil || uploads != 0 || posts != 0 {
		t.Fatal("invalid channel")
	}
	in.RemoteID = "channel/abc"
	if _, err := sendExternalFiles(t.Context(), c, rt, in, files); err != nil || uploads != 1 || posts != 1 {
		t.Fatal("file", err)
	}
	in.RemoteID = "contact/peer"
	if msg, err := externalSend(t.Context(), c, rt, in); err != nil || !msg.Owned || uploads != 1 || posts != 2 {
		t.Fatal("DM", err)
	}
}

func TestZoomActivityOnlyForSelectedIncoming(t *testing.T) {
	now := time.Now().Truncate(time.Second)
	when := now.Add(-time.Second).UTC().Format(time.RFC3339)
	sender := "me@example.org"
	reads := 0
	rt := roomsTestRuntime(func(r *http.Request) (*http.Response, error) {
		if r.URL.Path == "/v2/chat/users/me/sessions" {
			return roomsTestResponse(200, fmt.Sprintf(`{"sessions":[{"peer_contact_member_id":"peer","last_message_sent_time":%q}]}`, when)), nil
		}
		reads++
		return roomsTestResponse(200, fmt.Sprintf(`{"messages":[{"id":"m","date_time":%q,"sender":%q}]}`, when, sender)), nil
	})
	for _, test := range []struct {
		all      bool
		email    string
		incoming bool
		count    int
	}{{false, "them@example.org", false, 0}, {true, "me@example.org", false, 1}, {true, "them@example.org", true, 2}} {
		sender = test.email
		p, err := personalActivity(t.Context(), zoomTestAccount(), rt, store.ExternalChannelSelection{All: test.all}, now.Add(-time.Minute).UnixMilli(), 0, now)
		if err != nil || p.Incoming != test.incoming || reads != test.count {
			t.Fatalf("unexpected notice %+v %v", p, err)
		}
	}
}

func TestZoomQuotaKeepsChannelsAndDoesNotReplayWrites(t *testing.T) {
	c := zoomTestAccount()
	channels, sessions, posts := 0, 0, 0
	rt := roomsTestRuntime(func(r *http.Request) (*http.Response, error) {
		switch r.URL.Path {
		case "/v2/chat/users/me/channels":
			channels++
			return roomsTestResponse(200, `{"channels":[{"id":"one","name":"One"}]}`), nil
		case "/v2/chat/users/me/sessions":
			sessions++
			if sessions == 1 {
				resp := roomsTestResponse(429, "")
				resp.Header.Set("Retry-After", "80")
				return resp, nil
			}
			return roomsTestResponse(200, `{"sessions":[{"peer_contact_member_id":"peer","name":"Sol"}]}`), nil
		case "/v2/chat/users/me/messages":
			posts++
			return roomsTestResponse(429, ""), nil
		}
		return unexpectedChatRequest(t, r)
	})
	first, err := externalListChannels(t.Context(), c, rt, "")
	if err != nil || len(first.Items) != 1 || first.NextCursor == "" || sessions != 1 {
		t.Fatal("missing channels", err)
	}
	next, err := externalListChannels(t.Context(), c, rt, first.NextCursor)
	if err != nil || len(next.Items) != 1 || next.Items[0].ID != "contact/peer" || channels != 1 || sessions != 2 {
		t.Fatal("did not resume session page", err)
	}
	if _, err := externalSend(t.Context(), c, rt, externalWrite{RemoteID: "contact/peer", Text: "once"}); err == nil || posts != 1 {
		t.Fatal("retried a write")
	}
}
