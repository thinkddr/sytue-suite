// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package docus

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/catalogos"
	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

func TestDocusReflujoMovilNoAlteraPaginaNiHTML(t *testing.T) {
	tr, err := i18n.New("es", i18n.Common(), catalogos.Docs())
	if err != nil {
		t.Fatal(err)
	}
	ctx := &editor.Contexto{
		Tipo:  editor.Documento,
		Zoom:  100,
		Regla: true,
		T:     tr.T,
	}
	f := NuevoFolio(ctx)
	ctx.Lienzo = f
	const html = "<p>Texto largo de prueba para comprobar el reflujo móvil sin perder el formato de página A4.</p>"
	if !f.Cargar(html) {
		t.Fatal("no se cargó el HTML de prueba")
	}
	antesHTML := f.Serializar()
	antesPag := f.Pagina()

	w := test.NewTempWindow(t, f)
	w.Resize(fyne.NewSize(390, 740))

	anchoA4 := f.anchoTexto()
	f.PonerModoMovil(true)
	if !f.ModoMovil() {
		t.Fatal("ModoMovil debería estar activo")
	}
	if f.conRegla() {
		t.Fatal("en modo reflujo móvil la regla de escritorio debe ocultarse")
	}
	if got := f.anchoTexto(); got >= anchoA4 {
		t.Fatalf("el ancho de texto en reflujo (%g) debe ser menor que el de A4 (%g)", got, anchoA4)
	}
	if f.Pagina() != antesPag || f.Serializar() != antesHTML {
		t.Fatal("activar Vista móvil no puede modificar la configuración de página ni el HTML")
	}

	f.PonerModoLectura(true)
	if f.editable() {
		t.Fatal("en modo lectura móvil el folio no debe ser editable")
	}
	f.PonerModoLectura(false)
	if !f.editable() {
		t.Fatal("al salir del modo lectura el folio debe volver a ser editable")
	}

	// ProveedorMovil expone botones rápidos, panel de contexto y cuadrícula de inserción.
	if len(f.BotonesDockMovil(ctx)) == 0 {
		t.Fatal("Docus debe aportar botones rápidos al dock móvil")
	}
	if f.PanelContextoMovil(ctx, func() {}) == nil || f.PanelInsertarMovil(ctx, func() {}) == nil {
		t.Fatal("Docus debe aportar panel contextual y panel de inserción móvil")
	}
}
