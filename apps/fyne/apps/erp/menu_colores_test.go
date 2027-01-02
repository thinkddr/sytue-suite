// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package erp

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// Cambiar «Tinta y papel» repinta el menú existente con el fondo y el filete del lateral de
// la suite, sin cambiar su geometría, y la entrada con el foco lleva su aro de 2 px.
func TestElMenuERPLlevaLosColoresDelLateral(t *testing.T) {
	t.Cleanup(func() { tema.Elegir("") })
	tema.Elegir("claro")
	m := &Menu{RotuloCerrar: "Cerrar", RotuloPaleta: "Ir a…", NombrePaleta: "Buscar", RotuloIA: "Sytue AI"}
	m.Fijas = []Destino{{Rotulo: "Inicio", Activa: true}}
	o := m.Objeto(tema.Claro).(*fyne.Container)
	o.Resize(fyne.NewSize(menuMedido, 800))
	entrada, ok := buscarEntrada(o, "Inicio").(*Entrada)
	if !ok {
		t.Fatal("falta la entrada de Inicio")
	}
	for _, variante := range []string{"claro", "oscuro", "traslucido"} {
		tema.Elegir(variante)
		v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
		o.Refresh()
		fondo, divisor := o.Objects[0].(*canvas.Rectangle), o.Objects[1].(*canvas.Rectangle)
		quieroFondo, quieroDivisor := tema.Color("sidebar-bg", v), ui.BordeSobre("border-subtle", "sidebar-bg", v)
		if fondo.FillColor != quieroFondo || divisor.FillColor != quieroDivisor {
			t.Fatalf("%s: el mismo menú conserva fondo/filete %v/%v; quiero %v/%v", variante,
				fondo.FillColor, divisor.FillColor, quieroFondo, quieroDivisor)
		}
		if entrada.Size() != fyne.NewSize(anchoEntrada, entradaMedida) {
			t.Fatal("cambiar de tema ha cambiado la geometría del menú ERP")
		}
		r := test.WidgetRenderer(entrada).(*entradaRenderer)
		entrada.FocusGained()
		visible := false
		for _, objeto := range r.aro.Objetos() {
			visible = visible || objeto.Visible()
		}
		if !visible || r.aro.Margen() != 2 {
			t.Fatal("la entrada con el foco no lleva el aro de 2 px")
		}
		entrada.FocusLost()
	}
}
