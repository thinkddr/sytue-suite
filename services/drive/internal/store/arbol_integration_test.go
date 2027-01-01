// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

package store_test

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"git.sytue.eu/sytue/one/platform/pkg/pgtest"
	"git.sytue.eu/sytue/one/services/drive/db"
	"git.sytue.eu/sytue/one/services/drive/internal/domain"
	"git.sytue.eu/sytue/one/services/drive/internal/store"
)

func arbolDePrueba(t *testing.T) (*pgtest.Harness, *store.Store, context.Context, uuid.UUID) {
	t.Helper()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	st := store.New(h.Pool)
	ctx := store.WithOwner(tenantCtx("acme"), "ana")
	if _, err := st.EnsureQuota(ctx, 1<<30); err != nil {
		t.Fatal(err)
	}
	root, err := st.EnsureRoot(ctx)
	if err != nil {
		t.Fatal(err)
	}
	return h, st, ctx, root.ID
}

func nombresDe(ctx context.Context, t *testing.T, st *store.Store, id uuid.UUID) map[string]bool {
	t.Helper()
	carpetas, ficheros, err := st.ListChildren(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]bool{}
	for _, f := range carpetas {
		out[f.Name+"/"] = true
	}
	for _, f := range ficheros {
		out[f.Name] = true
	}
	return out
}

// Una carpeta tirada en la que antes se había tirado un fichero, y donde luego hubo otro
// con su mismo nombre, tiene que poder volver: revivir los dos chocaba con el índice y la
// carpeta entera se quedaba en la papelera hasta purgarse.
func TestRestaurarCarpetaDejaLoTiradoAntes(t *testing.T) {
	t.Parallel()
	_, st, ctx, raiz := arbolDePrueba(t)
	dir := carpeta(ctx, t, st, raiz, "Informes").ID
	viejo := seedFile(ctx, t, st, dir, "a.txt", 1)
	if _, err := st.DeleteFile(ctx, viejo.ID); err != nil {
		t.Fatal(err)
	}
	nuevo := seedFile(ctx, t, st, dir, "a.txt", 2)
	if _, err := st.DeleteFolder(ctx, dir); err != nil {
		t.Fatal(err)
	}
	// El tirado antes sigue viéndose por su cuenta; el de la carpeta, no.
	_, sueltos, err := st.ListTrash(ctx)
	if err != nil || len(sueltos) != 1 || sueltos[0].ID != viejo.ID {
		t.Fatalf("papelera: %+v, %v; quiero solo el que se tiró antes", sueltos, err)
	}
	if _, err := st.RestoreFolder(ctx, dir); err != nil {
		t.Fatalf("RestoreFolder: %v", err)
	}
	if _, err := st.GetFile(ctx, nuevo.ID); err != nil {
		t.Fatalf("el que se tiró con la carpeta no ha vuelto: %v", err)
	}
	if _, err := st.GetFile(ctx, viejo.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("el que ya estaba tirado ha vuelto solo: %v", err)
	}
	// Y se puede recuperar, con un nombre libre.
	f, err := st.RestoreFile(ctx, viejo.ID)
	if err != nil || f.Name != "a (2).txt" || f.FolderID != dir {
		t.Fatalf("RestoreFile: %+v, %v; quiero «a (2).txt» en su carpeta", f, err)
	}
}

