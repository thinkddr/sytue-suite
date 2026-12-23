// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
)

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
