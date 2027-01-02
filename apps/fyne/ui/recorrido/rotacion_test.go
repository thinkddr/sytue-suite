// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package recorrido

import (
	"image/color"
	"strings"
	"sync"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
)

func TestLaRotacionRestauraElFixtureAntesDelRecorrido(t *testing.T) {
	a := test.NewApp()
	t.Cleanup(a.Quit)
	w := test.NewTempWindow(t, container.NewCenter(widget.NewButton("Acción", nil)))
	w.SetPadded(false)
	w.Resize(fyne.NewSize(900, 600))
	tactil := false
	cambiar := func(valor bool) func() {
		previo := tactil
		tactil = valor
		return func() { tactil = previo }
	}
	ComprobarRotacion(t, w, "fixture", cambiar, false)
	if tactil || w.Canvas().Size() != fyne.NewSize(900, 600) {
		t.Fatal("la rotación cambió el modo táctil o la ventana del recorrido")
	}
}

func TestLaRotacionPreparaLosDatosTrasCambiarElTamano(t *testing.T) {
	a := test.NewApp()
	t.Cleanup(a.Quit)
	b := widget.NewButton("Acción al pie", nil)
	w := test.NewTempWindow(t, container.NewWithoutLayout(b))
	w.SetPadded(false)
	w.Resize(fyne.NewSize(900, 600))
	b.Move(fyne.NewPos(1000, 1000)) // Sin preparar, la geometría tiene que rechazarlo.
	cambiar := func(bool) func() { return func() {} }
	ComprobarRotacion(t, w, "datos", cambiar, false, func() {
		_, tam := w.Canvas().InteractiveArea()
		b.Resize(fyne.NewSize(32, 32))
		b.Move(fyne.NewPos(tam.Width-32, tam.Height-32))
	})
}

// rehaceTarde pone su botón donde cabe un rato después de cambiar de tamaño, como las apps que
// rehacen la pantalla con `go fyne.Do(…)` al cruzar un corte.
type rehaceTarde struct {
	b       *widget.Button
	tam     fyne.Size
	rutinas sync.WaitGroup
}

func (r *rehaceTarde) MinSize([]fyne.CanvasObject) fyne.Size { return fyne.Size{} }

func (r *rehaceTarde) Layout(_ []fyne.CanvasObject, t fyne.Size) {
	if t == r.tam {
		return
	}
	r.tam = t
	r.b.Resize(fyne.NewSize(32, 32))
	r.b.Move(fyne.NewPos(t.Width+100, 0))
	r.rutinas.Go(func() {
		time.Sleep(15 * time.Millisecond)
		fyne.Do(func() { r.b.Move(fyne.NewPos(r.tam.Width-32, r.tam.Height-32)) })
	})
}

// VISTO EN ROJO: con la máquina cargada, el recorrido de Cast medía las dos columnas de escritorio
// en 448 de ancho, antes de que la app rehiciera la pantalla.
func TestLaRotacionEsperaALaPantallaRehecha(t *testing.T) {
	a := test.NewApp()
	t.Cleanup(a.Quit)
	r := &rehaceTarde{b: widget.NewButton("Acción", nil)}
	t.Cleanup(r.rutinas.Wait)
	w := test.NewTempWindow(t, container.New(r, r.b))
	w.SetPadded(false)
	w.Resize(fyne.NewSize(900, 600))
	ComprobarRotacion(t, w, "tardía", func(bool) func() { return func() {} }, false)
}

// VISTO EN ROJO (2026-12-30): en el CI, medir una vez el iPad de 13 pulgadas pasaba del plazo, y se
// daba por mala la pantalla a medio rehacer sin volver a mirarla.
func TestMedirDespacioNoGastaElPlazo(t *testing.T) {
	a := test.NewApp()
	t.Cleanup(a.Quit)
	veces := 0
	_, fallos := asentada(func() (int, []string) {
		veces++
		if veces > 1 {
			return 1, nil
		}
		time.Sleep(plazoAsentar + time.Millisecond)
		return 1, []string{"a medio rehacer"}
	})
	if len(fallos) != 0 {
		t.Fatalf("no se ha vuelto a medir: %v", fallos)
	}
}

func TestLaRotacionNoPerdonaLoQueNoSeArregla(t *testing.T) {
	a := test.NewApp()
	t.Cleanup(a.Quit)
	r := canvas.NewRectangle(color.NRGBA{A: 255})
	w := test.NewTempWindow(t, container.NewWithoutLayout(container.NewWithoutLayout(r)))
	r.Resize(fyne.NewSize(-2, 14))
	_, fallos := asentada(func() (int, []string) { return geometriaRotacion(w.Canvas()) })
	if len(fallos) != 1 || !strings.Contains(fallos[0], "geometría inválida") {
		t.Fatalf("un ancho negativo que no se va pasa por bueno: %v", fallos)
	}
	if strings.Count(fallos[0], " › ") < 2 {
		t.Errorf("el fallo no dice de quién cuelga: %s", fallos[0])
	}
}

func TestLaRotacionDetectaControlesFueraDelViewport(t *testing.T) {
	a := test.NewApp()
	t.Cleanup(a.Quit)
	b := widget.NewButton("Acción", nil)
	w := test.NewTempWindow(t, container.NewWithoutLayout(b))
	w.SetPadded(false)
	w.Resize(fyne.NewSize(100, 100))
	b.Resize(fyne.NewSize(40, 40))
	b.Move(fyne.NewPos(90, 10))
	_, fallos := geometriaRotacion(w.Canvas())
	if !strings.Contains(strings.Join(fallos, " "), "fuera del viewport") {
		t.Fatal("el guardián acepta un mando fuera del viewport")
	}
	b.Move(fyne.NewPos(10, 10))
	if _, fallos := geometriaRotacion(w.Canvas()); len(fallos) != 0 {
		t.Fatalf("rechaza un mando que cabe: %v", fallos)
	}
}

func TestLaRotacionNoConfundeContenidoDesplazableConOverflow(t *testing.T) {
	a := test.NewApp()
	t.Cleanup(a.Quit)
	for _, propio := range []bool{false, true} {
		b := widget.NewButton("Acción al final", nil)
		fondo := canvas.NewRectangle(color.NRGBA{})
		fondo.SetMinSize(fyne.NewSize(80, 500))
		contenido := container.NewWithoutLayout(fondo, b)
		b.Resize(fyne.NewSize(60, 40))
		b.Move(fyne.NewPos(10, 450))
		scroll := container.NewVScroll(contenido)
		var viewport fyne.CanvasObject = scroll
		if propio {
			v := &viewportDeRotacion{contenido: contenido}
			v.ExtendBaseWidget(v)
			viewport = v
		}
		w := test.NewTempWindow(t, viewport)
		w.SetPadded(false)
		w.Resize(fyne.NewSize(100, 100))
		if !propio {
			scroll.ScrollToBottom()
		}
		if mandos, fallos := geometriaRotacion(w.Canvas()); mandos == 0 || len(fallos) != 0 {
			t.Fatalf("desplazador propio=%v: rechaza contenido recortado: mandos=%d, fallos=%v", propio, mandos, fallos)
		}
	}
}

// Como ui.DesplazaLado: Scrollable propio que el pintor recorta a su viewport.
type viewportDeRotacion struct {
	widget.BaseWidget
	contenido fyne.CanvasObject
}

func (v *viewportDeRotacion) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(v.contenido)
}

func (*viewportDeRotacion) Scrolled(*fyne.ScrollEvent) {}
