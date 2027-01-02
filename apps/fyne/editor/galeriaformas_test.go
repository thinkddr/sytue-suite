// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package editor

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/nucleo/office/escena"
)

// botonesDe son los de la cinta que cuelgan de `o`.
func botonesDe(o fyne.CanvasObject) (out []*BotonCinta) {
	switch x := o.(type) {
	case *BotonCinta:
		out = append(out, x)
	case *fyne.Container:
		for _, h := range x.Objects {
			out = append(out, botonesDe(h)...)
		}
	}
	return out
}

func TestLaGaleriaDeFormas(t *testing.T) {
	test.NewApp()
	c := &Contexto{}
	todas := 0
	for _, g := range escena.FormasPorGrupo() {
		todas += len(g.Formas)
		for _, id := range g.Formas {
			if f, ok := FormaDe(id); !ok || f.Clave != "slides.shape."+id {
				t.Errorf("%s: %+v, %v", id, f, ok)
			}
		}
	}
	if f, ok := FormaDe("roundRect:30000"); !ok || f.ID != "roundRect" {
		t.Errorf("una retocada es %+v, %v", f, ok)
	}
	if _, ok := FormaDe("nada"); ok {
		t.Error("«nada» no es una forma")
	}
	elegida := ""
	g := GaleriaFormas{Activa: "heart", SinLineas: true, AlElegir: func(id string) { elegida = id }}
	bs := botonesDe(g.Pintar(c))
	if len(bs) != todas-2 {
		t.Fatalf("%d botones y quería %d", len(bs), todas-2)
	}
	activas := 0
	for _, b := range bs {
		if b.Activo {
			activas++
			b.AlPulsar()
		}
	}
	if activas != 1 || elegida != "heart" {
		t.Errorf("%d activas y se elige %q", activas, elegida)
	}
	g.SinLineas, g.Movil = false, true
	bs = botonesDe(g.Pintar(c))
	if len(bs) != todas || bs[0].MinSize().Width < LadoBotonMovil {
		t.Errorf("en el móvil, %d botones de %v", len(bs), bs[0].MinSize())
	}
}
