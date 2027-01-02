// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package erp

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestNombreLibreLimpiaCaracteresYNoCuelga(t *testing.T) {
	dir := t.TempDir()
	ruta := nombreLibre(dir, `factura:2026/01?a*b<c>d|e.pdf`)
	base := filepath.Base(ruta)
	if strings.ContainsAny(base, `:?*<>|"`) {
		t.Fatalf("nombreLibre dejó caracteres prohibidos: %q", base)
	}
	if !strings.HasSuffix(base, ".pdf") {
		t.Fatalf("nombreLibre perdió la extensión: %q", base)
	}
	// Directorio inexistente / inaccesible (error distinto de ENOENT o ruta inalcanzable):
	// debe devolver una ruta sin entrar en bucle infinito.
	inaccesible := nombreLibre(filepath.Join(dir, "no-existe", "sub"), "informe.csv")
	if filepath.Base(inaccesible) != "informe.csv" {
		t.Fatalf("ruta inesperada: %q", inaccesible)
	}
}
