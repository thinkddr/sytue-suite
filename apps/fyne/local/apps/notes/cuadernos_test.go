// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"bytes"
	"context"
	"html"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"testing"

	pantalla "git.sytue.eu/sytue/one/apps/fyne/apps/notes"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/local/almacen"
	"git.sytue.eu/sytue/one/apps/nucleo/local/cuadernos"
	"git.sytue.eu/sytue/one/apps/nucleo/local/espacio"
	"git.sytue.eu/sytue/one/apps/nucleo/notas"
	privateNotes "git.sytue.eu/sytue/one/apps/nucleo/notes"
	"git.sytue.eu/sytue/one/apps/nucleo/notes/model"
)

// borrador es lo que la prueba deja en el diario sellado, como un borrador del editor.
type borrador struct {
	Texto string `json:"texto"`
}

// TestAbreLasNotasDeAntesConSusBorradores: Notepads, con las notas aún en el almacén de
// registros, las abre en los cuadernos (SQLite) diciendo cómo va el paso; lo que se
// escribe después va a la base y no al almacén, que se queda como estaba; y el borrador
// a medias que había en el diario sellado sigue ahí para el editor.
//
// VISTO EN ROJO (2026-12-06): abriendo el diario en otra carpeta, «el borrador del editor
// no ha sobrevivido al paso a los cuadernos: false {Texto:} <nil>»; abriendo sin
// Opciones.Avance, «el paso no ha dicho cómo iba: fases []»; y con la app escribiendo aún
// en el almacén (NewLocal sobre almacen.Abrir en lugar de los cuadernos), «escribir en
// los cuadernos ha cambiado el almacén de antes (6232 → 8512 bytes, <nil>)».
func TestAbreLasNotasDeAntesConSusBorradores(t *testing.T) {
	const sujeto = "instalacion-1"
	ctx := t.Context()
	dir := t.TempDir()

	// El Notepads de antes: una nota en el almacén y su borrador a medias en el diario.
	rec, err := almacen.Abrir(context.Background(), dir, "notes", sujeto)
	if err != nil {
		t.Fatal(err)
	}
	viejo, err := privateNotes.NewLocal(rec.Config)
	if err != nil {
		t.Fatal(err)
	}
	if err := almacen.Preparar(ctx, viejo); err != nil {
		t.Fatal(err)
	}
	svc, err := api.NewNotes("", nil, nil).WithPrivateData(viejo)
	if err != nil {
		t.Fatal(err)
	}
	libro, err := svc.CreateNotebook(ctx, api.NotebookInput{Title: "Casa"})
	if err != nil {
		t.Fatal(err)
	}
	nota, err := svc.CreateNote(ctx, libro.ID, api.NoteInput{Kind: "text", Content: "<p>la lista de la compra</p>"})
	if err != nil {
		t.Fatal(err)
	}
	// La clave de la pantalla: persona y organización (notes.Pantalla.claveAlmacen).
	dueño := sujeto + "/local"
	if err := rec.Config.Journal.Write(dueño, notas.EspacioBorradores, nota.ID, borrador{Texto: "la lista de la compra y pan"}); err != nil {
		t.Fatal(err)
	}
	viejo.Close()
	rec.Cerrar()
	registros, err := os.ReadFile(filepath.Join(dir, "registros.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	if !cuadernos.HayQueMigrar(dir) {
		t.Fatal("con las notas en el almacén, HayQueMigrar dice que no")
	}

	var fases []string
	repo, x, diario, err := abrirCuadernos(ctx, dir, sujeto, func(a almacen.Avance) {
		if !slices.Contains(fases, a.Fase) {
			fases = append(fases, a.Fase)
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	defer repo.Close()
	if x.Ruta() != filepath.Join(dir, cuadernos.Fichero) {
		t.Fatalf("la base está en %s", x.Ruta())
	}
	if !slices.Contains(fases, almacen.FaseCopiar) {
		t.Fatalf("el paso no ha dicho cómo iba: fases %v", fases)
	}
	if cuadernos.HayQueMigrar(dir) {
		t.Fatal("pasadas las notas, HayQueMigrar sigue diciendo que sí")
	}

	svc, err = api.NewNotes("", nil, nil).WithPrivateData(repo)
	if err != nil {
		t.Fatal(err)
	}
	ns, err := svc.ListNotes(ctx, libro.ID)
	if err != nil || len(ns) != 1 || ns[0].ID != nota.ID || ns[0].Content != "<p>la lista de la compra</p>" {
		t.Fatalf("la nota de antes no está en los cuadernos: %+v, %v", ns, err)
	}
	var b borrador
	if ok, err := diario.Read(dueño, notas.EspacioBorradores, nota.ID, &b); err != nil || !ok || b.Texto != "la lista de la compra y pan" {
		t.Fatalf("el borrador del editor no ha sobrevivido al paso a los cuadernos: %v %+v %v", ok, b, err)
	}

	// Lo nuevo va a la base; el almacén de antes no se toca.
	if _, err := svc.CreateNote(ctx, libro.ID, api.NoteInput{Kind: "text", Content: "<p>llamar al fontanero</p>"}); err != nil {
		t.Fatal(err)
	}
	ahora, err := os.ReadFile(filepath.Join(dir, "registros.jsonl"))
	if err != nil || !bytes.Equal(ahora, registros) {
		t.Fatalf("escribir en los cuadernos ha cambiado el almacén de antes (%d → %d bytes, %v)", len(registros), len(ahora), err)
	}
	vivas, err := x.Vivas(ctx)
	if err != nil {
		t.Fatal(err)
	}
	cuantas := 0
	for _, f := range vivas {
		if f.Kind == "note" {
			cuantas++
		}
	}
	if cuantas != 2 {
		t.Fatalf("notas en la base: %d (quería 2)", cuantas)
	}
}

// TestEnlazarUnaNotaDeEsteEquipo: el enlace que el editor compone para una nota lo guardan los
// cuadernos tal cual, y al pulsarlo —o al abrirlo desde fuera, con el esquema de la app— lleva a
// ella.
//
// VISTO EN ROJO (2026-12-27, en la ventana de verdad): sin dirección que componer (Pantalla.AppURL),
// enlazar una nota escribía su nombre sin enlace, y «Copiar enlace», «Llevar a una nota nueva»,
// «Índice» y «Enlazar» no salían.
func TestEnlazarUnaNotaDeEsteEquipo(t *testing.T) {
	ctx := t.Context()
	repo, _, _, err := abrirCuadernos(ctx, t.TempDir(), "instalacion-1", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer repo.Close()
	svc, err := api.NewNotes("", nil, nil).WithPrivateData(repo)
	if err != nil {
		t.Fatal(err)
	}
	libro, err := svc.CreateNotebook(ctx, api.NotebookInput{Title: "Casa"})
	if err != nil {
		t.Fatal(err)
	}
	destino, err := svc.CreateNote(ctx, libro.ID, api.NoteInput{Kind: "text", Title: "Mudanza"})
	if err != nil {
		t.Fatal(err)
	}
	url1 := enlaceDeNotepads("/?" + url.Values{"notebook": {libro.ID}, "note": {destino.ID}}.Encode())
	if !model.EnlaceANotaLocal(url1) || model.EsquemaDeNotepads != espacio.Esquema("notes") {
		t.Fatalf("el enlace que se compone no es el que se guarda: %q", url1)
	}
	cuerpo := `<p>ver <a href="` + html.EscapeString(url1) + `" target="_blank" rel="noopener noreferrer">Mudanza</a></p>`
	nota, err := svc.CreateNote(ctx, libro.ID, api.NoteInput{
		Kind: "text", Content: cuerpo, Links: []api.NoteLink{{TargetKind: "note", TargetID: destino.ID, Label: "Mudanza"}},
	})
	if err != nil || nota.Content != cuerpo {
		t.Fatalf("se guarda %q (%v)", nota.Content, err)
	}
	if ns, err := svc.LinkedNotes(ctx, "note", destino.ID, 0); err != nil || len(ns) != 1 || ns[0].ID != nota.ID {
		t.Fatalf("la nota enlazada no dice quién la enlaza: %+v, %v", ns, err)
	}
	u, err := url.Parse(url1)
	if err != nil {
		t.Fatal(err)
	}
	if e, ok := pantalla.LeerEntrante(u); !ok || e.Cuaderno != libro.ID || e.Nota != destino.ID || e.Crear {
		t.Fatalf("abierto desde fuera es %+v", e)
	}
}
