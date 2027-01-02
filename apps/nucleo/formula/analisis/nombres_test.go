// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package analisis

import (
	"encoding/json"
	"os"
	"reflect"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/formula"
)

func leerDeTestdata(t *testing.T, fichero string, en any) {
	t.Helper()
	crudo, err := os.ReadFile("testdata/" + fichero)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(crudo, en); err != nil {
		t.Fatal(err)
	}
}

// TestLosNombresDeLaSeleccionComoLaWeb: los vectores comunes con
// test/sheets-nombres-seleccion.test.tsx.
func TestLosNombresDeLaSeleccionComoLaWeb(t *testing.T) {
	var v struct {
		Rotulos    [][2]string
		Propuestos []struct {
			Hoja  [][]string
			Lados string
		}
		Casos []struct {
			Hoja  [][]string
			Lados string
			Sale  [][2]string
		}
	}
	leerDeTestdata(t, "nombres.json", &v)
	zona := func(h [][]string) formula.Rect { return formula.Rect{C2: len(h[0]) - 1, R2: len(h) - 1} }
	lados := func(x string) LadosNombres {
		return LadosNombres{Top: strings.Contains(x, "t"), Left: strings.Contains(x, "l"), Bottom: strings.Contains(x, "b"), Right: strings.Contains(x, "r")}
	}
	if len(v.Rotulos) == 0 || len(v.Casos) == 0 {
		t.Fatal("sin vectores")
	}
	for _, x := range v.Rotulos {
		if got := NombreDeRotulo(x[0]); got != x[1] {
			t.Errorf("%q → %q; debe ser %q", x[0], got, x[1])
		}
	}
	for i, x := range v.Propuestos {
		valor := func(c, f int) formula.Value { return formula.ValorLiteral(x.Hoja[f][c]) }
		if got := LadosPropuestos(zona(x.Hoja), valor); got != lados(x.Lados) {
			t.Errorf("propuesta %d: %+v; debe ser %q", i, got, x.Lados)
		}
	}
	for i, x := range v.Casos {
		got := [][2]string{}
		for _, n := range NombresDesde(zona(x.Hoja), lados(x.Lados), func(c, f int) string { return x.Hoja[f][c] }) {
			r := n.Rect
			got = append(got, [2]string{n.Nombre, extremoA1(r.C1+1, r.R1+1) + ":" + extremoA1(r.C2+1, r.R2+1)})
		}
		if !reflect.DeepEqual(got, x.Sale) {
			t.Errorf("caso %d: %q; debe ser %q", i, got, x.Sale)
		}
	}
}

// TestElEsquemaAutomaticoComoLaWeb: los vectores comunes con test/sheets-esquema-auto.test.ts.
func TestElEsquemaAutomaticoComoLaWeb(t *testing.T) {
	var v struct {
		Casos []struct {
			Nombre     string
			Celdas     map[string]string
			Rows, Cols [][3]int
			Summary    *PosicionResumen
		}
	}
	leerDeTestdata(t, "esquema_auto.json", &v)
	corto := func(gs []Grupo) [][3]int {
		out := make([][3]int, 0, len(gs))
		for _, g := range gs {
			out = append(out, [3]int{g.Start, g.End, g.Level})
		}
		return out
	}
	for _, x := range v.Casos {
		var formulas []FormulaDeEsquema
		for ref, f := range x.Celdas {
			r, _ := formula.ParseRangeRef(ref)
			celda := FormulaDeEsquema{C: r.C1, F: r.R1}
			for _, y := range formula.ExtractRefs(f) {
				if y.Hoja == "" {
					celda.Refs = append(celda.Refs, y.Rect)
				}
			}
			formulas = append(formulas, celda)
		}
		filas, cols, donde := EsquemaAutomatico(formulas)
		if !reflect.DeepEqual(corto(filas), x.Rows) || !reflect.DeepEqual(corto(cols), x.Cols) || !reflect.DeepEqual(donde, x.Summary) {
			t.Errorf("%s: filas %v, columnas %v, resumen %+v", x.Nombre, filas, cols, donde)
		}
	}
}

// TestElFiltroAvanzadoComoLaWeb: los vectores comunes con test/sheets-filtro-avanzado.test.tsx.
func TestElFiltroAvanzadoComoLaWeb(t *testing.T) {
	var v struct {
		Celdas map[string]string
		Casos  []struct {
			Criterios, Campo string
			Unicas, Sale     []int
		}
		Columnas []struct {
			Datos, Destino []string
			Sale           []int
			Campo          string
		}
	}
	leerDeTestdata(t, "filtro_avanzado.json", &v)
	m := formula.New(formula.Options{Sheets: []string{"Datos"}})
	for ref, texto := range v.Celdas {
		if err := m.SetCell("Datos", ref, texto); err != nil {
			t.Fatal(err)
		}
	}
	rango := func(x string) RangoDeHoja {
		r, ok := LeerRangoDeHoja(x, "Datos", []string{"Datos"})
		if !ok {
			t.Fatalf("%q no es un rango", x)
		}
		return r
	}
	for _, x := range v.Casos {
		var crit *RangoDeHoja
		if x.Criterios != "" {
			r := rango(x.Criterios)
			crit = &r
		}
		filas, campo := FilasQueValen(m, rango("A1:C6"), crit, func(c, f int) string {
			if s := v.Celdas[extremoA1(c+1, f+1)]; strings.HasPrefix(s, "=") {
				return s
			}
			return ""
		}, x.Unicas)
		for i := range filas {
			filas[i]++
		}
		if campo != x.Campo || len(filas) != len(x.Sale) || len(filas) > 0 && !reflect.DeepEqual(filas, x.Sale) {
			t.Errorf("%q %v: %v %q; debe ser %v %q", x.Criterios, x.Unicas, filas, campo, x.Sale, x.Campo)
		}
	}
	for _, x := range v.Columnas {
		if cols, campo := ColumnasQueSeCopian(x.Datos, x.Destino); campo != x.Campo || !reflect.DeepEqual(cols, x.Sale) {
			t.Errorf("%q: %v %q", x.Destino, cols, campo)
		}
	}
}
