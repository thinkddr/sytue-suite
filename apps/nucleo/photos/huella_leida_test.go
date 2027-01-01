// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestHuellaDeSoloSeFiaDeLaDelMismoFichero (FO-09): la huella que trae quien ya leyó el
// fichero se toma sin leerlo solo si está bien formada y el fichero sigue con el tamaño y
// la fecha de cuando se leyó; si no, se lee y sale la de verdad, con el tamaño y la fecha
// de antes de leerlo. Para ver si se ha fiado, la que se le da NO es la de sus bytes.
// VISTO EN ROJO quitando de SigueSiendo, una a una, la comparación del tamaño, la de la
// fecha y EsHuella, y con huellaDeFichero sin mirar la conocida (leía entero siempre).
func TestHuellaDeSoloSeFiaDeLaDelMismoFichero(t *testing.T) {
	t.Parallel()
	ruta := filepath.Join(t.TempDir(), "cumple.mp4")
	if err := os.WriteFile(ruta, []byte("un vídeo de gigas"), 0o600); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(ruta) //nolint:gosec // G304: el temporal de la prueba
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	info, err := f.Stat()
	if err != nil {
		t.Fatal(err)
	}
	s := sha256.Sum256([]byte("un vídeo de gigas"))
	deVerdad := hex.EncodeToString(s[:])

	leida, err := HuellaDe(t.Context(), f, HuellaLeida{})
	if err != nil || leida.Suma != deVerdad || leida.Tamano != info.Size() || !leida.Modificado.Equal(info.ModTime()) {
		t.Fatalf("sin huella conocida: %+v %v; quiero %s, %d bytes, %v", leida, err, deVerdad, info.Size(), info.ModTime())
	}

	otra := strings.Repeat("ab", sha256.Size)
	casos := []struct {
		nombre   string
		conocida HuellaLeida
		seFia    bool
	}{
		{"el mismo fichero", HuellaLeida{otra, leida.Tamano, leida.Modificado}, true},
		{"otro tamaño", HuellaLeida{otra, leida.Tamano + 1, leida.Modificado}, false},
		{"otra fecha", HuellaLeida{otra, leida.Tamano, leida.Modificado.Add(-time.Second)}, false},
		{"huella en mayúsculas", HuellaLeida{strings.ToUpper(otra), leida.Tamano, leida.Modificado}, false},
		{"huella corta", HuellaLeida{otra[:20], leida.Tamano, leida.Modificado}, false},
	}
	for _, c := range casos {
		quiero := deVerdad
		if c.seFia {
			quiero = c.conocida.Suma
		}
		if got, err := HuellaDe(t.Context(), f, c.conocida); err != nil || got.Suma != quiero {
			t.Errorf("%s: la huella es %q (%v); quiero %q", c.nombre, got.Suma, err, quiero)
		}
	}

	// Al enlazar se lee igual la cabecera, que es de donde se mide.
	_, suma, cabecera, err := huellaDeFichero(t.Context(), ruta, casos[0].conocida)
	if err != nil || suma != otra || string(cabecera) != "un vídeo de gigas" {
		t.Errorf("al enlazar con la huella conocida: %q, cabecera %q, %v", suma, cabecera, err)
	}
	if _, suma, _, err := huellaDeFichero(t.Context(), ruta, casos[2].conocida); err != nil || suma != deVerdad {
		t.Errorf("al enlazar un fichero cambiado: %q, %v; quiero la de verdad", suma, err)
	}
}
