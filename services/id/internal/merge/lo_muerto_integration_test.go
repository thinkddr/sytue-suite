// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

// D2, tanda 2: lo muerto no bloquea.
//
// Soltar una fuente devuelve su fila de estado a `legacy` y deja las capturas de
// la época soltada, que ningún lector sirve ya. Hasta esta tanda bloqueaban para
// siempre la fusión y el renombrado. Ahora no cuentan en ninguna de las dos
// organizaciones, y la fusión borra las del origen en la transacción de cada
// servicio, con la admisión del origen cerrada. Lo vivo sigue bloqueando, y la
// entrada privada del Hub de una época soltada se queda donde está.
//
// Sin VISTO EN ROJO: necesitan PostgreSQL, que no había donde se escribieron;
// corren en ci-integration.
package merge

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/platform/pkg/pgtest"
	basesdb "git.sytue.eu/sytue/one/services/bases/db"
	drivedb "git.sytue.eu/sytue/one/services/drive/db"
	hubdb "git.sytue.eu/sytue/one/services/hub/db"
	notesdb "git.sytue.eu/sytue/one/services/notes/db"
	photosdb "git.sytue.eu/sytue/one/services/syphotos/db"
)

// cerrarAdmision cierra la admisión del origen y del destino como la cierra el
// runner antes de mover nada, en una sola base.
func cerrarAdmision(t *testing.T, h *pgtest.Harness) {
	t.Helper()
	ctx := t.Context()
	job := uuid.New()
	if err := h.Pool.InTx(ctx, func(tx pgx.Tx) error {
		return pg.TransitionScopeAdmission(ctx, tx, job, origen, destino, "close")
	}); err != nil {
		t.Fatal(err)
	}
}

