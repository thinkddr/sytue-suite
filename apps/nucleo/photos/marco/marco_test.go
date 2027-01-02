// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package marco

import (
	"encoding/json"
	"image"
	"maps"
	"math"
	"os"
	"testing"
)

// Los mismos que pasa `editor/marcoDeImagen.test.ts`.
func TestLosCasosCompartidos(t *testing.T) {
	var casos struct {
		Foto, Imagen [2]float64
		Asas         []struct {
			Params, Queda map[string]float64
			Asa           Asa
			Hasta         Punto
			Libre         bool
		}
		Giros []struct {
			Hasta Punto
			Recto bool
			Queda float64
		}
		Ajustes []struct {
			Parte float64
			Llena bool
			Queda map[string]float64
		}
		Piezas []struct {
			Params, Vista, Con, Queda map[string]float64
			Pieza                     Pieza
		}
		Coberturas []struct {
			Filas [][]uint8
			Pieza *Pieza
		}
	}
	crudo, err := os.ReadFile("testdata/marco.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(crudo, &casos); err != nil {
		t.Fatal(err)
	}
	w, h, sw, sh := casos.Foto[0], casos.Foto[1], casos.Imagen[0], casos.Imagen[1]
	for _, c := range casos.Asas {
		antes := maps.Clone(c.Params)
		if q := ConAsa(c.Params, w, h, sw, sh, c.Asa, c.Hasta, c.Libre); !maps.Equal(q, c.Queda) {
			t.Errorf("%v de %v a %v: %v, y no %v", c.Asa, c.Params, c.Hasta, q, c.Queda)
		}
		if !maps.Equal(antes, c.Params) {
			t.Errorf("%v: ha tocado los de partida", c.Asa)
		}
	}
	for _, c := range casos.Giros {
		q := ConGiro(map[string]float64{"x": 0.5, "y": 0.5}, w, h, c.Hasta, c.Recto)
		if q["angulo"] != c.Queda {
			t.Errorf("girada hacia %v: %v°, y no %v°", c.Hasta, q["angulo"], c.Queda)
		}
	}
	for _, c := range casos.Ajustes {
		q := Ajustada(map[string]float64{"x": 2, "angulo": 3, "estirar": 2, "inclinar": 4, "opacidad": 0.7}, w, h, sw, sh, c.Parte, c.Llena)
		if !maps.Equal(q, c.Queda) {
			t.Errorf("ajustada (%v, llena %v): %v, y no %v", c.Parte, c.Llena, q, c.Queda)
		}
	}
	for _, c := range casos.Piezas {
		piezas(t, w, h, c.Params, c.Vista, c.Con, c.Queda, c.Pieza)
	}
	for _, c := range casos.Coberturas {
		coge := image.NewAlpha(image.Rect(0, 0, len(c.Filas[0]), len(c.Filas)))
		for y, fila := range c.Filas {
			copy(coge.Pix[y*coge.Stride:], fila)
		}
		if z, hay := PiezaDe(coge, w, h); hay != (c.Pieza != nil) || (hay && z != *c.Pieza) {
			t.Errorf("de %v sale %v (%v), y no %v", c.Filas, z, hay, c.Pieza)
		}
	}
}

// Lo que se maneja en la mesa es la pieza, y lo que se guarda, la foto entera.
func piezas(t *testing.T, w, h float64, params, vista, con, queda map[string]float64, z Pieza) {
	t.Helper()
	antes := maps.Clone(params)
	suya := APieza(params, w, h, z)
	if q := DePieza(suya, w, h, z); !maps.Equal(q, params) {
		t.Errorf("de %v a la pieza y de vuelta: %v", params, q)
	}
	for p, v := range suya {
		suya[p] = Redondeado(v)
	}
	if !maps.Equal(suya, vista) || !maps.Equal(antes, params) {
		t.Errorf("la pieza de %v: %v, y no %v", antes, suya, vista)
	}
	suya = APieza(params, w, h, z)
	maps.Copy(suya, con)
	if q := DePieza(suya, w, h, z); !maps.Equal(q, queda) {
		t.Errorf("la pieza de %v con %v: %v, y no %v", params, con, q, queda)
	}
}

func TestDentroDeshaceEn(t *testing.T) {
	c := De(map[string]float64{"x": 0.3, "y": 0.8, "ancho": 0.4, "angulo": 33, "inclinar": -20, "estirar": 2}, 400, 300, 200, 100)
	for _, a := range Asas {
		u, v := c.Dentro(c.Donde(a))
		if math.Abs(u-float64(a[0])*c.W/2) > 1e-9 || math.Abs(v-float64(a[1])*c.H/2) > 1e-9 {
			t.Errorf("%v vuelve en %v, %v", a, u, v)
		}
	}
}
