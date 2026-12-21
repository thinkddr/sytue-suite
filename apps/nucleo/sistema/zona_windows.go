// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build windows

package sistema

import (
	"context"
	"os/exec"
	"strings"
	"time"
)

func zonaDelSO() string {
	ctx, cancelar := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancelar()
	out, err := exec.CommandContext(ctx, "tzutil", "/g").Output()
	if err != nil {
		return ""
	}
	return zonaDeWindows[strings.TrimSpace(string(out))]
}

// zonaDeWindows son los nombres de `tzutil /g` de las zonas de la UE, el EEE y Suiza, que
// es donde se vende la suite, con su zona IANA (la «001» del mapa de CLDR). Una que no
// esté cae al desfase.
var zonaDeWindows = map[string]string{
	"GMT Standard Time":              "Europe/London",
	"Greenwich Standard Time":        "Atlantic/Reykjavik",
	"W. Europe Standard Time":        "Europe/Berlin",
	"Central Europe Standard Time":   "Europe/Budapest",
	"Central European Standard Time": "Europe/Warsaw",
	"Romance Standard Time":          "Europe/Paris",
	"GTB Standard Time":              "Europe/Bucharest",
	"E. Europe Standard Time":        "Europe/Chisinau",
	"FLE Standard Time":              "Europe/Helsinki",
	"Azores Standard Time":           "Atlantic/Azores",
	"UTC":                            "UTC",
}
