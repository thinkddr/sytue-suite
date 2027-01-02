// SPDX-License-Identifier: Apache-2.0
package integrationshttp

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/services/integrations/internal/connector"
)

const ownTeamsID = "bbbbbbbb-1111-4444-8111-111111111111"

func teamsTestConnection() connector.Instance {
	return connector.Instance{TemplateKey: tmplTeamsChat, Config: map[string]string{"_external_user_id": ownTeamsID}}
}

func TestExternalTeamsKeepsDirectsWhenTeamDenied(t *testing.T) {
	for _, denied := range []string{"team", "directory", "all"} {
		t.Run(denied, func(t *testing.T) {
			rt := roomsTestRuntime(func(r *http.Request) (*http.Response, error) {
				if r.Method != http.MethodGet {
					t.Fatalf("unexpected %s", r.Method)
				}
				switch r.URL.Path {
				case "/v1.0/me/chats":
					if denied == "all" {
						return roomsTestResponse(http.StatusForbidden, "{}"), nil
					}
					return roomsTestResponse(http.StatusOK, `{"value":[{"id":"19:dm","chatType":"oneOnOne","members":[{"userId":"`+ownTeamsID+`","displayName":"Yo"},{"userId":"`+contactExample+`","displayName":"Sol"}]}]}`), nil
				case "/v1.0/me/joinedTeams":
					if denied != "team" {
						return roomsTestResponse(http.StatusForbidden, "{}"), nil
					}
					return roomsTestResponse(http.StatusOK, `{"value":[{"id":"`+contactExample+`"},{"id":"`+ownTeamsID+`","displayName":"Studio"}]}`), nil
				case "/v1.0/teams/" + contactExample + "/channels":
					return roomsTestResponse(http.StatusForbidden, "{}"), nil
				case "/v1.0/teams/" + ownTeamsID + "/channels":
					return roomsTestResponse(http.StatusOK, `{"value":[{"id":"19:general","displayName":"General"}]}`), nil
				default:
					return unexpectedChatRequest(t, r)
				}
			})
			page, err := externalListChannels(t.Context(), teamsTestConnection(), rt, "")
			if denied == "all" {
				if err == nil {
					t.Fatal("total denial looked connected")
				}
				return
			}
			found := map[string]string{}
			for _, ch := range page.Items {
				found[ch.ID] = ch.Name
			}
			if err != nil || page.NextCursor != "" || found["chat/19:dm"] != "Sol" || (denied == "team" && found[ownTeamsID+"/19:general"] != "Studio / General") {
				t.Fatalf("available items lost %v %v", found, err)
			}
		})
	}
}

func TestExternalTeamsPagesBothListsWithoutRepeatingChats(t *testing.T) {
	teams := make([]string, 0, 11)
	for n := 11; n >= 1; n-- {
		teams = append(teams, fmt.Sprintf(`{"id":"10000000-0000-4000-8000-%012d","displayName":"Team %d"}`, n, n))
	}
	chats, channels := 0, 0
	rt := roomsTestRuntime(func(r *http.Request) (*http.Response, error) {
		switch r.URL.Path {
		case "/v1.0/me/chats":
			chats++
			switch r.URL.Query().Get("$skiptoken") {
			case "":
				return roomsTestResponse(http.StatusOK, `{"value":[{"id":"19:one","topic":"One"}],"@odata.nextLink":"https://graph.microsoft.com/v1.0/me/chats?$skiptoken=one%2B%3Atwo"}`), nil
			case "one+:two":
				return roomsTestResponse(http.StatusOK, `{"value":[{"id":"19:two","topic":"Two"}]}`), nil
			}
		case "/v1.0/me/joinedTeams":
			return roomsTestResponse(http.StatusOK, `{"value":[`+strings.Join(teams, ",")+`]}`), nil
		default:
			if strings.HasPrefix(r.URL.Path, "/v1.0/teams/") && strings.HasSuffix(r.URL.Path, "/channels") {
				channels++
				return roomsTestResponse(http.StatusOK, `{"value":[{"id":"19:general","displayName":"General"}]}`), nil
			}
		}
		return unexpectedChatRequest(t, r)
	})
	cursor := ""
	seen := map[string]bool{}
	for n := 0; n < 6; n++ {
		before := channels
		page, err := externalListChannels(t.Context(), teamsTestConnection(), rt, cursor)
		if err != nil || channels-before > 5 {
			t.Fatalf("unbounded team walk or error %d %v", channels-before, err)
		}
		for _, item := range page.Items {
			if seen[item.ID] {
				t.Fatalf("duplicate %q", item.ID)
			}
			seen[item.ID] = true
		}
		cursor = page.NextCursor
		if cursor == "" {
			break
		}
	}
	if cursor != "" || len(seen) != 13 || chats != 2 || channels != 11 {
		t.Fatalf("chats=%d teams=%d items=%d cursor=%q", chats, channels, len(seen), cursor)
	}
}

