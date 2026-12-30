// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package docus

import (
	"image/png"
	"os"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/nucleo/office/model"
)

const (
	contratoAntes = `<h1>Contrato de suministro</h1><p>El plazo de entrega es de treinta días desde la firma.</p>` +
		`<p>El transporte corre por cuenta del comprador.</p><ul><li>Material</li><li>Montaje</li></ul>` +
		`<table><tbody><tr><td>Concepto</td><td>Importe</td></tr><tr><td>Portes</td><td>120</td></tr></tbody></table><hr><p>En Madrid.</p>`
	contratoAhora = `<h1>Contrato de suministro</h1><p>El plazo de entrega es de cuarenta días naturales desde la firma.</p>` +
		`<ul><li>Material</li><li>Montaje</li><li>Garantía de dos años</li></ul>` +
		`<table><tbody><tr><td>Concepto</td><td>Importe</td></tr><tr><td>Seguro</td><td>80</td></tr></tbody></table>` +
		`<p>En <b>Madrid</b>.</p><p>Firmado por las dos partes.</p>`
)

func comparado(antes, ahora string) (string, int) {
	return model.CompararHTML(antes, ahora, model.OpcionesComparar{
		Autor: model.AutorDeMarcas{Nombre: "Ana", ID: "ana", TS: 1_700_000_000_000}, Formato: true, Dueno: true,
	})
}

// TestPonerLaComparacion: lo comparado se pone en UN paso de deshacer, el panel enseña cada cambio
// donde está, y rechazarlo todo devuelve el documento de partida.
func TestPonerLaComparacion(t *testing.T) {
	f := folioCon(t, contratoAhora)
	inicial := f.doc.HTML()
	html, n := comparado(contratoAntes, contratoAhora)
	if !f.PonerComparacion(html) {
		t.Fatal("lo comparado no se entiende")
	}
	cs := f.CambiosRastreados()
	if len(cs) != n || n == 0 {
		t.Fatalf("%d cambios en el panel y %d en la comparación", len(cs), n)
	}
	for i, c := range cs {
		f.ResaltarCambio(i)
		if len(f.revisado) == 0 || len(f.rectangulosDe(f.revisado[0])) == 0 {
			t.Errorf("%s «%s» no se puede señalar", c.Clase, c.Texto)
		}
	}
	if !f.ResolverCambios(false) || f.doc.HTML() != folioCon(t, contratoAntes).doc.HTML() {
		t.Errorf("rechazar todo: %s", f.doc.HTML())
	}
	f.deshacer()
	f.deshacer()
	if f.doc.HTML() != inicial {
		t.Errorf("deshacer la comparación: %s", f.doc.HTML())
	}
	if f.PonerComparacion(`<p>a</p><iframe src="x"></iframe>`) || f.doc.HTML() != inicial {
		t.Error("lo que no se entiende no se pone")
	}
}

// TestLaComparacionSeVe pinta el documento comparado con el panel abierto (SYTUE_CAPTURA_COMPARAR)
// y el cuadro de comparar (SYTUE_CAPTURA_COMPARAR_CUADRO).
func TestLaComparacionSeVe(t *testing.T) {
	html, _ := comparado(contratoAntes, contratoAhora)
	a := appDePrueba(t, &servicioDocs{rol: "owner", html: html})
	a.T = traductorDeParidad(t)
	a.loc = "es"
	a.AbrirID("d1", "Contrato")
	a.abierto.ctx.AbrirPanel(editor.PanelRevision)
	w := test.NewTempWindow(t, a.Objeto())
	w.SetPadded(false)
	w.Resize(fyne.NewSize(1280, 744))
	c := w.Canvas()
	guardarCaptura(t, c, "SYTUE_CAPTURA_COMPARAR")
	marcas := map[string]model.ClaseMarca{}
	for _, b := range a.abierto.folio.bloques {
		marcas[b.Texto()] = b.Base.Pista.Clase
	}
	for texto, clase := range map[string]model.ClaseMarca{
		"El plazo de entrega es de treintacuarenta días naturales desde la firma.": "",
		"El transporte corre por cuenta del comprador.":                            model.MarcaBorrado,
		"Garantía de dos años":                                                     model.MarcaInsercion,
		"Portes":                                                                   model.MarcaBorrado,
		"Seguro":                                                                   model.MarcaInsercion,
		"En Madrid.":                                                               model.MarcaFormato,
		"":                                                                         model.MarcaBorrado, // la raya
	} {
		if marcas[texto] != clase {
			t.Errorf("«%s» lleva la marca %q y es %q", texto, marcas[texto], clase)
		}
	}
	a.abierto.ctx.AbrirComparar(a.abierto.folio)
	guardarCaptura(t, c, "SYTUE_CAPTURA_COMPARAR_CUADRO")
}

func guardarCaptura(t *testing.T, c fyne.Canvas, variable string) {
	t.Helper()
	ruta := os.Getenv(variable)
	if ruta == "" {
		return
	}
	f, err := os.Create(ruta)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, c.Capture()); err != nil {
		t.Fatal(err)
	}
}
