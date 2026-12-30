// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package editor

import (
	"image/png"
	"os"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/tokens"
)

// TestLosAvataresDeLaCabecera: como `EditorHeader.tsx`: cuatro como mucho, con las dos letras del
// nombre —o de su identificador si aún no se conoce— y el color de su cursor; el grupo dice
// cuántos son en total. Ni en el teléfono ni sin nadie más.
func TestLosAvataresDeLaCabecera(t *testing.T) {
	test.NewTempApp(t)
	ctx := &Contexto{Tipo: Documento, Titulo: "Plan", Loc: "es", T: func(clave string, v i18n.Vars) string {
		if clave == "header.peers" && v["count"] == 5 {
			return "cinco"
		}
		return clave
	}}
	c := NuevaCabecera(ctx, func() {})
	w := test.NewTempWindow(t, c)
	poner := func(ancho float32, ps ...Presente) {
		ctx.Presentes = ps
		w.Resize(fyne.NewSize(ancho, 60))
		c.Resize(fyne.NewSize(ancho, c.Alto(ancho)))
		c.Sincronizar()
		c.Refresh()
	}
	poner(1200)
	if c.presentes.Visible() {
		t.Error("sin nadie más no hay avatares")
	}
	gente := []Presente{{"sub-ana", "Ana Ruiz"}, {"q7", ""}, {"c", "Çelik"}, {"d", "Dan"}, {"e", "Eva"}}
	poner(1200, gente...)
	if !c.presentes.Visible() || len(c.presentes.fila.Objects) != 4 || c.presentes.AccessibilityLabel() != "cinco" {
		t.Fatalf("visible %v, %d avatares, «%s»", c.presentes.Visible(), len(c.presentes.fila.Objects), c.presentes.AccessibilityLabel())
	}
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	for i, q := range []struct{ letras, nombre string }{{"AN", "Ana Ruiz"}, {"Q7", "header.peer"}, {"ÇE", "Çelik"}, {"DA", "Dan"}} {
		p := c.presentes.fila.Objects[i].(*ui.Pista)
		a := p.Hijo.(*avatarPresente)
		if a.letras.Text != q.letras || a.AccessibilityLabel() != q.nombre || p.Rotulo != q.nombre {
			t.Errorf("el %d: %q, %q", i, a.letras.Text, a.AccessibilityLabel())
		}
		if a.disco.FillColor != tema.Color(tokens.Persona(gente[i].ID), v) {
			t.Errorf("el %d no lleva el color de su cursor", i)
		}
	}
	if d := c.presentes.Position().X + c.presentes.Size().Width; d > c.comentarios.Position().X {
		t.Errorf("acaban en %v y el botón de comentarios empieza en %v", d, c.comentarios.Position().X)
	}
	if ruta := os.Getenv("SYTUE_CAPTURA_PRESENTES"); ruta != "" {
		f, err := os.Create(ruta)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		if err := png.Encode(f, w.Canvas().Capture()); err != nil {
			t.Fatal(err)
		}
	}
	poner(600, gente...)
	if c.presentes.Visible() {
		t.Error("por debajo de md no caben")
	}
	poner(1200)
	if c.presentes.Visible() || c.presentes.MinSize().Width != 0 {
		t.Error("se han ido y siguen los avatares")
	}
}
