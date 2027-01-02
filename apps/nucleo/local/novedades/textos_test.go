// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package novedades

import (
	"slices"
	"testing"
)

// TestLosTextosEstanEnTodosLosIdiomas: cada clave tiene su texto en los 26 idiomas, y no sobra
// ninguno.
func TestLosTextosEstanEnTodosLosIdiomas(t *testing.T) {
	if faltan := Textos.Faltan(); len(faltan) != 0 {
		t.Errorf("faltan %v", faltan)
	}
	claves := []Clave{TxAvisar, TxAvisarAyuda, TxNoSeSabe, TxPublicada, TxVer, TxSola, TxSolaAyuda, TxPuesta, TxReabrir, TxBajando, TxNoSePuso}
	for _, c := range claves {
		if _, ok := textosNovedades[string(c)]; !ok {
			t.Errorf("%q no tiene texto", c)
		}
	}
	for c := range textosNovedades {
		if !slices.Contains(claves, Clave(c)) {
			t.Errorf("%q no la pide nadie", c)
		}
	}
}
