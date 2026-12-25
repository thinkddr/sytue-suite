// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

import (
	"reflect"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
)

// TestAlRehacerUnCampoSeSigueEscribiendo: el cursor queda donde estaba, se entrara en él con el
// teclado o pulsando en su letra, y también en un área.
func TestAlRehacerUnCampoSeSigueEscribiendo(t *testing.T) {
	uno := func(texto string) *Entrada {
		e := NuevaEntrada("")
		e.Rotulo = "Nombre"
		e.PonerTexto(texto)
		return e
	}
	area := func(texto string) *AreaTexto {
		a := NuevaAreaTexto("")
		a.Rotulo = "Notas"
		a.PonerTexto(texto)
		return a
	}
	largo := "Una nota que no cabe en un renglón y se reparte en unos cuantos"
	for _, c := range []struct {
		nombre       string
		viejo, nuevo fyne.Focusable
		conRaton     bool
		cursor       int
		quiero       string
	}{
		{"en medio", uno("Ana Prado"), uno("Ana Prado"), false, 3, "Ana! Prado"},
		{"con el ratón", uno("Ana Prado"), uno("Ana Prado"), true, 3, "Ana! Prado"},
		{"más corto que antes", uno("Ana Prado"), uno("Ana"), false, 9, "Ana!"},
		{"un área", area(largo), area(largo), false, 30, largo[:30] + "!" + largo[30:]},
		{"un área, con el ratón", area(largo), area(largo), true, 30, largo[:30] + "!" + largo[30:]},
	} {
		viejo, nuevo := CampoDe(c.viejo), CampoDe(c.nuevo)
		caja := container.NewVBox(NuevaEntrada(""), c.viejo.(fyne.CanvasObject))
		w := test.NewTempWindow(t, caja)
		w.Resize(fyne.NewSize(180, 400))
		foco := c.viejo
		if c.conRaton {
			foco = viejo.editor
		}
		w.Canvas().Focus(foco)
		viejo.PonerCursor(c.cursor)

		m := RecordarFoco(caja, caja.Objects)
		if m.Devolver(caja.Objects) || w.Canvas().Focused() != foco {
			t.Errorf("%s: sin rehacer nada mueve el foco", c.nombre)
		}
		caja.Objects = []fyne.CanvasObject{NuevaEntrada(""), c.nuevo.(fyne.CanvasObject)}
		caja.Refresh()
		if !m.Devolver(caja.Objects) || CampoDe(w.Canvas().Focused()) != nuevo {
			t.Errorf("%s: el foco no pasa al nuevo", c.nombre)
			continue
		}
		w.Canvas().Focused().TypedRune('!')
		if nuevo.Texto() != c.quiero {
			t.Errorf("%s: queda %q", c.nombre, nuevo.Texto())
		}
	}
}

// TestPonerElCursorSeVe: la raya se pinta donde se pone.
func TestPonerElCursorSeVe(t *testing.T) {
	e := NuevaEntrada("")
	e.PonerTexto("Ana Prado")
	w := test.NewTempWindow(t, e)
	w.Resize(fyne.NewSize(200, 60))
	w.Canvas().Focus(e)
	e.PonerCursor(3)
	antes := w.Canvas().Capture()
	e.PonerCursor(9)
	if reflect.DeepEqual(w.Canvas().Capture(), antes) {
		t.Error("la raya sigue donde estaba")
	}
	e.PonerCursor(3)
	if !reflect.DeepEqual(w.Canvas().Capture(), antes) {
		t.Error("la raya no vuelve")
	}
}

// TestElFocoPasaAlWidgetRehecho: una pantalla que se rehace entera devuelve el foco al
// widget nuevo que ocupa el sitio del viejo. Por su nombre si sigue habiendo uno igual,
// aunque haya llegado otro delante; por su puesto entre los de su tipo si el nombre ha
// cambiado (una hora relativa que avanza); y no lo toca si el viejo sigue en la pantalla
// o si el foco no estaba en ella.
//
// Visto en ROJO a mano el 2026-12-22: sin el respaldo por puesto de `Devolver`, el caso
// del nombre cambiado deja el foco en el botón viejo.
func TestElFocoPasaAlWidgetRehecho(t *testing.T) {
	botones := func(nombres ...string) []fyne.CanvasObject {
		o := make([]fyne.CanvasObject, 0, len(nombres))
		for _, n := range nombres {
			o = append(o, NuevoBoton(n, func() {}))
		}
		return o
	}
	fuera := NuevoBoton("Fuera", func() {})
	caja := container.NewVBox(botones("Uno", "Dos", "Tres")...)
	ven := test.NewWindow(container.NewVBox(caja, fuera))
	t.Cleanup(ven.Close)
	c := ven.Canvas()

	rehacer := func(nuevos []fyne.CanvasObject) bool {
		var movido bool
		fyne.DoAndWait(func() {
			m := RecordarFoco(caja, caja.Objects)
			caja.Objects = nuevos
			caja.Refresh()
			movido = m.Devolver(caja.Objects)
		})
		return movido
	}
	enfocado := func() string {
		var s string
		fyne.DoAndWait(func() {
			if b, ok := c.Focused().(*Boton); ok {
				s = b.Texto
				if b == fuera {
					s = "fuera"
				}
				for i, o := range caja.Objects {
					if o == b {
						s += "@" + string(rune('0'+i))
					}
				}
			}
		})
		return s
	}

	fyne.DoAndWait(func() { c.Focus(caja.Objects[1].(*Boton)) })
	if !rehacer(botones("Cero", "Uno", "Dos", "Tres")) || enfocado() != "Dos@2" {
		t.Errorf("con uno nuevo delante, el foco está en %q y tenía que seguir en «Dos» (Dos@2)", enfocado())
	}
	if !rehacer(botones("Cero", "Uno", "Dos (hace 2 min)", "Tres")) || enfocado() != "Dos (hace 2 min)@2" {
		t.Errorf("con el nombre cambiado, el foco está en %q y tenía que ir al del mismo puesto", enfocado())
	}
	quedan := caja.Objects
	if rehacer(quedan) || enfocado() != "Dos (hace 2 min)@2" {
		t.Errorf("sin rehacer, Devolver ha movido el foco a %q", enfocado())
	}
	fyne.DoAndWait(func() { c.Focus(fuera) })
	if rehacer(botones("Uno")) || enfocado() != "fuera" {
		t.Errorf("con el foco fuera de la pantalla rehecha, Devolver lo ha movido a %q", enfocado())
	}
}
