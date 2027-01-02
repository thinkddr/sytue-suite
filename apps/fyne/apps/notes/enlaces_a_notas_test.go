// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// TestUnaNotaNoSeLlamaComoLaQueEnlaza: los `links[]` a notas de una nota de texto salen de lo que
// dice; una referencia, que ES su enlace, sí toma su nombre.
//
// VISTO EN ROJO (2026-12-27, en la ventana de verdad): al enlazar «Comprar cajas» desde una nota
// sin título, la nota se titulaba «Comprar cajas».
func TestUnaNotaNoSeLlamaComoLaQueEnlaza(t *testing.T) {
	enlaces := []api.NoteLink{{TargetKind: "note", TargetID: "n9", Label: "Comprar cajas"}}
	p, _ := pantallaConServicio(t, nil,
		api.Note{ID: "a", NotebookID: "c1", Kind: "text", Content: "ver Comprar cajas", Links: enlaces},
		api.Note{ID: "b", NotebookID: "c1", Kind: "crossref", Position: 1, Links: enlaces})
	p.activo.Vista = Columnas
	montar(t, p)
	for id, quiero := range map[string]string{"a": p.tr.T("note.untitled", nil), "b": "Comprar cajas"} {
		var titulo string
		recorrerInterno(p.lienzo.vivas[id], func(o fyne.CanvasObject) {
			if b, ok := o.(*BotonTitulo); ok {
				titulo = b.Texto
			}
		})
		if titulo != quiero {
			t.Errorf("la nota %s se titula %q y no %q", id, titulo, quiero)
		}
	}
}

// TestSeguirUnEnlaceQuitaSuFicha: pulsar el enlace antes de que salga su ficha, o con ella abierta,
// la deja; no vuelve hasta que el puntero sale y entra otra vez.
//
// VISTO EN ROJO (2026-12-27, en la ventana de verdad): la ficha salía después de haber ido a la
// otra nota, suelta en la esquina de la ventana.
func TestSeguirUnEnlaceQuitaSuFicha(t *testing.T) {
	p, _ := pantallaConServicio(t, nil)
	pr := NuevaProsa(Leer(`<p><a href="https://notes.sytue.eu/?notebook=c1&amp;note=n9">la lista</a></p>`))
	pr.tr = p.tr
	pr.Previa = func(string, func()) (VistaPrevia, bool) { return VistaPrevia{Titulo: "Lista", Encontrada: true}, true }
	seguidos := 0
	pr.AlEnlace = func(string) { seguidos++ }
	w := test.NewWindow(pr)
	t.Cleanup(w.Close)
	w.Resize(fyne.NewSize(400, 200))
	en := fyne.PointEvent{Position: fyne.NewPos(12, 10)}
	encima := func() { pr.MouseMoved(&desktop.MouseEvent{PointEvent: en}) }
	encima()
	if pr.hrefPrevia == "" {
		t.Fatal("el puntero no está sobre el enlace")
	}
	pr.Tapped(&en)
	time.Sleep(retardoPrevia + 100*time.Millisecond)
	fyne.DoAndWait(func() {})
	if seguidos != 1 || pr.ficha != nil {
		t.Fatalf("seguido %d veces y con ficha: %v", seguidos, pr.ficha != nil)
	}
	pr.MouseOut()
	encima()
	esperar(t, func() bool { fyne.DoAndWait(func() {}); return pr.ficha != nil })
	pr.Tapped(&en)
	if pr.ficha != nil {
		t.Error("la ficha abierta sigue al pulsar")
	}
}

// TestQueApuntaAquiDiceComoEmpiezaLaNota: la nota sin título que enlaza a esta se conoce por su
// principio.
//
// VISTO EN ROJO (2026-12-27): decía «Nueva nota», y con dos sin título no había forma de saber
// cuál era cada una.
func TestQueApuntaAquiDiceComoEmpiezaLaNota(t *testing.T) {
	p, _ := pantallaConServicio(t, nil)
	for _, c := range []struct {
		nota   api.Note
		quiero string
	}{
		{api.Note{ID: "a", Title: "Mudanza", Content: "<p>x</p>"}, "Mudanza"},
		{api.Note{ID: "b", Content: "<p>ver <b>las cajas</b></p>"}, "ver las cajas"},
		{api.Note{ID: "c"}, p.tr.T("note.untitled", nil)},
	} {
		if o := p.filaRetroenlace(c.nota, func() {}, p.variante()); o.Rotulo != c.quiero {
			t.Errorf("la fila dice %q y no %q", o.Rotulo, c.quiero)
		}
	}
}
