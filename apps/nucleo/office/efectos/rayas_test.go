// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package efectos

import (
	"cmp"
	"encoding/json"
	"os"
	"testing"
)

// TestLasRayasComoEnLaWeb mira los casos que escribe `packages/office/test/rayas.test.ts`.
func TestLasRayasComoEnLaWeb(t *testing.T) {
	crudo, err := os.ReadFile("../../../frontend/packages/office/test/vectores/rayas.json")
	if err != nil {
		t.Fatal(err)
	}
	var v struct {
		Estilos []struct {
			CSS string
			Da  Raya
		}
		Ordenes []struct {
			Orden, CSS string
			Da         *Raya
		}
	}
	if err := json.Unmarshal(crudo, &v); err != nil || len(v.Estilos) == 0 || len(v.Ordenes) == 0 {
		t.Fatal(err, len(v.Estilos), len(v.Ordenes))
	}
	deLaWeb := func(r Raya) Raya { return Raya{cmp.Or(r.Clase, Rayas[0]), r.Color} }
	for _, c := range v.Estilos {
		if got := deLaWeb(LeerRaya(c.CSS)); got != c.Da {
			t.Errorf("%q: %v, y la web %v", c.CSS, got, c.Da)
		}
	}
	for _, c := range v.Ordenes {
		got, ok := Raya{RayaPuntos, "0A0A0A"}.ConOrden(c.Orden)
		if ok != (c.Da != nil) || ok && (deLaWeb(got) != *c.Da || got.CSS() != c.CSS) {
			t.Errorf("%q: %v %v %q, y la web %v %q", c.Orden, got, ok, got.CSS(), c.Da, c.CSS)
		}
	}
}
