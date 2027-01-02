// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package formula

import (
	"errors"
	"math"
	"strings"
	"testing"
)

func da(t *testing.T, texto string, x, y float64) float64 {
	t.Helper()
	p, err := Leer(texto, "x", "y")
	if err != nil {
		t.Fatalf("%q: %v", texto, err)
	}
	m := p.Memoria()
	m[0], m[1] = x, y
	p.Hacer(m)
	return m[p.Cual("r")]
}

func TestLasCuentas(t *testing.T) {
	for texto, quiero := range map[string]float64{
		"r = 1 + 2 * 3":                        7,
		"r = (1 + 2) * 3":                      9,
		"r = 10 - 4 - 3":                       3,
		"r = 2 ^ 3 ^ 2":                        512,
		"r = -2 ^ 2":                           -4,
		"r = 2 ^ -1":                           0.5,
		"r = 7 % 4 - 8 / 4":                    1,
		"r = -1 % 4":                           3,
		"r = x * y":                            12,
		"R = X":                                3,
		"r = x > y ? 1 : 2":                    2,
		"r = x < y && y == 4":                  1,
		"r = x > y || y != 4 || !x":            0,
		"r = 1 < 2 ? 3 < 2 ? 5 : 6 : 7":        6,
		"k = x + 1\nr = k * k":                 16,
		"r = 1; r = r + 1 ;\n\n":               2,
		"r = clamp(5, 0, 2) + mix(0, 10, 0.5)": 7,
		"r = max(1, min(9, 4)) + abs(-2)":      6,
		"r = sin(pi / 2) + fract(2.25)":        1.25,
		"r = step(2, x) + step(4, x)":          1,
		"r = smoothstep(0, 1, 0.5)":            0.5,
		"r = round(2.5) + floor(-0.5)":         2,
		"r = if(0, 1, 2)":                      2,
		"r = .5 + 1.":                          1.5,
	} {
		if hay := da(t, texto, 3, 4); math.Abs(hay-quiero) > 1e-9 {
			t.Errorf("%q da %g y tocaba %g", texto, hay, quiero)
		}
	}
}

func TestDondeDejaDeEntenderse(t *testing.T) {
	for texto, sitio := range map[string][2]int{
		"":                      {1, 1},
		"1 + 2":                 {1, 1},
		"r = ":                  {1, 5},
		"r = 1 +":               {1, 8},
		"r = 1\n r = q":         {2, 6},
		"r = (1":                {1, 7},
		"r = sin 1":             {1, 9},
		"r = min(1)":            {1, 10},
		"r = 1 2":               {1, 7},
		"r = 1.2.3":             {1, 5},
		"sin = 1":               {1, 4},
		"pi = 3":                {1, 3},
		"r = $":                 {1, 5},
		"r = nada(1)":           {1, 5},
		"r = 1 ? 2":             {1, 10},
		"r = " + rep("(", 200):  {1, 105},
		"r = " + rep("-", 300):  {1, 105},
		"r = " + rep("2^", 200): {1, 205},
	} {
		_, err := Leer(texto, "x")
		var e *Error
		if !errors.As(err, &e) {
			t.Errorf("%.20q se entiende", texto)
		} else if e.Linea != sitio[0] || e.Columna != sitio[1] {
			t.Errorf("%.20q falla en %d:%d y tocaba %v", texto, e.Linea, e.Columna, sitio)
		}
	}
}

func rep(s string, n int) string { return strings.Repeat(s, n) }

// Ninguna fórmula cabe en más memoria de la que pide, por retorcida que sea.
func TestLaPilaTieneSitio(t *testing.T) {
	texto := "r = " + rep("(1+", 90) + "x" + rep(")", 90) + "\nq = max(max(1,max(2,3)),max(4,max(5,6)))"
	if hay := da(t, texto, 3, 4); hay != 93 {
		t.Errorf("da %g", hay)
	}
}

func FuzzLeer(f *testing.F) {
	f.Add("r = sin(x) * 2 ? y : -1; k = r")
	f.Add("r = ((((")
	f.Fuzz(func(_ *testing.T, texto string) {
		if len(texto) > 500 {
			return
		}
		if p, err := Leer(texto, "x", "y"); err == nil {
			p.Hacer(p.Memoria())
		}
	})
}
