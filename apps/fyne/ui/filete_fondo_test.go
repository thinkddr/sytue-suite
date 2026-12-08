// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

import (
	"image/color"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// Dos pelos que la paleta de tres niveles (ADR 0092) dejó a la vista. Los dos leían el
// borde con `tema.Color`, que lo da aplanado sobre `surface`, y los dos viven sobre otra
// cosa: la fila de Drive sobre la hoja y la del selector sobre el panel del diálogo.
// Mientras hoja y panel fueron del color de `surface` la diferencia era cero y nadie la
// veía.
//
// Los números están escritos a mano con la cuenta del navegador (fondo + α·(tinta −
// fondo), sRGB) y no salen de los ayudantes que usa el código: si salieran, la prueba se
// comprobaría a sí misma. Van a ±1 porque el alfa del token cabe en un byte solo
// aproximado (0,14 es 35,7/255).

// TestElPeloDeLaFilaDeDriveSeComponeSobreLaHoja: `border-b border-border/60` sobre
// `--sytue-sheet-bg`. En papel la hoja es el lienzo.
//
//	claro:  rgba(15, 29, 32, .084) sobre #f5f7f8  →  225,7 / 228,7 / 229,9
//	oscuro: rgba(229, 235, 236, .084) sobre #161b1d →  39,4 /  44,5 /  46,4
//
// VISTO EN ROJO (2026-12-06) con lo que había, `ConAlfa(tema.Color("border"), 0.6)`: el
// píxel salía (231, 233, 234) en claro y (43, 48, 50) en oscuro.
func TestElPeloDeLaFilaDeDriveSeComponeSobreLaHoja(t *testing.T) {
	tema.ElegirForma("marco")
	tema.ElegirCromo(tema.CromoPapel)
	t.Cleanup(func() { tema.Elegir(""); tema.ElegirCromo(""); tema.FormaDeLosGuardianes() })
	for _, c := range []struct {
		modo string
		v    tema.Variante
		web  color.NRGBA
	}{
		{"claro", tema.Claro, color.NRGBA{226, 229, 230, 255}},
		{"oscuro", tema.Oscuro, color.NRGBA{39, 44, 46, 255}},
	} {
		tema.Elegir(c.modo)
		// La prueba solo mira algo si la hoja NO es `surface`: sobre `surface` el aplanado
		// de siempre acierta y el defecto no existe.
		if tema.Color(FondoHoja(), c.v) == tema.Color("surface", c.v) {
			t.Fatalf("%s: la hoja y `surface` son del mismo color: la prueba no mira nada", c.modo)
		}
		fila := NuevaFilaDrive("memoria-2026.pdf", "pdf")
		fila.Resize(fyne.NewSize(460, MedidaFilaDrive()))
		img := pinta(t, 460, MedidaFilaDrive(), fila)
		// La última fila de píxeles de dispositivo, lejos de la tesela y del nombre.
		y := img.Bounds().Dy() - 1
		if got := px(img, 880, y); !cercaDe(got, c.web, 1) {
			t.Errorf("%s: el pelo de la fila de Drive pinta %v y la web %v", c.modo, got, c.web)
		}
	}
}

// TestElPeloDelSelectorSeComponeSobreElPanel: `border-b border-border-subtle` dentro
// del diálogo, que es `panel-surface`. En claro el panel es blanco, como `surface`, y lo
// cubre TestLaFilaDelSelectorEsLaDeLaWeb; el que distingue es el oscuro, donde el panel
// es `surface-raised`:
//
//	rgba(229, 235, 236, .09) sobre #24292b  →  53,4 / 58,5 / 60,4
//
// VISTO EN ROJO (2026-12-06) con `tema.Color("border-subtle")`: pintaba (47, 52, 54).
func TestElPeloDelSelectorSeComponeSobreElPanel(t *testing.T) {
	tema.ElegirColor("")
	tema.ElegirApp("")
	tema.Elegir("oscuro")
	t.Cleanup(func() { tema.Elegir(""); tema.ElegirColor(""); tema.ElegirApp("") })
	v := tema.Oscuro
	if tema.Color("panel-surface", v) == tema.Color("surface", v) {
		t.Fatal("el panel y `surface` son del mismo color en oscuro: la prueba no mira nada")
	}
	sala := filaDePrueba(api.Elegible{ID: "c1", Nombre: "General", Meta: "Anuncios", URL: "u"})
	sala.Resize(fyne.NewSize(514, 39))
	test.WidgetRenderer(sala).Refresh()
	img := pinta(t, 514, 40, sala)
	web := color.NRGBA{53, 58, 60, 255}
	if got := px(img, 400, 77); !cercaDe(got, web, 1) {
		t.Errorf("el pelo de la fila del selector pinta %v y la web %v", got, web)
	}
}