// Lo que se restaura con su carpeta en la papelera vuelve a la raíz: dentro de una
// carpeta tirada no se vería, y se purgaba con ella.
func TestRestaurarSinCarpetaVuelveALaRaiz(t *testing.T) {
	t.Parallel()
	_, st, ctx, raiz := arbolDePrueba(t)
	dir := carpeta(ctx, t, st, raiz, "Informes").ID
	sub := carpeta(ctx, t, st, dir, "Sub").ID
	dentro := seedFile(ctx, t, st, sub, "dentro.txt", 1)
	f := seedFile(ctx, t, st, dir, "a.txt", 1)
	if _, err := st.DeleteFile(ctx, f.ID); err != nil {
		t.Fatal(err)
	}
	for _, id := range []uuid.UUID{sub, dir} {
		if _, err := st.DeleteFolder(ctx, id); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := st.RestoreFile(ctx, f.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := st.RestoreFolder(ctx, sub); err != nil {
		t.Fatal(err)
	}
	if n := nombresDe(ctx, t, st, raiz); !n["a.txt"] || !n["Sub/"] {
		t.Fatalf("en la raíz hay %v; quiero a.txt y Sub/", n)
	}
	if _, err := st.PurgeFolder(ctx, dir); err != nil {
		t.Fatal(err)
	}
	for _, id := range []uuid.UUID{f.ID, dentro.ID} {
		if _, err := st.GetFile(ctx, id); err != nil {
			t.Fatalf("purgar la carpeta se ha llevado lo ya restaurado: %v", err)
		}
	}
}

// Mover una carpeta comprueba el destino como mover un fichero: viva y del ámbito. En una
// tirada, o en la de otra persona, dejaba de verse sin estar en ninguna papelera.
func TestMoverCarpetaPideUnDestinoVivoYPropio(t *testing.T) {
	t.Parallel()
	_, st, ctx, raiz := arbolDePrueba(t)
	mia, tirada := carpeta(ctx, t, st, raiz, "Mía").ID, carpeta(ctx, t, st, raiz, "Tirada").ID
	if _, err := st.DeleteFolder(ctx, tirada); err != nil {
		t.Fatal(err)
	}
	ajena, err := st.EnsureRoot(store.WithOwner(ctx, "beto"))
	if err != nil {
		t.Fatal(err)
	}
	for nombre, destino := range map[string]uuid.UUID{"tirada": tirada, "de otra persona": ajena.ID, "inexistente": uuid.New()} {
		if _, err := st.MoveFolder(ctx, mia, destino); !errors.Is(err, domain.ErrInvalidParent) {
			t.Errorf("mover a una carpeta %s: %v; quiero ErrInvalidParent", nombre, err)
		}
	}
	if !nombresDe(ctx, t, st, raiz)["Mía/"] {
		t.Fatal("la carpeta ya no está donde estaba")
	}
}

// Dos dispositivos a la vez: lo que uno pone en una carpeta mientras el otro la tira, y
// dos carpetas movidas cada una dentro de la otra. Pase lo que pase, nada queda vivo
// dentro de lo tirado ni suelto de la raíz.
func TestArbolConDosALaVez(t *testing.T) {
	t.Parallel()
	h, st, ctx, raiz := arbolDePrueba(t)
	aLaVez := func(a, b func()) {
		var wg sync.WaitGroup
		wg.Go(a)
		wg.Go(b)
		wg.Wait()
	}
	poner := map[string]func(destino uuid.UUID, i int) func(){
		"mover fichero": func(d uuid.UUID, i int) func() {
			f := seedFile(ctx, t, st, raiz, fmt.Sprintf("m%d.txt", i), 1)
			return func() { _, _ = st.MoveFile(ctx, f.ID, d) }
		},
		"mover en lote": func(d uuid.UUID, i int) func() {
			c := carpeta(ctx, t, st, raiz, fmt.Sprintf("lote%d", i)).ID
			return func() { _, _ = st.BatchMove(ctx, nil, []uuid.UUID{c}, d) }
		},
		"crear carpeta": func(d uuid.UUID, _ int) func() {
			return func() { _, _ = st.CreateFolder(ctx, d, "nueva", "ana", false) }
		},
		"subir": func(d uuid.UUID, i int) func() {
			return func() {
				_, _ = st.CreateFile(ctx, store.NewFileRecord{FolderID: d, Name: "s.txt", StorageKey: fmt.Sprintf("files/s%d", i), SizeBytes: 1})
			}
		},
	}
	const veces = 40
	for nombre, prepara := range poner {
		for i := range veces {
			d := carpeta(ctx, t, st, raiz, fmt.Sprintf("%s %d", nombre, i)).ID
			aLaVez(prepara(d, i), func() { _, _ = st.DeleteFolder(ctx, d) })
		}
	}
	for i := range veces {
		x, y := carpeta(ctx, t, st, raiz, fmt.Sprintf("x%d", i)).ID, carpeta(ctx, t, st, raiz, fmt.Sprintf("y%d", i)).ID
		aLaVez(func() { _, _ = st.MoveFolder(ctx, x, y) }, func() { _, _ = st.MoveFolder(ctx, y, x) })
	}
	var vivos, sueltas int
	if err := h.Pool.InMaintenanceTx(ctx, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `
			WITH RECURSIVE alcanzable AS (
				SELECT id FROM folders WHERE is_root
				UNION ALL
				SELECT f.id FROM folders f JOIN alcanzable a ON f.parent_id = a.id
			)
			SELECT (SELECT count(*) FROM files x JOIN folders p ON p.id = x.folder_id
			         WHERE x.deleted_at IS NULL AND p.deleted_at IS NOT NULL)
			     + (SELECT count(*) FROM folders x JOIN folders p ON p.id = x.parent_id
			         WHERE x.deleted_at IS NULL AND p.deleted_at IS NOT NULL),
			       (SELECT count(*) FROM folders WHERE id NOT IN (SELECT id FROM alcanzable))`).Scan(&vivos, &sueltas)
	}); err != nil {
		t.Fatal(err)
	}
	if vivos != 0 || sueltas != 0 {
		t.Fatalf("%d elementos vivos dentro de carpetas tiradas y %d carpetas sin camino a la raíz", vivos, sueltas)
	}
}
