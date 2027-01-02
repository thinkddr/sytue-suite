// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2027 Daniel Delgado Ramos

package ui

import (
	"image/color"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
)

func TestTablaEscritorioAlineaOrdenYTotalesSinSolaparlos(t *testing.T) {
	t.Cleanup(TactilDePrueba(false))
	const rotulo = "Importe total con impuestos"
	const resumen = "1.234.567.890,00 €"
	tb := tablaDeMuestra(1)
	tb.Columnas[2].Ordenable, tb.Columnas[2].Rotulo = true, rotulo
	tb.Ordenada = tb.Columnas[2].Clave
	tb.Resumen = []string{"Total", "", resumen}
	c, p := nuevaCabeceraTabla(tb), nuevaPieTabla(tb)
	r := test.WidgetRenderer(c).(*cabeceraTablaRenderer)
	pie := test.WidgetRenderer(p).(*pieTablaRenderer)
	for _, ancho := range []float32{300, 1200, 300} {
		c.Resize(fyne.NewSize(ancho, AltoCabeceraTabla))
		p.Resize(fyne.NewSize(ancho, AltoFilaTabla))
		r.Refresh()
		pie.Refresh()
		etiqueta, total := r.rotulos[2].letras[0], pie.celdas[2]
		flecha := r.flechas[2].Objeto()
		exacto(t, "final de la cabecera", etiqueta.Position().X+etiqueta.MinSize().Width, ancho-12)
		exacto(t, "final de los totales", total.Position().X+total.MinSize().Width, ancho-12)
		inicio := 2*ancho/3 + 12
		if flecha.Position().X < inicio-0.01 || total.Position().X < inicio-0.01 || !flecha.Visible() {
			t.Errorf("a %v la flecha o el total pisan la columna anterior", ancho)
		}
		if ancho == 300 && (!strings.HasSuffix(etiqueta.Text, "…") || !strings.HasSuffix(total.Text, "…")) {
			t.Error("no se recorta una columna que no cabe")
		}
		if ancho == 1200 && (etiqueta.Text != rotulo || total.Text != resumen) {
			t.Error("al ensanchar no vuelven los textos originales")
		}
	}
}

func TestTablaEscritorioDistingueOrdenYSeleccion(t *testing.T) {
	t.Cleanup(TactilDePrueba(false))
	tb := tablaDeMuestra(2)
	tb.AlOrdenar = func(string) {}
	tb.Marcada = func(i int) bool { return i == 0 }
	c := nuevaCabeceraTabla(tb)
	c.Resize(fyne.NewSize(640, AltoCabeceraTabla))
	r := test.WidgetRenderer(c).(*cabeceraTablaRenderer)
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	c.MouseMoved(&desktop.MouseEvent{Position: fyne.NewPos(90, 8)})
	if c.Cursor() != desktop.PointerCursor || r.rotulos[0].letras[0].Color != tema.Color("text", v) || !r.flechas[0].Objeto().Visible() {
		t.Error("el puntero no destaca la columna que se puede ordenar")
	}
	c.MouseMoved(&desktop.MouseEvent{Position: fyne.NewPos(300, 8)})
	if c.Cursor() != desktop.DefaultCursor || r.flechas[0].Objeto().Visible() {
		t.Error("la columna sin orden se presenta como botón")
	}

	f := nuevaFilaTabla(tb)
	f.Resize(fyne.NewSize(640, AltoFilaTabla))
	fila := test.WidgetRenderer(f).(*filaTablaRenderer)
	f.Poner(0)
	if fila.barra.FillColor != tema.Color("primary", v) || !fila.casilla.Marcada {
		t.Error("la fila marcada no se distingue")
	}
	f.Poner(1)
	if fila.barra.FillColor != (color.NRGBA{}) || fila.casilla.Marcada {
		t.Error("la segunda fila hereda la selección al reciclar la primera")
	}
}
