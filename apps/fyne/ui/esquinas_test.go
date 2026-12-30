// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
)

// TestBuscadoresPestanasYSegmentadosLlevanEsquina es el `etiquetas-cuadradas.test.ts` de
// la web en los controles comunes (docs/design.md §4.3): un buscador es un campo y lleva
// la esquina del campo (`rounded-md`), y ni la pestaña ni el segmentado son píldoras.
// VISTO EN ROJO (2026-12-20): los tres devolvían `tema.RadioPill`.
func TestBuscadoresPestanasYSegmentadosLlevanEsquina(t *testing.T) {
	conPetroleoClaro(t)
	buscador := NuevaEntrada("Buscar")
	buscador.Busqueda = true
	cromo := NuevaEntrada("Buscar")
	cromo.SobreCromo = true
	for nombre, e := range map[string]*Entrada{"buscador": buscador, "sobre el cromo": cromo} {
		if r := e.radio(); r != tema.RadioMD {
			t.Errorf("el %s tiene radio %v; el de un campo es %v", nombre, r, tema.RadioMD)
		}
	}

	seg := NuevoSegmentado("Vista", []string{"Día", "Semana", "Mes"}, func(int) {})
	for _, talla := range []TallaSegmento{SegmentoSM, SegmentoMD} {
		seg.Talla = talla
		carril, opcion := seg.radios(talla.medida())
		if carril >= tema.RadioPill || opcion >= tema.RadioPill {
			t.Errorf("segmentado %v: radios %v/%v, en píldora", talla, carril, opcion)
		}
	}

	p := NuevaPestana("Resumen", func() {})
	p.Resize(fyne.NewSize(120, 40))
	r := test.WidgetRenderer(p).(*pestanaRenderer)
	r.Layout(p.Size())
	if r.aro.arriba >= tema.RadioPill {
		t.Errorf("el aro de la pestaña va en píldora: %v", r.aro.arriba)
	}
}
