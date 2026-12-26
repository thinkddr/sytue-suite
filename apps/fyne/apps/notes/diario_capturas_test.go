// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"fmt"
	"testing"
	"time"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// Las capturas del diario, en los dos temas y en escritorio y teléfono: las que se
// comparan con las de la web. Sin `SYTUE_CAPTURAS` solo comprueban que pinta.
func TestLasCapturasDelDiario(t *testing.T) {
	for _, v := range []tema.Variante{tema.Claro, tema.Oscuro} {
		for _, tam := range []fyne.Size{{Width: 1280, Height: 800}, {Width: 390, Height: 844}} {
			nombre := fmt.Sprintf("diario-%dx%d-%s", int(tam.Width), int(tam.Height), map[tema.Variante]string{tema.Claro: "claro", tema.Oscuro: "oscuro"}[v])
			t.Run(nombre, func(t *testing.T) {
				conTema(t, v)
				p, w := montarCaptura(t, tam.Width, tam.Height, "list")
				hoy := time.Now().Format(time.DateOnly)
				c := DeCuaderno(api.Notebook{ID: "d1", Title: hoy, Color: "#86198f", Layout: "list", DailyDate: hoy, NoteCount: 6, OwnerSub: "yo"})
				p.Yo = func() string { return "yo" }
				p.cuadernos = append(p.cuadernos, c)
				p.activo = c
				p.notas = DeNotas(notasDelDiario())
				p.Repintar()
				if img := w.Canvas().Capture(); img.Bounds().Dx() == 0 {
					t.Fatal("la captura ha salido vacía")
				}
				capturar(t, w, nombre)
			})
		}
	}
}

func notasDelDiario() []api.Note {
	return []api.Note{
		{ID: "a", NotebookID: "d1", Kind: "todo", Title: "Llamar a la gestoría", Checked: true},
		{ID: "b", NotebookID: "d1", Kind: "todo", Title: "Revisar el presupuesto de octubre"},
		{ID: "c", NotebookID: "d1", Kind: "text", Content: "<p>La reunión se mueve al jueves a las 10:00.</p>"},
		{ID: "d", NotebookID: "d1", Kind: "text", Content: "<hr>"},
		{ID: "e", NotebookID: "d1", Kind: "link", Title: "sytue.eu", Data: []byte(`{"url":"https://sytue.eu"}`)},
		{ID: "f", NotebookID: "d1", Kind: "text", Pinned: true, Content: "<p>Ideas para el viaje: Lisboa o Oporto.</p>"},
	}
}

func conTema(t *testing.T, v tema.Variante) {
	t.Helper()
	nombre := "claro"
	if v == tema.Oscuro {
		nombre = "oscuro"
	}
	tema.Elegir(nombre)
	fyne.CurrentApp().Settings().SetTheme(tema.Sytue{})
	t.Cleanup(func() {
		tema.Elegir("")
		fyne.CurrentApp().Settings().SetTheme(tema.Sytue{})
	})
}

// TestEnElTelefonoLaCabeceraDelDiaEsUnaFila: por debajo de `sm` las flechas, «Hoy»,
// «Ir a…» y las acciones bajan a su línea bajo el título (`flex-wrap`) y van EN FILA,
// partiendo solo si no caben. Iban en una columna de 20 px pegada al borde: «Hoy» encima
// de «2026», «Ir a» cortado en x=0 y los iconos sobre la tira de la semana. Era el
// `FilaAuto{Derecha: 1}` que las envolvía: le daba a la fila su ancho mínimo, y el de
// una fila que parte (`AlAnchoFluido`) es 0.
//
// Visto en ROJO a mano el 2026-12-22: con aquel envoltorio «Hoy» e «Ir a…» medían 0 de
// ancho, uno 36 px debajo del otro; y quitado, la fila iba empujada a la derecha (la
// flecha en x=156) cuando la web la deja al principio de su línea.
func TestEnElTelefonoLaCabeceraDelDiaEsUnaFila(t *testing.T) {
	conTema(t, tema.Claro)
	p, w := montarCaptura(t, 390, 844, "list")
	hoy := time.Now().Format(time.DateOnly)
	c := DeCuaderno(api.Notebook{ID: "d1", Title: hoy, Color: "#86198f", Layout: "list", DailyDate: hoy, NoteCount: 6, OwnerSub: "yo"})
	p.Yo = func() string { return "yo" }
	p.cuadernos = append(p.cuadernos, c)
	p.activo = c
	p.notas = DeNotas(notasDelDiario())
	p.Repintar()
	d := fyne.CurrentApp().Driver()
	botones := map[string]*ui.Boton{}
	recorrer(w.Content(), func(o fyne.CanvasObject) {
		if b, ok := o.(*ui.Boton); ok && b.Visible() {
			if _, ya := botones[b.Texto]; !ya {
				botones[b.Texto] = b
			}
		}
	})
	bHoy, bIrA := botones[p.tr.T("daily.today", nil)], botones[p.tr.T("daily.goToDate", nil)]
	if bHoy == nil || bIrA == nil {
		t.Fatalf("no están «Hoy» e «Ir a…» en la cabecera: %v", botones)
	}
	ph, pi := d.AbsolutePositionForObject(bHoy), d.AbsolutePositionForObject(bIrA)
	if ph.Y != pi.Y || pi.X < ph.X+bHoy.Size().Width {
		t.Errorf("«Hoy» en %v (mide %v) e «Ir a…» en %v: no van en fila", ph, bHoy.Size(), pi)
	}
	// Al principio de la línea, bajo el título: las flechas no llevan `ml-auto`.
	var anterior *ui.BotonIcono
	recorrer(w.Content(), func(o fyne.CanvasObject) {
		if b, ok := o.(*ui.BotonIcono); ok && anterior == nil && b.Icono == iconos.ChevronIzquierda {
			anterior = b
		}
	})
	if anterior == nil {
		t.Fatal("no está la flecha del día anterior")
	}
	if x := d.AbsolutePositionForObject(anterior).X; x > tema.Espacio(4)+0.5 {
		t.Errorf("la flecha del día anterior empieza en x=%v: la fila va empujada a la derecha", x)
	}
	if bIrA.Size().Width < bIrA.MinSize().Width-0.5 {
		t.Errorf("«Ir a…» mide %v y pide %v: va recortado", bIrA.Size().Width, bIrA.MinSize().Width)
	}
}
