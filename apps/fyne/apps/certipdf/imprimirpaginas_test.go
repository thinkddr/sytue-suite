// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"strings"
	"testing"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

func TestImprimirConMarcasSangradoYSobreimpresion(t *testing.T) {
	antesImprimir, antesSin := imprimirPDF, sinImpresion
	var salio []byte
	imprimirPDF = func(_ string, datos []byte) error { salio = datos; return nil }
	sinImpresion = func() bool { return false }
	defer func() { imprimirPDF, sinImpresion = antesImprimir, antesSin }()

	p, _, w := abrirDeVerdad(t, paginasDeTexto(3, "imprenta"))
	p.pedirPaginasQueImprimir()
	a := p.dialogo
	if a == nil {
		t.Fatal("no se abrió el diálogo de imprimir")
	}

	// Sin marcadores en el documento, la opción «Por marcadores» no se ofrece.
	todos(w.Canvas().Overlays().Top(), func(o fyne.CanvasObject) {
		if c, ok := o.(*casillaNativa); ok && c.rotulo == a.t("pdf.print.byBookmarks") {
			t.Error("ofrece «Por marcadores» en un documento sin índice")
		}
	})

	// Antes de marcar «Marcas de corte y sangrado», el campo de sangrado no se ve.
	if hayEntradaConRotulo(a, a.t("pdf.print.bleed")) {
		t.Error("muestra el sangrado sin haber marcado las marcas de corte")
	}

	// Activar marcas de corte: aparece el campo de sangrado con valor por defecto 3.
	casillaMarcas := unoDe(t, w.Canvas().Overlays().Top(), func(c *casillaNativa) bool {
		return c.rotulo == a.t("pdf.print.marks")
	})
	casillaMarcas.AlCambiar(true)

	campoSangrado := entradaDe(t, a, a.t("pdf.print.bleed"))
	if campoSangrado.Texto() != "3" {
		t.Errorf("sangrado por defecto = %q; quería 3", campoSangrado.Texto())
	}

	// Un sangrado fuera de rango (0..50) deshabilita el botón de imprimir.
	campoSangrado.PonerTexto("55")
	if !a.botonAplicar.Inerte {
		t.Error("permite imprimir con sangrado 55 mm (> 50)")
	}
	campoSangrado.PonerTexto("-2")
	if !a.botonAplicar.Inerte {
		t.Error("permite imprimir con sangrado negativo")
	}
	campoSangrado.PonerTexto("5")
	if a.botonAplicar.Inerte {
		t.Error("mantiene apagado imprimir con sangrado válido de 5 mm")
	}

	// Activar simulación de sobreimpresión y enviar.
	casillaSobre := unoDe(t, w.Canvas().Overlays().Top(), func(c *casillaNativa) bool {
		return c.rotulo == a.t("pdf.print.overprint")
	})
	casillaSobre.AlCambiar(true)

	// Ancho original de página 1 antes de añadir marcas y sangrado.
	anchoAntes := p.Contenido.Paginas[0].Ancho

	pulsarDelPie(t, a)
	hasta(t, func() bool { return !p.Trabajando && len(salio) > 0 })

	doc, err := motor.LeerPDF(salio)
	if err != nil {
		t.Fatalf("PDF impreso inválido: %v", err)
	}
	if doc.NumPaginas() != 1 {
		t.Fatalf("se imprimieron %d páginas; quería 1", doc.NumPaginas())
	}
	pag0, err := doc.Pagina(0)
	if err != nil {
		t.Fatal(err)
	}
	if anchoDespues := pag0.Caja[2] - pag0.Caja[0]; anchoDespues <= anchoAntes {
		t.Errorf("con marcas de corte y sangrado el papel no crece: antes=%v después=%v", anchoAntes, anchoDespues)
	}
}

