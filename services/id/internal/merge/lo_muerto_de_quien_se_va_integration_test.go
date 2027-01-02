// SPDX-License-Identifier: Apache-2.0

//go:build integration

// D2, tanda 2, segunda parte: lo muerto de quien no vuelve.
//
// La purga de un tenant se quedaba retenida con 23503 por las capturas de una
// época ya soltada (y por los preflights abandonados de Photos), que colgaban de
// la fila de estado y no se podían borrar. Ahora su contrato las borra, persona a
// persona y solo con la fila en `legacy`; lo vigente no se toca por esta vía, el
// plan aceptado de Photos solo cae cuando nadie puede volver (supresión RGPD,
// baja propia ya anonimizada o el tenant), y nada cae con una retención legal.
//
// Sin VISTO EN ROJO: necesitan PostgreSQL, que no había donde se escribieron;
// corren en ci-integration.
package merge

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"

	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/platform/pkg/pgtest"
	notesdb "git.sytue.eu/sytue/one/services/notes/db"
	photosdb "git.sytue.eu/sytue/one/services/syphotos/db"
)

// La purga del tenant borra lo muerto y termina. Con el interruptor de D6, el
// contrato de soltar suelta antes lo congelado y el de lo muerto se lo lleva
// también; sin él, lo congelado sigue reteniendo la purga como antes, sin
// cambios, y lo que ya estaba suelto se borra igual. El otro tenant, intacto.
func TestLaPurgaDelTenantBorraLoMuertoYTermina(t *testing.T) {
	t.Parallel()
	const capturas = "notes_private_storage_snapshot"
	sembrar := func(t *testing.T) (*pgtest.Harness, *pg.Pool) {
		t.Helper()
		h := pgtest.New(t, notesdb.Migrations, notesdb.MigrationsDir)
		admin := h.PoolSinRLS(t)
		sembrarCapturaSoltada(t, admin, "acme", "ada")
		sembrarFuenteCongelada(t, admin, "acme", "bea")
		sembrarCapturaSoltada(t, admin, "otra", "ada")
		return h, admin
	}

	t.Run("con el interruptor", func(t *testing.T) {
		h, admin := sembrar(t)
		var sueltas []SueltaEnPurga
		var muertos []LoMuertoEnPurga
		res, err := pg.PurgarTenant(t.Context(), h.Pool, "acme", notesdb.MarkWriteTransaction,
			ContratoSoltarDelTenant("notes", "acme", func(s SueltaEnPurga) { sueltas = append(sueltas, s) }),
			ContratoPurgarLoMuertoDelTenant("notes", "acme", func(m LoMuertoEnPurga) { muertos = append(muertos, m) }))
		if err != nil {
			t.Fatal(err)
		}
		if !res.Completa() {
			t.Fatalf("la purga sigue retenida: %+v (sueltas %+v, muertos %+v)", res.Retenidas, sueltas, muertos)
		}
		if len(muertos) != 2 {
			t.Fatalf("lo muerto anotado: %+v", muertos)
		}
		for _, m := range muertos {
			if m.Err != nil || m.Filas != 2 {
				t.Errorf("%s: %+v", m.Owner, m)
			}
		}
		if n := cuantasCapturas(t, admin, capturas, "otra", "ada"); n != 2 {
			t.Fatalf("la purga de acme tocó otra: quedan %d", n)
		}
	})

	t.Run("sin el interruptor", func(t *testing.T) {
		h, admin := sembrar(t)
		var muertos []LoMuertoEnPurga
		res, err := pg.PurgarTenant(t.Context(), h.Pool, "acme", notesdb.MarkWriteTransaction,
			ContratoPurgarLoMuertoDelTenant("notes", "acme", func(m LoMuertoEnPurga) { muertos = append(muertos, m) }))
		if err != nil {
			t.Fatal(err)
		}
		if res.Completa() {
			t.Fatal("la fuente congelada dejó de retener la purga sin soltarla")
		}
		if n := cuantasCapturas(t, admin, capturas, "acme", "bea"); n != 2 {
			t.Fatalf("se borraron capturas vigentes: quedan %d", n)
		}
		if n := cuantasCapturas(t, admin, capturas, "acme", "ada"); n != 0 {
			t.Fatalf("lo muerto de ada sigue: %d", n)
		}
		if len(muertos) != 1 || muertos[0].Owner != "ada" || muertos[0].Err != nil {
			t.Fatalf("lo muerto anotado: %+v", muertos)
		}
	})
}