func TestExternalTeamsSelfMustBeAnExistingPrivateConversation(t *testing.T) {
	for _, mode := range []string{"missing", "incomplete", "private"} {
		valid := mode == "private"
		rt := roomsTestRuntime(func(r *http.Request) (*http.Response, error) {
			if r.Method == http.MethodGet && r.URL.Path == "/v1.0/chats/19:personal/members" {
				if mode == "incomplete" {
					return roomsTestResponse(http.StatusOK, `{"value":[{"userId":"`+ownTeamsID+`"},{"userId":"`+contactExample+`"}]}`), nil
				}
				return roomsTestResponse(http.StatusOK, `{"value":[{"userId":"`+ownTeamsID+`"}]}`), nil
			}
			if r.Method != http.MethodGet || r.URL.Path != "/v1.0/me/chats" {
				t.Fatalf("self must never be added twice or sent anything: %s %s", r.Method, r.URL.Path)
			}
			data := `{"id":"19:someone","chatType":"oneOnOne","members":[{"userId":"` + ownTeamsID + `"},{"userId":"` + contactExample + `"}]},{"id":"19:group","chatType":"group","members":[{"userId":"` + ownTeamsID + `"}]}`
			if mode != "missing" {
				data += `,{"id":"19:personal","chatType":"oneOnOne","members":[{"userId":"` + ownTeamsID + `"}]}`
			}
			return roomsTestResponse(http.StatusOK, `{"value":[`+data+`]}`), nil
		})
		remote, err := openExternalDirect(t.Context(), teamsTestConnection(), rt, ownTeamsID)
		if valid && (err != nil || remote != "chat/19:personal") || !valid && (err == nil || remote != "") {
			t.Fatalf("unsafe target %q err %v", remote, err)
		}
	}
}

func TestExternalTeamsRetryResumesOnlyTheFailedList(t *testing.T) {
	for _, fail := range []string{"chats", "teams"} {
		t.Run(fail, func(t *testing.T) {
			calls := map[string]int{}
			rt := roomsTestRuntime(func(r *http.Request) (*http.Response, error) {
				key := "teams"
				if r.URL.Path == "/v1.0/me/chats" {
					key = "chats"
				}
				if r.URL.Path == "/v1.0/teams/"+contactExample+"/channels" {
					return roomsTestResponse(http.StatusOK, `{"value":[{"id":"19:general","displayName":"General"}]}`), nil
				}
				calls[key]++
				if key == fail && calls[key] == 1 {
					return roomsTestResponse(http.StatusServiceUnavailable, "{}"), nil
				}
				if key == "chats" {
					return roomsTestResponse(http.StatusOK, `{"value":[{"id":"19:one","topic":"One"}]}`), nil
				}
				return roomsTestResponse(http.StatusOK, `{"value":[{"id":"`+contactExample+`","displayName":"Studio"}]}`), nil
			})
			first, err := externalListChannels(t.Context(), teamsTestConnection(), rt, "")
			if err != nil || len(first.Items) != 1 || first.NextCursor != fail+":" {
				t.Fatalf("missing retry %+v %v", first, err)
			}
			second, err := externalListChannels(t.Context(), teamsTestConnection(), rt, first.NextCursor)
			if err != nil || len(second.Items) != 1 || second.NextCursor != "" || second.Items[0].ID == first.Items[0].ID || calls[fail] != 2 || calls["chats"]+calls["teams"] != 3 {
				t.Fatalf("repeated page %+v %v %v", second, err, calls)
			}
		})
	}
}

func TestExternalTeamsCursorMustNotChooseTheTeamOrGraphURL(t *testing.T) {
	rt := roomsTestRuntime(func(r *http.Request) (*http.Response, error) {
		if r.URL.Path != "/v1.0/me/joinedTeams" {
			t.Fatal("cursor used as a URL or as a team membership")
		}
		return roomsTestResponse(http.StatusOK, `{"value":[]}`), nil
	})
	for _, cursor := range []string{"teams:../", "both:abc:", "both:", "https://example.org", "teams:" + contactExample} {
		_, err := externalListChannels(t.Context(), teamsTestConnection(), rt, cursor)
		if (err == nil) != (cursor == "teams:"+contactExample) {
			t.Fatalf("cursor %q err %v", cursor, err)
		}
	}
}
