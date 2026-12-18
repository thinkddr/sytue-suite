// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package indice_test

import (
	"path/filepath"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/local/almacen"
	"git.sytue.eu/sytue/one/apps/nucleo/local/indice"
	"git.sytue.eu/sytue/one/apps/nucleo/notes"
)

// Mientras Notepads no haya estrenado sus cuadernos SQLite, el Hub lee sus notas (la
// búsqueda, las tareas de Hoy y los avisos) del almacén de registros de antes. Con los
// cuadernos, de ellos: datosDePrueba y hoyDePrueba los abren como Notepads.
// VISTO EN ROJO (2026-12-06): sin leer el almacén cuando no hay cuadernos, «nota del
// almacén de antes = []»; y leyendo solo el almacén, con Notepads en la base, «tareas =
// [] (0)», «avisos de Notepads = []» y la búsqueda y lo reciente sin la nota.
func TestElHubLeeLasNotasDelAlmacenDeAntes(t *testing.T) {
	datos := t.TempDir()
	ctx := t.Context()
	rec, err := almacen.Abrir(ctx, filepath.Join(datos, "Datos", "notes"), "notes", "instalacion")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(rec.Cerrar)
	n, err := notes.NewLocal(rec.Config)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(n.Close)
	if err := almacen.Preparar(ctx, n); err != nil {
		t.Fatal(err)
	}
	libro, err := n.CreateNotebook(ctx, api.NotebookInput{Title: "Casa"})
	if err != nil {
		t.Fatal(err)
	}
	tarea, err := n.CreateNote(ctx, libro.ID, api.NoteInput{Title: "Llamar al fontanero por la reforma", Kind: "todo"})
	if err != nil {
		t.Fatal(err)
	}
	ahora := time.Now()
	if _, err := n.SetReminder(ctx, tarea.ID, api.NoteReminderInput{DueAt: ahora.Add(time.Hour).Truncate(time.Minute), TZID: "UTC"}); err != nil {
		t.Fatal(err)
	}
	s := indice.Leer(datos)
	if got := s.Buscar("reforma", 5); len(got) != 1 || got[0].Clase != indice.Nota || s.Fallos["notes"] != nil {
		t.Fatalf("nota del almacén de antes = %+v (%v)", got, s.Fallos)
	}
	if h := indice.LeerHoy(datos, ahora); len(h.Tareas) != 1 || h.Fallos["notes"] != nil {
		t.Fatalf("tareas del almacén de antes = %+v (%v)", h.Tareas, h.Fallos)
	}
	if por, fallos := indice.Avisos(datos, ahora); len(por["notes"]) != 1 || fallos["notes"] != nil {
		t.Fatalf("avisos del almacén de antes = %+v (%v)", por["notes"], fallos)
	}
}
