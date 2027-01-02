// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2027 Daniel Delgado Ramos

package ui

import (
	"image/color"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
)

func TestFilaDriveAlineaNombreYActualizaLaSeleccion(t *testing.T) {
	t.Cleanup(TactilDePrueba(false))
	t.Cleanup(func() { tema.Elegir("") })
	f := NuevaFilaDrive("Inventario.pdf", "pdf")
	f.Tamano, f.Fecha, f.Seleccionada = "24 KB", "15 de septiembre de 2027", true
	f.ConCasilla = true
	f.Resize(fyne.NewSize(800, MedidaFilaDrive()))
	r := test.WidgetRenderer(f).(*filaDriveRenderer)
	c := NuevaCabeceraDrive("Nombre", "Tamaño", "Modificado")
	c.ConCasilla = true
	c.Resize(fyne.NewSize(800, AltoCabeceraDrive))
	cab := test.WidgetRenderer(c).(*cabeceraDriveRenderer)
	cab.Layout(c.Size())
	for _, modo := range []string{"claro", "oscuro"} {
		tema.Elegir(modo)
		r.Refresh()
		v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
		exacto(t, "inicio del nombre", cab.nombre.letras[0].Position().X, r.nombre.Position().X)
		exacto(t, "inicio de la fecha", cab.fecha.letras[0].Position().X, r.fecha.Position().X)
		if r.nombre.Color != tema.Color("text", v) || r.fecha.Color != tema.Color("text-muted", v) || r.tamano.Color != r.fecha.Color {
			t.Errorf("%s: la fila reciclada conserva la tinta de otro tema", modo)
		}
		if r.barra.FillColor != tema.Color("primary", v) || r.barra.Size().Width != BarraFila() {
			t.Errorf("%s: no se ve el galón de selección", modo)
		}
		if r.fecha.TextSize != tema.TextoSM.Tam || r.fecha.Position().X+r.fecha.MinSize().Width > r.zonaMas.Position().X {
			t.Errorf("la fecha %q invade las acciones o tiene la talla del nombre", r.fecha.Text)
		}
	}
	f.Seleccionada = false
	r.Refresh()
	if r.barra.FillColor != (color.NRGBA{}) {
		t.Error("al desmarcar, la fila conserva el galón")
	}
}

func TestFilaListaDeEscritorioReservaEspacioAlTitulo(t *testing.T) {
	t.Cleanup(TactilDePrueba(false))
	f := NuevaFilaLista("Ana", "Equipo")
	f.Meta = strings.Repeat("W", 30)
	f.Resize(fyne.NewSize(220, MedidaFilaLista(true, 0)))
	r := test.WidgetRenderer(f).(*filaListaRenderer)
	r.Layout(f.Size())
	if r.titulo.Text != f.Titulo || !strings.HasSuffix(r.meta.Text, "…") || r.meta.Position().X <= r.titulo.Position().X+r.titulo.MinSize().Width {
		t.Errorf("la meta %q tapa el título %q", r.meta.Text, r.titulo.Text)
	}
	r.Layout(fyne.NewSize(1400, f.Size().Height))
	if r.meta.Text != f.Meta {
		t.Errorf("al ensanchar no se recupera el dato completo: %q", r.meta.Text)
	}
}

func TestFilaDriveTactilConservaSuJerarquia(t *testing.T) {
	t.Cleanup(TactilDePrueba(true))
	f := NuevaFilaDrive("Resumen.pdf", "pdf")
	f.Seleccionada = true
	f.Resize(fyne.NewSize(920, MedidaFilaDrive()))
	r := test.WidgetRenderer(f).(*filaDriveRenderer)
	r.Refresh()
	c := NuevaCabeceraDrive("Nombre", "Tamaño", "Modificado")
	c.Resize(fyne.NewSize(920, AltoCabeceraDrive))
	cab := test.WidgetRenderer(c).(*cabeceraDriveRenderer)
	cab.Layout(c.Size())
	exacto(t, "nombre sobre la tesela en táctil", cab.nombre.letras[0].Position().X, 12)
	if r.barra.FillColor != (color.NRGBA{}) || r.fecha.TextSize != tema.TextoBase.Tam {
		t.Error("el ajuste de escritorio se ha aplicado también en táctil")
	}
}
