// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build !js && !edicionlocal

package llamada

import (
	"testing"

	"github.com/livekit/protocol/livekit"
)

// TestSustitutoDeProtoyaml: los tipos de LiveKit pasan por el sustituto de
// apps/fyne/sustitutos/protoyaml y conservan los nombres del .proto (`empty_timeout`,
// `agent_name`), sin importar `gopkg.in/yaml.v3` directamente en apps/fyne/go.mod.
// El recorrido completo de Unmarshal y campos desconocidos está en sustitutos/protoyaml.
func TestSustitutoDeProtoyaml(t *testing.T) {
	sala := &livekit.RoomConfiguration{
		Name:         "reunión",
		EmptyTimeout: 30,
		Agents:       []*livekit.RoomAgentDispatch{{AgentName: "notas"}},
	}
	raw, err := sala.MarshalYAML()
	if err != nil {
		t.Fatal(err)
	}
	vuelta, ok := raw.(map[string]any)
	if !ok {
		t.Fatalf("MarshalYAML devolvió %T: %#v", raw, raw)
	}
	if vuelta["name"] != "reunión" || vuelta["empty_timeout"] != 30 {
		t.Fatalf("escrita: %#v", vuelta)
	}
	agentes, ok := vuelta["agents"].([]any)
	if !ok || len(agentes) != 1 {
		t.Fatalf("agentes: %#v", vuelta["agents"])
	}
	agente, ok := agentes[0].(map[string]any)
	if !ok || agente["agent_name"] != "notas" {
		t.Fatalf("agente: %#v", agentes[0])
	}
}
