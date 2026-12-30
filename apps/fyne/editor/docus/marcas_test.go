// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package docus

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

// TestLasMarcasDeLoQueNoSeVe: las mismas que en la web, caso a caso.
func TestLasMarcasDeLoQueNoSeVe(t *testing.T) {
	leido, err := os.ReadFile("../../../frontend/packages/office/test/vectores/docus-marcas.json")
	if err != nil {
		t.Fatal(err)
	}
	var casos []struct{ Nombre, HTML, Marcas string }
	if err := json.Unmarshal(leido, &casos); err != nil {
		t.Fatal(err)
	}
	for _, c := range casos {
		f := folioCon(t, c.HTML)
		var hay strings.Builder
		for i, caja := range f.cajas {
			for _, m := range marcasDe(caja, finDeCelda(f.cajas, i)) {
				hay.WriteString(m.signo)
			}
		}
		if hay.String() != c.Marcas {
			t.Errorf("%s: %s, se esperaba %s", c.Nombre, hay.String(), c.Marcas)
		}
	}
}

// TestLasMarcasNoMuevenElTexto: se encienden y se apagan, y ni el texto ni el documento cambian.
func TestLasMarcasNoMuevenElTexto(t *testing.T) {
	f := folioCon(t, `<p>uno dos</p><p>tres</p>`)
	antes, html := len(textos(f, 0)), f.doc.HTML()
	f.AlternarMarcas()
	if con := textos(f, 0); len(con) != antes+2 || !strings.Contains(strings.Join(con, ""), "¶") {
		t.Errorf("encendidas se pinta %q", con)
	}
	f.AlternarMarcas()
	if len(textos(f, 0)) != antes || f.doc.HTML() != html {
		t.Error("apagadas no queda todo como estaba")
	}
}
