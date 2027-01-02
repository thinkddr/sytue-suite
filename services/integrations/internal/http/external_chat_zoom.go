// SPDX-License-Identifier: Apache-2.0
package integrationshttp

import (
	"context"
	"net/http"

	cuentaschat "git.sytue.eu/sytue/one/apps/nucleo/cuentas/chat"
	"git.sytue.eu/sytue/one/platform/pkg/httpx"
	"git.sytue.eu/sytue/one/services/integrations/internal/connector"
)

const zoomBase = "https://api.zoom.us/v2"

// Una reunión instantánea, sin agenda ni participantes de Rooms. Solo se
// deserializa el enlace de asistentes, nunca start_url ni la clave de anfitrión.
func createZoomMeeting(ctx context.Context, rt connector.Runtime) (string, error) {
	var out struct {
		JoinURL string `json:"join_url"`
	}
	body := map[string]any{"type": 1, "topic": "Sytue Rooms", "default_password": true}
	err := roomsProviderJSON(ctx, rt, http.MethodPost, zoomBase+"/users/me/meetings", body, &out)
	if err != nil && httpx.AsError(err).Status < 500 {
		return "", err
	}
	link, invalid := cuentaschat.EnlaceZoom(out.JoinURL)
	if err != nil || invalid != nil {
		return "", httpx.NewError(http.StatusBadGateway, "external_meeting_unknown", "Check Zoom before creating another meeting.")
	}
	return link, nil
}
