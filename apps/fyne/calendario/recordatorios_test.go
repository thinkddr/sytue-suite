// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calendario

import (
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// TestLaFechaDelRecordatorioNoPasaPorDebajoDelReloj: en el cajón del teléfono la fila es
// estrecha y «6 de noviembre · 13:00» no cabía entre el borde y el reloj de «Posponer»:
// se pintaba entera, por debajo del reloj. En la web es un `block` dentro de un `min-w-0
// flex-1`: parte en dos líneas y la fila crece.
//
// Visto en ROJO a mano el 2026-12-22: a 200 la fecha acababa en x=137,6 con el reloj en
// x=116.
func TestLaFechaDelRecordatorioNoPasaPorDebajoDelReloj(t *testing.T) {
	p := &Pantalla{T: traductor(t), Cursor: time.Date(2026, 9, 21, 12, 0, 0, 0, time.UTC), Zona: time.UTC}
	p.alternarRec, p.posponerRec = func(api.Reminder) {}, func(api.Reminder, int) {}
	r := api.Reminder{ID: "r1", Summary: "Tenis", DTStart: time.Date(2026, 11, 6, 13, 0, 0, 0, time.UTC)}
	f := p.nuevaFilaRecordatorio(r, false, func() {}, func() {})
	f.ponerPosponer(p, r, false)
	const ancho = 200 // lo que deja el cajón de 360 a la fila, y algo menos
	alto := ui.AltoA(f, ancho)
	f.Resize(fyne.NewSize(ancho, alto))
	test.WidgetRenderer(f).Layout(f.Size())

	// Lo que pinta la fecha: sus líneas, con su desplazamiento dentro de la fila.
	fecha := p.cuandoRecordatorio(r.DTStart)
	var derecha, abajo float32
	var andar func(o fyne.CanvasObject, x, y float32)
	andar = func(o fyne.CanvasObject, x, y float32) {
		x, y = x+o.Position().X, y+o.Position().Y
		switch c := o.(type) {
		case *canvas.Text:
			if c.Text != "" && (c.Text == fecha || strings.Contains(fecha, c.Text)) && c.Text != "Tenis" {
				derecha = max(derecha, x+c.MinSize().Width)
				abajo = max(abajo, y+c.MinSize().Height)
			}
		case fyne.Widget:
			if c == fyne.Widget(f.reloj) || c == fyne.Widget(f.aspa) {
				return
			}
			for _, h := range test.WidgetRenderer(c).Objects() {
				andar(h, x, y)
			}
		}
	}
	for _, o := range test.WidgetRenderer(f).Objects() {
		andar(o, 0, 0)
	}
	if derecha == 0 {
		t.Fatalf("no se ve la fecha %q en la fila", fecha)
	}
	if reloj := f.reloj.Position().X; derecha > reloj {
		t.Errorf("la fecha acaba en x=%v y el reloj empieza en %v", derecha, reloj)
	}
	if abajo > alto+0.5 {
		t.Errorf("la fecha acaba en y=%v y la fila mide %v", abajo, alto)
	}
}
