// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// TestLasReglasSonLasDeLaWeb pasa los casos de `testdata/reglas.json`, los mismos que
// `reglas.test.ts`.
func TestLasReglasSonLasDeLaWeb(t *testing.T) {
	t.Parallel()
	datos, err := os.ReadFile(filepath.Join("testdata", "reglas.json"))
	if err != nil {
		t.Fatal(err)
	}
	var casos struct {
		Divisiones []struct {
			Unidad       unidad
			Zoom         float64
			Cada, Partes int
		}
		Iman []struct {
			Que                     string
			Valores, Guias          []float64
			Paso, Tolerancia, Corre float64
		}
		Recordadas []struct {
			Guardado json.RawMessage
			Son      vistaDeReglas
		}
		Cuadricula []struct {
			Unidad  unidad
			Paso    float64
			Fuertes int
		}
		Medidas []struct {
			Puntos float64
			Unidad unidad
			Idioma i18n.Locale
			Texto  string
		}
		Flechas []struct {
			Unidad unidad
			Paso   float64
		}
	}
	if err := json.Unmarshal(datos, &casos); err != nil {
		t.Fatal(err)
	}
	if len(casos.Divisiones)*len(casos.Iman)*len(casos.Recordadas)*len(casos.Cuadricula)*len(casos.Medidas)*len(casos.Flechas) == 0 {
		t.Fatal("falta algún grupo de casos")
	}
	igual := func(a, b float64) bool { return math.Abs(a-b) < 1e-9 }
	for _, c := range casos.Divisiones {
		if cada, partes := c.Unidad.divisiones(c.Zoom); cada != c.Cada || partes != c.Partes {
			t.Errorf("%s a %v: %d y %d; quería %d y %d", c.Unidad, c.Zoom, cada, partes, c.Cada, c.Partes)
		}
	}
	for _, c := range casos.Iman {
		if got := iman(c.Valores, c.Guias, c.Paso, c.Tolerancia); !igual(got, c.Corre) {
			t.Errorf("%s: %v; quería %v", c.Que, got, c.Corre)
		}
	}
	for _, c := range casos.Recordadas {
		if got := leerVistaDeReglas(string(c.Guardado)); got != c.Son {
			t.Errorf("%s: %+v; quería %+v", c.Guardado, got, c.Son)
		}
	}
	for _, c := range casos.Cuadricula {
		if paso, fuertes := c.Unidad.cuadricula(); !igual(paso, c.Paso) || fuertes != c.Fuertes {
			t.Errorf("%s: cada %v, fuertes %d", c.Unidad, paso, fuertes)
		}
	}
	for _, c := range casos.Medidas {
		if got := c.Unidad.medida(c.Puntos, c.Idioma); got != c.Texto {
			t.Errorf("%v %s: %q; quería %q", c.Puntos, c.Unidad, got, c.Texto)
		}
	}
	for _, c := range casos.Flechas {
		if got := c.Unidad.flecha(); !igual(got, c.Paso) {
			t.Errorf("una flecha en %s: %v; quería %v", c.Unidad, got, c.Paso)
		}
	}
	// Lo guardado que no es ni JSON, como al principio.
	if got := leerVistaDeReglas("{"); got != (vistaDeReglas{Ajustar: true, Unidad: "cm"}) {
		t.Errorf("con lo guardado roto: %+v", got)
	}
}
