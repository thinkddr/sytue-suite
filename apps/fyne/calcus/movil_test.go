// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/catalogos"
	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

func TestCalcusBarraMovilMuestraConfirmarYCancelarYProveedorMovil(t *testing.T) {
	defer ui.TactilDePrueba(true)()
	tr, err := i18n.New("es", i18n.Common(), catalogos.Docs())
	if err != nil {
		t.Fatal(err)
	}
	ctx := &editor.Contexto{Tipo: editor.Hoja, Zoom: 100, T: tr.T}
	lz := NuevoLienzo(NuevoLibro())
	lz.T = tr.T
	lz.Rejilla.Contexto = ctx
	ctx.Lienzo = lz
	w := test.NewTempWindow(t, lz.Objeto())
	w.Resize(fyne.NewSize(390, 740))

	if lz.Barra.confirmar.Visible() || lz.Barra.cancelar.Visible() {
		t.Fatal("sin foco en la barra de fórmulas, ✓ y ✕ deben estar ocultos")
	}
	w.Canvas().Focus(lz.Barra.ed)
	lz.Barra.ed.PonerTexto("=1+2")
	lz.Barra.Refresh()
	if !lz.Barra.confirmar.Visible() || !lz.Barra.cancelar.Visible() {
		t.Fatal("al enfocar la barra fx en modo táctil deben mostrarse ✓ y ✕")
	}

	// Confirmar escribe la fórmula en A1 y baja a A2.
	test.Tap(lz.Barra.confirmar)
	if got := lz.Rejilla.L.Crudo(0, 0); got != "=1+2" {
		t.Fatalf("A1 = %q tras pulsar ✓, quiero =1+2", got)
	}
	if sel := lz.Rejilla.Seleccion(); sel.F != 1 {
		t.Fatalf("fila activa tras confirmar = %d, quiero 1", sel.F)
	}

	// Cancelar descarta cambios sin escribir en A2.
	w.Canvas().Focus(lz.Barra.ed)
	lz.Barra.ed.PonerTexto("descartar")
	test.Tap(lz.Barra.cancelar)
	if got := lz.Rejilla.L.Crudo(0, 1); got != "" {
		t.Fatalf("A2 = %q tras pulsar ✕, debería seguir vacía", got)
	}

	if len(lz.BotonesDockMovil(ctx)) == 0 {
		t.Fatal("Calcus debe aportar botones rápidos al dock móvil")
	}
	if lz.PanelContextoMovil(ctx, func() {}) == nil || lz.PanelInsertarMovil(ctx, func() {}) == nil {
		t.Fatal("Calcus debe aportar paneles móviles de celda e inserción")
	}
}
