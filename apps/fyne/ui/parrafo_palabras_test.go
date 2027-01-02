// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

import (
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
)

func TestElParrafoOptativoPartePalabrasSinRomperGrafemas(t *testing.T) {
	for _, grafema := range []string{"a\u0301", "👩‍👩‍👧‍👦", "🇪🇸"} {
		texto := strings.Repeat(grafema, 5)
		p := NuevoParrafo(texto, tema.TextoBase, Normal, "text", tema.Claro)
		ancho := Medir(strings.Repeat(grafema, 2), p.Escalon, p.Peso).Width + 0.1
		if len(LineasDe(p, ancho)) != 1 {
			t.Fatal("el reparto normal ha empezado a cortar palabras")
		}
		p.PartirPalabras = true
		lineas := LineasDe(p, ancho)
		if len(lineas) < 2 || strings.Join(lineas, "") != texto {
			t.Fatalf("se pierde texto al repartir %q: %q", texto, lineas)
		}
		for _, linea := range lineas {
			if strings.ReplaceAll(linea, grafema, "") != "" {
				t.Fatalf("se ha separado un grafema de %q: %q", texto, linea)
			}
			if w := Medir(linea, p.Escalon, p.Peso).Width; w > ancho {
				t.Fatalf("la línea %q ocupa %g y solo caben %g", linea, w, ancho)
			}
		}
	}
}

func TestRecorteRespetaGrafemasYAncho(t *testing.T) {
	for _, g := range []string{"a\u0301", "👩‍👩‍👧‍👦", "🇪🇸"} {
		for _, fin := range []string{"", "…"} {
			for ancho := float32(1); ancho < 80; ancho += 4 {
				texto, w := truncado(strings.Repeat(g, 5), tema.TextoBase, Normal.Cara(), ancho, fin)
				if w > ancho || strings.ReplaceAll(strings.TrimSuffix(texto, fin), g, "") != "" {
					t.Fatalf("en %v se ve %q (%v)", ancho, texto, w)
				}
			}
		}
	}
}

// Las anchuras de los emoji dependen de la fuente del sistema. Comprueba
// los cortes incluso si en esa plataforma ninguna caja cae dentro de un emoji.
func TestRecorteRespetaGrafemasYAnchoSinFuente(t *testing.T) {
	const familia = "👩‍👩‍👧‍👦"
	for _, grupos := range [][]string{
		{familia, familia, familia},
		{"🙂", "👩🏽‍💻", "🇪🇸", "a\u0301"},
		{"a\u200d", "b"},
	} {
		texto := strings.Join(grupos, "")
		cortes := make([]int, len(grupos)+1)
		for i, g := range grupos {
			cortes[i+1] = cortes[i] + utf8.RuneCountInString(g)
		}
		if got := cortesGrafemas([]rune(texto)); !slices.Equal(got, cortes) {
			t.Errorf("en %q los cortes son %v, se esperaban %v", texto, got, cortes)
		}
	}
}
