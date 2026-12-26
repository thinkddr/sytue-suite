// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package store

import (
	"encoding/json"
	"testing"
)

// Una celda choca si lo que hay no es lo que se veía, salvo que ya sea lo que se escribe.
func TestCeldaChoca(t *testing.T) {
	for nombre, c := range map[string]struct {
		visto, hay, escribe string
		choca               bool
	}{
		"sin decir qué se veía":           {"", `"b"`, `"c"`, false},
		"lo que se veía sigue ahí":        {`"a"`, `"a"`, `"c"`, false},
		"otra persona la ha cambiado":     {`"a"`, `"b"`, `"c"`, true},
		"otra persona la ha vaciado":      {`"a"`, ``, `"c"`, true},
		"se veía vacía y lo sigue":        {`null`, ``, `"c"`, false},
		"se veía vacía y ya no":           {`null`, `"b"`, `"c"`, true},
		"ya está lo que se escribe":       {`"a"`, `"c"`, `"c"`, false},
		"las mismas opciones, otro orden": {`["x","y"]`, `["y","x"]`, `["x"]`, false},
	} {
		celda := Celda{SoloSiIgual: true}
		if c.visto != "" {
			celda.Expected = json.RawMessage(c.visto)
		}
		if got := celda.choca(json.RawMessage(c.hay), json.RawMessage(c.escribe)); got != c.choca {
			t.Errorf("%s: choca = %v", nombre, got)
		}
	}
}
