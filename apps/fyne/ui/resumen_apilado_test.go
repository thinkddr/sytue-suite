// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
)

// En el teléfono la clave iba en la misma línea que el valor y medía su texto entero:
// «Weiterleitungsadresse für Rechnungen» dejaba el valor en 16 px, una letra por
// renglón (medido en Chromium a 375 px). Ahora la clave va encima, con el «Editar» a su
// derecha, y el valor tiene la línea de debajo entera: lo medido en la web con el
// `ReviewSummary` apilado del muestrario, 343 px de ancho.
func TestElResumenSeApilaEnElTelefono(t *testing.T) {
	r := NuevoResumen(nil,
		FilaResumen{Clave: "Weiterleitungsadresse für Rechnungen", Valor: "buchhaltung@example.de", Mono: true, AlEditar: func() {}},
		FilaResumen{Clave: "Personas", Valor: "12"},
	)
	r.RotuloEditar = "Cambiar"
	r.Ventana = 375
	r.Resize(MedidaResumen(r, 343))
	test.WidgetRenderer(r).Layout(r.Size())

	interior := 343 - 2*(tema.Borde+MargenResumenX) // los 317 px de la web
	for i, v := range r.valores {
		if v.Size().Width != interior {
			t.Errorf("fila %d: el valor mide %.2f de ancho; en la web, %.2f (la línea entera)", i, v.Size().Width, interior)
		}
		c := r.claves[i]
		if bajo := c.Position().Y + c.Size().Height; v.Position().Y < bajo {
			t.Errorf("fila %d: el valor empieza en y=%.2f, dentro de la clave (que acaba en %.2f)", i, v.Position().Y, bajo)
		}
		if v.Position().X != c.Position().X {
			t.Errorf("fila %d: el valor no va bajo la clave (x=%.2f frente a %.2f)", i, v.Position().X, c.Position().X)
		}
	}
	// La clave comparte su línea con el «Editar»: 343 − 2 − 24 − 12 − «Cambiar».
	if c, e := r.claves[0], r.editar[0]; c.Size().Width+HuecoResumen > e.Position().X-c.Position().X+0.01 {
		t.Errorf("la clave (%.2f) se mete bajo el «Editar» (x=%.2f)", c.Size().Width, e.Position().X)
	}
	// Sin «Editar», la pista vacía de la derecha y su `gap-x-3` siguen ahí: 305 en la web.
	if w := r.claves[1].Size().Width; w != interior-HuecoResumen {
		t.Errorf("la clave sin «Editar» mide %.2f; en la web, %.2f", w, interior-HuecoResumen)
	}
	// 1 + 61 + 58 + 1 en la web (el filete de Tailwind 4 es el borde inferior de la fila).
	if h := r.Size().Height; h != 121 {
		t.Errorf("el resumen mide %.2f de alto; en la web, 121", h)
	}
	// Desde `sm:` sigue la rejilla de tres columnas: la clave en sus 11 rem.
	r.Ventana = 0
	r.Resize(fyne.NewSize(750, MedidaResumen(r, 750).Height))
	test.WidgetRenderer(r).Layout(r.Size())
	if w := r.claves[1].Size().Width; w != ClaveResumen {
		t.Errorf("en ancho la clave mide %.2f; en la web, %.2f", w, ClaveResumen)
	}
	if y0, y1 := r.claves[1].Position().Y, r.valores[1].Position().Y; y0 != y1 {
		t.Errorf("en ancho la clave y el valor van en la misma línea (y=%.2f, %.2f)", y0, y1)
	}
}
