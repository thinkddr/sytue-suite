// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rooms

import (
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

func primeraFilaMensaje(o fyne.CanvasObject) *FilaMensaje {
	if f, ok := o.(*FilaMensaje); ok && f.Visible() && f.MantenerDisponible() {
		return f
	}
	var hijos []fyne.CanvasObject
	switch x := o.(type) {
	case *fyne.Container:
		hijos = x.Objects
	case fyne.Widget:
		hijos = test.WidgetRenderer(x).Objects()
	}
	for _, h := range hijos {
		if f := primeraFilaMensaje(h); f != nil {
			return f
		}
	}
	return nil
}

// TestMantenerEnMovilEmpiezaSeleccionDeMensajes: mantener pulsado un mensaje dentro del
// historial (a través de VistaCanal y Historial) dispara AlSeleccionar en móvil.
func TestMantenerEnMovilEmpiezaSeleccionDeMensajes(t *testing.T) {
	t.Cleanup(ui.MovilDePrueba(true))
	t.Cleanup(ui.TactilDePrueba(true))

	p := NuevaPantalla(traductor(t), "es")
	p.Reloj(reloj())
	p.Lateral.EstadoCanales = Listo
	p.Lateral.Canales = []Canal{{ID: "c1", Nombre: "equipo"}}
	p.Canal.Historial.Estado = Listo
	p.Canal.Historial.Mensajes = ejemplo()
	var marcadas []string
	p.Canal.Historial.Extras = &ExtrasFila{
		AlElegir: func(m Mensaje) { marcadas = append(marcadas, m.ID) },
	}
	p.Abrir(Canal{ID: "c1", Nombre: "equipo"})

	w := test.NewWindow(p.Objeto())
	t.Cleanup(w.Close)
	w.SetPadded(false)
	w.Resize(fyne.NewSize(390, 744))
	_ = w.Canvas().Capture()

	fila := primeraFilaMensaje(p.Canal.Historial)
	if fila == nil {
		t.Fatal("no se encontró ninguna FilaMensaje seleccionable en el historial")
	}
	pos := fyne.CurrentApp().Driver().AbsolutePositionForObject(fila)
	centro := fyne.NewPos(pos.X+fila.Size().Width/2, pos.Y+fila.Size().Height/2)

	if !ui.MantenerDePrueba(w.Canvas(), centro, 600*time.Millisecond, fyne.NewDelta(4, 2)) {
		t.Fatal("mantener pulsado el mensaje en Rooms móvil no activó la selección")
	}
	if len(marcadas) != 1 || marcadas[0] != fila.Mensaje.ID {
		t.Fatalf("marcadas=%q; quiero solo %s", marcadas, fila.Mensaje.ID)
	}
}
