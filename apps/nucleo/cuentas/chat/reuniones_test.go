// SPDX-License-Identifier: Apache-2.0
package chat

import (
	"slices"
	"testing"
)

func TestInvitacionesExternas(t *testing.T) {
	const zoom = "https://us02web.zoom.us/j/123?pwd=a%2Bb"
	const huddle = "https://app.slack.com/huddle/T123/C456"
	const teams = "https://teams.cloud.microsoft/meet/123?p=abc"
	enlaces := Invitaciones("Agenda\n<" + huddle + "|Slack> (" + zoom + "). " + huddle + " " + teams + " https://zoom.us.example.org/j/123")
	if !slices.Equal(enlaces, []string{huddle, zoom, teams}) {
		t.Errorf("%v", enlaces)
	}
	if texto := textoConInvitaciones("Unirse", `<a href="`+teams+`">Unirse</a><a href="https://example.org">Otro</a>`); texto != "Unirse\n"+teams {
		t.Error(texto)
	}
	for _, in := range []string{"https://zoom.us/s/123", "https://zoom.us/j/123?ZaK=a", "https://zoom.us/j/123#x", "https://user@zoom.us/j/123", "https://zoom.us:1234/j/123"} {
		if link, err := EnlaceZoom(in); err == nil || link != "" {
			t.Errorf("accepted %q", in)
		}
	}
	if out, err := EnlaceZoom(zoom); err != nil || out != zoom {
		t.Errorf("%q %v", out, err)
	}
}
