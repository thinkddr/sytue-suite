// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ficheros

import (
	"os"
	"strings"
	"testing"
)

// TestPuentesIOSUsanARCYAutoreleasePool fija el contrato de memoria nativa en iOS
// (estos ficheros no se compilan en Linux): sin `-fobjc-arc`, las estáticas con objetos
// autoreleased (`[NSMutableDictionary dictionary]`, `interactionControllerWithURL:`)
// quedan colgando y provocan EXC_BAD_ACCESS al cabo de un rato.
func TestPuentesIOSUsanARCYAutoreleasePool(t *testing.T) {
	for _, archivo := range []string{"movil_ios.go", "movil_guardar_ios.go"} {
		crudo, err := os.ReadFile(archivo)
		if err != nil {
			t.Fatalf("leer %s: %v", archivo, err)
		}
		texto := string(crudo)
		for _, requerido := range []string{
			"-fobjc-arc",
			"@autoreleasepool",
			"connectedScenes",
		} {
			if !strings.Contains(texto, requerido) {
				t.Errorf("%s debe contener %q", archivo, requerido)
			}
		}
		if strings.Contains(texto, "[UIApplication sharedApplication].keyWindow") {
			t.Errorf("%s aún usa keyWindow obsoleto en lugar de connectedScenes", archivo)
		}
	}
	crudo, err := os.ReadFile("movil_ios.go")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(crudo), "NSString *csvCopy") {
		t.Error("movil_ios.go debe copiar exts_csv antes de dispatch_async")
	}
}
