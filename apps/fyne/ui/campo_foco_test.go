// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

import (
	"slices"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"
)

// TestElTabuladorParaUnaVezEnCadaCampo: el campo y su editor de dentro son dos objetos que
// admiten el foco, y se tabulaba dos veces por cada uno en toda la suite. Uno inerte se salta,
// y de uno de varias líneas también se sale.
func TestElTabuladorParaUnaVezEnCadaCampo(t *testing.T) {
	a, b, muerto, d := NuevaEntrada("a"), NuevaEntrada("b"), NuevaEntrada("no"), NuevaAreaTexto("d")
	muerto.Inerte(true)
	w := test.NewWindow(container.NewVBox(a, b, muerto, d))
	defer w.Close()
	c := w.Canvas()
	campos := map[string]*Entrada{"a": a, "b": b, "no": muerto, "d": &d.Entrada}
	donde := func() string {
		for n, e := range campos {
			if e.Enfocado() {
				if CampoDe(c.Focused()) != e {
					t.Errorf("el foco del lienzo no es el del campo %s", n)
				}
				return n
			}
		}
		return ""
	}
	recorre := func(paso func()) (out []string) {
		for range 4 {
			if f, ok := c.Focused().(fyne.Tabbable); ok && f.AcceptsTab() {
				t.Fatalf("%s se queda con el tabulador", donde())
			}
			paso()
			out = append(out, donde())
		}
		return out
	}
	if got := recorre(c.FocusNext); !slices.Equal(got, []string{"a", "b", "d", "a"}) {
		t.Errorf("con Tab va por %q", got)
	}
	if got := recorre(c.FocusPrevious); !slices.Equal(got, []string{"d", "b", "a", "d"}) {
		t.Errorf("con Mayús+Tab va por %q", got)
	}
	c.Focus(b)
	c.Focused().TypedRune('x')
	if donde() != "b" || b.Texto() != "x" {
		t.Errorf("Focus(campo) deja el foco en %q y se escribe %q", donde(), b.Texto())
	}
	// Con el foco en el editor de dentro, que es donde lo deja el ratón, es igual.
	for _, e := range []*Entrada{b, &d.Entrada} {
		c.Focus(e.editor)
		if donde() == "" || c.Focused() != fyne.Focusable(e.editor) {
			t.Fatalf("el foco no está en el editor: %q", donde())
		}
		recorre(c.FocusNext)
	}
	c.Focus(b.editor)
	c.FocusPrevious()
	if donde() != "a" {
		t.Errorf("con Mayús+Tab, de b pasa a %q", donde())
	}
	c.Unfocus()
	if donde() != "" {
		t.Errorf("al quitar el foco sigue en %q", donde())
	}
}

// TestPulsarEnElMargenNoSaleDelCampo: al apretar fuera de la línea de texto Fyne quita el
// foco, y al soltar lo devuelve. Quien se cierra al perderlo se cerraba.
func TestPulsarEnElMargenNoSaleDelCampo(t *testing.T) {
	e, otro := NuevaEntrada(""), NuevaEntrada("")
	var avisos []bool
	e.AlEnfocar = func(tiene bool) { avisos = append(avisos, tiene) }
	w := test.NewWindow(container.NewVBox(e, otro))
	defer w.Close()
	c := w.Canvas()
	// Lo que hace el driver de escritorio, en su orden.
	apretar := func(b desktop.MouseButton) {
		e.MouseIn(nil)
		e.MouseDown(&desktop.MouseEvent{Button: b})
		c.Unfocus()
	}
	c.Focus(e)
	apretar(desktop.MouseButtonPrimary)
	e.MouseUp(nil)
	c.Unfocus()
	e.Tapped(&fyne.PointEvent{Position: fyne.NewPos(60, 2)})
	if !slices.Equal(avisos, []bool{true}) || CampoDe(c.Focused()) != e {
		t.Errorf("pulsar en el margen avisa %v", avisos)
	}
	// En la letra tampoco: el foco pasa del campo a su editor.
	c.Focus(otro)
	c.Focus(e)
	avisos = nil
	e.editor.MouseDown(&desktop.MouseEvent{Button: desktop.MouseButtonPrimary})
	if len(avisos) != 0 || c.Focused() != fyne.Focusable(e.editor) {
		t.Errorf("pulsar en la letra avisa %v y deja el foco en %T", avisos, c.Focused())
	}
	// Ni con el dedo, que no aprieta antes, ni con el botón derecho en la letra.
	for nombre, pulsa := range map[string]func(){
		"el dedo": func() { e.Tapped(&fyne.PointEvent{Position: fyne.NewPos(60, 2)}) },
		"el menú": func() { e.editor.TappedSecondary(&fyne.PointEvent{}) },
	} {
		c.Focus(otro)
		c.Focus(e)
		avisos = nil
		pulsa()
		if len(avisos) != 0 || !e.Enfocado() {
			t.Errorf("%s avisa %v", nombre, avisos)
		}
		for o := c.Overlays().Top(); o != nil; o = c.Overlays().Top() {
			c.Overlays().Remove(o)
		}
	}
	c.Focus(e)
	avisos = []bool{true}
	// Soltar fuera sí es salir.
	apretar(desktop.MouseButtonPrimary)
	e.MouseOut()
	if !slices.Equal(avisos, []bool{true, false}) || e.Enfocado() {
		t.Errorf("soltar fuera avisa %v", avisos)
	}
	c.Focus(e)
	apretar(desktop.MouseButtonSecondary)
	if e.Enfocado() {
		t.Error("el botón derecho deja el campo como si se escribiera en él")
	}
	// Y sin estar en él, pulsarlo es entrar.
	avisos = nil
	apretar(desktop.MouseButtonPrimary)
	e.Tapped(&fyne.PointEvent{Position: fyne.NewPos(60, 2)})
	c.Focus(otro)
	if !slices.Equal(avisos, []bool{true, false}) {
		t.Errorf("entrar y pasar a otro avisa %v", avisos)
	}
}
