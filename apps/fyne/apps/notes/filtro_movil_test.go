// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// TestElFiltroDeLaPaginaVaEnSuLineaEnElTelefono es el `max-sm:order-last max-sm:w-full`
// de `BarraDeCuaderno` (NotesApp.tsx). PEDIDO (2026-12-20, «Arregla ese detalle de
// notepads en móviles»): abierto, el filtro de una página medía sus 208 de escritorio y
// en un teléfono de 390 el rótulo se cortaba. En el teléfono baja a su propia línea,
// debajo de exportar y «…», y ocupa el ancho de la columna; desde `sm`, la medida de
// siempre al lado de las demás herramientas.
// VISTO EN ROJO (2026-12-20): a 390 el campo medía 208 y compartía línea con «…».
func TestElFiltroDeLaPaginaVaEnSuLineaEnElTelefono(t *testing.T) {
	for _, c := range []struct {
		ancho      float32
		enSuLinea  bool
		anchoCampo func(float32) bool
	}{
		{390, true, func(w float32) bool { return w >= 300 }},
		{1280, false, func(w float32) bool { return w == AnchoFiltro }},
	} {
		p, _ := pantallaConServicio(t, nil, api.Note{ID: "a", NotebookID: "c1", Title: "compra"})
		w := test.NewWindow(p.Objeto())
		p.win = w
		w.Resize(fyne.NewSize(c.ancho, 844))
		p.Repintar()
		p.barra.AlAbrirFiltro()

		campo := p.barra.campoFiltro()
		var mas *ui.BotonIcono
		recorrerInterno(w.Content(), func(o fyne.CanvasObject) {
			if b, ok := o.(*ui.BotonIcono); ok && b.Rotulo == p.tr.T("common.more", nil) && b.Visible() {
				mas = b
			}
		})
		if mas == nil {
			w.Close()
			t.Fatalf("a %v no está el «…» de la página", c.ancho)
		}
		d := fyne.CurrentApp().Driver()
		yCampo, yMas := d.AbsolutePositionForObject(campo).Y, d.AbsolutePositionForObject(mas).Y
		if debajo := yCampo >= yMas+mas.Size().Height; debajo != c.enSuLinea {
			t.Errorf("a %v el filtro está en y=%v y el «…» en y=%v: en su línea = %v, se quería %v",
				c.ancho, yCampo, yMas, debajo, c.enSuLinea)
		}
		if !c.anchoCampo(campo.Size().Width) {
			t.Errorf("a %v el filtro mide %v de ancho", c.ancho, campo.Size().Width)
		}
		// En su línea ocupa la columna entera: empieza (con su ✕ delante) donde empieza
		// la línea de las herramientas y acaba a la misma distancia del otro borde.
		if c.enSuLinea {
			var exportar *ui.BotonIcono
			recorrerInterno(w.Content(), func(o fyne.CanvasObject) {
				if b, ok := o.(*ui.BotonIcono); ok && b.Rotulo == p.tr.T("export.label", nil) && b.Visible() {
					exportar = b
				}
			})
			margen := d.AbsolutePositionForObject(exportar).X
			inicio := d.AbsolutePositionForObject(campo).X - ui.LadoIconoSM - 4
			fin := d.AbsolutePositionForObject(campo).X + campo.Size().Width
			if inicio < margen-1 || inicio > margen+1 || fin < c.ancho-margen-1 || fin > c.ancho-margen+1 {
				t.Errorf("a %v el filtro va de x=%v a x=%v y la columna de %v a %v", c.ancho, inicio, fin, margen, c.ancho-margen)
			}
		}
		w.Close()
	}
}
