// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package exportar_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/local/almacen"
	"git.sytue.eu/sytue/one/apps/nucleo/local/cuadernos"
	"git.sytue.eu/sytue/one/apps/nucleo/local/espacio"
	"git.sytue.eu/sytue/one/apps/nucleo/local/exportar"
	privateNotes "git.sytue.eu/sytue/one/apps/nucleo/notes"
)

// Mientras Notepads no haya estrenado sus cuadernos SQLite, exportar todo lleva las notas
// de su almacén de antes, sin crear la base (eso es de Notepads al abrirse). Con la base,
// las de la base: TestTodoExportaCadaAppEnSuCarpeta, que las trae con «Traer».
// VISTO EN ROJO (2026-12-06): sin la vuelta al almacén, «partes: [{Producto:notes …
// Err:cuadernos: todavía no hay base SQLite en esta carpeta}]»; y sin el caso de los
// cuadernos, TestTodoExportaCadaAppEnSuCarpeta da «partes: [calendar contacts docs
// photos bases]» (Notepads, ya en la base, no se exportaba).
func TestTodoExportaLasNotasDelAlmacenDeAntes(t *testing.T) {
	ctx := t.Context()
	datos := t.TempDir()
	rutas := espacio.Rutas{Datos: datos}
	rec, err := almacen.Abrir(ctx, rutas.Producto("notes"), "notes", sujeto)
	if err != nil {
		t.Fatal(err)
	}
	repo, err := privateNotes.NewLocal(rec.Config)
	if err != nil {
		t.Fatal(err)
	}
	if err := almacen.Preparar(ctx, repo); err != nil {
		t.Fatal(err)
	}
	casa, err := repo.CreateNotebook(ctx, api.NotebookInput{Title: "Casa"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repo.CreateNote(ctx, casa.ID, api.NoteInput{Title: "Llamar al fontanero", Content: "<p>Por la reforma</p>"}); err != nil {
		t.Fatal(err)
	}
	repo.Close()
	rec.Cerrar()
	destino := t.TempDir()
	partes, err := exportar.Todo(ctx, exportar.Origen{Datos: datos, Sujeto: sujeto}, destino, func(p string) string { return strings.ToUpper(p[:1]) + p[1:] })
	if err != nil || len(partes) != 1 || partes[0].Producto != "notes" || partes[0].Ficheros != 1 {
		t.Fatalf("partes: %+v (%v)", partes, err)
	}
	if raw, _ := os.ReadFile(filepath.Join(destino, "Notes", "Casa.md")); !strings.Contains(string(raw), "Llamar al fontanero") {
		t.Fatalf("el .md no lleva la nota: %s", raw)
	}
	if _, err := os.Stat(filepath.Join(rutas.Producto("notes"), cuadernos.Fichero)); !os.IsNotExist(err) {
		t.Fatalf("exportar ha creado la base: %v", err)
	}
}
