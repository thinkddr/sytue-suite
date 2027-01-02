// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package docus

import (
	"slices"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/software"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/lectura"
	"git.sytue.eu/sytue/one/apps/nucleo/sistema/voz"
)

func leidos(f *Folio) (textos []string, desde, letra int) {
	ps, desde, letra := f.loQueSeLee()
	for _, p := range ps {
		textos = append(textos, p.texto)
	}
	return textos, desde, letra
}

// TestQueSeLeeEnVozAlta: los casos de `docs-lectura.test.ts`.
func TestQueSeLeeEnVozAlta(t *testing.T) {
	f := folioCon(t, `<div data-doc-header="">Encabezado</div><h1>Título</h1>`+
		`<p>Con <b>negrita</b> y <del data-track="del" data-author="A" data-author-id="a" data-ts="1">lo de antes</del>lo nuevo.</p><p><br></p><p>  </p>`+
		`<ul><li>Uno<ul><li>Dentro</li></ul></li></ul><table><tbody><tr><td>A</td><td>B</td></tr></tbody></table>`)
	textos, desde, _ := leidos(f)
	if quiero := []string{"Título", "Con negrita y lo nuevo.", "Uno", "Dentro", "A", "B"}; !slices.Equal(textos, quiero) || desde != 0 {
		t.Errorf("se lee %q desde el %d", textos, desde)
	}
	f = folioCon(t, `<p>Uno dos</p><p><b>Tres</b> cuatro</p><p></p>`)
	f.conCursor = true
	for _, c := range [][4]int{{0, 4, 0, 4}, {1, 7, 1, 7}, {0, 7, 1, 0}, {2, 0, 0, 0}} {
		f.cur, f.anc = punto{c[0], c[1]}, punto{c[0], c[1]}
		if _, desde, letra := leidos(f); desde != c[2] || letra != c[3] {
			t.Errorf("con el cursor en %v empieza por el %d, letra %d", f.cur, desde, letra)
		}
	}
}

// TestLeerEnVozAltaMarcaLaFrase: con la franja de sus mandos, la frase marcada donde esté su párrafo, y
// nada al acabar, al dejar el documento o si no hay voz.
func TestLeerEnVozAltaMarcaLaFrase(t *testing.T) {
	a, b, c := lectura.HablarCon, lectura.Voces, lectura.FraseImposible
	defer func() { lectura.HablarCon, lectura.Voces, lectura.FraseImposible = a, b, c }()
	var dicho []string
	var fin func()
	callada := 0
	lectura.HablarCon = func(texto, _, _ string, _ float64, acabar func()) (func(), error) {
		dicho, fin = append(dicho, texto), acabar
		return func() { callada++ }, nil
	}
	lectura.Voces, lectura.FraseImposible = func(string) []string { return nil }, 0

	f := folioCon(t, `<p>Uno</p><p>Dos y <b>dos</b></p><p>Tres</p>`)
	cv := software.NewCanvas()
	cv.SetContent(f)
	cv.Resize(fyne.NewSize(900, 700))
	f.conCursor, f.cur, f.anc = true, punto{1, 0}, punto{1, 0}
	if f.Franja() != nil {
		t.Fatal("hay franja sin leer")
	}
	f.AlternarVoz()
	if !f.Leyendo() || f.dicho == nil || *f.dicho != (coincidencia{b: 1, desde: 0, hasta: 9}) {
		t.Fatalf("lee %q y marca %+v", dicho, f.dicho)
	}
	franja := f.Franja()
	if ancha, estrecha := franja.AltoPara(900), franja.AltoPara(200); ancha <= 0 || estrecha <= ancha {
		t.Errorf("la franja mide %v, y en estrecho %v", ancha, estrecha)
	}
	// Un párrafo nuevo delante no le quita el sitio, y lo que ya no dice lo mismo no se marca.
	f.cur, f.anc = punto{0, 3}, punto{0, 3}
	f.Mandar(editor.InsertarTexto, "\n")
	f.Mandar(editor.InsertarRegla, "")
	fin()
	if f.dicho == nil || f.bloques[f.dicho.b].Texto() != "Tres" {
		t.Errorf("tras escribir delante marca %+v", f.dicho)
	}
	fin()
	if f.Leyendo() || f.dicho != nil || f.Franja() != nil || !slices.Equal(dicho, []string{"Dos y dos", "Tres"}) {
		t.Errorf("al acabar sigue: %q", dicho)
	}

	f.AlternarVoz()
	antes := callada
	CallarVoz()
	if callada == antes || f.Leyendo() {
		t.Error("al dejar el documento no se calla")
	}
	lectura.HablarCon = func(string, string, string, float64, func()) (func(), error) { return nil, voz.ErrNoDisponible }
	avisos := []string{}
	f.ctx.Avisar = func(titulo, _ string) { avisos = append(avisos, titulo) }
	f.AlternarVoz()
	if f.Leyendo() || !slices.Equal(avisos, []string{"pdf.speak.unsupported"}) {
		t.Errorf("sin voz avisa de %q", avisos)
	}
}
