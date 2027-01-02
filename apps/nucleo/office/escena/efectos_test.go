// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package escena

import (
	"encoding/json"
	"image"
	tintas "image/color"
	"math"
	"os"
	"slices"
	"testing"
)

// Los mismos casos que `efectos.test.ts`.
func TestLosEfectosDeUnaForma(t *testing.T) {
	for v, quiero := range map[string]string{
		"8 #2563eb": "8 #2563EB", "08 #2563EB": "8 #2563EB", "0 #2563EB": "", "61 #2563EB": "", "8": "", "8 rojo": "", "8 #2563EB ": "", "-3 #2563EB": "",
	} {
		if s := SanearResplandor(v); s != quiero {
			t.Errorf("%q queda %q y quería %q", v, s, quiero)
		}
	}
	for v, quiero := range map[float64]float64{0: 0, -1: 0, 0.4: 0, 1: 1, 6.4: 6, 90: 50, math.Inf(1): 0} {
		if n := BordesSuaves(v); n != quiero {
			t.Errorf("%v queda %v y quería %v", v, n, quiero)
		}
	}
}

// TestElReflejo: los casos de `efectos.test.ts`, y que la imagen sale del revés y se apaga.
func TestElReflejo(t *testing.T) {
	for v, quiero := range map[string]string{
		"55 4": "55 4", "055 04": "55 4", "100 0": "100 0", "0 4": "", "101 0": "", "55": "", "55 100": "", "55 -1": "", "5.5 4": "", "": "",
	} {
		if s := SanearReflejo(v); s != quiero {
			t.Errorf("%q queda %q y quería %q", v, s, quiero)
		}
	}
	// Dos franjas, roja arriba y verde abajo: el reflejo empieza por la verde.
	img := image.NewNRGBA(image.Rect(3, 5, 5, 15))
	for y := 5; y < 15; y++ {
		c := tintas.NRGBA{R: 255, A: 255}
		if y >= 10 {
			c = tintas.NRGBA{G: 255, A: 255}
		}
		img.SetNRGBA(3, y, c)
		img.SetNRGBA(4, y, c)
	}
	r := Reflejo{Parte: 60}.De(img)
	if r.Rect != image.Rect(0, 0, 2, 6) {
		t.Fatalf("mide %v", r.Rect)
	}
	if c := r.NRGBAAt(1, 0); c.G != 255 || c.R != 0 || c.A < 110 || c.A > 127 {
		t.Errorf("empieza en %v", c)
	}
	if c := r.NRGBAAt(0, 5); c.R != 255 || c.A == 0 || c.A > 20 {
		t.Errorf("acaba en %v", c)
	}
}

// TestLasSombrasDeDentro: los vectores de `efectos.test.ts`.
func TestLasSombrasDeDentro(t *testing.T) {
	datos, err := os.ReadFile("testdata/efectos-dentro.json")
	if err != nil {
		t.Fatal(err)
	}
	var casos []struct {
		Inner, Bevel, Interior, Bisel string
		Sombras                       []SombraDentro
	}
	if err := json.Unmarshal(datos, &casos); err != nil {
		t.Fatal(err)
	}
	if len(casos) < 10 {
		t.Fatalf("solo hay %d casos", len(casos))
	}
	for _, c := range casos {
		if i, b := SanearInterior(c.Inner), SanearBisel(c.Bevel); i != c.Interior || b != c.Bisel {
			t.Errorf("%q y %q quedan %q y %q", c.Inner, c.Bevel, i, b)
		}
		if s := SombrasDentro(c.Inner, c.Bevel); !slices.Equal(s, c.Sombras) {
			t.Errorf("%q y %q: %+v, quería %+v", c.Inner, c.Bevel, s, c.Sombras)
		}
	}
}
