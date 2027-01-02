// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/local/cuadernos"
)

// pantallaLocal es la de Sytue Office: el repositorio de este equipo, su diario de
// borradores y sin red a la que mirar. Con una nota de texto ya escrita.
func pantallaLocal(t *testing.T) (*Pantalla, string) {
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
	svc, err := api.NewNotes("", nil, nil).WithPrivateData(repo)
	if err != nil {
		t.Fatal(err)
	}
	w := test.NewTempWindow(t, nil)
	p := NuevaPantalla(trInterno(t), "es", svc, nil, w)
	p.Almacen, p.Yo, p.Org, p.SinCompartir = almacenDePrueba(t), func() string { return "ada" }, func() string { return "local" }, true
	w.SetContent(p.Objeto())
	w.Resize(fyne.NewSize(1280, 800))
	p.activo = DeCuaderno(c)
	p.cuadernos = []Cuaderno{p.activo}
	p.notas, p.lienzo.Fase = DeNotas([]api.Note{n}), Exito
	return p, n.ID
}

func contenidoLocal(t *testing.T, p *Pantalla, id string) string {
	t.Helper()
	lista, err := p.svc.ListNotes(t.Context(), p.activo.ID)
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range lista {
		if n.ID == id {
			return n.Content
		}
	}
	t.Fatalf("la nota %s no está", id)
	return ""
}

// En Sytue Office la ronda de los borradores corre cada 30 s, se esté escribiendo o no: si
// manda el de la nota abierta, lo que se escribe después se sigue guardando.
func TestEnLocalLaRondaDePendientesNoAtascaLaNotaAbierta(t *testing.T) {
	p, id := pantallaLocal(t)
	n, _ := p.nota(id)
	p.abrirEditor(n)
	teclear(p.edicion.editor.zona, " y")
	p.vaciar()
	teclear(p.edicion.editor.zona, " miel")
	p.guardarEdicion(p.edicion)
	esperar(t, func() bool { return contenidoLocal(t, p, id) == "<p>leche y miel</p>" || len(p.avisos.Avisos()) > 0 })
	if got := contenidoLocal(t, p, id); got != "<p>leche y miel</p>" {
		t.Fatalf("la nota se queda en %q, con el aviso %q", got, p.avisos.Avisos()[0].Titulo)
	}
}

// Arrastrar una nota, o borrarla y deshacerlo, cambia su versión sin tocar lo que dice:
// después se puede seguir escribiendo en ella.
func TestEnLocalSePuedeEscribirTrasMoverYTrasDeshacerUnBorrado(t *testing.T) {
	for nombre, antes := range map[string]func(p *Pantalla, id string) error{
		"mover": func(p *Pantalla, id string) error {
			return p.colocarVarias([]posicionNota{{id, api.NotePosition{X: 40, Y: 60, Col: 1}}}, true)
		},
		"borrar y deshacer": func(p *Pantalla, id string) error {
			if err := p.borrar(id, true); err != nil {
				return err
			}
			_, err := p.hist.Deshacer()
			return err
		},
	} {
		t.Run(nombre, func(t *testing.T) {
			p, id := pantallaLocal(t)
			if err := antes(p, id); err != nil {
				t.Fatal(err)
			}
			texto := "<p>leche y miel</p>"
			if err := p.editar(id, Parche{Contenido: &texto}, true); err != nil {
				t.Errorf("no se puede guardar: %v", err)
			}
			if got := contenidoLocal(t, p, id); got != texto {
				t.Errorf("la nota se queda en %q", got)
			}
		})
	}
}
