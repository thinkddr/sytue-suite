// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// TestCrearUnAlbumEsElMasFlotante: en «Álbumes» el «+» flotante pregunta el título y lo
// crea; era un formulario siempre abierto sobre las tarjetas. En un teléfono la pregunta
// cabe en la pantalla.
func TestCrearUnAlbumEsElMasFlotante(t *testing.T) {
	s := &servicioFalso{fotos: fotosDelServicio(3), porPagina: 3}
	a, w := appDePrueba(t, s)
	w.Resize(fyne.NewSize(390, 740))
	a.Arrancar()
	a.Ir(RutaAlbumes)
	if !a.capaAnyadir.Visible() || a.anyadir.Nombre != a.v.Traduce("albums.new") {
		t.Fatalf("el «+» de «Álbumes» se ve %v y crea %q", a.capaAnyadir.Visible(), a.anyadir.Nombre)
	}
	test.Tap(a.anyadir)
	var campo *ui.Entrada
	recorrer(w.Canvas().Overlays().Top(), fyne.Position{}, func(o fyne.CanvasObject, _ fyne.Position) {
		if e, es := o.(*ui.Entrada); es {
			campo = e
		}
	})
	if campo == nil {
		t.Fatal("el «+» no pregunta el título")
	}
	if fin := w.Canvas().Capture().Bounds().Dx(); campo.Size().Width <= 0 || campo.Size().Width > float32(fin) {
		t.Errorf("el campo mide %v en una pantalla de %d", campo.Size().Width, fin)
	}
	campo.PonerTexto("Viaje")
	campo.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	if contar(s, "POST /api/v1/albums") != 1 {
		t.Errorf("no se ha creado: %v", s.vistas())
	}
}
