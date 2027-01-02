// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rico

import (
	"strings"
	"testing"
)

// TestLasCorreccionesDeUnaImagenSeGuardan: con el mismo atributo y el mismo estilo que en la web
// (`correcciones-imagen.test.tsx`), y lo que no es una corrección no pasa.
func TestLasCorreccionesDeUnaImagenSeGuardan(t *testing.T) {
	d := Parse(`<p>a<img src="data:image/png;base64,AAAA" data-w="200" data-h="100" data-tone="0 40 sepia">b</p>`)
	if !d.Editable() {
		t.Fatalf("no se entiende: %v", d.NoEntendido())
	}
	im := d.Bloques()[0].ImagenEn(1)
	if im == nil || im.Tono != "0 40 sepia" {
		t.Fatalf("se lee %+v", im)
	}
	if !d.PonerImagen(im) {
		t.Fatal("no se guarda")
	}
	for _, x := range []string{`data-tone="0 40 sepia"`, `max-width:100%;filter:sepia(1) contrast(1.6667);display:inline-block`} {
		if !strings.Contains(d.HTML(), x) {
			t.Errorf("falta %s en %s", x, d.HTML())
		}
	}
	im.Tono = "url(x)"
	d.PonerImagen(im)
	if h := d.HTML(); strings.Contains(h, "data-tone") || strings.Contains(h, "filter") {
		t.Errorf("se cuela una que no lo es: %s", h)
	}
}
