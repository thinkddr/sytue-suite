// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package diapos

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// TestLosDatosDelGraficoSeAlcanzanEnElTelefono: al insertar un gráfico, su panel deja sitio al
// cuerpo, y el cuerpo corre hasta la última celda con el aspecto y la tabla juntos.
//
// EN ROJO (deducido leyendo, sin ejecutar) con el tope de 176 y el aspecto fijo encima: sus
// dos filas de 44 y el pie llenaban el panel, y de la tabla no se veía ni una celda.
func TestLosDatosDelGraficoSeAlcanzanEnElTelefono(t *testing.T) {
	defer ui.TactilDePrueba(true)()
	e, _, w := montar(t, conGraficoYDiagrama)
	w.Resize(fyne.NewSize(360, 740))
	e.SeleccionarSolo("g")
	e.alternarAbajo(abajoGrafico)
	w.Canvas().Capture()
	panel := e.panel.(*fyne.Container)
	s, ok := panel.Objects[3].(*container.Scroll)
	if !ok {
		t.Fatalf("el cuerpo es %T: el aspecto no corre con la tabla", panel.Objects[3])
	}
	if s.Size().Height < 2*ui.SueloTactilBarra {
		t.Errorf("al cuerpo le quedan %v de alto", s.Size().Height)
	}
	campos := buscar[*ui.Entrada](s)
	if len(campos) != 7 {
		t.Fatalf("en el cuerpo hay %d campos y son el título y 6 celdas", len(campos))
	}
	for i, c := range campos {
		if c.Size().Height < ui.SueloTactilBarra {
			t.Errorf("el campo %d mide %v de alto", i, c.Size().Height)
		}
	}
	dr := fyne.CurrentApp().Driver()
	ultima := campos[6]
	fin := dr.AbsolutePositionForObject(ultima).Y - dr.AbsolutePositionForObject(s.Content).Y + ultima.Size().Height
	if fin > s.Content.Size().Height {
		t.Errorf("la última celda acaba en %v y el contenido que corre en %v", fin, s.Content.Size().Height)
	}
}

// TestLosPanelesDeAbajoLleganA44ConElDedo: los botones de los paneles y las filas del
// diagrama, sin que el pie ni la fila los recorten.
//
// EN ROJO (deducido leyendo, sin ejecutar) con `editor.LadoBotonFila` y `editor.AltoBotonPanel` a pelo: 24.
func TestLosPanelesDeAbajoLleganA44ConElDedo(t *testing.T) {
	defer ui.TactilDePrueba(true)()
	e, _, w := montar(t, conGraficoYDiagrama)
	w.Resize(fyne.NewSize(360, 740))
	for id, abajo := range map[string]string{"g": abajoGrafico, "d": abajoSmart} {
		e.SeleccionarSolo(id)
		e.alternarAbajo(abajo)
		w.Canvas().Capture()
		botones := buscar[*editor.BotonPanel](e.panel)
		if len(botones) == 0 {
			t.Fatalf("%s: el panel no tiene botones", abajo)
		}
		for _, b := range botones {
			if s := b.Size(); s.Width < ui.SueloTactilBarra || s.Height < ui.SueloTactilBarra {
				t.Errorf("%s: «%s» mide %v", abajo, b.AccessibilityLabel(), s)
			}
			if p := b.Position(); p.X < 0 || p.X+b.Size().Width > 360 || p.Y < 0 {
				t.Errorf("%s: «%s» está en %v", abajo, b.AccessibilityLabel(), p)
			}
		}
	}
	for _, o := range []fyne.CanvasObject{nuevaOpcionMedio("Vídeo", nil), nuevaCasillaMedio("Bucle", false, func(bool) {})} {
		if h := o.MinSize().Height; h < ui.SueloTactilBarra {
			t.Errorf("%T mide %v de alto", o, h)
		}
	}
}
