// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package escena

import (
	"encoding/json"
	"image"
	pixel "image/color"
	"os"
	"testing"
)

// TestLasCorreccionesSonLasDeLaWeb: se leen, se escriben y dan los mismos píxeles.
func TestLasCorreccionesSonLasDeLaWeb(t *testing.T) {
	datos, err := os.ReadFile("testdata/correcciones.json")
	if err != nil {
		t.Fatal(err)
	}
	var v struct {
		Buenas []struct {
			V, Texto, Filtro string
			Pixeles          []struct{ De, A [3]uint8 }
		}
		Malas []string
	}
	if err := json.Unmarshal(datos, &v); err != nil {
		t.Fatal(err)
	}
	for _, b := range v.Buenas {
		c, ok := LeerCorreccion(b.V)
		if !ok || c.String() != b.Texto || FiltroDe(b.V) != b.Filtro {
			t.Errorf("%q: %q y %q; la web, %q y %q", b.V, c.String(), FiltroDe(b.V), b.Texto, b.Filtro)
		}
		for _, p := range b.Pixeles {
			r, g, az := c.Pixel(p.De[0], p.De[1], p.De[2])
			if s := [3]uint8{r, g, az}; s != p.A {
				t.Errorf("%q: %v da %v y la web %v", b.V, p.De, s, p.A)
			}
		}
	}
	for _, m := range v.Malas {
		if SanearCorreccion(m) != "" || FiltroDe(m) != "" {
			t.Errorf("%q no es una corrección y pasa por una", m)
		}
	}
}

// TestCorregirNoTocaLaOriginal: ni su opacidad.
func TestCorregirNoTocaLaOriginal(t *testing.T) {
	img := image.NewNRGBA(image.Rect(3, 3, 5, 4))
	img.SetNRGBA(3, 3, pixel.NRGBA{R: 200, G: 10, B: 10, A: 90})
	out := Correccion{Color: "gray"}.Corregir(img)
	if c := out.NRGBAAt(0, 0); c.R != c.G || c.G != c.B || c.A != 90 {
		t.Errorf("sale %v", c)
	}
	if img.NRGBAAt(3, 3).R != 200 {
		t.Error("ha cambiado la original")
	}
}
