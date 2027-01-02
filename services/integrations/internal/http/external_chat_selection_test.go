// SPDX-License-Identifier: Apache-2.0
package integrationshttp

import (
	"context"
	"net/http"
	"testing"

	"git.sytue.eu/sytue/one/services/integrations/internal/store"
)

func TestExternalChannelSelection(t *testing.T) {
	for _, tt := range []struct {
		key string
		all bool
		ids []string
		ok  bool
	}{
		{tmplSlackChat, true, nil, true},
		{tmplSlackChat, false, nil, false},
		{tmplSlackChat, false, []string{"C123", "D123"}, true},
		{tmplSlackChat, true, []string{"D123"}, true},
		{tmplSlackChat, false, []string{"C123", "C123"}, false},
		{tmplSlackChat, true, []string{"spaces/example"}, false},
		{tmplTeamsChat, false, []string{"chat/../messages"}, false},
		{tmplGoogleConversations, false, []string{"spaces/ABC123"}, true},
		{tmplZoomRooms, true, nil, true},
		{tmplZoomRooms, false, []string{"channel/abc123", "contact/xyz", "contact/person@example.org"}, true},
		{tmplZoomRooms, false, []string{"contact/../me"}, false},
		{tmplZoomRooms, false, []string{"channel/abc?to_contact=x"}, false},
	} {
		if validSelection(tt.key, store.ExternalChannelSelection{All: tt.all, IDs: tt.ids}) != tt.ok {
			t.Errorf("unexpected validation for %+v", tt)
		}
	}
}

func TestSlackDirectoryLabelsDirectsOnly(t *testing.T) {
	calls := 0
	rt := roomsTestRuntime(func(r *http.Request) (*http.Response, error) {
		calls++
		if r.URL.Path != "/api/users.list" {
			t.Fatal("unexpected Slack method")
		}
		return roomsTestResponse(http.StatusOK, `{"ok":true,"members":[{"id":"U123","profile":{"display_name":"Alex"}},{"id":"UBOT","is_bot":true,"name":"Build"},{"id":"UDEL","deleted":true,"profile":{"real_name":"Sol"}},{"id":"UMAIL","profile":{"email":"never@example.org"}}]}`), nil
	})
	items := []externalChannel{{Name: "U123", Kind: "public"}, {Name: "U123", Kind: "direct"}, {Name: "U000", Kind: "direct"}, {Name: "UBOT", Kind: "direct"}, {Name: "UDEL", Kind: "direct"}, {Name: "UMAIL", Kind: "direct"}}
	labelSlackDirects(context.Background(), rt, items)
	if items[3].Name != "Build" || items[4].Name != "Sol" || items[5].Name != "UMAIL" {
		t.Fatal("existing DMs need display labels, not email addresses")
	}
	if calls != 1 || items[0].Name != "U123" || items[1].Name != "Alex" || items[2].Name != "U000" {
		t.Fatal("unexpected Slack labels or requests")
	}
}
