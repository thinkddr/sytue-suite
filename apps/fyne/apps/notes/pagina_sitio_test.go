// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"fmt"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// TestUnaPaginaSeQuedaDondeEstaba: buscar, la papelera, las fijadas y una nota compartida
// siguen donde estaban cuando algo las repinta —restaurar una, un guardado, la red—, y otra
// página empieza por arriba.
//
// VISTO EN ROJO: cada repintado hacía un desplazador nuevo. Restaurar la nota 60 de la papelera
// devolvía a la primera, y una nota compartida larga se iba arriba mientras se escribía en ella.
func TestUnaPaginaSeQuedaDondeEstaba(t *testing.T) {
	p, w := montarCaptura(t, 1280, 700, "list")
	notas := make([]Nota, 0, 80)
	hits := make([]api.NoteHit, 0, 80)
	largo := ""
	for i := range 80 {
		n := api.Note{ID: fmt.Sprint("n", i), NotebookID: "x", Kind: "text", Title: fmt.Sprint("Nota ", i)}
		notas = append(notas, DeNota(n))
		hits = append(hits, api.NoteHit{ID: n.ID, NotebookID: "x", Title: n.Title, Kind: "text"})
		largo += fmt.Sprintf("<p>línea %d</p>", i)
	}
	p.papelera.Notas, p.papelera.Fase = notas, Exito
	p.busqueda.Resultados, p.busqueda.Fase, p.busqueda.Buscada, p.busqueda.Consulta = hits, Exito, "nota", "nota"
	p.fijadas.Notas, p.fijadas.Fase = hits, Exito
	p.comp.fase, p.comp.abierta = Exito, "n1"
	p.comp.notas = []api.NotaCompartida{{Note: api.Note{ID: "n1", NotebookID: "x", Kind: "text", Content: largo}, Permiso: api.NivelEditar}}
	desplazador := func() (s *container.Scroll) {
		w.Canvas().Capture()
		recorrerInterno(w.Content(), func(o fyne.CanvasObject) {
			if x, es := o.(*container.Scroll); es && x.Content != nil && x.Size().Height > 400 && x.Content.MinSize().Height > 1000 {
				s = x
			}
		})
		if s == nil {
			t.Fatalf("%v: no hay nada que desplazar", p.vista)
		}
		return s
	}
	for _, vista := range []Vista{VistaPapelera, VistaBusqueda, VistaFijadas, VistaCompartidas} {
		p.vista = vista
		p.Repintar()
		s := desplazador()
		if s.Offset.Y != 0 {
			t.Errorf("%v empieza en %.0f", vista, s.Offset.Y)
		}
		s.ScrollToOffset(fyne.NewPos(0, 500))
		p.Repintar()
		if y := desplazador().Offset.Y; y != 500 {
			t.Errorf("%v: repintada, pasa de 500 a %.0f", vista, y)
		}
	}
	// Al volver a una por la barra lateral se empieza por arriba, como en la web.
	p.vista = VistaCuaderno
	p.Repintar()
	p.vista = VistaCompartidas
	p.Repintar()
	if y := desplazador().Offset.Y; y != 0 {
		t.Errorf("al volver a la página, empieza en %.0f", y)
	}
}
