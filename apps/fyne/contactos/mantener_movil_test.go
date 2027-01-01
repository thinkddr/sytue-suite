// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package contactos

import (
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// TestMantenerEnMovilSeleccionaContactoEnLista: mantener pulsado un contacto dentro de la
// lista virtualizada (widget.List con ConFilasGestos) lo selecciona para acciones en lote
// sin abrir su ficha, incluso con el botón flotante y los avisos encima.
func TestMantenerEnMovilSeleccionaContactoEnLista(t *testing.T) {
	t.Cleanup(ui.MovilDePrueba(true))
	t.Cleanup(ui.TactilDePrueba(true))

	s := &servicioFalso{contactos: []api.Contact{persona("c1", "Ana López"), persona("c2", "Brais Silva")}}
	a := appDePrueba(t, s)
	a.Cargar()
	p := a.Pantalla
	p.Ventana = 390

	w := test.NewWindow(p.Construir())
	t.Cleanup(w.Close)
	w.SetPadded(false)
	w.Resize(fyne.NewSize(390, 744))
	_ = w.Canvas().Capture()

	var fila *FilaContacto
	for _, o := range p.reservaLista.Filas(w.Canvas()) {
		if f, ok := o.(*FilaContacto); ok && f.Visible() && f.Cabecera == "" && f.Nombre != "" {
			fila = f
			break
		}
	}
	if fila == nil {
		t.Fatal("no se encontró ninguna FilaContacto visible")
	}
	pos := fyne.CurrentApp().Driver().AbsolutePositionForObject(fila)
	centro := fyne.NewPos(pos.X+fila.Size().Width/2, pos.Y+fila.Size().Height/2)

	if !ui.MantenerDePrueba(w.Canvas(), centro, 600*time.Millisecond, fyne.NewDelta(3, 4)) {
		t.Fatal("mantener pulsado el contacto en el teléfono no disparó la selección múltiple")
	}
	if p.DetalleAbierto {
		t.Fatal("mantener pulsado abrió la ficha en lugar de seleccionar")
	}
	if len(p.Lote) != 1 || p.Lote[0].DisplayName() != fila.Nombre {
		t.Fatalf("lote=%+v; quiero solo %s", p.Lote, fila.Nombre)
	}
}