// inspeccionar es la comprobación previa de una base, con lo vivo y lo muerto.
func inspeccionar(t *testing.T, h *pgtest.Harness) pg.ScopeMergeInspection {
	t.Helper()
	ctx := t.Context()
	var got pg.ScopeMergeInspection
	if err := h.Pool.InTx(ctx, func(tx pgx.Tx) error {
		inventory, err := pg.ConsultaInventarioDeFusion(ctx, tx)
		if err != nil {
			return err
		}
		if len(inventory.Missing) > 0 {
			t.Fatalf("tablas sin política: %v", inventory.Missing)
		}
		got, err = pg.InspectScopeBoundMerge(ctx, tx, inventory, origen, destino)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	return got
}

// muertaDe busca la línea de lo muerto de una tabla y una organización.
func muertaDe(t *testing.T, insp pg.ScopeMergeInspection, tabla, org string) pg.DeadScopeRows {
	t.Helper()
	i := slices.IndexFunc(insp.Dead, func(d pg.DeadScopeRows) bool { return d.Table == tabla && d.Org == org })
	if i < 0 {
		t.Fatalf("%s del %s no sale como muerta: %+v", tabla, org, insp.Dead)
	}
	return insp.Dead[i]
}

// capturasDeNotes deja dos capturas de Notes de una época dada.
func capturasDeNotes(t *testing.T, admin *pg.Pool, tenant, owner string, epoca uuid.UUID) {
	t.Helper()
	if _, err := admin.Exec(t.Context(), `INSERT INTO notes_private_storage_snapshot(tenant,owner_sub,epoch,kind,id,payload)
	    SELECT $1,$2,$3,v.kind,v.id,'\x7b7d'::bytea FROM (VALUES('notebook','b1'),('note','n1')) v(kind,id)`, tenant, owner, epoca); err != nil {
		t.Fatal(err)
	}
}

func cuantasCapturas(t *testing.T, admin *pg.Pool, tabla, tenant, owner string) int {
	t.Helper()
	var n int
	// La tabla es una constante del propio test.
	if err := admin.QueryRow(t.Context(), `SELECT count(*) FROM `+tabla+` WHERE tenant=$1 AND owner_sub=$2`, tenant, owner).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// capturaSoltadaDeBases deja en Bases la forma que deja soltar: la fila de estado
// en `legacy` y una captura de una época que ya no es la vigente.
func capturaSoltadaDeBases(t *testing.T, admin *pg.Pool, tenant, owner string) {
	t.Helper()
	ctx := t.Context()
	if _, err := admin.Exec(ctx, `INSERT INTO bases_private_storage_states(tenant,owner_sub) VALUES($1,$2)`, tenant, owner); err != nil {
		t.Fatal(err)
	}
	if _, err := admin.Exec(ctx, `INSERT INTO bases_private_storage_snapshot(tenant,owner_sub,epoch,kind,id,payload) VALUES($1,$2,gen_random_uuid(),'base','b1','\x7b7d'::bytea)`, tenant, owner); err != nil {
		t.Fatal(err)
	}
}

// Las capturas de una época soltada no bloquean en ninguna de las dos, y solo las
// del origen son para borrar. Lo muerto es lo que habría bloqueado sin la regla:
// en las tablas ligadas al ámbito (Bases) se miran las dos organizaciones y lo del
// destino sale aparte, sin borrar; en las que no lo están (Notes) el destino no se
// mira, porque la fusión no lo mueve ni lo toca (TestCapturaDelDestinoNoBloqueaLaFusion).
func TestLoMuertoNoBloqueaYSeCuentaEnLasDos(t *testing.T) {
	t.Parallel()
	sinBloqueos := func(t *testing.T, h *pgtest.Harness) {
		t.Helper()
		ctx := t.Context()
		if err := h.Pool.InTx(ctx, func(tx pgx.Tx) error {
			inventory, err := pg.ConsultaInventarioDeFusion(ctx, tx)
			if err != nil {
				return err
			}
			return pg.CheckScopeBoundMerge(ctx, tx, inventory, origen, destino)
		}); err != nil {
			t.Fatalf("la comprobación previa contó lo muerto: %v", err)
		}
	}

	t.Run("notes", func(t *testing.T) {
		h := pgtest.New(t, notesdb.Migrations, notesdb.MigrationsDir)
		admin := h.PoolSinRLS(t)
		sembrarCapturaSoltada(t, admin, origen, "alice")
		sembrarCapturaSoltada(t, admin, destino, "carol")

		insp := inspeccionar(t, h)
		if len(insp.Blockers) != 0 {
			t.Fatalf("lo muerto bloqueó: %+v", insp.Blockers)
		}
		src := muertaDe(t, insp, "notes_private_storage_snapshot", "source")
		if src.Rows != 2 || !slices.Equal(src.Subjects, []string{"alice"}) || !src.Purgeable() {
			t.Fatalf("lo muerto del origen: %+v", src)
		}
		if slices.ContainsFunc(insp.Dead, func(d pg.DeadScopeRows) bool { return d.Org == "target" }) {
			t.Fatalf("se miraron las capturas del destino de una tabla que no se mueve: %+v", insp.Dead)
		}
		sinBloqueos(t, h)
	})

	t.Run("bases", func(t *testing.T) {
		h := pgtest.New(t, basesdb.Migrations, basesdb.MigrationsDir)
		admin := h.PoolSinRLS(t)
		capturaSoltadaDeBases(t, admin, origen, "alice")
		capturaSoltadaDeBases(t, admin, destino, "carol")

		insp := inspeccionar(t, h)
		if len(insp.Blockers) != 0 {
			t.Fatalf("lo muerto bloqueó: %+v", insp.Blockers)
		}
		src := muertaDe(t, insp, "bases_private_storage_snapshot", "source")
		if src.Rows != 1 || !slices.Equal(src.Subjects, []string{"alice"}) || !src.Purgeable() {
			t.Fatalf("lo muerto del origen: %+v", src)
		}
		dst := muertaDe(t, insp, "bases_private_storage_snapshot", "target")
		if dst.Rows != 1 || !slices.Equal(dst.Subjects, []string{"carol"}) || dst.Purgeable() {
			t.Fatalf("lo muerto del destino: %+v", dst)
		}
		sinBloqueos(t, h)
	})
}

// La época vigente sigue bloqueando: la fuente congelada y sus capturas.
func TestLaEpocaVigenteSigueBloqueando(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, notesdb.Migrations, notesdb.MigrationsDir)
	admin := h.PoolSinRLS(t)
	sembrarFuenteCongelada(t, admin, origen, "bob")

	insp := inspeccionar(t, h)
	if len(insp.Dead) != 0 {
		t.Fatalf("lo vivo salió como muerto: %+v", insp.Dead)
	}
	var estado, capturas bool
	for _, b := range insp.Blockers {
		estado = estado || (b.Table == "notes_private_storage_states" && b.Reason == pg.BlockState)
		capturas = capturas || (b.Table == "notes_private_storage_snapshot" && b.Reason == pg.BlockCapture && b.Rows == 2)
	}
	if !estado || !capturas {
		t.Fatalf("la fuente viva no bloquea entera: %+v", insp.Blockers)
	}
}

// La base decide: sin la admisión del origen cerrada por esta fusión no borra
// nada, y con ella solo borra lo muerto. El guardián lo comprueba otra vez en la
// fila, así que ni con los ajustes de la purga a mano se toca lo vivo.
func TestLaPurgaPideLaAdmisionCerradaYSoloBorraLoMuerto(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, notesdb.Migrations, notesdb.MigrationsDir)
	ctx := t.Context()
	admin := h.PoolSinRLS(t)
	sembrarCapturaSoltada(t, admin, origen, "alice")
	sembrarFuenteCongelada(t, admin, origen, "bob")
	const tabla = "notes_private_storage_snapshot"

	purgar := func() ([]pg.PurgedRows, error) {
		insp := inspeccionar(t, h)
		var purged []pg.PurgedRows
		err := h.Pool.InTx(ctx, func(tx pgx.Tx) error {
			var err error
			purged, err = pg.PurgeDeadScopeBound(ctx, tx, insp, origen, destino)
			return err
		})
		return purged, err
	}

	if _, err := purgar(); !errors.Is(err, pg.ErrScopeBoundMerge) {
		t.Fatalf("sin la admisión cerrada, la purga debía negarse como un bloqueo: %v", err)
	}
	if n := cuantasCapturas(t, admin, tabla, origen, "alice"); n != 2 {
		t.Fatalf("se borró sin la admisión cerrada: quedan %d", n)
	}

	cerrarAdmision(t, h)
	purged, err := purgar()
	if err != nil {
		t.Fatal(err)
	}
	if len(purged) != 1 || purged[0] != (pg.PurgedRows{Table: tabla, People: 1, Rows: 2}) {
		t.Fatalf("lo purgado: %+v", purged)
	}
	if n := cuantasCapturas(t, admin, tabla, origen, "alice"); n != 0 {
		t.Fatalf("lo muerto sigue: %d filas", n)
	}
	if n := cuantasCapturas(t, admin, tabla, origen, "bob"); n != 2 {
		t.Fatalf("la purga tocó lo vivo: quedan %d de 2", n)
	}

	// Con los ajustes de la purga puestos a mano y sin RLS, el guardián de la fila
	// sigue negando el borrado de una captura vigente.
	err = admin.InTx(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT set_config('app.merge_purge','on',true),set_config('app.merge_source',$1,true),set_config('app.merge_target',$2,true)`, origen, destino); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `DELETE FROM notes_private_storage_snapshot WHERE tenant=$1 AND owner_sub='bob'`, origen)
		return err
	})
	var dbErr *pgconn.PgError
	if !errors.As(err, &dbErr) || dbErr.Code != "PST01" {
		t.Fatalf("el guardián dejó borrar una captura vigente: %v", err)
	}
}

// Tras soltar, la fusión mueve la fila de estado con su historia y borra las
// capturas de la época soltada. Notes no está ligada al ámbito; Bases sí; en
// Photos, el preflight abandonado antes de aceptarse está muerto.
func TestMoveServiceTrasSoltarLaFuente(t *testing.T) {
	t.Parallel()
	t.Run("notes", func(t *testing.T) {
		h := pgtest.New(t, notesdb.Migrations, notesdb.MigrationsDir)
		ctx := t.Context()
		admin := h.PoolSinRLS(t)
		epoca := uuid.New()
		estadoDeNotes(t, admin, origen, "alice", epoca.String())
		capturasDeNotes(t, admin, origen, "alice", epoca)
		cuadernoSinCifrar(t, admin, origen, "bob")
		cerrarAdmision(t, h)

		res, err := MoveService(ctx, h.Pool, origen, destino)
		if err != nil {
			t.Fatal(err)
		}
		if len(res.Purged) != 1 || res.Purged[0] != (pg.PurgedRows{Table: "notes_private_storage_snapshot", People: 1, Rows: 2}) {
			t.Fatalf("lo purgado: %+v", res.Purged)
		}
		if res.Releases["notes_private_storage_states"] != 1 {
			t.Fatalf("la historia de soltar que viaja: %v", res.Releases)
		}
		if got := historiaDe(t, admin, destino, "alice"); !strings.Contains(got, epoca.String()) {
			t.Fatalf("la historia de soltar no viajó: %s", got)
		}
		restos, err := LeftoversIn(ctx, h.Pool, "notes", origen)
		if err != nil || len(restos) != 0 {
			t.Fatalf("restos del origen: %+v %v", restos, err)
		}
	})

	t.Run("bases", func(t *testing.T) {
		h := pgtest.New(t, basesdb.Migrations, basesdb.MigrationsDir)
		ctx := t.Context()
		admin := h.PoolSinRLS(t)
		epoca := uuid.New()
		if _, err := admin.Exec(ctx, `INSERT INTO bases_private_storage_states(tenant,owner_sub,releases) VALUES($1,'alice',jsonb_build_array(jsonb_build_object('epoch',$2::text)))`, origen, epoca.String()); err != nil {
			t.Fatal(err)
		}
		if _, err := admin.Exec(ctx, `INSERT INTO bases_private_storage_snapshot(tenant,owner_sub,epoch,kind,id,payload) VALUES($1,'alice',$2,'base','b1','\x7b7d'::bytea)`, origen, epoca); err != nil {
			t.Fatal(err)
		}
		cerrarAdmision(t, h)

		res, err := MoveService(ctx, h.Pool, origen, destino)
		if err != nil {
			t.Fatal(err)
		}
		if len(res.Purged) != 1 || res.Purged[0] != (pg.PurgedRows{Table: "bases_private_storage_snapshot", People: 1, Rows: 1}) {
			t.Fatalf("lo purgado: %+v", res.Purged)
		}
		if n := cuenta(ctx, t, admin, "bases_private_storage_states", destino); n != 1 {
			t.Fatalf("la fila de estado no llegó al destino: %d", n)
		}
		restos, err := LeftoversIn(ctx, h.Pool, "bases", origen)
		if err != nil || len(restos) != 0 {
			t.Fatalf("restos del origen: %+v %v", restos, err)
		}
	})

	t.Run("photos", func(t *testing.T) {
		h := pgtest.New(t, photosdb.Migrations, photosdb.MigrationsDir)
		ctx := t.Context()
		admin := h.PoolSinRLS(t)
		if _, err := admin.Exec(ctx, `INSERT INTO photos_private_storage_preflights(tenant,owner_sub,epoch,ticket,inventory_sha256,backend_rows,backend_blobs,original_blobs)
		    VALUES($1,'alice',gen_random_uuid(),gen_random_uuid(),repeat('a',64),0,0,1)`, origen); err != nil {
			t.Fatal(err)
		}
		cerrarAdmision(t, h)

		res, err := MoveService(ctx, h.Pool, origen, destino)
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Contains(res.Purged, pg.PurgedRows{Table: "photos_private_storage_preflights", People: 1, Rows: 1}) {
			t.Fatalf("el preflight abandonado no se purgó: %+v", res.Purged)
		}
		restos, err := LeftoversIn(ctx, h.Pool, "photos", origen)
		if err != nil || len(restos) != 0 {
			t.Fatalf("restos del origen: %+v %v", restos, err)
		}
	})

	// El plan de importación aceptado es lo que una app toma por una importación a
	// medias: cuenta como vivo aunque la fuente siga en legacy, y no se borra.
	t.Run("photos con el plan aceptado", func(t *testing.T) {
		h := pgtest.New(t, photosdb.Migrations, photosdb.MigrationsDir)
		ctx := t.Context()
		admin := h.PoolSinRLS(t)
		if _, err := admin.Exec(ctx, `INSERT INTO photos_private_storage_preflights(tenant,owner_sub,epoch,ticket,inventory_sha256,backend_rows,backend_blobs,original_blobs,plan_room_id,plan_event_id)
		    VALUES($1,'alice',gen_random_uuid(),gen_random_uuid(),repeat('a',64),0,0,1,'!plan:example.test','$aceptado')`, origen); err != nil {
			t.Fatal(err)
		}
		cerrarAdmision(t, h)

		if _, err := MoveService(ctx, h.Pool, origen, destino); !errors.Is(err, pg.ErrScopeBoundMerge) {
			t.Fatalf("el plan aceptado no bloqueó: %v", err)
		}
		if n := cuantasCapturas(t, admin, "photos_private_storage_preflights", origen, "alice"); n != 1 {
			t.Fatalf("el plan aceptado se tocó: quedan %d", n)
		}
	})
}

// entradaDelHub da de alta el plan de clave de la entrada privada de avisos de una
// persona, con la época que se le pase, como lo hace el Hub.
func entradaDelHub(t *testing.T, admin *pg.Pool, tenant, owner string, epoca uuid.UUID) {
	t.Helper()
	ctx := t.Context()
	if err := admin.InTx(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT set_config('app.tenant',$1,true),set_config('app.private_ingress_owner',$2,true),
		    set_config('app.private_ingress_product','hub',true),set_config('app.private_ingress_epoch',$3::text,true)`, tenant, owner, epoca.String()); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `INSERT INTO private_ingress_key_plans(tenant,owner_sub,product,epoch,key_generation,key_id,profile,public_recipient)
		    VALUES($1,$2,'hub',$3,1,encode(sha256(convert_to($4::text,'UTF8')),'hex'),'age-X25519-v1',$4::text)`, tenant, owner, epoca, "age1"+owner)
		return err
	}); err != nil {
		t.Fatal(err)
	}
}

