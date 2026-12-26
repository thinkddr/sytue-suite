// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package drive

import (
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// TestEnElTelefonoLasInsigniasVanBajoLaMeta: en una fila de «Unidades de equipo» las
// insignias («Archivada», el rol) y «Abrir» iban a la derecha también en el teléfono,
// y a 360 la columna del texto se quedaba en nada: «Legal» perdía el nombre y su meta
// salía en una línea por encima de los botones (auditoría del 2026-12-20,
// drive equipos-360). Por debajo de `sm` las insignias bajan a la columna del texto,
// bajo la meta (`sm:hidden` / `max-sm:hidden` en TeamDrives.tsx), y el nombre se lee.
// VISTO EN ROJO (2026-12-20) con las insignias siempre a la derecha.
func TestEnElTelefonoLasInsigniasVanBajoLaMeta(t *testing.T) {
	tr := traductor(t)
	q := NuevaVistaEquipos(tr)
	archivada := time.Date(2026, 9, 1, 10, 0, 0, 0, time.UTC)
	q.Fase, q.Ventana = Exito, 360
	q.Unidades = []api.UnidadEquipo{{ID: "u2", Name: "Legal", Role: api.RolEditar, ArchivedAt: &archivada}}
	ancho := float32(296)
	contenido := q.contenidoLista(tema.Claro, &ancho)
	contenido.Resize(fyne.NewSize(ancho, contenido.MinSize().Height))
	var fila *FilaPlana
	recorrer(contenido, func(o fyne.CanvasObject) {
		if f, ok := o.(*FilaPlana); ok {
			fila = f
		}
	})
	if fila == nil {
		t.Fatal("no hay fila")
	}
	test.WidgetRenderer(fila)
	fila.Resize(fyne.NewSize(ancho, fila.MinSize().Height))
	r := fila.r
	if r.nombre.Text != "Legal" {
		t.Errorf("a 360 el nombre se lee %q; quiero «Legal» entero", r.nombre.Text)
	}
	finMeta := r.metaParte.Position().Y + r.metaParte.Size().Height
	for _, p := range r.insignias {
		pos := p.marco.Position()
		if pos.Y < finMeta {
			t.Errorf("la insignia %q está en y=%v, por encima del final de la meta (%v)", p.i.Texto, pos.Y, finMeta)
		}
		if pos.X > r.nombre.Position().X+200 {
			t.Errorf("la insignia %q sigue a la derecha (x=%v)", p.i.Texto, pos.X)
		}
	}
}
