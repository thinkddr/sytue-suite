// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"encoding/json"
	"fmt"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// muchasNotas son sesenta de un cuaderno, más de las que caben en la ventana. Las impares, tareas
// hechas.
func muchasNotas(cuaderno string) []api.Note {
	notas := make([]api.Note, 60)
	for i := range notas {
		notas[i] = api.Note{ID: fmt.Sprintf("%s-%d", cuaderno, i), NotebookID: cuaderno, Kind: "text", Title: fmt.Sprint("Nota ", i), Col: i % NumColumnas, X: 24, Y: i * 90, Position: i}
		if i%2 == 1 {
			notas[i].Kind, notas[i].Checked = "todo", true
		}
	}
	return notas
}

// aLaVista dice si la tarjeta de la nota cae entera en lo que enseña el desplazador.
func aLaVista(p *Pantalla, id string) bool {
	t := p.lienzo.vivas[id]
	if t == nil || t.fuera {
		return false
	}
	d, s := fyne.CurrentApp().Driver(), p.desplazador
	arriba, desde := d.AbsolutePositionForObject(t).Y, d.AbsolutePositionForObject(s).Y
	return arriba >= desde && arriba+t.Size().Height <= desde+s.Size().Height
}

func pantallaLarga(t *testing.T, vista Disposicion) (*Pantalla, *servicioFalso) {
	t.Helper()
	test.NewTempApp(t)
	lista := func(c string) string {
		b, err := json.Marshal(map[string]any{"notes": muchasNotas(c)})
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	p, falso := pantallaConServicio(t, map[string]string{
		"GET /notebooks/c2/notes/page": lista("c2"),
		"GET /notebooks/c1/notes/page": lista("c1"),
		"POST /notebooks/c1/notes":     `{"id":"n9","notebook_id":"c1","kind":"text","title":"Nueva","position":60}`,
	}, muchasNotas("c1")...)
	p.cuadernos[1].Vista = vista
	p.activo.Vista, p.cuadernos[0].Vista, p.cuadernoLeido = vista, vista, "c1"
	montar(t, p)
	return p, falso
}

// TestLaNotaALaQueSeLlegaSeVe: un resultado de la búsqueda, un enlace, una tarea o «Ir a»
// llevan a la nota y no al principio de su cuaderno, como en NotesApp.tsx («la nota a la que
// se ha llegado se lleva a la vista en cuanto está pintada»).
//
// VISTO EN ROJO (2026-12-27): quedaba elegida cincuenta notas más abajo, sin que se viera.
func TestLaNotaALaQueSeLlegaSeVe(t *testing.T) {
	for _, vista := range []Disposicion{Lista, Columnas, Libre} {
		t.Run(fmt.Sprint("disposición ", int(vista)), func(t *testing.T) {
			p, _ := pantallaLarga(t, vista)
			p.abrirResultado(api.NoteHit{ID: "c1-50", NotebookID: "c1"})
			if !aLaVista(p, "c1-50") {
				t.Error("en el mismo cuaderno no se ve")
			}
			p.abrirResultado(api.NoteHit{ID: "c1-49", NotebookID: "c1"})
			if !aLaVista(p, "c1-49") {
				t.Error("la de al lado no se ve")
			}
			// Una vez allí, la página es de quien la lee.
			p.desplazador.ScrollToTop()
			p.Repintar()
			if p.desplazador.Offset.Y != 0 {
				t.Error("un repintado la devuelve a la nota")
			}
			p.abrirResultado(api.NoteHit{ID: "c2-50", NotebookID: "c2"})
			esperar(t, func() bool { return p.cuadernoLeido == "c2" })
			if !aLaVista(p, "c2-50") {
				t.Error("en otro cuaderno no se ve")
			}
		})
	}
}

// TestLlegarAUnaNotaQuitaLoQueLaEsconde: con un filtro que la oculta, ir a ella lo quita, como
// en «Archivos del cuaderno» de la web; el que la deja ver se queda.
//
// VISTO EN ROJO (2026-12-27): se quedaba el cuaderno filtrado, sin la nota, como si pulsar no
// hiciera nada.
func TestLlegarAUnaNotaQuitaLoQueLaEsconde(t *testing.T) {
	p, _ := pantallaLarga(t, Lista)
	p.enfoque = "pending"
	p.Repintar()
	p.abrirResultado(api.NoteHit{ID: "c1-51", NotebookID: "c1"})
	if p.enfoque != "all" || !aLaVista(p, "c1-51") {
		t.Errorf("con el enfoque %q, la nota se ve: %v", p.enfoque, aLaVista(p, "c1-51"))
	}
	p.filtro = "Nota 5"
	p.Repintar()
	p.abrirResultado(api.NoteHit{ID: "c1-52", NotebookID: "c1"})
	if p.filtro != "Nota 5" || !aLaVista(p, "c1-52") {
		t.Errorf("con el filtro %q, la nota se ve: %v", p.filtro, aLaVista(p, "c1-52"))
	}
	p.abrirResultado(api.NoteHit{ID: "c2-7", NotebookID: "c2"})
	esperar(t, func() bool { return p.cuadernoLeido == "c2" })
	if p.filtro != "" || !aLaVista(p, "c2-7") {
		t.Errorf("con el filtro %q del cuaderno anterior, la nota se ve: %v", p.filtro, aLaVista(p, "c2-7"))
	}
}

// TestLoQueSeCapturaSeVe: la nota nueva va al final, y la que se mueve con Alt+flechas sigue a
// la vista.
//
// VISTO EN ROJO (2026-12-27, en la ventana de verdad): escribir y pulsar Intro en un cuaderno
// largo no cambiaba nada en la pantalla.
func TestLoQueSeCapturaSeVe(t *testing.T) {
	p, _ := pantallaLarga(t, Lista)
	if err := p.crear(api.NoteInput{Kind: "text", Title: "Nueva"}); err != nil {
		t.Fatal(err)
	}
	if !aLaVista(p, "n9") {
		t.Error("la nota recién creada no se ve")
	}
	p.desplazador.ScrollToTop()
	p.lienzo.Seleccionada = "c1-3"
	p.Repintar()
	for i := range 30 {
		p.moverConTeclado(fyne.KeyDown)
		esperar(t, func() bool { return len(p.enMovimiento) == 0 })
		if !aLaVista(p, "c1-3") {
			t.Fatalf("a las %d pulsaciones se pierde de vista", i+1)
		}
	}
}

// TestAtrasVuelveADondeSeEstaba: al cuaderno del que se salió por un enlace se vuelve por donde
// iba, y no a su principio (`deVuelta` en NotesApp.tsx).
//
// VISTO EN ROJO (2026-12-27): volvía arriba del todo.
func TestAtrasVuelveADondeSeEstaba(t *testing.T) {
	p, _ := pantallaLarga(t, Lista)
	p.abrirResultado(api.NoteHit{ID: "c1-30", NotebookID: "c1"})
	p.desplazador.ScrollToOffset(fyne.NewPos(0, p.desplazador.Offset.Y+60))
	y := p.desplazador.Offset.Y
	p.abrirResultado(api.NoteHit{ID: "c2-5", NotebookID: "c2"})
	esperar(t, func() bool { return p.cuadernoLeido == "c2" })
	p.recorrer(-1)
	esperar(t, func() bool { return p.cuadernoLeido == "c1" })
	if got := p.desplazador.Offset.Y; got != y {
		t.Errorf("se dejó en %.0f y vuelve a %.0f", y, got)
	}
}
