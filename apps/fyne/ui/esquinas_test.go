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
// la web en los controles comunes. Los estilos modernized de Marco los hicieron píldora
// —buscadores, pestañas, segmentados—, y el mismo día (2026-12-20) volvieron a la
// esquina de un control, en las dos formas (docs/design.md §4.3): un buscador es un
// campo y lleva la del campo (`rounded-md`); la pestaña y el segmentado de Marco, la de
// control (`rounded-control`).
// VISTO EN ROJO (2026-12-20): en Marco los tres devolvían `tema.RadioPill`.
func TestBuscadoresPestanasYSegmentadosLlevanEsquina(t *testing.T) {
	t.Cleanup(tema.FormaDeLosGuardianes)
	conPetroleoClaro(t)
	for _, forma := range []string{"marco", "carril"} {
		tema.ElegirForma(forma)
		t.Run(forma, func(t *testing.T) {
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
				if forma == "marco" && (carril != tema.Forma("radius-control") || opcion != tema.Forma("radius-control")) {
					t.Errorf("segmentado %v en Marco: radios %v/%v, quiero los de control (%v)",
						talla, carril, opcion, tema.Forma("radius-control"))
				}
			}

			p := NuevaPestana("Resumen", func() {})
			p.Resize(fyne.NewSize(120, 40))
			r := test.WidgetRenderer(p).(*pestanaRenderer)
			r.Layout(p.Size())
			if forma == "marco" && r.ficha.radio != tema.Forma("radius-control") {
				t.Errorf("la pestaña de Marco tiene radio %v; quiero el de control (%v)", r.ficha.radio, tema.Forma("radius-control"))
			}
			if r.ficha.radio >= tema.RadioPill || r.aro.arriba >= tema.RadioPill {
				t.Errorf("la pestaña va en píldora: caja %v, aro %v", r.ficha.radio, r.aro.arriba)
			}
		})
	}
}
