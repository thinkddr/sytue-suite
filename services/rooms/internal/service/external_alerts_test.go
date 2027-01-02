// SPDX-License-Identifier: Apache-2.0
package service

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/platform/pkg/hubnotify"
	"git.sytue.eu/sytue/one/services/rooms/internal/domain"
)

func TestExternalAlertReceiptAndPrivacy(t *testing.T) {
	a := hubnotify.RoomsAlert{Tenant: "acme", Subject: "private-owner", Provider: "slack"}
	n, ok := externalChatNotice("https://rooms.example", a)
	if !ok || n.Subject != a.Subject || n.Source != "rooms" || n.Type != "rooms.message" || n.URL != "https://rooms.example/rooms/acme/?connect-external=1&service=slack" {
		t.Fatal("unexpected Rooms destination")
	}
	raw := externalPushJSON(a, domain.NotifyPrefs{DNDStart: 1320, DNDEnd: 480}, strings.TrimPrefix(n.URL, "https://rooms.example"))
	var payload map[string]any
	if json.Unmarshal(raw, &payload) != nil || strings.Contains(string(raw), a.Subject) || payload["url"] != "/rooms/acme/?connect-external=1&service=slack" || payload["tag"] != "rooms-external-slack-acme" || payload["dndEnd"] != float64(480) {
		t.Fatal("unsafe or incomplete push payload")
	}
	for _, tc := range []struct {
		id       string
		accepted bool
	}{{"00000000-0000-0000-0000-000000000000", false}, {"ff0e4280-a892-47cc-a9a7-376230968064", true}} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/internal/notifications" || r.Method != http.MethodPost {
				t.Error("wrong Hub endpoint")
			}
			if err := json.NewEncoder(w).Encode(map[string]string{"id": tc.id}); err != nil {
				t.Error(err)
			}
		}))
		got, err := hubnotify.New(srv.URL, "fixture").SendAccepted(t.Context(), n)
		srv.Close()
		if err != nil || got != tc.accepted {
			t.Fatalf("receipt %v %v", got, err)
		}
	}
	a.Subject = "organizacion:*"
	if _, ok := externalChatNotice("https://rooms.example", a); ok {
		t.Fatal("collective recipient")
	}
}
