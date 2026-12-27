// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// TestConUnaCapaLasTeclasNoTocanLoDeDetras: con un diálogo o un menú abierto y el foco en nada
// —basta pulsar en su fondo—, las teclas del cuaderno no hacen nada.
//
// VISTO EN ROJO: la «n» creaba una nota detrás del diálogo, Escape quitaba la selección, y
// deshacer, «Ir a» y el modo concentración también iban.
func TestConUnaCapaLasTeclasNoTocanLoDeDetras(t *testing.T) {
	p, w := montarCaptura(t, 1280, 800, "list")
	c := w.Canvas()
	p.lienzo.Seleccionada = "n1"
	p.Repintar()
	c.Overlays().Add(canvas.NewRectangle(nil))
	c.Unfocus()
	mandar := func() {
		c.OnTypedRune()('n')
		c.OnTypedKey()(&fyne.KeyEvent{Name: fyne.KeyEscape})
		p.atajo(p.alternarConcentracion)()
		p.atajo(p.abrirIrA)()
	}
	mandar()
	if p.creando || p.lienzo.Seleccionada != "n1" || p.concentrado || len(c.Overlays().List()) != 1 {
		t.Errorf("con una capa: creando %v, elegida %q, concentrado %v y %d capas",
			p.creando, p.lienzo.Seleccionada, p.concentrado, len(c.Overlays().List()))
	}
	c.Overlays().Remove(c.Overlays().Top())
	mandar()
	if p.lienzo.Seleccionada != "" || !p.concentrado || len(c.Overlays().List()) != 1 {
		t.Errorf("sin ella: elegida %q, concentrado %v y %d capas", p.lienzo.Seleccionada, p.concentrado, len(c.Overlays().List()))
	}
}

// TestIrAUnaNotaDelDiarioAbreElDia: llegar a una nota de un día —desde la búsqueda, las fijadas,
// un aviso o un enlace— la enseña aunque el diario se hubiera dejado en Semana.
//
// VISTO EN ROJO: se quedaba en la semana, donde la nota es una línea sin elegir.
func TestIrAUnaNotaDelDiarioAbreElDia(t *testing.T) {
	p, _ := pantallaConServicio(t, nil, api.Note{ID: "a", NotebookID: "d1"})
	p.activo = DeCuaderno(api.Notebook{ID: "d1", Layout: "list", DailyDate: "2026-10-01"})
	p.cuadernos = append(p.cuadernos, p.activo)
	for _, desde := range []string{"d1", "c1"} {
		p.dia.vista = VistaSem
		if desde == "c1" {
			p.activo = p.cuadernos[0]
		}
		p.abrirResultado(api.NoteHit{ID: "a", NotebookID: "d1"})
		if p.vistaDiario() != VistaDia || p.activo.ID != "d1" || p.lienzo.Seleccionada != "a" {
			t.Errorf("desde %s: vista %q, cuaderno %s, nota %q", desde, p.vistaDiario(), p.activo.ID, p.lienzo.Seleccionada)
		}
	}
}
