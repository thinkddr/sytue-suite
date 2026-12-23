// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build windows

package sistema

import (
	"context"
	"os/exec"
	"strings"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/calendar/event"
)

func zonaDelSO() string {
	ctx, cancelar := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancelar()
	out, err := exec.CommandContext(ctx, "tzutil", "/g").Output()
	if err != nil {
		return ""
	}
	nombre := strings.TrimSpace(string(out))
	if nombre == "FLE Standard Time" {
		// CLDR da Kiev; la suite se vende en la UE y las reglas son las mismas.
		return "Europe/Helsinki"
	}
	iana, _ := event.ZonaDeWindows(nombre) // una que no esté cae al desfase
	return iana
}
