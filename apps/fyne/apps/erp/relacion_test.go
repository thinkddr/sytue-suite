// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package erp

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
)

// PEDIDO (2026-12-22, «Sigue refinando la UI y UX de todas las apps»): el «Quitar» de una
// relación elegida era el carácter «×» en `text-sm`: unos 6 px de aspa, que el suavizado
// dejaba en 2,5:1 sobre el campo oscuro. Ahora es el icono de cerrar de 16, el de quitar y
// descartar en la suite. En la web, igual (`SelectorRelacion.test.tsx`).
func TestQuitarLaRelacionEsElIconoDeCerrar(t *testing.T) {
	// Sin `test.NewTempApp(t)`: al acabar deja otra app sin el tema de la suite, y lo que
	// venga detrás mide con otra letra (TestLasColumnasSeRepartenComoElNavegador).
	var cambio []string
	s := NuevoSelectorRelacion(traductor(t), "contactos", "c1", "Talleres Sur", func(v, e string) { cambio = []string{v, e} })
	w := test.NewTempWindow(t, s)
	w.Resize(fyne.NewSize(349, CampoFicha.Alto()))
	s.Resize(fyne.NewSize(349, CampoFicha.Alto()))
	var aspa fyne.CanvasObject
	for _, o := range test.WidgetRenderer(s).Objects() {
		if d := iconos.De(o); d != nil && o.Visible() {
			aspa = o
		}
	}
	if aspa == nil {
		t.Fatal("quitar no es un icono")
	}
	if aspa.Size() != fyne.NewSquareSize(16) {
		t.Errorf("el icono de quitar mide %v y no 16", aspa.Size())
	}
	if r := aspa.Position().X + aspa.Size().Width; r > s.Size().Width-OpcionRelacionPX {
		t.Errorf("el icono acaba en %v, dentro del `px-3` del campo", r)
	}
	centro := aspa.Position().Add(fyne.NewPos(8, 8))
	s.Tapped(&fyne.PointEvent{Position: centro})
	if len(cambio) != 2 || cambio[0] != "" || cambio[1] != "" {
		t.Errorf("tocar el icono no quita la relación: %v", cambio)
	}
}