// Fuera de la purga del tenant, lo vigente nunca: una fuente congelada da
// ErrPrivateStorageStillRetained y no pierde nada. Un DELETE sin la llave, en el
// contexto del dueño, no borra ninguna captura. Y la purga de una persona en un
// tenant no toca la misma persona en otro.
func TestLaPurgaDeQuienNoVuelveNoTocaLoVigente(t *testing.T) {
	t.Parallel()
	const capturas = "notes_private_storage_snapshot"
	ctx := t.Context()
	notes, _ := FuentePorProducto("notes")
	h := pgtest.New(t, notesdb.Migrations, notesdb.MigrationsDir)
	admin := h.PoolSinRLS(t)
	sembrarCapturaSoltada(t, admin, "acme", "ada")
	sembrarCapturaSoltada(t, admin, "otra", "ada")
	sembrarFuenteCongelada(t, admin, "acme", "bea")

	if _, err := PurgarLoMuertoDeFuente(ctx, h.Pool, notes, "acme", "bea", pg.DepartedErasure); !errors.Is(err, pg.ErrPrivateStorageStillRetained) {
		t.Fatalf("la fuente congelada: %v", err)
	}
	if n := cuantasCapturas(t, admin, capturas, "acme", "bea"); n != 2 {
		t.Fatalf("lo vigente perdió capturas: quedan %d", n)
	}

	_ = h.Pool.InTx(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT set_config('app.tenant','acme',true),set_config('app.owner_sub','ada',true)`); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `DELETE FROM notes_private_storage_snapshot WHERE tenant='acme' AND owner_sub='ada'`)
		return err
	})
	if n := cuantasCapturas(t, admin, capturas, "acme", "ada"); n != 2 {
		t.Fatalf("un DELETE sin la llave borró: quedan %d", n)
	}

	filas, err := PurgarLoMuertoDeFuente(ctx, h.Pool, notes, "acme", "ada", pg.DepartedAccountDeleted)
	if err != nil || filas != 2 {
		t.Fatalf("lo muerto de ada en acme: %d %v", filas, err)
	}
	if n := cuantasCapturas(t, admin, capturas, "otra", "ada"); n != 2 {
		t.Fatalf("la purga de acme tocó otra: quedan %d", n)
	}
	// Repetirla no borra nada más ni falla.
	if filas, err := PurgarLoMuertoDeFuente(ctx, h.Pool, notes, "acme", "ada", pg.DepartedAccountDeleted); err != nil || filas != 0 {
		t.Fatalf("repetida: %d %v", filas, err)
	}
}

// El plan aceptado de Photos cuenta como vivo con una baja propia (alive_if): una
// app lo toma por una importación a medias. Con la baja ya anonimizada o con la
// supresión RGPD se borra también; el preflight abandonado, con cualquiera.
func TestElPlanAceptadoDePhotosSoloCaeConLaSupresion(t *testing.T) {
	t.Parallel()
	const preflights = "photos_private_storage_preflights"
	ctx := t.Context()
	photos, _ := FuentePorProducto("photos")
	h := pgtest.New(t, photosdb.Migrations, photosdb.MigrationsDir)
	admin := h.PoolSinRLS(t)
	for _, owner := range []string{"ada", "bea"} {
		if _, err := admin.Exec(ctx, `INSERT INTO photos_private_storage_states(tenant,owner_sub) VALUES('acme',$1)`, owner); err != nil {
			t.Fatal(err)
		}
		if _, err := admin.Exec(ctx, `INSERT INTO photos_private_storage_preflights(tenant,owner_sub,epoch,ticket,inventory_sha256,backend_rows,backend_blobs,original_blobs)
		    VALUES('acme',$1,gen_random_uuid(),gen_random_uuid(),repeat('a',64),0,0,1),('acme',$1,gen_random_uuid(),gen_random_uuid(),repeat('b',64),0,0,1)`, owner); err != nil {
			t.Fatal(err)
		}
		if _, err := admin.Exec(ctx, `UPDATE photos_private_storage_preflights SET plan_room_id='!plan:fixture.invalid',plan_event_id='$plan'
		    WHERE tenant='acme' AND owner_sub=$1 AND inventory_sha256=repeat('a',64)`, owner); err != nil {
			t.Fatal(err)
		}
	}

	if filas, err := PurgarLoMuertoDeFuente(ctx, h.Pool, photos, "acme", "ada", pg.DepartedAccountDeleted); err != nil || filas != 1 {
		t.Fatalf("baja propia: %d %v", filas, err)
	}
	var aceptado bool
	if err := admin.QueryRow(ctx, `SELECT plan_event_id IS NOT NULL FROM photos_private_storage_preflights WHERE tenant='acme' AND owner_sub='ada'`).Scan(&aceptado); err != nil || !aceptado {
		t.Fatalf("con una baja propia no queda el plan aceptado: %v %v", aceptado, err)
	}

	// Ya anonimizada, la baja propia no tiene vuelta: el plan cae también.
	if filas, err := PurgarLoMuertoDeFuente(ctx, h.Pool, photos, "acme", "ada", pg.DepartedAccountPurged); err != nil || filas != 1 {
		t.Fatalf("baja propia anonimizada: %d %v", filas, err)
	}
	if n := cuantasCapturas(t, admin, preflights, "acme", "ada"); n != 0 {
		t.Fatalf("con la baja anonimizada quedan %d preflights", n)
	}

	if filas, err := PurgarLoMuertoDeFuente(ctx, h.Pool, photos, "acme", "bea", pg.DepartedErasure); err != nil || filas != 2 {
		t.Fatalf("supresión: %d %v", filas, err)
	}
	if n := cuantasCapturas(t, admin, preflights, "acme", "bea"); n != 0 {
		t.Fatalf("con la supresión quedan %d preflights", n)
	}
}

// Con una retención legal activa sobre la persona o sobre toda la organización, lo
// muerto no se borra con ningún motivo, ni siquiera con la supresión: Notes evalúa
// sus holds «en el punto de borrado». La de otra persona, o una ya liberada, no
// detiene nada.
func TestLaRetencionLegalDetieneLaPurgaDeQuienNoVuelve(t *testing.T) {
	t.Parallel()
	const capturas = "notes_private_storage_snapshot"
	ctx := t.Context()
	notes, _ := FuentePorProducto("notes")
	h := pgtest.New(t, notesdb.Migrations, notesdb.MigrationsDir)
	admin := h.PoolSinRLS(t)
	sembrarCapturaSoltada(t, admin, "acme", "ada")
	sembrarCapturaSoltada(t, admin, "acme", "bea")
	sembrarCapturaSoltada(t, admin, "acme", "cai")
	retener := func(subject any, liberada bool) {
		t.Helper()
		if _, err := admin.Exec(ctx, `INSERT INTO legal_holds(tenant,subject,created_by,released_at)
		    VALUES('acme',$1,'quien-retiene',CASE WHEN $2 THEN now() END)`, subject, liberada); err != nil {
			t.Fatal(err)
		}
	}
	retener("ada", false)
	retener("bea", true)
	retener("otra-persona", false)

	for _, motivo := range []string{pg.DepartedAccountDeleted, pg.DepartedAccountPurged, pg.DepartedErasure} {
		if _, err := PurgarLoMuertoDeFuente(ctx, h.Pool, notes, "acme", "ada", motivo); !errors.Is(err, pg.ErrPrivateStorageLegalHold) {
			t.Fatalf("%s con la persona retenida: %v", motivo, err)
		}
	}
	if n := cuantasCapturas(t, admin, capturas, "acme", "ada"); n != 2 {
		t.Fatalf("lo retenido perdió capturas: quedan %d", n)
	}
	if filas, err := PurgarLoMuertoDeFuente(ctx, h.Pool, notes, "acme", "bea", pg.DepartedAccountDeleted); err != nil || filas != 2 {
		t.Fatalf("con la retención liberada: %d %v", filas, err)
	}

	retener(nil, false)
	if _, err := PurgarLoMuertoDeFuente(ctx, h.Pool, notes, "acme", "cai", pg.DepartedErasure); !errors.Is(err, pg.ErrPrivateStorageLegalHold) {
		t.Fatalf("con la organización retenida: %v", err)
	}
	if n := cuantasCapturas(t, admin, capturas, "acme", "cai"); n != 2 {
		t.Fatalf("la retención de la organización no detuvo nada: quedan %d", n)
	}
}
