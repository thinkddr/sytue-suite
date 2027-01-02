// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package drive

import (
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// TestMantenerEnMovilSeleccionaEnListaYRejillaSinRomperMenuEscritorio: en el teléfono,
// mantener pulsada una fila de la lista virtual o una tarjeta de la rejilla marca el
// elemento para acciones en lote sin abrirlo ni abrir el menú «⋯»; en escritorio el clic
// derecho sigue abriendo el menú contextual.
func TestMantenerEnMovilSeleccionaEnListaYRejillaSinRomperMenuEscritorio(t *testing.T) {
	tr := traductor(t)

	// 1. Vista de lista móvil (widget.List con filaTactilDrive + ConFilasGestos).
	t.Run("lista móvil", func(t *testing.T) {
		t.Cleanup(ui.MovilDePrueba(true))
		t.Cleanup(ui.TactilDePrueba(true))

		e := NuevoExplorador(tr)
		e.Fase, e.Ventana = Exito, 390
		e.Elementos = []Elemento{{ID: "f1", Nombre: "contrato.pdf"}, {ID: "f2", Nombre: "foto.jpg"}}
		var abiertas, menus, marcadas []string
		e.AlAbrir = func(el Elemento) { abiertas = append(abiertas, el.ID) }
		e.AlMenu = func(el Elemento, _ fyne.CanvasObject) { menus = append(menus, el.ID) }
		e.AlMover = func(Elemento) {}
		e.AlSeleccionar = func(id string) { marcadas = append(marcadas, id) }

		w := test.NewWindow(ui.NuevoArmazon(e.Objeto(tema.Claro)))
		t.Cleanup(w.Close)
		w.SetPadded(false)
		w.Resize(fyne.NewSize(390, 744))
		_ = w.Canvas().Capture()

		var fila *filaTactilDrive
		for _, o := range e.reservaFilas.Filas(w.Canvas()) {
			if f, ok := o.(*filaTactilDrive); ok && f.Visible() && f.el.ID != "" {
				fila = f
				break
			}
		}
		if fila == nil {
			t.Fatal("no se encontró ninguna filaTactilDrive visible")
		}
		pos := fyne.CurrentApp().Driver().AbsolutePositionForObject(fila)
		centro := fyne.NewPos(pos.X+fila.Size().Width/2, pos.Y+fila.Size().Height/2)

		if !ui.MantenerDePrueba(w.Canvas(), centro, 600*time.Millisecond, fyne.NewDelta(4, 2)) {
			t.Fatal("mantener pulsada la fila en Drive móvil no disparó la selección")
		}
		if len(abiertas) != 0 || len(menus) != 0 || len(marcadas) != 1 || marcadas[0] != fila.el.ID {
			t.Fatalf("abiertas=%q menus=%q marcadas=%q", abiertas, menus, marcadas)
		}
	})

	// 2. Vista de rejilla móvil (TarjetaDrive).
	t.Run("rejilla móvil", func(t *testing.T) {
		t.Cleanup(ui.MovilDePrueba(true))
		t.Cleanup(ui.TactilDePrueba(true))

		e := NuevoExplorador(tr)
		e.Fase, e.Ventana, e.Rejilla = Exito, 390, true
		e.Elementos = []Elemento{{ID: "f1", Nombre: "contrato.pdf"}, {ID: "f2", Nombre: "foto.jpg"}}
		var abiertas, menus, marcadas []string
		e.AlAbrir = func(el Elemento) { abiertas = append(abiertas, el.ID) }
		e.AlMenu = func(el Elemento, _ fyne.CanvasObject) { menus = append(menus, el.ID) }
		e.AlSeleccionar = func(id string) { marcadas = append(marcadas, id) }

		w := test.NewWindow(ui.NuevoArmazon(e.Objeto(tema.Claro)))
		t.Cleanup(w.Close)
		w.SetPadded(false)
		w.Resize(fyne.NewSize(390, 744))
		_ = w.Canvas().Capture()

		if len(e.tarjetas) == 0 {
			t.Fatal("la rejilla no pintó tarjetas")
		}
		tj := e.tarjetas[0]
		pos := fyne.CurrentApp().Driver().AbsolutePositionForObject(tj.objeto)
		centro := fyne.NewPos(pos.X+tj.objeto.Size().Width/2, pos.Y+tj.objeto.Size().Height/2)

		if !ui.MantenerDePrueba(w.Canvas(), centro, 600*time.Millisecond, fyne.NewDelta(-3, 5)) {
			t.Fatal("mantener pulsada la tarjeta en Drive móvil no disparó la selección")
		}
		if len(abiertas) != 0 || len(menus) != 0 || len(marcadas) != 1 || marcadas[0] != tj.el.ID {
			t.Fatalf("abiertas=%q menus=%q marcadas=%q", abiertas, menus, marcadas)
		}
	})

	// 3. Escritorio: clic derecho en TarjetaDrive y ui.FilaDrive sigue abriendo el menú contextual.
	t.Run("escritorio conserva menu", func(t *testing.T) {
		t.Cleanup(ui.TactilDePrueba(false))

		menus, marcas := 0, 0
		tj := NuevaTarjetaDrive("doc.pdf", "pdf", false)
		tj.AlMarcar = func() { marcas++ }
		tj.AlMenu = func(fyne.CanvasObject) { menus++ }
		w := test.NewWindow(tj)
		t.Cleanup(w.Close)
		w.Resize(MedidaTarjetaDrive(180))
		_ = w.Canvas().Capture()
		tj.TappedSecondary(&fyne.PointEvent{})
		if menus != 1 || marcas != 0 {
			t.Fatalf("en escritorio TarjetaDrive: menus=%d marcas=%d; quiero 1 y 0", menus, marcas)
		}

		f := ui.NuevaFilaDrive("doc.pdf", "pdf")
		f.ConCasilla = true
		f.AlMarcar = func() { marcas++ }
		f.AlMenu = func(fyne.CanvasObject) { menus++ }
		w2 := test.NewWindow(f)
		t.Cleanup(w2.Close)
		w2.Resize(fyne.NewSize(400, 60))
		_ = w2.Canvas().Capture()
		f.TappedSecondary(&fyne.PointEvent{})
		if menus != 2 || marcas != 0 {
			t.Fatalf("en escritorio FilaDrive: menus=%d marcas=%d; quiero 2 y 0", menus, marcas)
		}
	})
}
