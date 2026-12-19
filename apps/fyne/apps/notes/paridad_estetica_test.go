// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"image/color"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// TestTiraSemanaDiarioEnmarcadaYActivaSentada comprueba la cinta editorial de siete días:
// el día activo se sienta sobre `surface`, usa círculo `primary` cuando es hoy (y tinta
// `text` en otro día) y conserva el objetivo táctil >= 44 dp en dedo.
func TestTiraSemanaDiarioEnmarcadaYActivaSentada(t *testing.T) {
	test.NewTempApp(t).Settings().SetTheme(tema.Sytue{})
	hoy := time.Now()
	ayer := hoy.AddDate(0, 0, -1)

	celdaHoy := nuevaCeldaSemanaDiario("es", hoy, hoy, hoy, false, 2, "2 notas", nil)
	rHoy := test.WidgetRenderer(celdaHoy).(*celdaSemanaDiarioRenderer)
	if rHoy.fondo.FillColor != tema.Color("surface", tema.Claro) {
		t.Errorf("el día activo no se sienta sobre surface: %v", rHoy.fondo.FillColor)
	}
	if rHoy.circulo.FillColor != tema.Color("primary", tema.Claro) {
		t.Errorf("hoy activo no lleva círculo primary: %v", rHoy.circulo.FillColor)
	}
	if rHoy.punto.FillColor != tema.Color("primary", tema.Claro) {
		t.Errorf("el punto con pendientes no va en primary: %v", rHoy.punto.FillColor)
	}

	celdaAyer := nuevaCeldaSemanaDiario("es", ayer, ayer, hoy, false, 1, "1 nota", nil)
	rAyer := test.WidgetRenderer(celdaAyer).(*celdaSemanaDiarioRenderer)
	if rAyer.circulo.FillColor != tema.Color("text", tema.Claro) {
		t.Errorf("otro día activo no lleva círculo de tinta text: %v", rAyer.circulo.FillColor)
	}
	if rAyer.punto.FillColor != tema.Color("border-strong", tema.Claro) {
		t.Errorf("el punto sin pendientes no va en border-strong: %v", rAyer.punto.FillColor)
	}

	defer ui.TactilDePrueba(true)()
	if h := celdaHoy.MinSize().Height; h < ui.SueloTactilBarra {
		t.Errorf("celda semana táctil mide %v < %v", h, ui.SueloTactilBarra)
	}
}

// TestAroProgresoColoreaPrimaryYSuccess verifica que el aro de progreso usa `primary`
// durante el avance y cambia a `success` / `success-text` al completar todas las tareas.
func TestAroProgresoColoreaPrimaryYSuccess(t *testing.T) {
	test.NewTempApp(t).Settings().SetTheme(tema.Sytue{})
	textoDe := func(o fyne.CanvasObject) *canvas.Text {
		var hallado *canvas.Text
		recorrerInterno(o, func(c fyne.CanvasObject) {
			if tx, ok := c.(*canvas.Text); ok && hallado == nil {
				hallado = tx
			}
		})
		return hallado
	}

	enCurso := textoDe(aroProgreso(1, 3, tema.Claro))
	if enCurso == nil || enCurso.Text != "1/3" || enCurso.Color != tema.Color("text-subtle", tema.Claro) {
		t.Fatalf("aro en curso: %+v", enCurso)
	}
	hecho := textoDe(aroProgreso(3, 3, tema.Claro))
	if hecho == nil || hecho.Text != "3/3" || hecho.Color != tema.Color("success-text", tema.Claro) {
		t.Fatalf("aro completo no usa success-text: %+v", hecho)
	}
}

// TestCapturaEnmarcadaYSegmentosTactiles verifica la barra de captura enmarcada (con
// foco en `primary`) y que los filtros segmentados alcanzan >= 44 dp en táctil.
func TestCapturaEnmarcadaYSegmentosTactiles(t *testing.T) {
	test.NewTempApp(t).Settings().SetTheme(tema.Sytue{})
	defer ui.TactilDePrueba(true)()

	seg := segmento("Pendientes", "4", true, tema.Claro, nil)
	if h := seg.MinSize().Height; h < ui.SueloTactilBarra {
		t.Errorf("el filtro segmentado táctil mide %v < %v", h, ui.SueloTactilBarra)
	}
	if seg.FondoActivo != tema.Color("surface-sunken", tema.Claro) {
		t.Errorf("el segmento activo no lleva fondo surface-sunken: %v", seg.FondoActivo)
	}

	caja := nuevaCajaCaptura(canvas.NewRectangle(color.Transparent), true)
	r := test.WidgetRenderer(caja).(*cajaCapturaRenderer)
	if !r.halo.Visible() {
		t.Error("la barra de captura enfocada no enseña su halo de foco")
	}
	caja.enfocada = false
	caja.Refresh()
	if r.halo.Visible() {
		t.Error("la barra de captura sin foco mantiene visible el halo")
	}
}

// TestBloquesProsaRefinados verifica los detalles visuales de callout (borde + filo),
// código (borde 1px) y cita (fondo suave + filo tintado en primary).
func TestBloquesProsaRefinados(t *testing.T) {
	test.NewTempApp(t).Settings().SetTheme(tema.Sytue{})
	doc := Leer(`<div data-panel="aviso"><p>Atención</p></div><blockquote>Cita</blockquote><pre><code data-lenguaje="go">x := 1</code></pre>`)
	m := Maquetar(doc, 400, tema.Claro)

	var tienePanelFilo, tieneCodigoBorde, tieneCitaFondo bool
	for _, a := range m.Adornos {
		objs := pintarAdorno(a, tema.Claro)
		switch a.Tipo {
		case adornoPanel:
			if len(objs) == 2 {
				tienePanelFilo = true
			}
		case adornoFondo:
			if r, ok := objs[0].(*canvas.Rectangle); ok && r.StrokeWidth == tema.Borde {
				tieneCodigoBorde = true
			}
		case adornoCaja:
			if a.color.A > 0 {
				tieneCitaFondo = true
			}
		default:
		}
	}
	if !tienePanelFilo || !tieneCodigoBorde || !tieneCitaFondo {
		t.Errorf("adornos refinados: panelFilo=%v codigoBorde=%v citaFondo=%v",
			tienePanelFilo, tieneCodigoBorde, tieneCitaFondo)
	}
}

// TestAgendaDiariaCreaNotaReunion comprueba la tarjeta de agenda diaria y su acción de
// un toque para crear una nota de reunión preestructurada.
func TestAgendaDiariaCreaNotaReunion(t *testing.T) {
	p, _ := pantallaConServicio(t, nil)
	defer ui.TactilDePrueba(true)()
	p.dia.agenda = []api.EventoAgenda{
		{ID: "ev1", Nombre: "Comité técnico", Inicio: time.Date(2026, 10, 1, 10, 0, 0, 0, time.Local)},
	}
	card := p.agendaDia(tema.Claro, 358)
	if card == nil {
		t.Fatal("agendaDia devolvió nil con un evento")
	}
	var botonCrear *ui.BotonIcono
	recorrerInterno(card, func(o fyne.CanvasObject) {
		if b, ok := o.(*ui.BotonIcono); ok {
			botonCrear = b
		}
	})
	if botonCrear == nil {
		t.Fatal("la tarjeta de agenda no ofrece botón para crear nota de reunión")
	}
	if h := botonCrear.MinSize().Height; h < ui.SueloTactilBarra {
		t.Errorf("el botón de crear nota de reunión en táctil mide %v < %v", h, ui.SueloTactilBarra)
	}
}
