// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package recorrido

import (
	"image/color"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/mobile"
	"fyne.io/fyne/v2/test"
)

func TestLosDispositivosSonLosQueDicen(t *testing.T) {
	vistos := map[string]bool{}
	for _, d := range Dispositivos {
		if vistos[d.Nombre] {
			t.Errorf("%s está dos veces", d.Nombre)
		}
		vistos[d.Nombre] = true
		w := test.NewTempWindow(t, canvas.NewRectangle(color.White))
		w.SetPadded(false)
		PonerDispositivo(w, d)
		pos, util := w.Canvas().InteractiveArea()
		if w.Canvas().Size() != d.Tam || util != d.Util() || pos != fyne.NewPos(d.Izquierda, d.Arriba) {
			t.Errorf("%s: %v, y útil %v en %v", d.Nombre, w.Canvas().Size(), util, pos)
		}
	}
}

// Costuras ve la franja de otro color, y no se queja de lo que no lo es.
func TestLasCosturasSeVen(t *testing.T) {
	gris, tinte := color.NRGBA{R: 200, G: 200, B: 200, A: 255}, color.NRGBA{A: 12}
	duo := Dispositivo{Tam: fyne.NewSize(400, 300), Derecha: 84}
	pie := Dispositivo{Tam: fyne.NewSize(400, 300), Abajo: 34}
	for _, c := range []struct {
		nombre string
		d      Dispositivo
		sangra bool
		o      func() fyne.CanvasObject
		fallos int
	}{
		{"cortada en la cámara", duo, false, func() fyne.CanvasObject { return canvas.NewRectangle(gris) }, 1},
		{"sigue bajo la cámara", duo, true, func() fyne.CanvasObject { return canvas.NewRectangle(gris) }, 0},
		{"cortada en la barra de inicio", pie, true, func() fyne.CanvasObject { return canvas.NewRectangle(gris) }, 1},
		{"con un tinte encima", duo, true, func() fyne.CanvasObject {
			return container.NewStack(canvas.NewRectangle(gris), canvas.NewRectangle(tinte))
		}, 0},
		{"un botón pequeño al borde", duo, true, func() fyne.CanvasObject {
			b := canvas.NewRectangle(color.Black)
			b.Resize(fyne.NewSize(20, 20))
			b.Move(fyne.NewPos(296, 100))
			return container.NewStack(canvas.NewRectangle(gris), container.NewWithoutLayout(b))
		}, 0},
		{"esquina redondeada que no sangra bajo la cámara", duo, true, func() fyne.CanvasObject {
			r := canvas.NewRectangle(gris)
			r.CornerRadius = 12
			r.Resize(fyne.NewSize(100, 300))
			r.Move(fyne.NewPos(216, 0))
			return container.NewWithoutLayout(r)
		}, 1},
		{"degradado en la franja recurre a Capture", duo, false, func() fyne.CanvasObject {
			g := canvas.NewHorizontalGradient(gris, color.Black)
			g.Resize(fyne.NewSize(400, 300))
			return container.NewWithoutLayout(g)
		}, 1},
	} {
		w := test.NewTempWindow(t, c.o())
		w.SetPadded(false)
		w.Canvas().(mobile.EdgeBleedCanvas).SetEdgeBleed(c.sangra)
		PonerDispositivo(w, c.d)
		if f := Costuras(w.Canvas()); len(f) != c.fallos {
			t.Errorf("%s: %q", c.nombre, f)
		}
	}
}
