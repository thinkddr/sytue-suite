// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package recorrido

import (
	"image/color"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
)

// luz es un widget que se enciende: `Activa` es lo que dice y el cuadro, lo que se ve.
type luz struct {
	widget.BaseWidget
	Activa bool
}

func nuevaLuz() *luz { l := &luz{}; l.ExtendBaseWidget(l); return l }

func (l *luz) Tapped(*fyne.PointEvent) { l.Activa = !l.Activa }
func (l *luz) MinSize() fyne.Size      { return fyne.NewSize(40, 40) }

func (l *luz) CreateRenderer() fyne.WidgetRenderer {
	c := canvas.NewRectangle(color.White)
	return &luzRenderer{WidgetRenderer: widget.NewSimpleRenderer(c), l: l, c: c}
}

type luzRenderer struct {
	fyne.WidgetRenderer
	l *luz
	c *canvas.Rectangle
}

func (r *luzRenderer) Refresh() {
	r.c.FillColor = color.White
	if r.l.Activa {
		r.c.FillColor = color.Black
	}
	r.c.Refresh()
}

// TestSeVeLoQueCambiaSinRepintarse: es el fallo de los filtros de Mail en pequeño.
func TestSeVeLoQueCambiaSinRepintarse(t *testing.T) {
	a, b := nuevaLuz(), nuevaLuz()
	w := test.NewTempWindow(t, container.NewHBox(a, b))
	w.Resize(fyne.NewSize(200, 100))
	if got := SinRepintar(w.Canvas()); len(got) != 0 {
		t.Fatalf("recién montado: %v", got)
	}
	test.Tap(b)
	if got := SinRepintar(w.Canvas()); len(got) != 1 || !strings.Contains(got[0], "luz") {
		t.Errorf("encendida sin repintar: %v", got)
	}
	if got := SinRepintar(w.Canvas()); len(got) != 0 {
		t.Errorf("ya repintada: %v", got)
	}
}

// TestSeVeElPulsableTapado: uno encima de otro se lleva el toque; uno dentro de otro, no.
func TestSeVeElPulsableTapado(t *testing.T) {
	debajo, encima := nuevaLuz(), nuevaLuz()
	pila := container.NewStack(debajo, encima)
	w := test.NewTempWindow(t, pila)
	if got := Tapados(w.Canvas()); len(got) != 1 {
		t.Errorf("uno encima de otro: %v", got)
	}
	encima.Resize(fyne.NewSize(10, 40)) // asoman 30: se pulsa ahí
	if got := Tapados(w.Canvas()); len(got) != 0 {
		t.Errorf("debajo asoma: %v", got)
	}
	encima.Hide()
	if got := Tapados(w.Canvas()); len(got) != 0 {
		t.Errorf("sin nada encima: %v", got)
	}
}

// TestElFondoNoCargaConLoDeEncima: lo que cambia se le apunta a quien lo pinta, no al fondo
// que ocupa toda la ventana ni a una capa transparente que va delante.
func TestElFondoNoCargaConLoDeEncima(t *testing.T) {
	fondo, l, delante := widget.NewCard("", "", nil), nuevaLuz(), nuevaLuz()
	w := test.NewTempWindow(t, container.NewStack(fondo, container.NewHBox(l), container.NewVBox(delante)))
	w.Resize(fyne.NewSize(200, 100))
	delante.Hide()
	SinRepintar(w.Canvas())
	test.Tap(l)
	if got := SinRepintar(w.Canvas()); len(got) != 1 || !strings.Contains(got[0], "luz") {
		t.Errorf("con un fondo detrás: %v", got)
	}
}
