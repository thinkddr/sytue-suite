// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"context"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/local/cuadernos"
	"git.sytue.eu/sytue/one/apps/nucleo/notas"
	"git.sytue.eu/sytue/one/apps/nucleo/offline"
)

// equipoPrivado es un cuaderno de una cuenta con el contenido cifrado: el repositorio de
// registros DE VERDAD y el diario del equipo, para montar la pantalla más de una vez.
type equipoPrivado struct {
	repo   api.NotesData
	diario *offline.Store
	c      api.Notebook
	id     string
}

func nuevoEquipoPrivado(t *testing.T) *equipoPrivado {
	t.Helper()
	x, err := cuadernos.AbrirCon(t.Context(), t.TempDir(), "ada", cuadernos.Opciones{})
	if err != nil {
		t.Fatal(err)
	}
	repo, err := x.Repositorio()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(repo.Close)
	c, err := repo.CreateNotebook(t.Context(), api.NotebookInput{Title: "Mudanza", Layout: "list"})
	if err != nil {
		t.Fatal(err)
	}
	n, err := repo.CreateNote(t.Context(), c.ID, api.NoteInput{Kind: "text", Title: "Compra", Content: "<p>leche</p>"})
	if err != nil {
		t.Fatal(err)
	}
	return &equipoPrivado{repo: repo, diario: almacenDePrueba(t), c: c, id: n.ID}
}

func (e *equipoPrivado) montar(t *testing.T) *Pantalla {
	t.Helper()
	work, err := notas.NewLocalWork(t.Context(), e.repo.PrivateStorageScope(), e.diario, func(context.Context) (func(), error) { return func() {}, nil })
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(work.Close)
	w := test.NewTempWindow(t, nil)
	p, err := NuevaPantallaPrivada(t.Context(), work, trInterno(t), "es", e.repo, nil, w)
	if err != nil {
		t.Fatal(err)
	}
	w.SetContent(p.Objeto())
	w.Resize(fyne.NewSize(1280, 800))
	p.activo = DeCuaderno(e.c)
	p.cuadernos = []Cuaderno{p.activo}
	p.notas, p.lienzo.Fase = DeNotas([]api.Note{e.nota(t)}), Exito
	return p
}

func (e *equipoPrivado) nota(t *testing.T) api.Note {
	t.Helper()
	lista, err := e.repo.ListNotes(t.Context(), e.c.ID)
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range lista {
		if n.ID == e.id {
			return n
		}
	}
	t.Fatal("la nota no está")
	return api.Note{}
}

// otroGuarda es otro dispositivo, que cambia el texto de la nota.
func (e *equipoPrivado) otroGuarda(t *testing.T, contenido string) {
	t.Helper()
	in := e.nota(t).Input()
	in.Content = contenido
	if _, err := e.repo.UpdateNote(t.Context(), e.id, e.c.ID, in); err != nil {
		t.Fatal(err)
	}
}

func sinPendientes(t *testing.T, p *Pantalla) {
	t.Helper()
	if q, err := p.vida().work.Pending(t.Context()); err != nil || q.Count != 0 {
		t.Errorf("en el diario quedan %d cosas de algo ya resuelto (%v)", q.Count, err)
	}
}

// Escribir, renombrar y seguir escribiendo, sin esperar entre medias, lo guarda todo. VISTO
// EN ROJO: el título y el texto no llegaban nunca los dos.
func TestEnPrivadoElTextoYElTituloSeGuardanLosDos(t *testing.T) {
	e := nuevoEquipoPrivado(t)
	p := e.montar(t)
	n, _ := p.nota(e.id)
	p.abrirEditor(n)
	teclear(p.edicion.editor.zona, " y")
	p.guardarEdicion(p.edicion)
	titulo := "La compra"
	p.lanzar(func() error { return p.editar(e.id, Parche{Titulo: &titulo}, true) })
	teclear(p.edicion.editor.zona, " miel")
	p.cerrarEditor()
	esperarDurante(t, 20*time.Second, func() bool {
		n := e.nota(t)
		return n.Title == titulo && n.Content == "<p>leche y miel</p>"
	})
	esperar(t, func() bool { return len(p.cambios) == 0 })
	sinPendientes(t, p)
	if n := len(p.avisos.Avisos()); n != 0 {
		t.Errorf("salen %d avisos", n)
	}
}