// estadoDelHub deja la fila de estado del Hub en legacy, con la historia de soltar
// que se le pase.
func estadoDelHub(t *testing.T, admin *pg.Pool, tenant, owner string, releases ...uuid.UUID) {
	t.Helper()
	historia := make([]string, 0, len(releases))
	for _, e := range releases {
		historia = append(historia, `{"epoch":"`+e.String()+`"}`)
	}
	if _, err := admin.Exec(t.Context(), `INSERT INTO hub_private_storage_states(tenant,owner_sub,releases) VALUES($1,$2,$3::jsonb)`,
		tenant, owner, "["+strings.Join(historia, ",")+"]"); err != nil {
		t.Fatal(err)
	}
}

// La entrada privada del Hub de una época que ya está en `releases` no bloquea y
// se queda donde está, con el nombre retirado: su guarda conserva la historia. La
// de una época dada de alta y no soltada sigue bloqueando.
func TestEntradaDelHubDeEpocaSoltadaNoBloquea(t *testing.T) {
	t.Parallel()
	t.Run("soltada", func(t *testing.T) {
		h := pgtest.New(t, hubdb.Migrations, hubdb.MigrationsDir)
		ctx := t.Context()
		admin := h.PoolSinRLS(t)
		epoca := uuid.New()
		estadoDelHub(t, admin, origen, "alice", epoca)
		entradaDelHub(t, admin, origen, "alice", epoca)

		insp := inspeccionar(t, h)
		if len(insp.Blockers) != 0 {
			t.Fatalf("la entrada soltada bloqueó: %+v", insp.Blockers)
		}
		plan := muertaDe(t, insp, "private_ingress_key_plans", "source")
		if plan.Kind != pg.DeadIngress || plan.Product != "hub" || plan.Purgeable() {
			t.Fatalf("la entrada muerta: %+v", plan)
		}
		cerrarAdmision(t, h)
		res, err := MoveService(ctx, h.Pool, origen, destino)
		if err != nil {
			t.Fatal(err)
		}
		if len(res.Purged) != 0 {
			t.Fatalf("la entrada no se borra: %+v", res.Purged)
		}
		if n := cuantasCapturas(t, admin, "private_ingress_key_plans", origen, "alice"); n != 1 {
			t.Fatalf("la entrada soltada no se quedó en el origen: %d", n)
		}
		restos, err := LeftoversIn(ctx, h.Pool, "hub", origen)
		if err != nil || len(restos) != 0 {
			t.Fatalf("la verificación final cuenta la entrada que se queda: %+v %v", restos, err)
		}
	})

	t.Run("sin soltar", func(t *testing.T) {
		h := pgtest.New(t, hubdb.Migrations, hubdb.MigrationsDir)
		admin := h.PoolSinRLS(t)
		estadoDelHub(t, admin, origen, "bob")
		entradaDelHub(t, admin, origen, "bob", uuid.New())

		insp := inspeccionar(t, h)
		if !slices.ContainsFunc(insp.Blockers, func(b pg.ScopeBoundBlocker) bool {
			return b.Table == "private_ingress_key_plans" && slices.Equal(b.Subjects, []string{"bob"})
		}) {
			t.Fatalf("la entrada viva no bloqueó: %+v", insp.Blockers)
		}
		if slices.ContainsFunc(insp.Dead, func(d pg.DeadScopeRows) bool { return d.Table == "private_ingress_key_plans" }) {
			t.Fatalf("la entrada viva salió como muerta: %+v", insp.Dead)
		}
	})
}

