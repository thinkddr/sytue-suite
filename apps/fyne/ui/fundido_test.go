// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
)

// TestCerrarAMediaEntradaNoCierraLaApp: un panel que se cierra antes de que acabe su
// animación de entrada. El fotograma que faltaba recolocaba la capa ya cerrada, y la lista
// de un selector en un teléfono leía un Flotante nil: la app se cerraba (informe de un
// iPhone con la v4.2.5). Además, el panel tiene que quedar a la vista para la vez siguiente
// y la animación vieja no puede tocar la nueva.
//
// VISTO EN ROJO con el código de antes: el mismo `nil pointer dereference` de aquel informe,
// en Selector.Alternar.func2.
func TestCerrarAMediaEntradaNoCierraLaApp(t *testing.T) {
	tactilAntes, arrancarAntes := tactilDePrueba, arrancarFundido
	tactil := true
	tactilDePrueba = &tactil
	var enMarcha []*fyne.Animation
	arrancarFundido = func(a *fyne.Animation) { enMarcha = append(enMarcha, a) }
	t.Cleanup(func() { tactilDePrueba, arrancarFundido = tactilAntes, arrancarAntes })

	s := NuevoSelector([]string{"Uno", "Dos", "Tres"}, nil)
	menu := NuevoMenu(NuevoElementoMenu("Uno", iconos.ChevronAbajo, nil), NuevoElementoMenu("Dos", iconos.ChevronAbajo, nil))
	dialogo := NuevoDialogo("Reglas", cuerpoDe(60))
	var popover *Emergente
	w := test.NewTempWindow(t, container.NewWithoutLayout(s))
	w.Resize(fyne.NewSize(390, 700))
	s.Resize(MedidaSelector(CampoMD, 200))
	c := w.Canvas()

	for _, p := range []struct {
		nombre         string
		abrir, cerrar  func()
		seVuelveAAbrir bool
	}{
		{"la lista de un selector, al elegir", s.Alternar, s.Alternar, true},
		{"la lista de un selector, al perder el foco", s.Alternar, s.FocusLost, true},
		{"la lista de un selector, por el velo", s.Alternar, func() { c.Overlays().Top().(*capa).Descartar() }, true},
		{"un menú", func() { menu.Mostrar(s) }, menu.Cerrar, true},
		{"un diálogo", func() { dialogo.Mostrar(c) }, dialogo.Cerrar, true},
		{"un popover", func() { popover = MostrarPopover(s, cuerpoDe(60)) }, func() { popover.Cerrar() }, false},
	} {
		t.Run(p.nombre, func(t *testing.T) {
			enMarcha = nil
			p.abrir()
			if len(enMarcha) != 1 {
				t.Fatalf("la entrada ha arrancado %d animaciones, quiero 1", len(enMarcha))
			}
			cp := c.Overlays().Top().(*capa)
			enMarcha[0].Tick(0.4)
			if cp.panel.Visible() {
				t.Fatal("a media entrada se ve ya el panel de verdad: la prueba no prueba nada")
			}
			p.cerrar()
			if c.Overlays().Top() != nil {
				t.Fatal("no se ha cerrado")
			}
			enMarcha[0].Tick(1) // el fotograma que quedaba en camino
			if !cp.panel.Visible() || cp.fundido != nil {
				t.Error("cerrado a media entrada, el panel se queda escondido o la imagen puesta")
			}
			if !p.seVuelveAAbrir {
				return
			}
			p.abrir()
			p.cerrar()
			p.abrir()
			nueva := c.Overlays().Top().(*capa)
			enMarcha[len(enMarcha)-2].Tick(1)
			if nueva.fundido.objeto() == nil || nueva.panel.Visible() {
				t.Error("la animación de la vez anterior ha acabado con la de esta")
			}
			enMarcha[len(enMarcha)-1].Tick(1)
			if nueva.fundido.objeto() != nil || !nueva.panel.Visible() {
				t.Error("al volver a abrirlo no acaba de entrar")
			}
			p.cerrar()
		})
	}
}
