// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package editor

import (
	"fmt"
	"math"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/nucleo/webref"
)

// TestElLienzoYLaSombraSonLosDeLaWeb: el fondo de detrás del papel y su sombra se leen de la hoja, para
// que un cambio en la web ponga esto en rojo en vez de dejar dos editores distintos.
func TestElLienzoYLaSombraSonLosDeLaWeb(t *testing.T) {
	hoja := webref.Read(t, "apps/frontend/packages/office/src/editor/canvas/superficies.css")
	claro, oscuro, ok := strings.Cut(hoja, "[data-theme='dark'] .sytue-editor {")
	if !ok {
		t.Fatal("superficies.css ya no lleva el tema oscuro")
	}
	valor := func(bloque, nombre string) string {
		_, v, _ := strings.Cut(bloque, "--"+nombre+":")
		v, _, _ = strings.Cut(v, ";")
		return strings.Join(strings.Fields(v), " ")
	}
	token := func(v string) string { return strings.TrimSuffix(strings.TrimPrefix(v, "var(--sytue-"), ")") }
	for _, c := range []struct {
		v      tema.Variante
		bloque string
	}{{tema.Claro, claro}, {tema.Oscuro, oscuro}} {
		if q := tema.Color(token(valor(c.bloque, "editor-canvas-bg")), c.v); ColorMesa(c.v) != q {
			t.Errorf("tema %v: el lienzo es %v y en la web %v", c.v, ColorMesa(c.v), q)
		}
		var capas []string
		for _, s := range CapasSombraPagina(c.v) {
			capas = append(capas, fmt.Sprintf("%g %g %g %g %v", s.DesplX, s.DesplY, s.Desenfoque, s.Extension, s.Color))
		}
		var web []string
		for _, s := range strings.Split(valor(c.bloque, "editor-page-shadow"), ", transparent)") {
			medidas, tinta, ok := strings.Cut(strings.TrimPrefix(s, ", "), " color-mix(in srgb, ")
			if !ok {
				continue
			}
			nombre, tanto, _ := strings.Cut(tinta, " ")
			var p float64
			if _, err := fmt.Sscanf(tanto, "%g%%", &p); err != nil {
				t.Fatal(err)
			}
			col := tema.Color(token(nombre), c.v)
			col.A = uint8(math.Round(p / 100 * 255))
			web = append(web, fmt.Sprintf("%s %v", strings.ReplaceAll(medidas, "px", ""), col))
		}
		if a, b := strings.Join(capas, "; "), strings.Join(web, "; "); a != b || len(web) != 2 {
			t.Errorf("tema %v:\n  aquí %s\n  web  %s", c.v, a, b)
		}
	}
}
