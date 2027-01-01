// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package erp

import (
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

func primeraPiezaERP[T fyne.CanvasObject](o fyne.CanvasObject) (T, bool) {
	var cero T
	if x, ok := o.(T); ok && x.Visible() {
		return x, true
	}
	var hijos []fyne.CanvasObject
	switch x := o.(type) {
	case *fyne.Container:
		hijos = x.Objects
	case fyne.Widget:
		hijos = test.WidgetRenderer(x).Objects()
	}
	for _, h := range hijos {
		if x, ok := primeraPiezaERP[T](h); ok {
			return x, true
		}
	}
	return cero, false
}

// TestMantenerEnMovilSeleccionaFilaYTarjeta: mantener pulsado un registro en ERP (tanto en
// filas móviles como en vista de tarjetas) lo marca en lote sin abrir su ficha, incluso si
// el dedo cae sobre una insignia de estado encima de la fila.
func TestMantenerEnMovilSeleccionaFilaYTarjeta(t *testing.T) {
	t.Cleanup(ui.MovilDePrueba(true))
	t.Cleanup(ui.TactilDePrueba(true))

	t.Run("fila móvil", func(t *testing.T) {
		l := NuevaLista(traductor(t))
		l.Modelo, l.Pagina, l.Fase, l.Ventana = facturaArnes(), facturasArnes(), Exito, 390
		var abiertas, marcadas []string
		l.AlAbrir = func(r Registro) { abiertas = append(abiertas, r.ID) }
		l.AlMarcar = func(id string) { marcadas = append(marcadas, id) }

		obj := l.Objeto(tema.Claro)
		w := test.NewWindow(ui.NuevoArmazon(obj))
		t.Cleanup(w.Close)
		w.SetPadded(false)
		w.Resize(fyne.NewSize(390, 744))
		_ = w.Canvas().Capture()

		fila, ok := primeraPiezaERP[*FilaERP](obj)
		if !ok {
			t.Fatal("no se encontró ninguna FilaERP visible")
		}
		pos := fyne.CurrentApp().Driver().AbsolutePositionForObject(fila)
		centro := fyne.NewPos(pos.X+fila.Size().Width/2, pos.Y+fila.Size().Height/2)

		if !ui.MantenerDePrueba(w.Canvas(), centro, 600*time.Millisecond, fyne.NewDelta(4, -2)) {
			t.Fatal("mantener pulsada la fila ERP en móvil no disparó la selección")
		}
		if len(abiertas) != 0 || len(marcadas) != 1 || marcadas[0] != l.Pagina.Registros[0].ID {
			t.Fatalf("abiertas=%q marcadas=%q", abiertas, marcadas)
		}
	})

	t.Run("tarjeta", func(t *testing.T) {
		l := NuevaLista(traductor(t))
		l.Modelo, l.Pagina, l.Fase, l.Ventana, l.Modo = facturaArnes(), facturasArnes(), Exito, 390, ModoTarjetas
		var abiertas, marcadas []string
		l.AlAbrir = func(r Registro) { abiertas = append(abiertas, r.ID) }
		l.AlMarcar = func(id string) { marcadas = append(marcadas, id) }

		obj := l.Objeto(tema.Claro)
		w := test.NewWindow(ui.NuevoArmazon(obj))
		t.Cleanup(w.Close)
		w.SetPadded(false)
		w.Resize(fyne.NewSize(390, 744))
		_ = w.Canvas().Capture()

		tj, ok := primeraPiezaERP[*TarjetaReg](obj)
		if !ok {
			t.Fatal("no se encontró ninguna TarjetaReg visible")
		}
		pos := fyne.CurrentApp().Driver().AbsolutePositionForObject(tj)
		centro := fyne.NewPos(pos.X+tj.Size().Width/2, pos.Y+tj.Size().Height/2)

		if !ui.MantenerDePrueba(w.Canvas(), centro, 600*time.Millisecond, fyne.NewDelta(-4, 3)) {
			t.Fatal("mantener pulsada la tarjeta ERP en móvil no disparó la selección")
		}
		if len(abiertas) != 0 || len(marcadas) != 1 || marcadas[0] != l.Pagina.Registros[0].ID {
			t.Fatalf("abiertas=%q marcadas=%q", abiertas, marcadas)
		}
	})
}