// Otro dispositivo ha cambiado la nota: en una cuenta cifrada también se pregunta. VISTO EN
// ROJO: el choque del repositorio no era el 409 del servicio, y salía «No se ha podido
// guardar» en cada intento, sin forma de elegir.
func TestEnPrivadoUnChoqueSePregunta(t *testing.T) {
	for nombre, elegir := range map[string]struct {
		f      func(p *Pantalla)
		quiero string
	}{
		"la mía":  {func(p *Pantalla) { c := p.conflicto; p.iniciar(func() { p.quedarmeConLaMia(c, func() {}) }) }, "<p>leche y miel</p>"},
		"la otra": {func(p *Pantalla) { p.adoptarLaOtra(p.conflicto) }, "<p>pan</p>"},
	} {
		t.Run(nombre, func(t *testing.T) {
			e := nuevoEquipoPrivado(t)
			p := e.montar(t)
			n, _ := p.nota(e.id)
			p.abrirEditor(n)
			e.otroGuarda(t, "<p>pan</p>")
			teclear(p.edicion.editor.zona, " y miel")
			p.cerrarEditor()
			esperar(t, func() bool { return p.conflicto != nil })
			elegir.f(p)
			esperar(t, func() bool { return p.conflicto == nil })
			if n, _ := p.nota(e.id); n.Contenido != elegir.quiero || e.nota(t).Content != elegir.quiero {
				t.Fatalf("en pantalla %q y guardada %q", n.Contenido, e.nota(t).Content)
			}
			sinPendientes(t, p)
			// Y se puede seguir escribiendo.
			mas := elegir.quiero + "<p>y más</p>"
			if err := p.editar(e.id, Parche{Contenido: &mas}, true); err != nil {
				t.Fatal(err)
			}
		})
	}
}

// Una petición que se quedó a medias y que el repositorio ya no admite no tapa los guardados
// que vienen después.
func TestEnPrivadoUnaEntregaViejaNoTapaLasSiguientes(t *testing.T) {
	e := nuevoEquipoPrivado(t)
	p := e.montar(t)
	work := p.vida().work
	n, _ := p.nota(e.id)
	in := n.Crudo.Input()
	in.Content = "<p>leche y</p>"
	d := borradorEdicion{Version: 2, NoteID: e.id, NotebookID: e.c.ID, Revision: "r1", FromInput: true, Input: in, ExpectedUpdatedAt: n.Crudo.UpdatedAt}
	if err := work.Write(t.Context(), notas.EspacioBorradores, "edicion:vieja", d); err != nil {
		t.Fatal(err)
	}
	if _, err := work.BeginEditorDelivery(t.Context(), "edicion:vieja", d); err != nil {
		t.Fatal(err)
	}
	// Se movió desde otro sitio: la versión que lleva ya no vale, y lo que decía sí.
	if err := e.repo.(interface {
		MoveNote(context.Context, string, api.NotePosition) error
	}).MoveNote(t.Context(), e.id, api.NotePosition{X: 30, Y: 40, Col: 1}); err != nil {
		t.Fatal(err)
	}
	p.vaciar()
	if got := e.nota(t); got.Content != "<p>leche y</p>" || got.X != 30 {
		t.Fatalf("queda %q en x=%d", got.Content, got.X)
	}
	sinPendientes(t, p)
}

// Lo escrito se quedó en el equipo y, antes de volver, otro dispositivo cambió la nota: al
// abrirla se ve lo de aquí, y al guardarlo se pregunta en vez de pisar lo del otro.
func TestUnBorradorDeUnaVersionAnteriorPregunta(t *testing.T) {
	e := nuevoEquipoPrivado(t)
	p := e.montar(t)
	n, _ := p.nota(e.id)
	p.abrirEditor(n)
	teclear(p.edicion.editor.zona, " y miel")
	esperar(t, func() bool { return p.edicion.durable != nil && !abierto(p.edicion.durable.Done()) })
	p.Cerrar() // sin guardar: el sistema la ha matado
	if err := p.Join(t.Context()); err != nil {
		t.Fatal(err)
	}
	e.otroGuarda(t, "<p>pan</p>")
	p = e.montar(t)
	n, _ = p.nota(e.id)
	p.abrirEditor(n)
	if got := p.edicion.html; got != "<p>leche y miel</p>" {
		t.Fatalf("al volver a abrirla sale %q", got)
	}
	teclear(p.edicion.editor.zona, "!")
	p.cerrarEditor()
	esperar(t, func() bool { return p.conflicto != nil })
	if got := e.nota(t).Content; got != "<p>pan</p>" {
		t.Fatalf("lo del otro ha quedado en %q sin preguntar", got)
	}
}
