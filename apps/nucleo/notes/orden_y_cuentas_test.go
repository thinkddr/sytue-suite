// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"fmt"
	"slices"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// TestUnaNotaNuevaVaAlFinal: sin posición en la petición, la nota va detrás de todas las del
// cuaderno, esté en la columna que esté, como en el servicio. Las apps reparten las nuevas en
// tres columnas, y una lista se ordena por la posición: con todas en 0 mandaba la columna, y
// la cuarta nota se metía entre la primera y la segunda al volver a abrir el cuaderno.
//
// VISTO EN ROJO (2026-12-27): todas en la posición 0, en los dos puertos.
func TestUnaNotaNuevaVaAlFinal(t *testing.T) {
	for nombre, abrir := range puertosDeNotas {
		t.Run(nombre, func(t *testing.T) {
			ctx, r := t.Context(), abrir(t)
			libro, err := r.CreateNotebook(ctx, api.NotebookInput{Title: "Lista"})
			if err != nil {
				t.Fatal(err)
			}
			otro, err := r.CreateNotebook(ctx, api.NotebookInput{Title: "Otro"})
			if err != nil {
				t.Fatal(err)
			}
			crear := func(cuaderno string, in api.NoteInput) api.Note {
				t.Helper()
				n, err := r.CreateNote(ctx, cuaderno, in)
				if err != nil {
					t.Fatal(err)
				}
				return n
			}
			crear(otro.ID, api.NoteInput{Title: "ajena", Position: new(40)})
			quiere := make([]string, 7)
			for i := range quiere {
				quiere[i] = crear(libro.ID, api.NoteInput{Title: fmt.Sprint(i), Col: new(i % 3)}).ID
			}
			ns, err := r.ListNotes(ctx, libro.ID)
			if err != nil {
				t.Fatal(err)
			}
			slices.SortStableFunc(ns, func(a, b api.Note) int { return a.Position - b.Position })
			for i, n := range ns {
				if n.ID != quiere[i] || n.Position != i+1 {
					t.Errorf("en el sitio %d está %q, en la posición %d", i, n.Title, n.Position)
				}
			}
			// La que dice dónde va, va ahí; y guardar una no la mueve.
			if n := crear(libro.ID, api.NoteInput{Title: "copia", Position: new(2)}); n.Position != 2 {
				t.Errorf("la copia va a la posición %d", n.Position)
			}
			if n, err := r.UpdateNote(ctx, quiere[0], libro.ID, api.NoteInput{Kind: "text", Title: "cambiada"}); err != nil || n.Position != 1 {
				t.Errorf("guardarla la lleva a la posición %d (%v)", n.Position, err)
			}
		})
	}
}

// TestLosCuadernosDicenCuantasNotasTienen: la barra lateral pone el número de cada cuaderno,
// que en el servicio sale con el listado. Las de la papelera no cuentan.
//
// VISTO EN ROJO (2026-12-27): 0 en todos; el número se veía en el cuaderno abierto y se iba al
// abrir otro.
func TestLosCuadernosDicenCuantasNotasTienen(t *testing.T) {
	for nombre, abrir := range puertosDeNotas {
		t.Run(nombre, func(t *testing.T) {
			ctx, r := t.Context(), abrir(t)
			libro, err := r.CreateNotebook(ctx, api.NotebookInput{Title: "Lista"})
			if err != nil {
				t.Fatal(err)
			}
			cuantas := func() int {
				t.Helper()
				libros, err := r.ListNotebooks(ctx)
				if err != nil {
					t.Fatal(err)
				}
				return libros[slices.IndexFunc(libros, func(n api.Notebook) bool { return n.ID == libro.ID })].NoteCount
			}
			if n := cuantas(); n != 0 {
				t.Errorf("recién creado tiene %d", n)
			}
			var ultima string
			for range 3 {
				n, err := r.CreateNote(ctx, libro.ID, api.NoteInput{Title: "x"})
				if err != nil {
					t.Fatal(err)
				}
				ultima = n.ID
			}
			if n := cuantas(); n != 3 {
				t.Errorf("con tres notas dice %d", n)
			}
			if err := r.DeleteNote(ctx, ultima); err != nil {
				t.Fatal(err)
			}
			if n := cuantas(); n != 2 {
				t.Errorf("con una en la papelera dice %d", n)
			}
		})
	}
}
