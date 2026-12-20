// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// TestLaCintaLlevaSalidaYCajonComoLaWeb: con un PDF abierto no hay BarraMovil extra ni
// título del fichero en la cinta; la salida `<` va siempre en la fila de pestañas y el
// botón `☰` del panel lateral solo por debajo de Estrecho (1024 px), como en PdfApp.tsx
// y Barra.tsx.
func TestLaCintaLlevaSalidaYCajonComoLaWeb(t *testing.T) {
	p, w := documentoDeRecorrido(t)
	tr, err := i18n.New("es", i18n.Common())
	if err != nil {
		t.Fatal(err)
	}
	barra, restaurar := ui.BarraSuiteDePrueba(tr, iconos.PDF)
	defer restaurar()
	w.SetContent(barra.Montar(p.Objeto()))
	donde := fyne.CurrentApp().Driver().AbsolutePositionForObject

	contar := func(raiz fyne.CanvasObject, rotulo string) int {
		n := 0
		var ver func(fyne.CanvasObject)
		ver = func(o fyne.CanvasObject) {
			if o == nil || !o.Visible() {
				return
			}
			if b, ok := o.(*ui.BotonIcono); ok && b.Rotulo == rotulo {
				n++
			}
			switch x := o.(type) {
			case *fyne.Container:
				for _, c := range x.Objects {
					ver(c)
				}
			case fyne.Widget:
				for _, c := range test.WidgetRenderer(x).Objects() {
					ver(c)
				}
			}
		}
		ver(raiz)
		return n
	}

	w.Resize(fyne.NewSize(1280, 800))
	fyne.DoAndWait(func() {})
	var titulo *ui.Rotulo
	todos(w.Content(), func(o fyne.CanvasObject) {
		if r, ok := o.(*ui.Rotulo); ok && r.Texto == "a.pdf" {
			titulo = r
		}
	})
	if titulo != nil {
		t.Error("en escritorio la cinta no debe pintar el nombre del documento")
	}
	if got := contar(p.marco, p.t("pdf.back")); got != 1 {
		t.Errorf("a 1280 la cinta tiene %d botones de salida; quiero 1", got)
	}
	if got := contar(p.marco, p.t("pdf.panel.title")); got != 0 {
		t.Errorf("a 1280 el botón del cajón debe estar oculto (lg:hidden), veo %d", got)
	}

	defer ui.TactilDePrueba(true)()
	w.Resize(fyne.NewSize(390, 844))
	fyne.DoAndWait(func() {})
	fyne.DoAndWait(func() {})
	if y := donde(p.marco).Y; y != ui.AltoBarraSuite() {
		t.Errorf("la cinta empieza en y=%v; quiero justo bajo la barra de la suite (%v), sin BarraMovil extra", y, ui.AltoBarraSuite())
	}
	if got := contar(p.marco, p.t("pdf.back")); got != 1 {
		t.Errorf("a 390 la cinta tiene %d botones de salida; quiero 1", got)
	}
	if got := contar(p.marco, p.t("pdf.panel.title")); got != 1 {
		t.Errorf("a 390 la cinta tiene %d botones del cajón; quiero 1", got)
	}
	// Al abrir el panel en estrecho, sube como superposición a pantalla completa.
	p.PanelAbierto = true
	p.Recomponer()
	fyne.DoAndWait(func() {})
	top := w.Canvas().Overlays().Top()
	if top == nil {
		t.Fatal("a 390 el panel abierto no monta su superposición en el lienzo")
	}
	if pos := donde(top); pos.Y != 0 {
		t.Errorf("la superposición del panel empieza en y=%v; quiero 0 (toda la pantalla)", pos.Y)
	}
}

// TestAlAbrirLasHojasMidenSuZoom: dentro del armazón, el documento recién abierto pinta
// sus hojas a la medida del zoom al ancho. El desplazador se colocaba antes de calcular
// ese zoom y, sin otra pasada, las hojas se quedaban a la del zoom 1 (100×162 en un
// hueco de 1000), arrimadas a la derecha.
func TestAlAbrirLasHojasMidenSuZoom(t *testing.T) {
	p, _ := documentoDeRecorrido(t)
	pag := p.Contenido.Paginas[0]
	if got, quiero := p.hojas[0].Size().Width, float32(pag.Ancho*p.Zoom); p.Zoom <= 1 || got < quiero-1 || got > quiero+1 {
		t.Errorf("al %.2f la primera hoja mide %v de ancho; quiero %v", p.Zoom, got, quiero)
	}
}
