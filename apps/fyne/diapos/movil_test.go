// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package diapos

import (
	"slices"
	"testing"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

func TestDiaposTiraInferiorEnTelefonoVerticalYProveedorMovil(t *testing.T) {
	defer ui.TactilDePrueba(true)()
	e, ctx, w := montar(t, conFormas)
	w.Resize(fyne.NewSize(390, 740))

	if !e.carril.tira {
		t.Fatal("en 390×740 vertical el carril debe estar en modo tira horizontal")
	}
	if e.carril.Position().Y <= 0 {
		t.Fatalf("la tira de diapositivas móvil debe ir ABAJO del escenario, Y=%g", e.carril.Position().Y)
	}
	if e.deslizZona.Position().Y != 0 {
		t.Fatalf("el escenario debe ir arriba en Y=0, obtuve %g", e.deslizZona.Position().Y)
	}
	if e.zona.Objects[0].Visible() {
		t.Fatal("bajo CorteMD la mini-barra de Diapos debe ocultarse")
	}
	if !e.carril.pie[0].Visible() || e.carril.pie[1].Visible() || e.carril.pie[2].Visible() || e.carril.pie[3].Visible() {
		t.Fatal("en la tira móvil solo «+» debe quedar visible en el pie")
	}
	// Con una sola diapositiva no se muestra el asa de reordenado.
	if m0 := e.carril.pila.Objects[0].(*Miniatura); m0.asa.Visible() {
		t.Fatal("con una sola diapositiva el asa de reordenar debe estar oculta")
	}

	btns := e.BotonesDockMovil(ctx)
	if len(btns) == 0 {
		t.Fatal("Diapos debe aportar botones rápidos al dock móvil")
	}
	rotPresentar := ctx.Traducir("slides.present")
	for _, o := range btns {
		if b, ok := o.(*editor.BotonCinta); ok && b.Rotulo == rotPresentar {
			t.Fatal("«Presentar» va en la cabecera móvil de 52 px, no en el dock inferior")
		}
	}
	if e.PanelContextoMovil(ctx, func() {}) == nil {
		t.Fatal("Diapos debe aportar la pestaña móvil de diapositiva")
	}
	ins := e.PanelInsertarMovil(ctx, func() {})
	if ins == nil {
		t.Fatal("Diapos debe aportar el panel móvil de inserción")
	}
	// Seis fichas principales + 8 formas (`BotonCinta`) + 4 SmartArt = 10 BotonFichaMovil + 8 BotonCinta.
	if nFormas := len(buscar[*editor.BotonCinta](ins)); nFormas != 8 {
		t.Fatalf("el panel Insertar móvil debe mostrar las 8 formas básicas, hay %d", nFormas)
	}
	if nFichas := len(buscar[*editor.BotonFichaMovil](ins)); nFichas != 10 {
		t.Fatalf("el panel Insertar móvil debe mostrar 6 acciones + 4 SmartArt (10 fichas), hay %d", nFichas)
	}
}

func TestDiaposAsaDeMiniaturaReordenaConElDedoYTeclado(t *testing.T) {
	defer ui.TactilDePrueba(true)()
	e, ctx, w := montar(t, `{"slides":[{"id":"a","boxes":[]},{"id":"b","boxes":[]},{"id":"c","boxes":[]}]}`)
	w.Resize(fyne.NewSize(390, 740))

	ids := func() []string {
		out := make([]string, len(e.m.Diapos))
		for i, d := range e.m.Diapos {
			out[i] = d.ID
		}
		return out
	}
	m0 := e.carril.pila.Objects[0].(*Miniatura)
	if !m0.Horizontal || !m0.asa.Visible() {
		t.Fatalf("en tira con 3 diapositivas el asa debe ser visible en horizontal (horiz=%v visible=%v)", m0.Horizontal, m0.asa.Visible())
	}
	if tam := m0.asa.Size(); tam.Width < ui.SueloTactilBarra || tam.Height < ui.SueloTactilBarra {
		t.Fatalf("el asa táctil de la miniatura mide %v, mínimo %v×%v", tam, ui.SueloTactilBarra, ui.SueloTactilBarra)
	}
	// Arrastrar una miniatura hacia la derecha la mueve un puesto.
	paso := MedidaMiniatura(e.m).Width + 8
	m0.asa.Dragged(&fyne.DragEvent{Dragged: fyne.NewDelta(paso, 0)})
	m0.asa.DragEnd()
	if got := ids(); !slices.Equal(got, []string{"b", "a", "c"}) {
		t.Fatalf("arrastrar el asa en horizontal dejó %v, quiero [b a c]", got)
	}
	// Flecha derecha en el asa mueve la diapositiva un puesto más.
	e.carril.pila.Objects[1].(*Miniatura).asa.TypedKey(&fyne.KeyEvent{Name: fyne.KeyRight})
	if got := ids(); !slices.Equal(got, []string{"b", "c", "a"}) {
		t.Fatalf("flecha derecha sobre el asa dejó %v, quiero [b c a]", got)
	}
	// En solo lectura el asa se oculta.
	ctx.SoloLectura = true
	e.Refrescar()
	if e.carril.pila.Objects[0].(*Miniatura).asa.Visible() {
		t.Fatal("en solo lectura el asa de reordenar debe ocultarse")
	}
}
