// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package drive

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

// hijosRecorriendoTodo es lo que hacía childVersions antes del índice: recorrer y
// descodificar todas las cabezas en cada listado. Se queda aquí como referencia.
func hijosRecorriendoTodo(heads []storage.ObjectVersion, id string) ([]string, error) {
	byObject := map[string][]storage.ObjectVersion{}
	for _, version := range heads {
		byObject[version.ObjectID] = append(byObject[version.ObjectID], version)
	}
	var candidates []storage.ObjectVersion
	for _, versions := range byObject {
		for _, head := range versions {
			item, err := decodeSummary(head)
			if err != nil || item.SourceKind != "folder" && item.SourceKind != "file" || item.ParentID != id || head.Commit.State != "live" {
				continue
			}
			if len(versions) != 1 {
				return nil, ErrConflict
			}
			candidates = append(candidates, head)
		}
	}
	slices.SortFunc(candidates, func(a, b storage.ObjectVersion) int {
		x, _ := decodeSummary(a)
		y, _ := decodeSummary(b)
		if x.SourceKind != y.SourceKind {
			if x.SourceKind == "folder" {
				return -1
			}
			return 1
		}
		return strings.Compare(childKey(x), childKey(y))
	})
	ids := make([]string, len(candidates))
	for i, c := range candidates {
		ids[i] = c.ObjectID
	}
	return ids, nil
}

// arbolDePrueba: la raíz con 30 ficheros, cuatro carpetas con ficheros y carpetas
// dentro, una carpeta en la papelera y un fichero con dos cabezas en `sub_2`.
func arbolDePrueba(t *testing.T) (*Repository, []string) {
	t.Helper()
	r := queryFixture(t, 30)
	now := time.Date(2026, 10, 28, 10, 0, 0, 0, time.UTC)
	carpetas := []string{"root"}
	for i := 1; i <= 4; i++ {
		sub := fmt.Sprintf("sub_%d", i)
		addQueryRow(t, r, "folder", sub, api.Folder{ID: sub, ParentID: new("root"), Name: fmt.Sprintf("Carpeta %d", 5-i), UpdatedAt: now})
		carpetas = append(carpetas, sub)
		for j := 1; j <= 6; j++ {
			id := fmt.Sprintf("%s_f%d", sub, j)
			addQueryRow(t, r, "file", id, api.File{ID: id, FolderID: sub, Name: fmt.Sprintf("Nota %d.md", 7-j), Version: 1, UpdatedAt: now})
		}
		hondo := sub + "_hondo"
		addQueryRow(t, r, "folder", hondo, api.Folder{ID: hondo, ParentID: new(sub), Name: "Dentro", UpdatedAt: now})
		carpetas = append(carpetas, hondo)
		addQueryRow(t, r, "file", hondo+"_f", api.File{ID: hondo + "_f", FolderID: hondo, Name: "a.txt", Version: 1, UpdatedAt: now})
	}
	borrada := now
	addQueryRow(t, r, "folder", "papelera", api.Folder{ID: "papelera", ParentID: new("root"), Name: "Vieja", UpdatedAt: now, DeletedAt: &borrada})
	// Dos cabezas del mismo fichero: un conflicto que el listado de su carpeta dice.
	objeto := objectID("file", "sub_2_f3")
	otra := r.heads[objeto][0]
	otra.RevisionID, otra.Reference.EventID = "index_sub_2_f3_otra", "$index_sub_2_f3_otra"
	r.heads[objeto] = append(r.heads[objeto], otra)
	return r, carpetas
}

func TestListarCadaCarpetaDaLoMismoQueRecorrerTodoElDrive(t *testing.T) {
	r, carpetas := arbolDePrueba(t)
	ctx, done, err := r.start(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer done()
	view, err := r.currentObservation(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range append(carpetas, "papelera", "no_existe") {
		quiero, errQuiero := hijosRecorriendoTodo(view.snapshot.Heads, id)
		versiones, errHay := r.childVersions(ctx, id)
		if !errors.Is(errHay, errQuiero) && (errHay != nil || errQuiero != nil) {
			t.Fatalf("%s: error %v, antes %v", id, errHay, errQuiero)
		}
		hay := make([]string, len(versiones))
		for i, v := range versiones {
			hay[i] = v.ObjectID
		}
		if errQuiero == nil && !slices.Equal(hay, quiero) {
			t.Fatalf("%s:\n hay   %v\n antes %v", id, hay, quiero)
		}
	}
	if _, err := r.childVersions(ctx, "sub_2"); !errors.Is(err, ErrConflict) {
		t.Fatalf("la carpeta con un hijo de dos cabezas no dice conflicto: %v", err)
	}
	if v, err := r.childVersions(ctx, "root"); err != nil || len(v) != 4+30 {
		t.Fatalf("la raíz: %d hijos, %v", len(v), err)
	}
}

// Recorrer el árbol entero —lo que hace la copia a «En mi iPhone»— construye el índice
// UNA vez por observación, no una por carpeta. Antes cada listado recorría y
// descodificaba todas las cabezas con el cerrojo cogido.
func TestElIndiceDeHijosSeHaceUnaVezPorObservacion(t *testing.T) {
	r, carpetas := arbolDePrueba(t)
	ctx, done, err := r.start(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer done()
	view, err := r.currentObservation(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if view.hijos != nil {
		t.Fatal("el índice existe antes de listar nada")
	}
	var primero *indiceHijos
	for _, id := range carpetas {
		if _, err := r.childVersions(ctx, id); err != nil && !errors.Is(err, ErrConflict) {
			t.Fatal(err)
		}
		if primero == nil {
			primero = view.hijos
		}
		if view.hijos == nil || view.hijos != primero {
			t.Fatalf("al listar %s el índice se ha rehecho", id)
		}
	}
	// Lo que devuelve es una copia: tocarla no cambia el índice.
	a, _ := r.childVersions(ctx, "root")
	a[0] = storage.ObjectVersion{}
	if b, _ := r.childVersions(ctx, "root"); b[0].ObjectID == "" {
		t.Fatal("el listado devuelve el índice, no una copia")
	}
	clearObservation(view)
	if view.hijos != nil {
		t.Fatal("una observación retirada conserva su índice")
	}
}
