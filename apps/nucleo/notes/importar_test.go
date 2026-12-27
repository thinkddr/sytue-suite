// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/local/almacen"
	"git.sytue.eu/sytue/one/apps/nucleo/notes"
	"git.sytue.eu/sytue/one/apps/nucleo/notes/model"
)

func abrirLocal(t *testing.T, dir string) (*notes.Repository, func()) {
	t.Helper()
	rec, err := almacen.Abrir(context.Background(), dir, "notes", "instalacion-1")
	if err != nil {
		t.Fatal(err)
	}
	repo, err := notes.New(rec.Config)
	if err != nil {
		rec.Cerrar()
		t.Fatal(err)
	}
	if err := almacen.Preparar(t.Context(), repo); err != nil {
		t.Fatal("preparar:", err)
	}
	return repo, func() { repo.Close(); rec.Cerrar() }
}

const enexDePrueba = `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE en-export SYSTEM "http://xml.evernote.com/pub/evernote-export3.dtd">
<en-export export-date="20260101T000000Z" application="Evernote" version="10">
<note><title>Lista de la compra</title><content><![CDATA[<?xml version="1.0" encoding="UTF-8"?><!DOCTYPE en-note SYSTEM "http://xml.evernote.com/pub/enml2.dtd"><en-note><div>pan y leche</div></en-note>]]></content></note>
<note><title>Viaje</title><content><![CDATA[<?xml version="1.0" encoding="UTF-8"?><en-note><div>billetes</div></en-note>]]></content></note>
</en-export>`

// Importar sin servicio: Markdown y Evernote entran como cuaderno nuevo, en el puerto en
// claro de Sytue Office, y siguen ahí al reabrir.
func TestImportarVolcadoSinServicio(t *testing.T) {
	dir := t.TempDir()
	repo, cerrar := abrirLocal(t, dir)
	ctx := t.Context()

	vp, err := repo.PreviewNotebook(ctx, []byte(enexDePrueba), "Evernote.enex")
	if err != nil || len(vp.Notas) != 2 {
		t.Fatal("ensayo", vp, err)
	}
	if libros, _ := repo.ListNotebooks(ctx); len(libros) != 0 {
		t.Fatal("el ensayo no debe crear nada", libros)
	}
	imp, err := repo.ImportNotebook(ctx, []byte(enexDePrueba), "Evernote.enex")
	if err != nil || imp.Importadas != 2 || imp.Descartadas != 0 {
		t.Fatal("importar enex", imp, err)
	}
	md, err := repo.ImportNotebook(ctx, []byte("# Ideas\n\nescribir **más**\n"), "Ideas.md")
	if err != nil || md.Importadas != 1 {
		t.Fatal("importar markdown", md, err)
	}
	cerrar()

	repo2, cerrar2 := abrirLocal(t, dir)
	defer cerrar2()
	libros, err := repo2.ListNotebooks(ctx)
	if err != nil || len(libros) != 2 {
		t.Fatal("cuadernos tras reabrir", libros, err)
	}
	ns, err := repo2.ListNotes(ctx, imp.Notebook.ID)
	if err != nil || len(ns) != 2 {
		t.Fatal("notas tras reabrir", ns, err)
	}
	if !strings.Contains(ns[0].Content+ns[1].Content, "pan y leche") {
		t.Fatal("el contenido no ha entrado", ns)
	}
}

func TestImportarRechazaLoIlegible(t *testing.T) {
	repo, cerrar := abrirLocal(t, t.TempDir())
	defer cerrar()
	if _, err := repo.ImportNotebook(t.Context(), []byte("{no es un volcado"), "x.onex"); err == nil {
		t.Fatal("un .onex roto debería fallar")
	}
	if _, err := repo.ImportNotebook(t.Context(), make([]byte, 33<<20), "x.onex"); !errors.Is(err, model.ErrInvalidInput) {
		t.Fatal("el tope del volcado", err)
	}
}

func TestImportarConservaFechasYNotasLargas(t *testing.T) {
	repo, cerrar := abrirLocal(t, t.TempDir())
	defer cerrar()
	ctx := t.Context()

	cuerpoLargo := "<p>" + strings.Repeat("texto ", 50_000) + "</p>" // ~300 KB (> 200 KB)
	volcado := `{"formato":"sytue.notepads","version":1,
		"notebook":{"title":"Archivo histórico","created_at":"2022-04-01T09:00:00Z","updated_at":"2023-06-15T12:30:00Z"},
		"notas":[
			{"kind":"todo","title":"Hecha","content":"<p>listo</p>","checked":true,
			 "checked_at":"2023-05-01T11:00:00Z","created_at":"2022-04-02T10:00:00Z","updated_at":"2023-05-01T11:00:00Z"},
			{"kind":"text","title":"Larga","content":"` + cuerpoLargo + `",
			 "created_at":"2021-01-10T08:15:00Z","updated_at":"2024-02-20T18:45:00Z"}
		]}`
	imp, err := repo.ImportNotebook(ctx, []byte(volcado), "Archivo.onex")
	if err != nil {
		t.Fatalf("ImportNotebook: %v", err)
	}
	if imp.Importadas != 2 || imp.Descartadas != 0 {
		t.Fatalf("importadas=%d descartadas=%d; quiero 2 y 0", imp.Importadas, imp.Descartadas)
	}
	wantNbUpdated := time.Date(2023, 6, 15, 12, 30, 0, 0, time.UTC)
	if !imp.Notebook.UpdatedAt.Equal(wantNbUpdated) {
		t.Errorf("notebook.UpdatedAt = %v; quiero %v", imp.Notebook.UpdatedAt, wantNbUpdated)
	}
	ns, err := repo.ListNotes(ctx, imp.Notebook.ID)
	if err != nil || len(ns) != 2 {
		t.Fatalf("ListNotes: %v (%d)", err, len(ns))
	}
	wantHecha := time.Date(2023, 5, 1, 11, 0, 0, 0, time.UTC)
	wantLargaCreado := time.Date(2021, 1, 10, 8, 15, 0, 0, time.UTC)
	wantLargaAct := time.Date(2024, 2, 20, 18, 45, 0, 0, time.UTC)
	for _, n := range ns {
		switch n.Title {
		case "Hecha":
			if n.CheckedAt == nil || !n.CheckedAt.Equal(wantHecha) {
				t.Errorf("Hecha.CheckedAt = %v; quiero %v", n.CheckedAt, wantHecha)
			}
		case "Larga":
			if len(n.Content) < 250_000 {
				t.Errorf("Larga se recortó a %d bytes", len(n.Content))
			}
			if !n.CreatedAt.Equal(wantLargaCreado) || !n.UpdatedAt.Equal(wantLargaAct) {
				t.Errorf("Larga fechas = (%v, %v); quiero (%v, %v)", n.CreatedAt, n.UpdatedAt, wantLargaCreado, wantLargaAct)
			}
		default:
			t.Errorf("nota inesperada: %q", n.Title)
		}
	}
}
