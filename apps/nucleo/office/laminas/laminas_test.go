// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package laminas

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"

	"git.sytue.eu/sytue/one/apps/nucleo/office/figuras"
)

// TestElGraficoEsElDeLaWeb: la figura de cada gráfico, leída y vuelta a hornear, es byte a byte la
// que escribe la web (`docs-blocks.test.ts`), que solo cambia en cómo escribe las comillas.
func TestElGraficoEsElDeLaWeb(t *testing.T) {
	crudo, err := os.ReadFile("../../../frontend/packages/office/test/vectores/docus-graficos.json")
	if err != nil {
		t.Fatal(err)
	}
	var casos []struct{ Aria, SinDatos, HTML string }
	if err := json.Unmarshal(crudo, &casos); err != nil || len(casos) < 13 {
		t.Fatalf("%d casos: %v", len(casos), err)
	}
	for i, c := range casos {
		nodos, err := html.ParseFragment(strings.NewReader(c.HTML), &html.Node{Type: html.ElementNode, Data: "body", DataAtom: atom.Body})
		if err != nil {
			t.Fatal(err)
		}
		l, ok := De(nodos[0])
		if !ok || l.Grafico == nil {
			t.Fatalf("%d: no es un gráfico", i)
		}
		mio := strings.ReplaceAll(HTMLDeGrafico(l.Grafico, TextosGrafico{Aria: c.Aria, SinDatos: c.SinDatos}), "&#34;", "&quot;")
		if mio != c.HTML {
			t.Errorf("caso %d:\n%s\ny la web\n%s", i, mio, c.HTML)
		}
	}
}

// De una figura ajena solo se lee lo que se entiende.
func TestElAspectoDeUnGraficoAjeno(t *testing.T) {
	g := leerGrafico(map[string]string{
		"data-chart-type": "radar", "data-chart-grid": `[["","A"],["x","1"]]`, "data-chart-variant": "doughnut",
		"data-chart-title": "   ", "data-chart-legend": "top", "data-chart-colors": `red,"><script>`,
	})
	if g.Tipo != "bar" || g.Variante+g.Titulo+g.Leyenda != "" || g.Etiquetas != nil || g.Colores != nil {
		t.Errorf("%+v", g)
	}
	if v := GraficoNuevo("area"); v.Tipo != "line" || v.Variante != "area" || figuras.ClaseGrafico(&v) != "area" {
		t.Errorf("%+v", v)
	}
}
