// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package editor

import (
	"image/color"
	"slices"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
)

// TestLosColoresRecientes: los de fuera de la paleta se recuerdan, seis y el último delante, y
// salen debajo de ella; los suyos no.
func TestLosColoresRecientes(t *testing.T) {
	coloresSueltos = nil
	t.Cleanup(func() { coloresSueltos = nil })
	for _, c := range []string{"#000001", "#000002", "#000003", "#000004", "#000005", "#000006", "#000007", "#000003"} {
		recordarColor(c)
	}
	quiere := []string{"#000003", "#000007", "#000006", "#000005", "#000004", "#000002"}
	if r := ColoresRecientes(); !slices.Equal(r, quiere) {
		t.Fatalf("recientes %v, y van %v", r, quiere)
	}
	var elegido string
	m := NuevaMuestraCinta(&Contexto{}, iconos.EdNinguno, "Relleno", "", nil, func(c string) { elegido = c })
	w := test.NewTempWindow(t, container.NewWithoutLayout(m))
	w.Resize(fyne.NewSize(400, 400))
	m.Resize(MedidaBotonCinta())
	test.Tap(m)
	if m.recientes == nil || len(m.recientes.celdas) != 6 {
		t.Fatal("los recientes no salen debajo de la paleta")
	}
	test.Tap(m.recientes.celdas[2].(*celdaPaleta))
	if elegido != "#000006" || ColoresRecientes()[0] != "#000006" {
		t.Errorf("elegido %q, recientes %v", elegido, ColoresRecientes())
	}
	test.Tap(m)
	test.Tap(m.paleta.celdas[4].(*celdaPaleta))
	if elegido != PaletaContenido[4] || ColoresRecientes()[0] != "#000006" {
		t.Errorf("uno de la paleta (%q) se ha colado en los recientes: %v", elegido, ColoresRecientes())
	}
}

// TestElCuentagotasCogeElColorDeLaVentana: pulsa donde hay un color y lo pone; con Escape, nada.
func TestElCuentagotasCogeElColorDeLaVentana(t *testing.T) {
	coloresSueltos = nil
	t.Cleanup(func() { coloresSueltos = nil })
	var elegidos []string
	m := NuevaMuestraCinta(&Contexto{}, iconos.EdNinguno, "Relleno", "", nil, func(c string) { elegidos = append(elegidos, c) })
	mancha := canvas.NewRectangle(color.NRGBA{R: 0xA1, G: 0xB2, B: 0xC3, A: 0xFF})
	w := test.NewTempWindow(t, container.NewWithoutLayout(mancha, m))
	w.SetPadded(false)
	w.Resize(fyne.NewSize(400, 400))
	m.Resize(MedidaBotonCinta())
	mancha.Move(fyne.NewPos(300, 300))
	mancha.Resize(fyne.NewSize(50, 50))
	mirar := func() *mirilla {
		t.Helper()
		test.Tap(m)
		test.Tap(m.gotas)
		g, ok := w.Canvas().Focused().(*mirilla)
		if !ok || w.Canvas().Overlays().Top() == nil {
			t.Fatal("el cuentagotas no ha puesto su mirilla, o no tiene el teclado")
		}
		return g
	}
	mirar().TypedKey(&fyne.KeyEvent{Name: fyne.KeyEscape})
	if len(elegidos) != 0 || w.Canvas().Overlays().Top() != nil {
		t.Fatalf("Escape tenía que quitarla sin elegir: %v", elegidos)
	}
	mirar()
	w.Canvas().Unfocus()
	w.Canvas().OnTypedKey()(&fyne.KeyEvent{Name: fyne.KeyEscape})
	if len(elegidos) != 0 || w.Canvas().Overlays().Top() != nil {
		t.Fatalf("Escape sin foco tenía que quitarla sin elegir: %v", elegidos)
	}
	en := fyne.NewPos(320, 330)
	mirar().Tapped(&fyne.PointEvent{Position: en, AbsolutePosition: en})
	if !slices.Equal(elegidos, []string{"#A1B2C3"}) || m.Color != "#A1B2C3" || w.Canvas().Overlays().Top() != nil {
		t.Errorf("elegidos %v, actual %q", elegidos, m.Color)
	}
}
