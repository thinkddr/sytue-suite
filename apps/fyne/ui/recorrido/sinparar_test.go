// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package recorrido

import (
	"image/color"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
)

// rayado es un widget que rehace su raya en cada colocación, como hacen muchos de la suite; con
// `pide`, además refresca el fondo, que ya estaba puesto.
type rayado struct {
	widget.BaseWidget
	pide bool
}

func (r *rayado) CreateRenderer() fyne.WidgetRenderer {
	return &rayadoRenderer{r: r, fondo: canvas.NewRectangle(color.White)}
}

type rayadoRenderer struct {
	r     *rayado
	fondo *canvas.Rectangle
	raya  *canvas.Rectangle
}

func (x *rayadoRenderer) Destroy()           {}
func (x *rayadoRenderer) Refresh()           { x.Layout(x.r.Size()) }
func (x *rayadoRenderer) MinSize() fyne.Size { return fyne.NewSize(20, 20) }
func (x *rayadoRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{x.fondo, x.raya}
}

func (x *rayadoRenderer) Layout(t fyne.Size) {
	x.fondo.Resize(t)
	x.raya = canvas.NewRectangle(color.Black)
	x.raya.Resize(fyne.NewSize(t.Width, 1))
	if x.r.pide {
		x.fondo.Refresh()
	}
}

// TestSeVeLoQueSePintaSinParar: rehacer objetos al colocarse no es un bucle; pedir además otro
// fotograma, sí. Es el fallo de la regla de Docus en pequeño.
func TestSeVeLoQueSePintaSinParar(t *testing.T) {
	bueno, malo := &rayado{}, &rayado{pide: true}
	bueno.ExtendBaseWidget(bueno)
	malo.ExtendBaseWidget(malo)
	w := test.NewTempWindow(t, container.NewHBox(bueno))
	if got := SinParar(w.Canvas()); len(got) != 0 {
		t.Errorf("solo rehace su raya: %v", got)
	}
	w.SetContent(container.NewHBox(bueno, malo))
	if got := SinParar(w.Canvas()); len(got) != 1 {
		t.Errorf("rehace su raya y refresca el fondo: %v", got)
	}
	malo.Hide()
	if got := SinParar(w.Canvas()); len(got) != 0 {
		t.Errorf("escondido no se pinta: %v", got)
	}
}
