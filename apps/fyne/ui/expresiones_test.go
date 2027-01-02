// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

import (
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/expresion/expresiontest"
)

// VISTO EN ROJO quitando un paréntesis a `reDeCanal` de Rooms: «missing closing )».
func TestLasPerezosasDeLasAppsCompilan(t *testing.T) { expresiontest.Comprobar(t, "..", 200) }
