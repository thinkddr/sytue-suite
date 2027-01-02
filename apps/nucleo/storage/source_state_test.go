// SPDX-License-Identifier: Apache-2.0
package storage

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestAppMigrationCapabilitiesRoundtripAndValidate(t *testing.T) {
	t.Parallel()
	scope := Scope{Tenant: "acme", Subject: "alice", Product: "mail"}
	want := AppMigrationState{Version: 1, Scope: scope, Mode: "legacy", MaxBodyBytes: 100 << 20, PrivateIngressReady: true}
	raw, err := json.Marshal(want)
	if err != nil {
		t.Fatal(err)
	}
	var got AppMigrationState
	if json.Unmarshal(raw, &got) != nil || got.Validate(scope) != nil || got != want {
		t.Fatal("capability roundtrip changed", got)
	}
	for _, bad := range []AppMigrationState{{Version: 2, LegacyMigrationState: want.LegacyMigrationState}, {Version: 1, LegacyMigrationState: want.LegacyMigrationState, MaxBodyBytes: -1}, {Version: 1, LegacyMigrationState: want.LegacyMigrationState, MaxBodyBytes: MaxFileBytes + 1}} {
		if bad.Validate(scope) == nil {
			t.Fatal("invalid capability accepted", bad)
		}
	}
}

// Las fechas de la retirada viajan con su nombre, no salen si no las hay (un servidor o
// un cliente anterior no las conoce) y no cambian lo que se valida.
//
// VISTO EN ROJO (2026-12-22), con source_retires_at fuera del JSON: «source_retires_at no
// viaja: <nil>».
func TestAppMigrationStateLlevaLaRetiradaDeLaFuente(t *testing.T) {
	t.Parallel()
	scope := Scope{Tenant: "acme", Subject: "alice", Product: "mail"}
	sin := AppMigrationState{Version: 1, LegacyMigrationState: LegacyMigrationState{Scope: scope, Mode: "legacy"}}
	raw, err := json.Marshal(sin)
	if err != nil || strings.Contains(string(raw), "source_reti") {
		t.Fatal("sin retirada no tiene que salir nada:", string(raw), err)
	}
	dia := time.Date(2026, 12, 29, 10, 0, 0, 0, time.UTC)
	for nombre, leer := range map[string]func(AppMigrationState) *time.Time{
		"source_retires_at": func(s AppMigrationState) *time.Time { return s.SourceRetiresAt },
		"source_retired_at": func(s AppMigrationState) *time.Time { return s.SourceRetiredAt },
	} {
		cuerpo := strings.TrimSuffix(string(raw), "}") + `,"` + nombre + `":"2026-12-29T10:00:00Z"}`
		var got AppMigrationState
		if err := json.Unmarshal([]byte(cuerpo), &got); err != nil || got.Validate(scope) != nil {
			t.Fatal(nombre, err)
		}
		if v := leer(got); v == nil || !v.Equal(dia) {
			t.Errorf("%s no viaja: %v", nombre, v)
		}
		if vuelta, err := json.Marshal(got); err != nil || !strings.Contains(string(vuelta), `"`+nombre+`":"2026-12-29T10:00:00Z"`) {
			t.Errorf("%s no sale: %s", nombre, vuelta)
		}
	}
}