// Al purgar lo muerto de Drive, la clave COMPARTIDA y la PROPIA pasan a candidatas
// del barrido de huérfanos, y las dos con la persona que las tenía: el barrido le
// mira la retención legal antes de borrar. La propia va con la organización de la
// fila (el origen), que es donde está su objeto: hasta la 0055 se quedaba en el
// almacén sin ninguna fila que la nombrara. La del almacén externo sigue fuera: el
// barrido no sabe llegar a ella, fallaría cada vez y taparía la cola.
//
// Sin VISTO EN ROJO: necesita PostgreSQL, que no había donde se escribió.
func TestLaPurgaDeDriveApuntaLoPropioConSuOrganizacion(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, drivedb.Migrations, drivedb.MigrationsDir)
	ctx := t.Context()
	admin := h.PoolSinRLS(t)
	epoca := uuid.New()
	claves := map[string]string{"f1": "shared/drive/ab/cdef", "f2": "propia/1234", "f3": "ext/proveedor/objeto"}
	if _, err := admin.Exec(ctx, `INSERT INTO drive_private_storage_states(tenant,owner_sub) VALUES($1,'alice')`, origen); err != nil {
		t.Fatal(err)
	}
	for id, clave := range claves {
		if _, err := admin.Exec(ctx, `INSERT INTO drive_private_storage_snapshot(tenant,owner_sub,epoch,kind,id,payload) VALUES($1,'alice',$2,'file',$3,'\x7b7d'::bytea)`, origen, epoca, id); err != nil {
			t.Fatal(err)
		}
		if _, err := admin.Exec(ctx, `INSERT INTO drive_private_storage_source_blobs(tenant,owner_sub,epoch,kind,id,storage_key,size_bytes,checksum) VALUES($1,'alice',$2,'file',$3,$4,1,'x')`, origen, epoca, id, clave); err != nil {
			t.Fatal(err)
		}
	}
	cerrarAdmision(t, h)
	insp := inspeccionar(t, h)
	if len(insp.Blockers) != 0 {
		t.Fatalf("lo muerto de Drive bloqueó: %+v", insp.Blockers)
	}
	var purged []pg.PurgedRows
	if err := h.Pool.InTx(ctx, func(tx pgx.Tx) error {
		var err error
		purged, err = pg.PurgeDeadScopeBound(ctx, tx, insp, origen, destino)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(purged, pg.PurgedRows{Table: "drive_private_storage_source_blobs", People: 1, Rows: 3}) {
		t.Fatalf("lo purgado: %+v", purged)
	}
	var candidatas, personas []string
	if err := admin.QueryRow(ctx, `SELECT coalesce(array_agg(storage_key || ' @' || coalesce(organizacion, '') ORDER BY storage_key),ARRAY[]::text[]) FROM blobs_candidatos`).Scan(&candidatas); err != nil {
		t.Fatal(err)
	}
	if want := []string{"propia/1234 @" + origen, "shared/drive/ab/cdef @"}; !slices.Equal(candidatas, want) {
		t.Fatalf("candidatas del barrido: %v, se esperaba %v", candidatas, want)
	}
	if err := admin.QueryRow(ctx, `SELECT coalesce(array_agg(storage_key || ' @' || organizacion || ' ' || persona ORDER BY storage_key),ARRAY[]::text[]) FROM blobs_candidatos_personas`).Scan(&personas); err != nil {
		t.Fatal(err)
	}
	if want := []string{"propia/1234 @" + origen + " alice", "shared/drive/ab/cdef @" + origen + " alice"}; !slices.Equal(personas, want) {
		t.Fatalf("de quién era cada clave: %v, se esperaba %v", personas, want)
	}
}

// Photos con la misma persona en las dos: historia de soltar en el origen y, en el
// destino, su fila de estado sin historia con un preflight abandonado colgando de
// ella (FK sin cascada). Juntar se quedaría con la fila del origen y tendría que
// quitar la del destino, y la fusión moría a mitad con un 23503. El preflight está
// muerto, pero en el destino no se borra nada: la comprobación previa lo da como
// bloqueo del destino (BlockSharedState) y no se escribe nada.
func TestPhotosConElPreflightDelDestinoAtadoASuEstadoBloqueaAntes(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, photosdb.Migrations, photosdb.MigrationsDir)
	ctx := t.Context()
	admin := h.PoolSinRLS(t)
	if _, err := admin.Exec(ctx, `INSERT INTO photos_private_storage_states(tenant,owner_sub,releases) VALUES($1,'alice',jsonb_build_array(jsonb_build_object('epoch',gen_random_uuid()::text)))`, origen); err != nil {
		t.Fatal(err)
	}
	if _, err := admin.Exec(ctx, `INSERT INTO photos_private_storage_preflights(tenant,owner_sub,epoch,ticket,inventory_sha256,backend_rows,backend_blobs,original_blobs)
	    VALUES($1,'alice',gen_random_uuid(),gen_random_uuid(),repeat('a',64),0,0,1)`, destino); err != nil {
		t.Fatal(err)
	}
	atado := func(b pg.ScopeBoundBlocker) bool {
		return b.Table == "photos_private_storage_preflights" && b.Org == "target" && b.Reason == pg.BlockSharedState && slices.Equal(b.Subjects, []string{"alice"})
	}

	insp := inspeccionar(t, h)
	if !slices.ContainsFunc(insp.Blockers, atado) {
		t.Fatalf("el preflight atado del destino no bloqueó: %+v", insp.Blockers)
	}
	if slices.ContainsFunc(insp.Dead, func(d pg.DeadScopeRows) bool { return d.Table == "photos_private_storage_preflights" }) {
		t.Fatalf("el preflight atado salió como muerto: %+v", insp.Dead)
	}

	cerrarAdmision(t, h)
	_, err := MoveService(ctx, h.Pool, origen, destino)
	if !slices.ContainsFunc(bloqueosDe(t, err), atado) {
		t.Fatalf("la fusión no se paró por el preflight atado: %v", err)
	}
	if n := cuantasCapturas(t, admin, "photos_private_storage_preflights", destino, "alice"); n != 1 {
		t.Fatalf("el preflight del destino se tocó: quedan %d", n)
	}
	if n := cuenta(ctx, t, admin, "photos_private_storage_states", origen); n != 1 {
		t.Fatalf("la fila de estado del origen se movió con la fusión bloqueada: quedan %d", n)
	}
}

