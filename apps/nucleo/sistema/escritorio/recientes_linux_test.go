// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build linux && !android

package escritorio

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// TestApuntarYOlvidarRecientesEnElDisco: por el camino entero, con la lista en su carpeta. Una
// lista puesta de solo lectura —la forma de siempre de no querer recientes— no se cambia.
func TestApuntarYOlvidarRecientesEnElDisco(t *testing.T) {
	busPropio(t) // sin portal: nadie ha apagado los recientes
	casa := t.TempDir()
	t.Setenv("XDG_DATA_HOME", casa)
	for _, r := range []string{"/tmp/uno.odt", "/tmp/dos.odt"} {
		if err := ApuntarReciente(r, "application/x"); err != nil {
			t.Fatal(err)
		}
	}
	if got := Recientes(); !slices.Equal(got, []string{"/tmp/dos.odt", "/tmp/uno.odt"}) {
		t.Fatalf("los recientes son %q", got)
	}
	if l, _ := os.ReadDir(casa); len(l) != 1 {
		t.Errorf("quedan temporales: %v", l)
	}
	if err := OlvidarRecientes(); err != nil || len(Recientes()) != 0 {
		t.Errorf("al olvidar: %v, y quedan %q", err, Recientes())
	}
	if err := os.Chmod(filepath.Join(casa, "recently-used.xbel"), 0o400); err != nil {
		t.Fatal(err)
	}
	if err := ApuntarReciente("/tmp/uno.odt", ""); err == nil {
		t.Error("se ha escrito en una lista de solo lectura")
	}
}
