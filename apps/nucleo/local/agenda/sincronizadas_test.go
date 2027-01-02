// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package agenda

import (
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"testing"
)

// Las que son copia de las de una cuenta; un estado ilegible no esconde los demás.
func TestSincronizadas(t *testing.T) {
	dir := t.TempDir()
	if got := Sincronizadas(filepath.Join(dir, "no-esta")); len(got) != 0 {
		t.Errorf("sin carpeta: %v", got)
	}
	raw, err := json.Marshal(estado{Colecciones: map[string]*estadoColeccion{"a": {Local: "l1"}, "b": {Local: "l2"}, "c": nil, "d": {}}})
	if err != nil {
		t.Fatal(err)
	}
	for nombre, datos := range map[string]string{"g.json": string(raw), "roto.json": "{", "otro.txt": string(raw)} {
		if err := os.WriteFile(filepath.Join(dir, nombre), []byte(datos), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if got := Sincronizadas(dir); !maps.Equal(got, map[string]bool{"l1": true, "l2": true}) {
		t.Errorf("%v", got)
	}
}
