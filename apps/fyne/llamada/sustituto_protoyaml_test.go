// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build !js && !edicionlocal

package llamada

import (
	"testing"

	"github.com/livekit/protocol/livekit"
	"gopkg.in/yaml.v3"
)

// TestSustitutoDeProtoyaml: los tipos de LiveKit se leen y se escriben en YAML con el módulo de
// apps/fyne/sustitutos/protoyaml igual que con el suyo, que pesa 5 MB.
//
// VISTO EN ROJO sin UseProtoNames (sale `emptyTimeout`) y sin leer el mensaje en Unmarshal.
func TestSustitutoDeProtoyaml(t *testing.T) {
	var sala livekit.RoomConfiguration
	if err := yaml.Unmarshal([]byte("name: reunión\nempty_timeout: 30\nagents:\n  - agent_name: notas\n"), &sala); err != nil {
		t.Fatal(err)
	}
	if sala.GetName() != "reunión" || sala.GetEmptyTimeout() != 30 || len(sala.GetAgents()) != 1 || sala.GetAgents()[0].GetAgentName() != "notas" {
		t.Fatalf("leída: %v", &sala)
	}
	escrita, err := yaml.Marshal(&sala)
	if err != nil {
		t.Fatal(err)
	}
	var vuelta map[string]any
	if err := yaml.Unmarshal(escrita, &vuelta); err != nil {
		t.Fatal(err)
	}
	if vuelta["name"] != "reunión" || vuelta["empty_timeout"] != 30 {
		t.Fatalf("escrita:\n%s", escrita)
	}
	if err := yaml.Unmarshal([]byte("no_existe: 1\n"), &sala); err == nil {
		t.Fatal("un campo que no existe se da por bueno")
	}
}
