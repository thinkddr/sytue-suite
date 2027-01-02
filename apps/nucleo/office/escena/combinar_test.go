// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package escena

import (
	"encoding/json"
	"math"
	"os"
	"slices"
	"strings"
	"testing"
)

// TestCombinarDaLoMismoQueLaWeb: los vectores los escribe `packages/escena/src/combinar.test.ts`.
func TestCombinarDaLoMismoQueLaWeb(t *testing.T) {
	crudo, err := os.ReadFile("testdata/combinar.json")
	if err != nil {
		t.Fatal(err)
	}
	var v struct {
		Casos []struct {
			Op         string
			Formas, Da []string
		}
		Formas []struct {
			Forma, Contorno string
			Libre           struct {
				Forma      string
				X, Y, W, H float64
			}
		}
	}
	if err := json.Unmarshal(crudo, &v); err != nil || len(v.Casos) == 0 || len(v.Formas) == 0 {
		t.Fatal(err, len(v.Casos), len(v.Formas))
	}
	for _, c := range v.Casos {
		if da := Combinar(c.Op, c.Formas); !slices.Equal(da, c.Da) && len(da)+len(c.Da) > 0 {
			t.Errorf("%s de %q:\n%q\ny la web\n%q", c.Op, c.Formas, da, c.Da)
		}
	}
	for _, f := range v.Formas {
		d := ContornoDe(f.Forma, 160, 90, 1.5)
		if d != f.Contorno {
			t.Errorf("%s:\n%s\ny la web\n%s", f.Forma, d, f.Contorno)
		}
		if d == "" {
			continue
		}
		forma, r := FormaDeTrazado(d, 1.5)
		w := f.Libre
		lejos := math.Abs(r.X-w.X) + math.Abs(r.Y-w.Y) + math.Abs(r.W-w.W) + math.Abs(r.H-w.H)
		if forma != w.Forma || lejos > 1e-6 || !EsLibre(forma) {
			t.Errorf("%s libre:\n%s %v\ny la web\n%v", f.Forma, forma, r, w)
		}
	}
}

func TestUnaFormaLibreEsSoloUnTrazado(t *testing.T) {
	for _, f := range []string{"M 0 0 L 1 0 L 1 1 Z", "|M 0 0 L 1 1", "M 0 0 C 0 1 1 1 1 0 Z|M 0.5 0 L 0.5 1"} {
		if !EsLibre(f) || !ConTrazado(f) || DeCatalogo(f) {
			t.Errorf("%q es una forma libre", f)
		}
	}
	for _, f := range []string{
		"", "|", "M 0 0", "M 0 0 L 1", "L 0 0 Z", "M 0 0 L 1e9 0 Z", `M 0 0 L 1 1"><script>`,
		"M 0 0" + strings.Repeat(" L 1 1", 8000),
	} {
		if EsLibre(f) {
			t.Errorf("%.40q no es una forma libre", f)
		}
	}
	if c, l, ok := TrazadoDeForma("M 0 0 L 1 1 Z", 104, 54); !ok || c != "M 2 2 L 102 52 Z" || l != "" {
		t.Error(c, l, ok)
	}
	if !SoloLineas("|M 0 0 L 1 1") {
		t.Error("no tiene nada que rellenar")
	}
}
