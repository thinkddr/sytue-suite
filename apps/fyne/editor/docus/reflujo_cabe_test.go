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

// TestElFolioEnReflujoCabeEnLaVista: por debajo de 768 el folio se maqueta al ancho de
// la vista, y el papel tiene que caber en ella. El desplazador colocaba la página con
// el ancho de ANTES —el A4, 794— porque el folio cambiaba el ancho del reflujo después
// de que el desplazador midiera: el papel de 354 salía centrado en 794, a x = 238, y
// en un teléfono de 390 se leía cortado por la derecha. Pasaba al estrechar la ventana
// (o girar una tableta) y al abrir directamente estrecho.
func TestElFolioEnReflujoCabeEnLaVista(t *testing.T) {
	tr, err := i18n.New("es", i18n.Common(), catalogos.Docs())
	if err != nil {
		t.Fatal(err)
	}
	comprobar := func(f *Folio, cuando string) {
		t.Helper()
		if !f.enReflujo() {
			t.Fatalf("%s: a 390 el folio no está en reflujo", cuando)
		}
		vista := f.scroll.Size().Width
		if p := f.pag.Size().Width; p > vista {
			t.Errorf("%s: la página mide %v de ancho y la vista %v", cuando, p, vista)
		}
		x, _ := f.pag.origen()
		if izq := x - MargenReflujo; izq < 0 || izq+f.anchoReflujo > vista+0.5 {
			t.Errorf("%s: el papel va de %v a %v y la vista mide %v", cuando, izq, izq+f.anchoReflujo, vista)
		}
		if f.scroll.Offset.X != 0 {
			t.Errorf("%s: la vista queda desplazada %v de lado", cuando, f.scroll.Offset.X)
		}
	}
	nuevo := func(ancho float32) (*Folio, fyne.Window) {
		ctx := &editor.Contexto{Tipo: editor.Documento, Zoom: 100, Regla: true, ModoMovil: true, T: tr.T}
		f := NuevoFolio(ctx)
		ctx.Lienzo = f
		if !f.Cargar("<h1>Propuesta de reforma de la oficina</h1><p>Esta propuesta resume el alcance.</p>") {
			t.Fatal("no se cargó el documento")
		}
		w := test.NewTempWindow(t, f)
		w.SetPadded(false)
		w.Resize(fyne.NewSize(ancho, 800))
		return f, w
	}

	f, w := nuevo(1024)
	if f.enReflujo() {
		t.Fatal("a 1024 el folio no va en reflujo")
	}
	w.Resize(fyne.NewSize(390, 800))
	comprobar(f, "al estrechar de 1024 a 390")

	f, _ = nuevo(390)
	comprobar(f, "al abrir a 390")
}
