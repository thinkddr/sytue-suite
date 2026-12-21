// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package anfitrion

import (
	"os"
	"strings"
	"testing"
)

// TestTecladoIOSNoBloqueaLaColaPrincipal fija que AltoTeclado nunca llama a
// dispatch_sync sobre la cola principal (interbloqueo con drawloop() de Fyne →
// 0x8badf00d) y sincroniza la altura con atómicos C11.
func TestTecladoIOSNoBloqueaLaColaPrincipal(t *testing.T) {
	crudo, err := os.ReadFile("teclado_ios.go")
	if err != nil {
		t.Fatal(err)
	}
	texto := string(crudo)
	if strings.Contains(texto, "dispatch_sync(") {
		t.Error("teclado_ios.go no debe usar dispatch_sync sobre la cola principal")
	}
	for _, requerido := range []string{
		"#include <stdatomic.h>",
		"_Atomic float",
		"_Atomic int",
		"@autoreleasepool",
	} {
		if !strings.Contains(texto, requerido) {
			t.Errorf("teclado_ios.go debe contener %q", requerido)
		}
	}
}
