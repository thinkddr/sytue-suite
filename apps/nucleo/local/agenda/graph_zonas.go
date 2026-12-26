// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package agenda

import (
	"strings"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/calendar/event"
)

// zonaIANA es el nombre IANA de una zona de Graph (`originalStartTimeZone`: de Windows,
// «Romance Standard Time», o ya de IANA, que es el que lee el resto de la edición), o "" si
// es UTC, no se conoce o este sistema no la tiene: entonces el evento se guarda en UTC.
func zonaIANA(z string) string {
	z = strings.TrimSpace(z)
	if v, ok := event.ZonaDeWindows(z); ok {
		z = v
	}
	if z == "" || z == "UTC" || strings.HasPrefix(z, "tzone://") {
		return ""
	}
	if _, err := time.LoadLocation(z); err != nil {
		return ""
	}
	return z
}
