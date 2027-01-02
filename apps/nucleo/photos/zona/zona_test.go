// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package zona

import (
	"encoding/json"
	"image"
	"image/color"
	"math"
	"os"
	"slices"
	"testing"
)

// TestLaVaritaEsLaDeLaWeb: los mismos dibujos y las mismas líneas que en
// `editor/zonas.test.ts`, punto por punto.
func TestLaVaritaEsLaDeLaWeb(t *testing.T) {
	var f struct {
		Colores map[string][]uint8
		Casos   []struct {
			Nombre     string
			Filas      []string
			X, Y       float64
			Tolerancia float64
			Unida      bool
			Puntos     []float64
		}
	}
	datos, err := os.ReadFile("testdata/varita.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(datos, &f); err != nil {
		t.Fatal(err)
	}
	if len(f.Casos) < 4 {
		t.Fatalf("solo hay %d casos", len(f.Casos))
	}
	const lado = 4 // cada letra son 4×4 píxeles
	for _, c := range f.Casos {
		foto := image.NewNRGBA(image.Rect(0, 0, lado*len(c.Filas[0]), lado*len(c.Filas)))
		for y := range foto.Rect.Dy() {
			for x := range foto.Rect.Dx() {
				k := f.Colores[c.Filas[y/lado][x/lado:x/lado+1]]
				a := uint8(255)
				if len(k) > 3 {
					a = k[3]
				}
				foto.SetNRGBA(x, y, color.NRGBA{R: k[0], G: k[1], B: k[2], A: a})
			}
		}
		zona, hay := Parecida(foto, Punto{c.X, c.Y}, c.Tolerancia, c.Unida)
		if hay != (c.Puntos != nil) || !slices.Equal(zona.Puntos, c.Puntos) {
			t.Errorf("%s: %v %v\ntoca %v", c.Nombre, hay, zona.Puntos, c.Puntos)
		}
	}
}

// dosColores es una foto partida en dos por x = corte, con algo de grano.
func dosColores(w, h, corte int) *image.NRGBA {
	foto := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			c := color.NRGBA{R: 200, G: 60, B: 40, A: 255}
			if x >= corte {
				c = color.NRGBA{R: 40, G: 80, B: 190, A: 255}
			}
			if (x+3*y)%5 == 0 {
				c.G += 3
			}
			foto.SetNRGBA(x, y, c)
		}
	}
	return foto
}

// El camino del imán baja por la raya aunque los dos toques queden a un lado de ella.
//
// VISTO EN ROJO (2026-12-28): con todos los píxeles al mismo precio va recto y no la toca.
func TestElImanSigueElBorde(t *testing.T) {
	m := NuevoIman(dosColores(200, 160, 100))
	camino := m.Camino(Punto{0.45, 0.1}, Punto{0.45, 0.9})
	if len(camino) < 4 || camino[0] != (Punto{0.45, 0.1}) || camino[len(camino)-1] != (Punto{0.45, 0.9}) {
		t.Fatalf("el camino es %v", camino)
	}
	enLaRaya := 0.0
	for i := 1; i < len(camino); i++ {
		if a, b := camino[i-1], camino[i]; a[0] > 0.49 && a[0] < 0.51 && b[0] > 0.49 && b[0] < 0.51 {
			enLaRaya += b[1] - a[1]
		}
	}
	if enLaRaya < 0.6 {
		t.Errorf("solo va por la raya %.2f de los 0,8: %v", enLaRaya, camino)
	}
	if c := m.Camino(Punto{0.3, 0.3}, Punto{0.3, 0.3}); len(c) != 2 {
		t.Errorf("de un punto a él mismo: %v", c)
	}
}

// VISTO EN ROJO (2026-12-28): sin `aguanta`, la pasada cruza al azul.
func TestLaPasadaSeParaEnElBorde(t *testing.T) {
	foto := dosColores(200, 160, 100)
	coge := Pasada(foto, []Punto{{0.4, 0.3}, {0.4, 0.7}}, 0.15) // 30 píxeles: llegaría a 110
	for _, c := range []struct {
		x, y int
		si   bool
	}{{80, 80, true}, {98, 80, true}, {102, 80, false}, {108, 80, false}, {45, 80, false}, {80, 10, false}} {
		if hay := coge.AlphaAt(c.x, c.y).A > 0; hay != c.si {
			t.Errorf("en %d, %d: %v", c.x, c.y, hay)
		}
	}
	z, hay := Rodear(coge, 60)
	if !hay || len(z.Puntos) > 120 || !z.EsZona() {
		t.Errorf("la línea es %v %v", hay, z)
	}
	if _, hay := Rodear(image.NewAlpha(image.Rect(0, 0, 10, 10)), 60); hay {
		t.Error("de nada sale una línea")
	}
}

// Un trazo de lápiz recto por el que se aprieta y se afloja no pierde el punto en el que cambia; si
// lo que cambia no se nota, sí.
func TestSimplificarNoPierdeLaPresion(t *testing.T) {
	linea, presion := make([]Punto, 101), make([]float64, 101)
	for i := range linea {
		s := float64(i) / 100
		linea[i], presion[i] = Punto{s, 0.5}, 1-math.Abs(s-0.5)
	}
	quedan, suya := ConPresion(linea, presion, 0.1, 0.002)
	if len(quedan) != 3 || quedan[1] != linea[50] || !slices.Equal(suya, []float64{0.5, 1, 0.5}) {
		t.Errorf("quedan %v con %v", quedan, suya)
	}
	if quedan, suya = ConPresion(linea, presion, 0.001, 0.002); len(quedan) != 2 || len(suya) != 2 {
		t.Errorf("con un pincel de nada quedan %v con %v", quedan, suya)
	}
	if quedan, suya = ConPresion(linea[:1], presion[:1], 0.1, 0.002); len(quedan) != 1 || len(suya) != 1 {
		t.Errorf("de un toque quedan %v con %v", quedan, suya)
	}
}
