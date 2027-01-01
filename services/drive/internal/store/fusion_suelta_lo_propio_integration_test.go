//go:build integration

// SPDX-License-Identifier: Apache-2.0
package store_test

import (
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/platform/pkg/pgtest"
	"git.sytue.eu/sytue/one/services/drive/db"
	"git.sytue.eu/sytue/one/services/drive/internal/domain"
	"git.sytue.eu/sytue/one/services/drive/internal/store"
)

// Las políticas de la 0055 solo dejan anotar una clave propia, y de quién era,
// durante la purga de lo muerto de una fusión de VERDAD: la admisión del origen
// cerrada hacia el destino. Poner a mano las variables de la purga de una fusión
// no basta. Lo que sí anota la fusión lo comprueba
// services/id/internal/merge (TestLaPurgaDeDriveApuntaLoPropioConSuOrganizacion).
//
// Sin VISTO EN ROJO: necesita PostgreSQL, que no había donde se escribió.
func TestSinLaAdmisionCerradaNadieAnotaLoPropioComoFusion(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	ctx := t.Context()
	for nombre, sql := range map[string]string{
		"clave propia": `INSERT INTO blobs_candidatos (storage_key, organizacion) VALUES ('` + clavePropia + `', 'acme')`,
		"de quién era": `INSERT INTO blobs_candidatos_personas (storage_key, organizacion, persona) VALUES ('` + clavePropia + `', 'acme', 'ana')`,
	} {
		t.Run(nombre, func(t *testing.T) {
			err := h.Pool.InTx(ctx, func(tx pgx.Tx) error {
				if err := pg.SetTenant(ctx, tx, "acme"); err != nil {
					return err
				}
				if _, err := tx.Exec(ctx, `SELECT set_config('app.merge_purge', 'on', true),
				        set_config('app.merge_source', 'acme', true),
				        set_config('app.merge_target', 'globex', true)`); err != nil {
					return err
				}
				_, err := tx.Exec(ctx, sql)
				return err
			})
			var pgErr *pgconn.PgError
			if !errors.As(err, &pgErr) || pgErr.Code != "42501" {
				t.Fatalf("sin la admisión cerrada se anotó como fusión: %v", err)
			}
		})
	}
}

// TestLaPurgaDeFusionEncolaLoPropioYElBarridoRespetaUsoYRetencion comprueba el ciclo
// completo de la migración 0055 dentro de Drive: al purgar las capturas muertas del
// origen durante una fusión se encolan sus claves propias (con el origen y la persona),
// se omiten las externas (`ext/`), y tras terminar la fusión el barrido borra la
// huérfana bajo el origen, conserva la que sigue viva en el destino y aplaza si hay
// retención legal sobre la persona en el destino.
func TestLaPurgaDeFusionEncolaLoPropioYElBarridoRespetaUsoYRetencion(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	ctx := t.Context()
	st := store.New(h.Pool)
	admin := h.PoolSinRLS(t)

	const (
		origen  = "acme"
		destino = "globex"
	)
	claveHuerfana := "files/origen/huerfana"
	claveViva := "files/origen/viva"
	sembrarCapturasDeDrive(t, admin, origen, "ana", map[string]string{
		"f1": claveHuerfana,
		"f2": claveViva,
		"f3": claveCompartida,
		"f4": claveExterna,
	})
	// Fichero vivo en el destino que sigue usando claveViva (como si la fusión lo hubiera movido).
	ctxDestino := store.WithOwner(tenantCtx(destino), "ana")
	if _, err := st.EnsureQuota(ctxDestino, 1<<30); err != nil {
		t.Fatal(err)
	}
	rootDestino, err := st.EnsureRoot(ctxDestino)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.CreateFile(ctxDestino, store.NewFileRecord{
		FolderID: rootDestino.ID, Name: "vivo.txt", ContentType: "text/plain",
		SizeBytes: 4, StorageKey: claveViva, Checksum: "x", OwnerSub: "ana",
	}); err != nil {
		t.Fatal(err)
	}

	mergeID := uuid.New()
	if err := h.Pool.InMergeTx(ctx, func(tx pgx.Tx) error {
		return pg.TransitionScopeAdmission(ctx, tx, mergeID, origen, destino, "close")
	}); err != nil {
		t.Fatal(err)
	}
	var insp pg.ScopeMergeInspection
	if err := h.Pool.InTx(ctx, func(tx pgx.Tx) error {
		inv, err := pg.ConsultaInventarioDeFusion(ctx, tx)
		if err != nil {
			return err
		}
		insp, err = pg.InspectScopeBoundMerge(ctx, tx, inv, origen, destino)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if err := h.Pool.InTx(ctx, func(tx pgx.Tx) error {
		_, err := pg.PurgeDeadScopeBound(ctx, tx, insp, origen, destino)
		return err
	}); err != nil {
		t.Fatal(err)
	}

	cola := candidatosEnCola(t, admin)
	if cola[claveHuerfana] != origen || cola[claveViva] != origen || cola[claveCompartida] != "" {
		t.Fatalf("cola tras purga de fusión: %+v", cola)
	}
	if _, ext := cola[claveExterna]; ext {
		t.Fatalf("la clave externa no debe encolarse: %+v", cola)
	}

	// La fusión termina: la admisión se completa de origen a destino.
	if err := h.Pool.InMergeTx(ctx, func(tx pgx.Tx) error {
		return pg.TransitionScopeAdmission(ctx, tx, mergeID, origen, destino, "complete")
	}); err != nil {
		t.Fatal(err)
	}

	// Con retención legal sobre ana en el destino, el barrido no borra lo huérfano.
	hold, err := st.CreateHold(tenantCtx(destino), domain.LegalHold{Subject: "ana", Case: "fusion", CreatedBy: "admin"})
	if err != nil {
		t.Fatal(err)
	}
	if borrados := barrer(t, st); len(borrados) != 0 {
		t.Fatalf("con retención en destino se borraron claves: %+v", borrados)
	}
	if err := st.ReleaseHold(tenantCtx(destino), hold.ID, "admin"); err != nil {
		t.Fatal(err)
	}

	// Sin retención: la huérfana se borra bajo el origen, la compartida se borra y la viva nunca se toca.
	borrados := barrer(t, st)
	want := []store.BlobCandidato{
		{Clave: claveHuerfana, Organizacion: origen, Almacen: origen},
		{Clave: claveCompartida},
	}
	if len(borrados) != len(want) || borrados[0] != want[0] || borrados[1] != want[1] {
		t.Fatalf("borrados=%+v; quiero %+v", borrados, want)
	}
}
