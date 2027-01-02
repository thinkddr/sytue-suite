// SPDX-License-Identifier: Apache-2.0
package integrationshttp

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/services/integrations/internal/connector"
)

const contactExample = "aaaaaaaa-1111-4444-8111-111111111111"

func TestExternalContactsByAccount(t *testing.T) {
	for _, tc := range []struct{ key, path, cursor, body, id, next string }{
		{tmplSlackChat, "/api/users.list", "", `{"ok":true,"members":[{"id":"UDEL","deleted":true,"name":"D"},{"id":"UBOT","is_bot":true,"name":"B"},{"id":"U321","profile":{"display_name":"Sol","email":"a@example.org"}}],"response_metadata":{"next_cursor":"opaque+"}}`, "U321", "opaque+"},
		{tmplTeamsChat, "/v1.0/users", "", `{"value":[{"id":"` + contactExample + `","displayName":"Sol","mail":"a@example.org"}]}`, contactExample, ""},
		{tmplGoogleConversations, "/v1/people/me/connections", "", `{"connections":[{"names":[{"displayName":"Sol"}],"emailAddresses":[{"value":"a@example.org"},{"value":"b@example.org?cc=other@example.org"}]}],"nextPageToken":"p"}`, "a@example.org", "p"},
		{tmplZoomRooms, "/v2/chat/users/me/contacts", "", `{"contacts":[{"first_name":"Sol","email":"a@example.org","member_id":"abc"}]}`, "abc", "external:"},
		{tmplZoomRooms, "/v2/chat/users/me/contacts", "external:p+", `{"contacts":[{"first_name":"Sol","email":"a@example.org"}]}`, "a@example.org", ""},
	} {
		t.Run(tc.key, func(t *testing.T) {
			rt := roomsTestRuntime(func(r *http.Request) (*http.Response, error) {
				if r.Method != http.MethodGet || r.URL.Path != tc.path {
					t.Fatalf("request %s %s", r.Method, r.URL.Path)
				}
				if tc.cursor != "" && (r.URL.Query().Get("type") != "external" || r.URL.Query().Get("next_page_token") != "p+") {
					t.Error("wrong Zoom directory")
				}
				return roomsTestResponse(http.StatusOK, tc.body), nil
			})
			p, err := listExternalContacts(t.Context(), tc.key, rt, tc.cursor)
			if err != nil || len(p.Items) != 1 || p.Items[0] != (externalContact{ID: tc.id, Name: "Sol", Email: "a@example.org"}) || p.Next != tc.next {
				t.Fatalf("contacts %+v %v", p, err)
			}
		})
	}
}

func TestExternalDirectNeverPostsMessage(t *testing.T) {
	for _, tc := range []struct{ key, path, id, body, want string }{
		{tmplSlackChat, "/api/conversations.open", "U123", `{"ok":true,"channel":{"id":"D456"}}`, "D456"},
		{tmplTeamsChat, "/v1.0/chats", contactExample, `{"id":"19:one@thread.v2"}`, "chat/19:one@thread.v2"},
		{tmplGoogleConversations, "/v1/spaces:setup", "a@example.org", `{"name":"spaces/sol","spaceType":"DIRECT_MESSAGE"}`, "spaces/sol"},
	} {
		t.Run(tc.key, func(t *testing.T) {
			conn := connector.Instance{TemplateKey: tc.key, Config: map[string]string{"_external_user_id": "bbbbbbbb-1111-4444-8111-111111111111"}}
			calls := 0
			rt := roomsTestRuntime(func(r *http.Request) (*http.Response, error) {
				calls++
				var req map[string]any
				if r.Method != http.MethodPost || r.URL.Path != tc.path || json.NewDecoder(r.Body).Decode(&req) != nil || req["text"] != nil {
					t.Fatalf("unexpected %s %s", r.Method, r.URL.Path)
				}
				raw, _ := json.Marshal(req)
				if !strings.Contains(string(raw), tc.id) {
					t.Error("recipient missing")
				}
				return roomsTestResponse(http.StatusOK, tc.body), nil
			})
			remote, err := openExternalDirect(t.Context(), conn, rt, tc.id)
			if err != nil || remote != tc.want {
				t.Fatalf("result %q %v", remote, err)
			}
			for _, invalid := range []string{"", "../messages", "a@example.org\r\nBcc: other@example.org"} {
				if _, err := openExternalDirect(t.Context(), conn, rt, invalid); err == nil {
					t.Error("invalid contact accepted")
				}
			}
			if calls != 1 {
				t.Errorf("%d requests", calls)
			}
		})
	}
}

func TestGoogleReadRequiresGrantAndMatchingSpace(t *testing.T) {
	conn := connector.Instance{TemplateKey: tmplGoogleConversations, Config: map[string]string{"_external_user_id": "users/1"}}
	calls := 0
	rt := roomsTestRuntime(func(r *http.Request) (*http.Response, error) {
		calls++
		if r.URL.Path != "/v1/spaces/one/messages" || r.URL.Query().Get("orderBy") != "createTime desc" {
			t.Error("wrong messages request")
		}
		return roomsTestResponse(http.StatusOK, `{"messages":[{"name":"spaces/one/messages/m1","sender":{"name":"users/1"}},{"name":"spaces/two/messages/m2"},{"name":"spaces/one/messages/m3","deleteTime":"2026-01-01T10:00:00Z"}],"nextPageToken":"more"}`), nil
	})
	p, err := externalListMessages(t.Context(), conn, rt, "spaces/one", "", "")
	if err != nil || p.Capabilities["read"] || calls != 0 {
		t.Fatal("read without consent")
	}
	conn.Config[googleReadKey] = "yes"
	p, err = externalListMessages(t.Context(), conn, rt, "spaces/one", "", "")
	if err != nil || !p.Capabilities["read"] || calls != 1 || len(p.Items) != 1 || !p.Items[0].Owned || p.NextCursor != "more" {
		t.Fatalf("page %+v %v", p, err)
	}
}

func TestZoomParticipantLinkOnly(t *testing.T) {
	for _, valid := range []bool{true, false} {
		rt := roomsTestRuntime(func(r *http.Request) (*http.Response, error) {
			var req map[string]any
			if r.Method != http.MethodPost || r.URL.Path != "/v2/users/me/meetings" || json.NewDecoder(r.Body).Decode(&req) != nil || req["type"] != float64(1) || req["invitees"] != nil {
				t.Error("wrong instant meeting request")
			}
			if !valid {
				return roomsTestResponse(http.StatusCreated, `{"start_url":"https://zoom.us/s/123"}`), nil
			}
			return roomsTestResponse(http.StatusCreated, `{"start_url":"https://zoom.us/s/123","join_url":"https://zoom.us/j/123?pwd=p"}`), nil
		})
		link, err := createZoomMeeting(t.Context(), rt)
		if valid && (err != nil || link != "https://zoom.us/j/123?pwd=p") || !valid && (err == nil || link != "") {
			t.Errorf("valid %t, %q %v", valid, link, err)
		}
	}
	req, err := oauthFormRequest(t.Context(), "https://zoom.us/oauth/token", url.Values{"client_id": {"fixture"}, "client_secret": {"sample"}, "grant_type": {"refresh_token"}})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = req.Body.Close() }()
	id, pass, ok := req.BasicAuth()
	if !ok || id != "fixture" || pass != "sample" || req.ParseForm() != nil || req.PostForm.Has("client_secret") || req.PostForm.Has("client_id") {
		t.Error("invalid client authentication")
	}
}
