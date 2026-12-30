// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"fmt"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/fyne/ui/recorrido"
)

// TestConUnBotonDelLectorEnfocadoValenLosAtajos: al pulsar un botón se queda con el foco, y en
// la web la «J» siguiente llega igual al documento (`esAtajoDeApp` solo se la deja a un campo).
//
// VISTO EN ROJO: «Destacar» y después «J» no hacía nada, ni con ningún otro del lector.
func TestConUnBotonDelLectorEnfocadoValenLosAtajos(t *testing.T) {
	for _, tam := range []fyne.Size{fyne.NewSize(1280, 844), fyne.NewSize(390, 844)} {
		b, w, _ := buzonConVentana(t, servicioConTodas(), tam)
		b.Abrir(b.P.Bandeja.Conversaciones[0])
		var subida rune
		w.Canvas().SetOnTypedRune(func(r rune) { subida = r })
		vistos := map[fyne.Focusable]bool{}
		for range 200 {
			w.Canvas().FocusNext()
			f := w.Canvas().Focused()
			if f == nil || vistos[f] {
				break
			}
			vistos[f] = true
			if _, escribe := f.(fyne.Shortcutable); escribe {
				continue // un campo de texto sí se la queda
			}
			nombre := fmt.Sprintf("%T", f)
			if a, es := f.(fyne.Accessible); es {
				nombre += " " + a.AccessibilityLabel()
			}
			subida = 0
			f.TypedRune('j')
			if subida != 'j' {
				t.Errorf("a %v, %s se queda la letra", tam.Width, nombre)
			}
			w.Canvas().Focus(f)
		}
		t.Logf("a %v: %d controles", tam.Width, len(vistos))
	}
}

// TestRecordarmeloSeEligeEnUnSoloDialogo: las fechas llevan la suya a la derecha y el campo va
// debajo, con «Guardar» en el pie, como DialogoRecordatorio. MEDIDO en Chrome a 1280: botones de
// 36 cada 42 y la fecha a 17 del borde del botón.
//
// VISTO EN ROJO: la fecha iba pegada al rótulo, y «Elegir fecha y hora…» abría otro diálogo.
func TestRecordarmeloSeEligeEnUnSoloDialogo(t *testing.T) {
	b, w, _ := buzonConVentana(t, servicioConTodas(), fyne.NewSize(1280, 844))
	x := b.P.Lector
	enElDialogo := func(texto string) *ui.Boton {
		t.Helper()
		o := recorrido.Buscar(w.Canvas().Overlays().Top(), func(o fyne.CanvasObject) bool {
			x, es := o.(*ui.Boton)
			return es && x.Texto == texto
		})
		if len(o) != 1 {
			t.Fatalf("«%s» sale %d veces en el diálogo", texto, len(o))
		}
		return o[0].(*ui.Boton)
	}
	b.Abrir(b.P.Bandeja.Conversaciones[0])
	x.Ahora = func() time.Time { return time.Date(2026, 9, 11, 9, 30, 0, 0, time.Local) }
	var puesto time.Time
	x.AlRecordar = func(c time.Time) { puesto = c }
	x.pedirRecordatorio()
	pos := fyne.CurrentApp().Driver().AbsolutePositionForObject
	manana, semana := enElDialogo(x.T.T("snooze.tomorrow", nil)), enElDialogo(x.T.T("snooze.nextWeek", nil))
	if a, y := manana.Size().Height, pos(semana).Y-pos(manana).Y; a != 36 || y != 42 {
		t.Errorf("los botones miden %v y van cada %v", a, y)
	}
	if n := manana.AccessibilityLabel(); n != "Mañana, sáb, 8:00" {
		t.Errorf("«Mañana» se llama %q", n)
	}
	fechas := recorrido.Buscar(w.Canvas().Overlays().Top(), func(o fyne.CanvasObject) bool {
		x, es := o.(*canvas.Text)
		return es && x.Text == "sáb, 8:00"
	})
	if len(fechas) != 1 {
		t.Fatalf("la fecha de «Mañana» sale %d veces", len(fechas))
	}
	fecha := fechas[0].(*canvas.Text)
	if g := pos(manana).X + manana.Size().Width - pos(fecha).X - ui.Medir(fecha.Text, tema.TextoSM, ui.SemiNegrita).Width; g < 16 || g > 18 {
		t.Errorf("la fecha queda a %v del borde", g)
	}
	guardar := enElDialogo(x.T.T("common.save", nil))
	test.Tap(guardar)
	if puesto.IsZero() || w.Canvas().Overlays().Top() != nil {
		t.Errorf("«Guardar» pone %v y el diálogo sigue: %v", puesto, w.Canvas().Overlays().Top() != nil)
	}
	puesto = time.Time{}
	x.pedirRecordatorio()
	test.Tap(enElDialogo(x.T.T("snooze.tomorrow", nil)))
	if puesto.Day() != 12 || w.Canvas().Overlays().Top() != nil {
		t.Errorf("«Mañana» pone %v", puesto)
	}
}