// lineaDeFuente es la línea «fuente» que vería la consola para Notes, con lo que
// soltar desbloquea según el inventario real.
func lineaDeFuente(t *testing.T, h *pgtest.Harness) (pg.ScopeBoundBlocker, Bloqueo) {
	t.Helper()
	ctx := t.Context()
	var insp pg.ScopeMergeInspection
	var soltables map[string]string
	if err := h.Pool.InTx(ctx, func(tx pgx.Tx) error {
		inventory, err := pg.ConsultaInventarioDeFusion(ctx, tx)
		if err != nil {
			return err
		}
		soltables = soltarDesbloquea(inventory)
		insp, err = pg.InspectScopeBoundMerge(ctx, tx, inventory, origen, destino)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	i := slices.IndexFunc(insp.Blockers, func(b pg.ScopeBoundBlocker) bool {
		return b.Table == "notes_private_storage_states" && b.Reason == pg.BlockState && b.Org == "source"
	})
	if i < 0 {
		t.Fatalf("la fuente congelada no bloqueó: %+v", insp.Blockers)
	}
	lineas := agregar(nil, "notes", insp.Blockers, soltables)
	j := slices.IndexFunc(lineas, func(b Bloqueo) bool { return b.Kind == TipoFuente && b.Org == "source" })
	if j < 0 {
		t.Fatalf("sin línea de fuente: %+v", lineas)
	}
	return insp.Blockers[i], lineas[j]
}

// Soltar solo se promete si desbloquea. Quien tiene historia de soltar en la otra
// organización, al soltar la tendría en las dos, y eso bloquea sin salida: sale
// atado (Tied) y su línea no es soltable. Sin nada en la otra, sí lo es.
func TestSoltarNoSePrometeAQuienQuedariaConHistoriaEnLasDos(t *testing.T) {
	t.Parallel()
	t.Run("con historia en el destino", func(t *testing.T) {
		h := pgtest.New(t, notesdb.Migrations, notesdb.MigrationsDir)
		admin := h.PoolSinRLS(t)
		sembrarFuenteCongelada(t, admin, origen, "alice")
		estadoDeNotes(t, admin, destino, "alice", uuid.NewString())
		sembrarFuenteCongelada(t, admin, origen, "bob")

		fuente, linea := lineaDeFuente(t, h)
		if !slices.Equal(fuente.Tied, []string{"alice"}) {
			t.Fatalf("atadas: %v, se esperaba solo alice", fuente.Tied)
		}
		if linea.Releasable {
			t.Fatalf("se promete soltar a quien quedaría con historia en las dos: %+v", linea)
		}
	})

	t.Run("sin nada en el destino", func(t *testing.T) {
		h := pgtest.New(t, notesdb.Migrations, notesdb.MigrationsDir)
		admin := h.PoolSinRLS(t)
		sembrarFuenteCongelada(t, admin, origen, "bob")

		fuente, linea := lineaDeFuente(t, h)
		if len(fuente.Tied) != 0 || !linea.Releasable {
			t.Fatalf("soltar sí desbloquea aquí: %+v %+v", fuente, linea)
		}
	})
}
