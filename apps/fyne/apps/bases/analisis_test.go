// SPDX-License-Identifier: Apache-2.0
package bases

import (
	"math"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

func TestAnalisisDeVista(t *testing.T) {
	var c struct {
		X, Y, Series              []float64
		Single, Pairs, Transforms map[string]float64
	}
	leerCasos(t, "analisis.json", &c)
	comprobar := func(k string, got, want float64) {
		t.Helper()
		if !validoAnalisis(got) || math.Abs(got-want) > 1e-8 {
			t.Errorf("%s = %v, quiero %v", k, got, want)
		}
	}
	for k, x := range c.Single {
		comprobar(k, estadistico(k, c.X, 1, 87.5), x)
	}
	for k, x := range c.Pairs {
		comprobar(k, parejas(k, c.X, c.Y), x)
	}
	comprobar("weighted", parejas("weighted", []float64{1, 5}, []float64{1, 3}), 4)
	grupos := make([]filaAnalisis, len(c.Series))
	for i, x := range c.Series {
		grupos[i] = filaAnalisis{n: 1, valor: x}
	}
	for k, x := range c.Transforms {
		filas := planAnalisis{modo: k, meta: 1}.presentar(grupos)
		comprobar(k, filas[len(filas)-1].resultado, x)
	}
	if validoAnalisis(parejas("corr", []float64{0, 0}, []float64{1, 2})) || validoAnalisis(estadistico("avg", nil, 0, 0)) {
		t.Fatal("un indefinido no es cero")
	}
	p := planAnalisis{x: api.BasesField{ID: "x"}, y: api.BasesField{ID: "y"}, medida: "diff"}
	rs := []api.BasesRecord{{Data: map[string]any{"x": 0.0, "y": 2.0}}, {Data: map[string]any{"x": 5.0}}, {Data: map[string]any{}}}
	comprobar("pares completos", p.medir(rs), -2)
	for k, x := range map[string]float64{"count": 3, "filled": 2, "empty": 1, "coverage": 200.0 / 3, "distinct": 2, "unique": 100, "repeat": 0} {
		p.medida = k
		comprobar(k, p.medir(rs), x)
	}
}

func TestAnalisisEnElMenu(t *testing.T) {
	_, w := abrirCon(t, nuevoFalso(620), nil)
	pulsarEnMenu(t, w, "Personas", "Análisis")
	if s := textos(w); !strings.Contains(s, "Registros: 620") || !strings.Contains(s, "Copiar CSV") {
		t.Fatalf("análisis incompleto: %s", s)
	}
}
