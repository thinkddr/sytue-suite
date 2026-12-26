// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ficheros

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestUnaCopiaTemporalNoSeQueda: se va al borrarla, y la de una app que se cerró de golpe, la
// próxima vez; la que otra app está usando ahora, no. VISTO EN ROJO sin mirar la fecha.
func TestUnaCopiaTemporalNoSeQueda(t *testing.T) {
	raiz := t.TempDir()
	t.Setenv("TMPDIR", raiz) // en Windows es TMP
	t.Setenv("TMP", raiz)
	vieja, ajena := filepath.Join(raiz, prefijoTemporal+"1"), filepath.Join(raiz, prefijoTemporal+"2")
	for _, d := range []string{vieja, ajena} {
		if err := os.Mkdir(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	ayer := time.Now().Add(-caducaTemporal - time.Hour)
	if err := os.Chtimes(vieja, ayer, ayer); err != nil {
		t.Fatal(err)
	}
	ruta, borrar, err := Temporal("../acta.pdf", strings.NewReader("hola"))
	if err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(ruta); err != nil || string(b) != "hola" || filepath.Base(ruta) != "acta.pdf" { //nolint:gosec // la acaba de escribir Temporal
		t.Errorf("%s lleva %q (%v)", ruta, b, err)
	}
	borrar()
	quedan, _ := filepath.Glob(filepath.Join(raiz, "*"))
	if len(quedan) != 1 || quedan[0] != ajena {
		t.Errorf("quedan %v", quedan)
	}
}
