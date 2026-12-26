// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calendario

import (
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// PEDIDO (2026-12-22, «Sigue refinando la UI y UX de todas las apps»): en el desplegable
// de la fecha, la barra de la columna de horas iba encima de la hora elegida. La columna
// ya era 8 px más ancha que sus botones para la barra, pero los botones se estiraban
// hasta el borde y el pulgar (6 px) se pintaba sobre la píldora.
func TestLaBarraDeLasHorasNoPisaLaElegida(t *testing.T) {
	a, w := appConVentana(t, &escrituras{})
	inicio := time.Date(2026, 9, 22, 10, 0, 0, 0, time.UTC)
	f := a.P.nuevoFormulario(Edicion{Inicio: inicio, Fin: inicio.Add(time.Hour), Zona: "UTC"}, a.destinos(), AccionesFormulario{})
	f.d.Mostrar(w.Canvas())
	f.iconosFecha[0].Tapped(nil)
	capas := w.Canvas().Overlays().List()
	selector := capas[len(capas)-1]
	desplaza := buscarObjeto(selector, func(o fyne.CanvasObject) bool { _, ok := o.(*container.Scroll); return ok })
	elegida := buscarObjeto(selector, func(o fyne.CanvasObject) bool { b, ok := o.(*ui.Boton); return ok && b.Texto == "10:00" })
	if desplaza == nil || elegida == nil {
		t.Fatal("el selector no tiene la columna de horas con las 10:00")
	}
	if elegida.(*ui.Boton).Variante != ui.Primario {
		t.Fatal("las 10:00 no salen elegidas")
	}
	d := fyne.CurrentApp().Driver()
	fin := d.AbsolutePositionForObject(elegida).X + elegida.Size().Width
	barra := d.AbsolutePositionForObject(desplaza).X + desplaza.Size().Width - tema.AnchoBarraDesplazamiento
	if fin > barra {
		t.Errorf("la hora elegida acaba en %v y la barra empieza en %v", fin, barra)
	}
}
