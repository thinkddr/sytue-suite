// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package escritorio

import (
	"os"
	"strings"
	"testing"
)

// TestPuentesAppleSegurosEnMemoria fija las guardas nativas de iOS/macOS que no se
// compilan en Linux: sin carrera de dispatch_release en biometria_apple.go y con
// @autoreleasepool en escritorio_ios.go.
func TestPuentesAppleSegurosEnMemoria(t *testing.T) {
	bio, err := os.ReadFile("biometria_apple.go")
	if err != nil {
		t.Fatal(err)
	}
	textoBio := string(bio)
	for _, requerido := range []string{
		"#include <stdatomic.h>",
		"principal ? NULL : dispatch_semaphore_create(0)",
		"atomic_store(&hecho, 1)",
		"atomic_load(&hecho)",
	} {
		if !strings.Contains(textoBio, requerido) {
			t.Errorf("biometria_apple.go debe contener %q", requerido)
		}
	}

	iosSrc, err := os.ReadFile("escritorio_ios.go")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(iosSrc), "@autoreleasepool") {
		t.Error("escritorio_ios.go debe envolver sytueInsigniaIOS en @autoreleasepool")
	}

	avisosSrc, err := os.ReadFile("avisos_apple.go")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(avisosSrc), "@autoreleasepool") < 4 {
		t.Error("avisos_apple.go debe envolver los puntos de entrada y el bloque completionHandler en @autoreleasepool")
	}
}
