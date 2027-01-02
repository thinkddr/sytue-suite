// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calendario

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// En una tableta de pie y en un plegable abierto la barra se parte en filas y se ve entera; en
// un teléfono, de pie o tumbado, es la tira de siempre, que allí el alto no sobra.
func TestLaBarraDelCalendarioSePartePorLoQueHay(t *testing.T) {
	for _, c := range []struct {
		hueco fyne.Size
		tira  bool
	}{
		{fyne.NewSize(402, 700), true},
		{fyne.NewSize(750, 330), true},
		{fyne.NewSize(574, 1090), false}, // iPad de 11 de pie, con el menú al lado
		{fyne.NewSize(607, 579), false},  // iPhone Duo abierto
		{fyne.NewSize(1000, 700), false},
	} {
		izquierda := []fyne.CanvasObject{ui.NuevoBoton("Hoy", nil), ui.NuevoBoton("Anterior", nil), ui.NuevoBoton("Siguiente", nil)}
		derecha := []fyne.CanvasObject{ui.NuevoBoton("Buscar eventos", nil), ui.NuevoBoton("Semana laboral", nil), ui.NuevoBoton("Nuevo evento", nil)}
		cab := NuevaCabeceraVista("21 – 27 de septiembre de 2026", izquierda, derecha)
		vista := ui.NuevoFondoAlPie("surface")
		w := test.NewTempWindow(t, container.New(&bajoCabecera{c: cab}, cab, vista))
		w.SetPadded(false)
		w.Resize(c.hueco)
		if cab.enTira(c.hueco.Width) != c.tira {
			t.Errorf("con %v, en tira=%v", c.hueco, !c.tira)
		}
		if cab.Size().Height != cab.AltoPara(c.hueco.Width) || vista.Position().Y != cab.Size().Height {
			t.Errorf("con %v la barra mide %v y la vista empieza en %v", c.hueco, cab.Size(), vista.Position())
		}
		if c.tira {
			continue
		}
		for _, b := range derecha {
			pos := fyne.CurrentApp().Driver().AbsolutePositionForObject(b)
			if fin := pos.X + b.Size().Width; pos.X < 0 || fin > c.hueco.Width {
				t.Errorf("con %v, %q acaba en %v", c.hueco, b.(*ui.Boton).AccessibilityLabel(), fin)
			}
		}
	}
}

// Una frase larga centrada se reparte en su ancho en vez de salirse por la derecha.
func TestUnaFraseCentradaNoSeSale(t *testing.T) {
	par := ui.NuevoParrafo("No hay ningún evento que coincida con lo que buscas en ninguno de tus calendarios",
		tema.TextoSM, ui.Normal, "text-muted", tema.Claro)
	c := &centrado{Y: 20}
	objs := []fyne.CanvasObject{par}
	alto := c.AltoCon(objs, 220)
	c.Layout(objs, fyne.NewSize(220, alto))
	if par.Position().X < 0 || par.Position().X+par.Size().Width > 220 || par.Size().Height+40 > alto+0.5 || par.Size().Height < 2*tema.TextoSM.Linea {
		t.Errorf("en 220×%v está en %v y mide %v", alto, par.Position(), par.Size())
	}
}

// loDelMes es el mes que se desplaza; detrás va su papel, que sigue hasta el pie de la pantalla.
func loDelMes(vista fyne.CanvasObject) *container.ThemeOverride {
	return vista.(*fyne.Container).Objects[1].(*container.ThemeOverride)
}

// En un teléfono tumbado el mes no cabe entero: bajo la barra de inicio sigue su papel.
func TestElPapelDelMesLlegaAlPie(t *testing.T) {
	defer ui.TactilDePrueba(true)()
	defer ui.PieDePrueba(20)()
	p := pantallaDeMuestra(t)
	w := test.NewTempWindow(t, p.vista())
	w.SetPadded(false)
	w.Resize(fyne.NewSize(750, 280))
	papel := p.vista().(*fyne.Container).Objects[0].(fyne.Widget)
	if fin := test.WidgetRenderer(papel).Objects()[0].Size().Height; fin != 280+20 {
		t.Errorf("el papel acaba en %v", fin)
	}
}
