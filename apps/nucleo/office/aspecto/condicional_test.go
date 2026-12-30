// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package aspecto

import (
	"encoding/json"
	"math"
	"strconv"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/formula"
)

// Los vectores son los de `packages/office/test/sheets-advanced.test.ts` y
// `sheets-format.test.ts`.

func celdas(m map[string]float64) func(c, f int) formula.Value {
	return func(c, f int) formula.Value {
		if v, ok := m[formula.NumToCol(c)+strconv.Itoa(f+1)]; ok {
			return v
		}
		return ""
	}
}

func nunca(string, int, int) bool { return false }

func TestElFormatoCondicionalEsElDeLaWeb(t *testing.T) {
	g := celdas(map[string]float64{"A1": 10, "A2": 3, "A3": 20})
	m := Decorar([]Regla{{Rango: "A1:A3", Op: "gt", Valor: new("5"), Relleno: "#FEF08A"}}, g, nunca, maxColumnas, maxFilas, 0)
	if m[Celda{0, 0}].Relleno != "#FEF08A" || m[Celda{0, 1}] != nil || m[Celda{0, 2}].Relleno != "#FEF08A" {
		t.Error("la regla de celda no rellena solo las que cumplen")
	}
	verde := Regla{Rango: "A1", Op: "gt", Valor: new("0"), Relleno: "#BBF7D0"}
	amarillo := Regla{Rango: "A1", Op: "gt", Valor: new("0"), Relleno: "#FEF08A"}
	if Decorar([]Regla{verde, amarillo}, g, nunca, maxColumnas, maxFilas, 0)[Celda{}].Relleno != "#BBF7D0" {
		t.Error("no gana la PRIMERA regla de relleno")
	}

	g = celdas(map[string]float64{"A1": 10, "A2": 20, "A3": 10, "A4": 5})
	m = Decorar([]Regla{{Rango: "A1:A4", Clase: "top", Puesto: 2, Relleno: "#FED7AA"}}, g, nunca, maxColumnas, maxFilas, 0)
	if m[Celda{0, 0}] == nil || m[Celda{0, 1}] == nil || m[Celda{0, 2}] == nil || m[Celda{0, 3}] != nil {
		t.Error("los dos superiores no incluyen los empates del umbral")
	}
	m = Decorar([]Regla{{Rango: "A1:A4", Clase: "dup", Relleno: "#FBCFE8"}}, g, nunca, maxColumnas, maxFilas, 0)
	if m[Celda{0, 0}] == nil || m[Celda{0, 1}] != nil {
		t.Error("los duplicados no se marcan bien")
	}
	m = Decorar([]Regla{{Rango: "A1:A4", Clase: "unique", Relleno: "#BFDBFE"}}, g, nunca, maxColumnas, maxFilas, 0)
	if m[Celda{0, 1}] == nil || m[Celda{0, 0}] != nil {
		t.Error("los únicos no se marcan bien")
	}

	g = celdas(map[string]float64{"A1": 5, "A2": 20, "A3": 12.5})
	m = Decorar([]Regla{{Rango: "A1:A3", Clase: "colorScale", Escala: []string{"#000000", "#ffffff"}}}, g, nunca, maxColumnas, maxFilas, 0)
	if m[Celda{0, 0}].Relleno != "#000000" || m[Celda{0, 1}].Relleno != "#ffffff" || m[Celda{0, 2}].Relleno != "#808080" {
		t.Errorf("la escala de colores da %q %q %q", m[Celda{0, 0}].Relleno, m[Celda{0, 1}].Relleno, m[Celda{0, 2}].Relleno)
	}
	m = Decorar([]Regla{{Rango: "A1:A3", Clase: "iconSet", Iconos: "arrows"}}, g, nunca, maxColumnas, maxFilas, 0)
	if m[Celda{0, 0}].Icono != "arrows:0" || m[Celda{0, 1}].Icono != "arrows:2" || m[Celda{0, 2}].Icono != "arrows:1" {
		t.Error("los iconos no van por tercios")
	}
	if got := ColorEnEscala([]string{"#000000", "#ff0000", "#ffffff"}, 0.25); got != "#800000" {
		t.Errorf("colorScaleAt de tres colores da %q", got)
	}

	g = celdas(map[string]float64{"A1": 10, "A2": 20, "A3": -20})
	m = Decorar([]Regla{{Rango: "A1:A3", Clase: "dataBar", Color: "#2563EB"}}, g, nunca, maxColumnas, maxFilas, 0)
	if b := m[Celda{0, 1}].Barra; b.Frac != 1 || b.Neg {
		t.Errorf("la barra de 20 es %+v", b)
	}
	if b := m[Celda{0, 2}].Barra; !b.Neg {
		t.Error("la barra de −20 no es negativa")
	}
	if b := m[Celda{0, 0}].Barra; math.Abs(b.Frac-0.5) > 1e-9 {
		t.Errorf("la barra de 10 mide %v", b.Frac)
	}

	m = Decorar([]Regla{{Rango: "A1:A2", Clase: "formula", Formula: "=X", Relleno: "#E9D5FF"}}, g,
		func(_ string, _, df int) bool { return df == 0 }, maxColumnas, maxFilas, 0)
	if m[Celda{0, 0}] == nil || m[Celda{0, 1}] != nil {
		t.Error("la regla de fórmula no usa el evaluador con la fila relativa")
	}

	// condMatches: miles y coma es-ES, el texto sin distinguir mayúsculas, las vacías
	// y los errores nunca.
	for _, c := range []struct {
		r    Regla
		v    formula.Value
		sale bool
	}{
		{Regla{Op: "le", Valor: new("1.000,5")}, 1000.5, true},
		{Regla{Op: "gt", Valor: new("100")}, "texto", false},
		{Regla{Op: "gt", Valor: new("100")}, formula.ErrDiv0, false},
		{Regla{Op: "ne", Valor: new("x")}, "", false},
		{Regla{Op: "contains", Valor: new("HOLA")}, "dijo hola ayer", true},
		{Regla{Op: "eq", Valor: new("sí")}, "SÍ", true},
		{Regla{Op: "eq", Valor: new("5")}, 5.0, true},
	} {
		if got := c.r.Cumple(c.v); got != c.sale {
			t.Errorf("condMatches(%s %s, %v) = %v", c.r.Op, *c.r.Valor, c.v, got)
		}
	}
}

