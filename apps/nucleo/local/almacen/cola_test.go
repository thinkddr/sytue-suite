// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package almacen_test

import (
	"reflect"
	"slices"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/local/almacen"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

// TestLaColaDelPuertoDaSoloLoAñadido: con la marca vacía, StorageObjectTail da lo mismo
// que StorageObjectHistory; después, solo los índices añadidos desde la marca, también
// los que escribe otra instancia, y nada si no hay nada nuevo. La marca deja de servir
// al compactar (el diario se vuelve a leer) y cuando una línea cambia un registro que ya
// se había leído: el motor tiene que cargarlo todo.
// VISTO EN ROJO dando todo desde el principio con cualquier marca, sin mirar la
// generación y sin contar los registros reescritos.
func TestLaColaDelPuertoDaSoloLoAñadido(t *testing.T) {
	dir := t.TempDir()
	ctx := t.Context()
	a, recA := abrirNotas(t, dir)
	defer recA.Cerrar()
	defer a.Close()
	p := recA.Puerto
	binding, err := p.StorageBindings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	sala := binding.Rooms[0]
	historia := func() []storage.RecordEntry {
		t.Helper()
		page, err := p.StorageObjectHistory(ctx, sala, "", 100)
		if err != nil {
			t.Fatal(err)
		}
		return page.Entries
	}
	cola := func(desde storage.TailMark) ([]storage.RecordEntry, storage.TailMark, bool) {
		t.Helper()
		entries, marca, ok, err := p.StorageObjectTail(ctx, sala, desde)
		if err != nil {
			t.Fatal(err)
		}
		return entries, marca, ok
	}
	libro, err := a.CreateNotebook(ctx, api.NotebookInput{Title: "Antes"})
	if err != nil {
		t.Fatal(err)
	}
	todo, marca, ok := cola(storage.TailMark{})
	antes := historia()
	if !ok || len(todo) == 0 || !reflect.DeepEqual(todo, antes) {
		t.Fatalf("con la marca vacía, %d entradas (%v) y en la historia %d", len(todo), ok, len(antes))
	}

	if _, err := a.CreateNote(ctx, libro.ID, api.NoteInput{Title: "Una", Content: "<p>uno</p>", Kind: "text"}); err != nil {
		t.Fatal(err)
	}
	nuevas, siguiente, ok := cola(marca)
	if despues := historia(); !ok || len(nuevas) == 0 || !reflect.DeepEqual(nuevas, despues[len(antes):]) {
		t.Fatalf("tras escribir, %d entradas (%v) y se añadieron %d", len(nuevas), ok, len(despues)-len(antes))
	}
	if nada, igual, ok := cola(siguiente); !ok || len(nada) != 0 || igual != siguiente {
		t.Fatalf("sin nada nuevo, %d entradas (%v), marca %v y era %v", len(nada), ok, igual, siguiente)
	}

	b, recB := abrirNotas(t, dir)
	antes = historia()
	if _, err := b.CreateNotebook(ctx, api.NotebookInput{Title: "De la otra"}); err != nil {
		t.Fatal(err)
	}
	b.Close()
	recB.Cerrar()
	deOtra, marca, ok := cola(siguiente)
	if despues := historia(); !ok || len(deOtra) == 0 || !reflect.DeepEqual(deOtra, despues[len(antes):]) {
		t.Fatalf("lo de otra instancia, %d entradas (%v) y se añadieron %d", len(deOtra), ok, len(despues)-len(antes))
	}

	if _, err := recA.Compactar(ctx); err != nil {
		t.Fatal(err)
	}
	if _, _, ok := cola(marca); ok {
		t.Fatal("la marca sigue sirviendo después de compactar")
	}
	todo, marca, ok = cola(storage.TailMark{})
	if !ok || !reflect.DeepEqual(todo, historia()) {
		t.Fatal("después de compactar, la marca vacía no da la historia")
	}

	primera := todo[0]
	otro := primera.Record
	otro.Payload = slices.Clone(otro.Payload)
	otro.Payload[len(otro.Payload)-1] = ' '
	if err := almacen.Reescribir(p, primera.Reference, otro); err != nil {
		t.Fatal(err)
	}
	if _, _, ok := cola(marca); ok {
		t.Fatal("la marca sigue sirviendo con un registro leído cambiado")
	}
}