func TestImprimirPorMarcadores(t *testing.T) {
	antesImprimir, antesSin := imprimirPDF, sinImpresion
	var salio []byte
	imprimirPDF = func(_ string, datos []byte) error { salio = datos; return nil }
	sinImpresion = func() bool { return false }
	defer func() { imprimirPDF, sinImpresion = antesImprimir, antesSin }()

	// Documento de 5 páginas con 3 marcadores: «Cap 1» (pág 0 → cubre 1-2), «Cap 2» (pág 2 → cubre 3-4), «Anexo» (pág 4 → cubre 5).
	base, err := motor.LeerPDF(paginasDeTexto(5, "capitulo"))
	if err != nil {
		t.Fatal(err)
	}
	conMarc, err := motor.EscribirIndicePDF(base, []motor.Marcador{
		{Titulo: "Cap 1", Pagina: 0, Nivel: 0},
		{Titulo: "Cap 2", Pagina: 2, Nivel: 0},
		{Titulo: "Anexo", Pagina: 4, Nivel: 0},
	})
	if err != nil {
		t.Fatal(err)
	}

	p, _, w := abrirDeVerdad(t, conMarc)
	p.pedirPaginasQueImprimir()
	a := p.dialogo
	if a == nil {
		t.Fatal("no se abrió el diálogo de imprimir")
	}

	// Cambiar al modo «Por marcadores»: sin ninguno elegido, Imprimir está apagado.
	casillaPorMarc := unoDe(t, w.Canvas().Overlays().Top(), func(c *casillaNativa) bool {
		return c.rotulo == a.t("pdf.print.byBookmarks")
	})
	casillaPorMarc.AlCambiar(true)
	if !a.botonAplicar.Inerte {
		t.Error("con 0 marcadores marcados deja imprimir")
	}

	// Elegir «Cap 1» (índice 0 → páginas 1-2) y «Anexo» (índice 2 → página 5).
	marcar := func(titulo string) {
		t.Helper()
		c := unoDe(t, w.Canvas().Overlays().Top(), func(c *casillaNativa) bool {
			return strings.HasPrefix(c.rotulo, titulo)
		})
		c.AlCambiar(true)
	}
	marcar("Cap 1")
	marcar("Anexo")
	if a.botonAplicar.Inerte {
		t.Error("con marcadores elegidos sigue apagado imprimir")
	}

	// Comprueba el contrato exacto de campos: marcadores="0,2" y sin «paginas».
	d := nuevoDialogoImprimir(a)
	d.porMarcadores = true
	d.marcadores[0] = true
	d.marcadores[2] = true
	d.marcas = true
	d.sangradoTexto = "4"
	d.sobreimpresion = true
	campos := d.campos()
	if campos["marcadores"] != "0,2" {
		t.Errorf("campos[marcadores] = %q; quería 0,2", campos["marcadores"])
	}
	if _, hay := campos["paginas"]; hay {
		t.Errorf("en modo por marcadores no debe enviar paginas: %+v", campos)
	}
	if campos["marcas"] != "1" || campos["sangrado"] != "4" || campos["sobreimpresion"] != "1" {
		t.Errorf("campos de impresión incompletos: %+v", campos)
	}

	// Pulsar Imprimir con el motor real: deben salir exactamente las páginas 1, 2 y 5.
	pulsarDelPie(t, a)
	hasta(t, func() bool { return !p.Trabajando && len(salio) > 0 })
	doc, err := motor.LeerPDF(salio)
	if err != nil {
		t.Fatalf("PDF por marcadores inválido: %v", err)
	}
	if got := hojasDe(t, doc); got != "1,2,5" {
		t.Errorf("páginas impresas por marcadores = %s; quería 1,2,5", got)
	}
}

func hayEntradaConRotulo(a *dialogoAbierto, rotulo string) bool {
	hay := false
	todos(a.cuerpo, func(o fyne.CanvasObject) {
		if e, ok := o.(*ui.Entrada); ok && e.Rotulo == rotulo {
			hay = true
		}
	})
	return hay
}
