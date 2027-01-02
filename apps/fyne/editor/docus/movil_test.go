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
	w.SetPadded(false)
	w.Resize(fyne.NewSize(390, 740))

	anchoA4 := f.anchoTexto()
	f.PonerModoMovil(true)
	if !f.ModoMovil() || !f.enReflujo() {
		t.Fatal("ModoMovil y el reflujo deberían estar activos en <768 px")
	}
	if f.conRegla() {
		t.Fatal("en modo reflujo móvil la regla de escritorio debe ocultarse")
	}
	if got := f.anchoTexto(); got >= anchoA4 {
		t.Fatalf("el ancho de texto en reflujo (%g) debe ser menor que el de A4 (%g)", got, anchoA4)
	}
	if f.pr == nil || !f.pr.borde.Visible() || f.pr.borde.CornerRadius != RadioReflujo {
		t.Fatal("el folio en reflujo móvil debe pintar borde redondeado de 10 px")
	}
	if _, y := f.pag.origen(); y != AireReflujo+MargenReflujoArriba {
		t.Fatalf("el margen superior del reflujo es y=%g; quiero %g", y, AireReflujo+MargenReflujoArriba)
	}
	if f.Pagina() != antesPag || f.Serializar() != antesHTML {
		t.Fatal("activar Vista móvil no puede modificar la configuración de página ni el HTML")
	}

	// En ≥768 px el reflujo se desactiva automáticamente aunque ModoMovil siga en true.
	w.Resize(fyne.NewSize(1024, 768))
	if f.enReflujo() || !f.conRegla() || f.pr.borde.Visible() {
		t.Fatal("en escritorio (>=768 px) el reflujo móvil debe desactivarse y recuperar A4 + regla")
	}
	w.Resize(fyne.NewSize(390, 740))
	if !f.enReflujo() {
		t.Fatal("al volver por debajo de 768 px el reflujo móvil debe reactivarse")
	}

	f.PonerModoLectura(true)
	if f.editable() {
		t.Fatal("en modo lectura móvil el folio no debe ser editable")
	}
	f.PonerModoLectura(false)
	if !f.editable() {
		t.Fatal("al salir del modo lectura el folio debe volver a ser editable")
	}

	// ProveedorMovil expone botones rápidos (con divisores y limpiar formato), panel de contexto y 8 elementos de inserción.
	if len(f.BotonesDockMovil(ctx)) < 16 {
		t.Fatalf("Docus debe aportar botones rápidos y divisores al dock móvil, obtuve %d", len(f.BotonesDockMovil(ctx)))
	}
	if f.PanelContextoMovil(ctx, func() {}) == nil {
		t.Fatal("Docus debe aportar panel contextual móvil")
	}
	ins := f.PanelInsertarMovil(ctx, func() {})
	if ins == nil {
		t.Fatal("Docus debe aportar panel de inserción móvil")
	}
	if n := len(piezasDe(ins)); n != 20 {
		t.Fatalf("PanelInsertarMovil debe ofrecer los 8 elementos de la web, los 6 de los desplegables, la ecuación, los sobres, el dibujo, el cuadro de texto, la portada y la letra capital, y da %d", n)
	}

	// Por defecto Docus nace con ModoMovil activado (paridad con EditorApp.tsx).
	var porDefecto bool
	pantallaConCarga(tr.T, "es", nil, func(c *editor.Contexto) {
		porDefecto = c.ModoMovil
	})
	if !porDefecto {
		t.Fatal("Docus debe activar ModoMovil por defecto")
	}
}
