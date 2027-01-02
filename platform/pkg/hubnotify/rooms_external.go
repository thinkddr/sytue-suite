// SPDX-License-Identifier: Apache-2.0
package hubnotify

import (
	"context"
	"net/url"

	"github.com/google/uuid"
)

// RoomsAlert is the entire internal gateway response for an incoming DM.
// Only the suite recipient and the service are shared with Rooms.
type RoomsAlert struct {
	Tenant   string `json:"tenant"`
	Subject  string `json:"subject"`
	Provider string `json:"provider"`
}

const RoomsAlertsPath = "/internal/v1/rooms/external-alerts"

// EnlaceConversacionesRooms opens the connected service without exposing the
// remote account or chat identifier to the notification service or OS.
func EnlaceConversacionesRooms(publicURL, org, provider string) string {
	return enlace(publicURL, org, "/rooms/", url.Values{"connect-external": {"1"}, "service": {provider}})
}

// SendAccepted checks the receipt before any additional delivery to devices.
// Hub returns an empty notification (zero UUID) when the user has muted it.
func (c *Client) SendAccepted(ctx context.Context, n Notification) (bool, error) {
	var receipt struct {
		ID uuid.UUID `json:"id"`
	}
	err := c.sendWithReceipt(ctx, n, &receipt)
	return err == nil && receipt.ID != uuid.Nil, err
}