// TestUnaReglaDeRangoEnormeNoRecorreFueraDeLaRejilla (FYE-03): A1:A9999999 se
// queda en la extensión de la hoja, no en el millón de filas de Excel.
func TestUnaReglaDeRangoEnormeNoRecorreFueraDeLaRejilla(t *testing.T) {
	leidas := 0
	g := func(c, f int) formula.Value { leidas++; return float64(1) }
	m := Decorar([]Regla{{Rango: "A1:A9999999", Op: "gt", Valor: new("0"), Relleno: "#FEF08A"}}, g, nunca, 26, 100, 0)
	if leidas > 100 || len(m) > 100 {
		t.Fatalf("leídas %d celdas y decoradas %d con una hoja de %d filas", leidas, len(m), 100)
	}
}

// TestLaReglaPuedePintarSoloLaLetra: una regla de un libro importado puede pintar solo la
// letra («en rojo si es negativo») o la letra y el relleno; antes se perdía al sanear. Cada
// canal es el de la primera regla que lo da, como `buildCondDecor`.
func TestLaReglaPuedePintarSoloLaLetra(t *testing.T) {
	var cruda ReglaCruda
	if err := json.Unmarshal([]byte(`{"range":"A1:A2","op":"lt","value":"0","textColor":"#C00000"}`), &cruda); err != nil {
		t.Fatal(err)
	}
	r, ok := cruda.Sanear()
	if !ok || r.Tinta != "#C00000" || r.Relleno != "" {
		t.Fatalf("la regla de solo letra se pierde al sanear: %+v %v", r, ok)
	}
	g := celdas(map[string]float64{"A1": -1, "A2": 2})
	ambos := Regla{Rango: "A1:A2", Op: "gt", Valor: new("-5"), Relleno: "#FEF08A", Tinta: "#1D4ED8"}
	m := Decorar([]Regla{r, ambos}, g, nunca, maxColumnas, maxFilas, 0)
	if a1 := m[Celda{0, 0}]; a1 == nil || a1.Tinta != "#C00000" || a1.Relleno != "#FEF08A" {
		t.Errorf("A1 = %+v: la letra de la primera y el relleno de la segunda", a1)
	}
	if a2 := m[Celda{0, 1}]; a2 == nil || a2.Tinta != "#1D4ED8" {
		t.Errorf("A2 = %+v", a2)
	}
	if b, err := json.Marshal(r); err != nil || !strings.Contains(string(b), `"textColor":"#C00000"`) {
		t.Errorf("al guardar: %s", b)
	}
}
