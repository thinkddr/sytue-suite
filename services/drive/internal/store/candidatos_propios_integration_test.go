// SPDX-License-Identifier: Apache-2.0

//go:build integration

package store_test

import (
	"context"
	"errors"
	"maps"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/platform/pkg/pgtest"
	"git.sytue.eu/sytue/one/services/drive/db"
	"git.sytue.eu/sytue/one/services/drive/internal/store"
)

// Migración 0051: la purga de lo muerto de una persona que se va con la
// organización en pie (su baja, su supresión) encola también las claves PROPIAS de
// sus capturas, con su organización, y anota de quién era cada clave que soltó,
// propia o compartida; el barrido borra las propias en su organización. Nunca una
// que otra fila siga usando, y nunca la de alguien en retención legal, aunque la
// organización haya cambiado de nombre.
//
// Sin VISTO EN ROJO: necesitan PostgreSQL, que no había donde se escribieron.

const (
	clavePropia     = "files/3f1c2b9e-0000-4000-8000-000000000001/0123456789abcdef0123456789abcdef"
	claveCompartida = "shared/drive/acme/0123456789abcdef"
	claveExterna    = "ext/v1/3f1c2b9e-0000-4000-8000-000000000002/objeto"
)

// sembrarCapturasDeDrive deja a `owner` en legacy con una captura de una época ya
// muerta cuyas fuentes apuntan a `claves` (id → clave).
func sembrarCapturasDeDrive(t *testing.T, admin *pg.Pool, tenant, owner string, claves map[string]string) {
	t.Helper()
	ctx := t.Context()
	epoca := uuid.New()
	if _, err := admin.Exec(ctx, `INSERT INTO drive_private_storage_states(tenant,owner_sub) VALUES($1,$2)`, tenant, owner); err != nil {
		t.Fatal(err)
	}
	for id, clave := range claves {
		if _, err := admin.Exec(ctx, `INSERT INTO drive_private_storage_snapshot(tenant,owner_sub,epoch,kind,id,payload) VALUES($1,$2,$3,'file',$4,'\x7b7d'::bytea)`, tenant, owner, epoca, id); err != nil {
			t.Fatal(err)
		}
		if _, err := admin.Exec(ctx, `INSERT INTO drive_private_storage_source_blobs(tenant,owner_sub,epoch,kind,id,storage_key,size_bytes,checksum) VALUES($1,$2,$3,'file',$4,$5,1,'x')`, tenant, owner, epoca, id, clave); err != nil {
			t.Fatal(err)
		}
	}
}

// purgarLoMuertoDe corre la purga de lo muerto de quien no vuelve como la lanza
// Sytue ID en una baja o una supresión: una transacción propia de la aplicación.
func purgarLoMuertoDe(t *testing.T, h *pgtest.Harness, tenant, owner, motivo string) {
	t.Helper()
	ctx := t.Context()
	if err := h.Pool.InTx(ctx, func(tx pgx.Tx) error {
		_, err := pg.PurgeDepartedDeadPrivateStorage(ctx, tx, pg.DepartedPurge{
			Table: "drive_private_storage_states", Tenant: tenant, Owner: owner, Reason: motivo,
		})
		return err
	}); err != nil {
		t.Fatal(err)
	}
}

// candidatosEnCola lee la cola entera sin RLS: clave → organización (vacía en las
// compartidas).
func candidatosEnCola(t *testing.T, admin *pg.Pool) map[string]string {
	t.Helper()
	return leerPares(t, admin, `SELECT storage_key, coalesce(organizacion,'') FROM blobs_candidatos`)
}

// personasEnCola lee sin RLS de quién era cada clave: «clave organización/persona».
func personasEnCola(t *testing.T, admin *pg.Pool) []string {
	t.Helper()
	rows, err := admin.Query(t.Context(), `SELECT storage_key || ' ' || organizacion || '/' || persona
		 FROM blobs_candidatos_personas ORDER BY 1`)
	if err != nil {
		t.Fatal(err)
	}
	out, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func leerPares(t *testing.T, admin *pg.Pool, sql string) map[string]string {
	t.Helper()
	rows, err := admin.Query(t.Context(), sql)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err != nil {
			t.Fatal(err)
		}
		out[k] = v
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

// barrer pasa el barrido como si el margen ya hubiera vencido y devuelve lo que
// mandó borrar, ordenado por clave. Sin almacén donde buscar: lo dudoso se aparta.
func barrer(t *testing.T, st *store.Store) []store.BlobCandidato {
	t.Helper()
	return barrerBuscando(t, st, nil)
}

// barrerBuscando es barrer con un almacén que tiene los objetos de `objetos`
// («organización|clave»): el barrido pregunta ahí dónde está lo dudoso. Con
// objetos nil no hay a quién preguntar.
func barrerBuscando(t *testing.T, st *store.Store, objetos map[string]bool) []store.BlobCandidato {
	t.Helper()
	var borrados []store.BlobCandidato
	almacen := store.AlmacenDelBarrido{Borrar: func(_ context.Context, c store.BlobCandidato) error {
		borrados = append(borrados, c)
		return nil
	}}
	if objetos != nil {
		almacen.Existe = func(_ context.Context, org, clave string) (bool, error) { return objetos[org+"|"+clave], nil }
	}
	if _, err := st.PurgarBlobsCandidatos(t.Context(), time.Now().Add(time.Minute), 100, almacen); err != nil {
		t.Fatal(err)
	}
	slices.SortFunc(borrados, func(a, b store.BlobCandidato) int { return strings.Compare(a.Clave, b.Clave) })
	return borrados
}

// retener pone una retención legal sobre `persona` en `tenant` y devuelve su id.
func retener(t *testing.T, admin *pg.Pool, tenant, persona string) string {
	t.Helper()
	var id string
	if err := admin.QueryRow(t.Context(), `INSERT INTO legal_holds (tenant, subject, created_by) VALUES ($1, $2, 'dpo') RETURNING id`,
		tenant, persona).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

func levantar(t *testing.T, admin *pg.Pool, id string) {
	t.Helper()
	if _, err := admin.Exec(t.Context(), `UPDATE legal_holds SET released_at = now(), released_by = 'dpo' WHERE id = $1`, id); err != nil {
		t.Fatal(err)
	}
}

func TestLaSupresionEncolaLaClavePropiaYElBarridoLaBorraEnSuOrganizacion(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	admin := h.PoolSinRLS(t)
	st := store.New(h.Pool)
	sembrarCapturasDeDrive(t, admin, "acme", "ana", map[string]string{"f1": clavePropia, "f2": claveCompartida, "f3": claveExterna})

	purgarLoMuertoDe(t, h, "acme", "ana", pg.DepartedErasure)
	if got, quiere := candidatosEnCola(t, admin), map[string]string{clavePropia: "acme", claveCompartida: ""}; !maps.Equal(got, quiere) {
		t.Fatalf("cola tras la supresión: %v, quiero %v (la externa no se encola)", got, quiere)
	}
	if got, quiere := personasEnCola(t, admin), []string{clavePropia + " acme/ana", claveCompartida + " acme/ana"}; !slices.Equal(got, quiere) {
		t.Fatalf("de quién era cada clave: %v, quiero %v", got, quiere)
	}
	// Ni la propia organización ve en la cola las claves propias ni de quién era
	// cada clave: solo el barrido.
	var propias, personas int
	if err := h.Pool.InTx(t.Context(), func(tx pgx.Tx) error {
		if err := pg.SetTenant(t.Context(), tx, "acme"); err != nil {
			return err
		}
		return tx.QueryRow(t.Context(), `SELECT (SELECT count(*) FROM blobs_candidatos WHERE organizacion IS NOT NULL),
		        (SELECT count(*) FROM blobs_candidatos_personas)`).Scan(&propias, &personas)
	}); err != nil || propias != 0 || personas != 0 {
		t.Fatalf("una transacción normal ve %d claves propias y %d personas de la cola (%v)", propias, personas, err)
	}

	borrados := barrer(t, st)
	quiere := []store.BlobCandidato{{Clave: clavePropia, Organizacion: "acme", Almacen: "acme"}, {Clave: claveCompartida}}
	if !slices.Equal(borrados, quiere) {
		t.Fatalf("el barrido mandó borrar %+v, quiero %+v", borrados, quiere)
	}
	if got, personas := candidatosEnCola(t, admin), personasEnCola(t, admin); len(got) != 0 || len(personas) != 0 {
		t.Fatalf("lo borrado sigue en la cola: %v, %v", got, personas)
	}
}

// Con la organización entera yéndose, lo propio se va con su prefijo: no se encola,
// ni se anota de quién era nada. Una baja propia (account_deleted), la baja ya
// anonimizada (account_purged) y la supresión, sí.
func TestSoloLaBajaDeUnaPersonaEncolaLoPropio(t *testing.T) {
	t.Parallel()
	deAna := []string{clavePropia + " acme/ana", claveCompartida + " acme/ana"}
	for motivo, quiere := range map[string]struct {
		cola     map[string]string
		personas []string
	}{
		pg.DepartedTenantPurge:    {cola: map[string]string{claveCompartida: ""}},
		pg.DepartedAccountDeleted: {cola: map[string]string{clavePropia: "acme", claveCompartida: ""}, personas: deAna},
		pg.DepartedAccountPurged:  {cola: map[string]string{clavePropia: "acme", claveCompartida: ""}, personas: deAna},
		pg.DepartedErasure:        {cola: map[string]string{clavePropia: "acme", claveCompartida: ""}, personas: deAna},
	} {
		t.Run(motivo, func(t *testing.T) {
			h := pgtest.New(t, db.Migrations, db.MigrationsDir)
			admin := h.PoolSinRLS(t)
			sembrarCapturasDeDrive(t, admin, "acme", "ana", map[string]string{"f1": clavePropia, "f2": claveCompartida})
			purgarLoMuertoDe(t, h, "acme", "ana", motivo)
			if got := candidatosEnCola(t, admin); !maps.Equal(got, quiere.cola) {
				t.Fatalf("cola: %v, quiero %v", got, quiere.cola)
			}
			if got := personasEnCola(t, admin); !slices.Equal(got, quiere.personas) {
				t.Fatalf("de quién era: %v, quiero %v", got, quiere.personas)
			}
		})
	}
}

// Fuera de la purga de lo muerto de esa persona nadie anota una clave propia ni de
// quién era una clave: ni una transacción normal de su organización, ni con
// app.owner_sub puesto a mano. La compartida sí, como desde la 0022 (control).
func TestUnaTransaccionNormalNoAnotaLoDeUnaBaja(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	ctx := t.Context()
	for nombre, sql := range map[string]string{
		"clave propia":   `INSERT INTO blobs_candidatos (storage_key, organizacion) VALUES ('` + clavePropia + `', 'acme')`,
		"de quién era":   `INSERT INTO blobs_candidatos_personas (storage_key, organizacion, persona) VALUES ('` + claveCompartida + `', 'acme', 'ana')`,
		"propia de otra": `INSERT INTO blobs_candidatos (storage_key, organizacion) VALUES ('` + clavePropia + `', 'globex')`,
	} {
		t.Run(nombre, func(t *testing.T) {
			err := h.Pool.InTx(ctx, func(tx pgx.Tx) error {
				if err := pg.SetTenant(ctx, tx, "acme"); err != nil {
					return err
				}
				if _, err := tx.Exec(ctx, `SELECT set_config('app.owner_sub', 'ana', true)`); err != nil {
					return err
				}
				_, err := tx.Exec(ctx, sql)
				return err
			})
			var pgErr *pgconn.PgError
			if !errors.As(err, &pgErr) || pgErr.Code != "42501" {
				t.Fatalf("una transacción normal anotó lo de una baja: %v", err)
			}
		})
	}
	if err := store.New(h.Pool).AnotarBlobCandidato(ctx, claveCompartida); err != nil {
		t.Fatalf("la compartida debía seguir anotándose desde cualquier transacción: %v", err)
	}
}

// Una clave propia que otra fila sigue usando —un fichero, aunque sea de otra
// organización con la misma cadena, o un cifrado de la misma— sale de la cola sin
// borrarse. De quién era se queda: si la vuelven a soltar, su retención sigue
// mandando (migración 0052, punto 5).
func TestElBarridoNoBorraUnaClavePropiaQueOtraFilaUsa(t *testing.T) {
	t.Parallel()
	for _, caso := range []string{"fichero", "cifrado"} {
		t.Run(caso, func(t *testing.T) {
			h := pgtest.New(t, db.Migrations, db.MigrationsDir)
			ctx := t.Context()
			admin := h.PoolSinRLS(t)
			st := store.New(h.Pool)
			sembrarCapturasDeDrive(t, admin, "acme", "ana", map[string]string{"f1": clavePropia})
			switch caso {
			case "fichero":
				var raiz string
				if err := admin.QueryRow(ctx, `INSERT INTO folders (tenant, name, is_root) VALUES ('otra', '', true) RETURNING id`).Scan(&raiz); err != nil {
					t.Fatal(err)
				}
				if _, err := admin.Exec(ctx, `INSERT INTO files (tenant, folder_id, name, storage_key) VALUES ('otra', $1, 'sigue.pdf', $2)`, raiz, clavePropia); err != nil {
					t.Fatal(err)
				}
			case "cifrado":
				if _, err := admin.Exec(ctx, `INSERT INTO cipher_blobs (tenant, owner_sub, product, id, storage_key, size_bytes, sha256)
				    VALUES ('acme', 'bea', 'drive', 'AAAAAAAAAAAAAAAAAAAAAAAAAA', $1, 1, repeat('a', 64))`, clavePropia); err != nil {
					t.Fatal(err)
				}
			}
			purgarLoMuertoDe(t, h, "acme", "ana", pg.DepartedErasure)
			if got := candidatosEnCola(t, admin); got[clavePropia] != "acme" {
				t.Fatalf("la supresión no encoló la clave propia: %v", got)
			}
			if borrados := barrer(t, st); len(borrados) != 0 {
				t.Fatalf("el barrido borró una clave en uso: %+v", borrados)
			}
			if got := candidatosEnCola(t, admin); len(got) != 0 {
				t.Fatalf("la clave en uso debía salir de la cola: %v", got)
			}
			if got := personasEnCola(t, admin); !slices.Equal(got, []string{clavePropia + " acme/ana"}) {
				t.Fatalf("de quién era debía quedarse mientras el objeto exista: %v", got)
			}
		})
	}
}

// Una retención legal que llega después de la baja aplaza el borrado, de la clave
// propia y de la compartida que soltó: se quedan en la cola mientras dure, y al
// levantarla el barrido las borra.
func TestElBarridoNoBorraLoDeQuienEstaEnRetencion(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	admin := h.PoolSinRLS(t)
	st := store.New(h.Pool)
	sembrarCapturasDeDrive(t, admin, "acme", "ana", map[string]string{"f1": clavePropia, "f2": claveCompartida})
	purgarLoMuertoDe(t, h, "acme", "ana", pg.DepartedErasure)

	retencion := retener(t, admin, "acme", "ana")
	if borrados := barrer(t, st); len(borrados) != 0 {
		t.Fatalf("el barrido borró lo de una persona en retención: %+v", borrados)
	}
	if got := candidatosEnCola(t, admin); len(got) != 2 {
		t.Fatalf("lo retenido debía seguir en la cola: %v", got)
	}

	levantar(t, admin, retencion)
	borrados := barrer(t, st)
	if quiere := []store.BlobCandidato{{Clave: clavePropia, Organizacion: "acme", Almacen: "acme"}, {Clave: claveCompartida}}; !slices.Equal(borrados, quiere) {
		t.Fatalf("levantada la retención, el barrido mandó borrar %+v, quiero %+v", borrados, quiere)
	}
}

// Dos personas soltaron la misma clave antes de que pasara el barrido: con una de
// ellas en retención la clave espera, sea cual sea la que la anotó primero.
func TestLaClaveDeDosPersonasEsperaALaRetencionDeCualquiera(t *testing.T) {
	t.Parallel()
	for _, retenida := range []string{"ana", "bea"} {
		t.Run(retenida, func(t *testing.T) {
			h := pgtest.New(t, db.Migrations, db.MigrationsDir)
			admin := h.PoolSinRLS(t)
			st := store.New(h.Pool)
			for _, p := range []string{"ana", "bea"} {
				sembrarCapturasDeDrive(t, admin, "acme", p, map[string]string{"f-" + p: clavePropia})
			}
			purgarLoMuertoDe(t, h, "acme", "ana", pg.DepartedErasure)
			purgarLoMuertoDe(t, h, "acme", "bea", pg.DepartedAccountDeleted)
			if got, quiere := personasEnCola(t, admin), []string{clavePropia + " acme/ana", clavePropia + " acme/bea"}; !slices.Equal(got, quiere) {
				t.Fatalf("de quién era: %v, quiero %v", got, quiere)
			}

			retencion := retener(t, admin, "acme", retenida)
			if borrados := barrer(t, st); len(borrados) != 0 {
				t.Fatalf("el barrido borró la clave de %s, en retención: %+v", retenida, borrados)
			}
			levantar(t, admin, retencion)
			if borrados := barrer(t, st); len(borrados) != 1 || borrados[0] != (store.BlobCandidato{Clave: clavePropia, Organizacion: "acme", Almacen: "acme"}) {
				t.Fatalf("levantada la retención, el barrido mandó borrar %+v", borrados)
			}
		})
	}
}

// La organización cambia de nombre (acme → acme-sl) con la clave en la cola. El
// objeto sigue bajo tenants/acme/, pero la retención se va con la organización al
// nombre nuevo: mientras dura el cambio el barrido espera, y después busca la
// retención con el nombre de ahora. Antes la buscaba con «acme» y, al no
// encontrarla, borraba lo retenido.
func TestLoRetenidoNoSeBorraTrasCambiarDeNombre(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	ctx := t.Context()
	admin := h.PoolSinRLS(t)
	st := store.New(h.Pool)
	sembrarCapturasDeDrive(t, admin, "acme", "ana", map[string]string{"f1": clavePropia, "f2": claveCompartida})
	purgarLoMuertoDe(t, h, "acme", "ana", pg.DepartedErasure)
	retencion := retener(t, admin, "acme", "ana")

	cambio := uuid.New()
	paso := func(fase string) {
		t.Helper()
		if err := h.Pool.InMergeTx(ctx, func(tx pgx.Tx) error {
			return pg.TransitionScopeAdmission(ctx, tx, cambio, "acme", "acme-sl", fase)
		}); err != nil {
			t.Fatal(err)
		}
	}
	paso("close")
	// Con el cambio en curso no se sabe dónde acabará cada retención: se espera,
	// aunque en el nombre viejo ya no quede ninguna.
	if _, err := admin.Exec(ctx, `UPDATE legal_holds SET tenant = 'acme-sl' WHERE id = $1`, retencion); err != nil {
		t.Fatal(err)
	}
	if borrados := barrer(t, st); len(borrados) != 0 {
		t.Fatalf("el barrido borró con el cambio de nombre a medias: %+v", borrados)
	}
	paso("complete")
	if borrados := barrer(t, st); len(borrados) != 0 {
		t.Fatalf("el barrido no vio la retención en el nombre nuevo y borró: %+v", borrados)
	}
	if got := candidatosEnCola(t, admin); got[clavePropia] != "acme" {
		t.Fatalf("la clave propia debía seguir en la cola con el nombre donde está el objeto: %v", got)
	}

	levantar(t, admin, retencion)
	// El objeto propio se borra donde está: bajo el nombre viejo.
	if borrados, quiere := barrer(t, st), []store.BlobCandidato{{Clave: clavePropia, Organizacion: "acme", Almacen: "acme"}, {Clave: claveCompartida}}; !slices.Equal(borrados, quiere) {
		t.Fatalf("levantada la retención, el barrido mandó borrar %+v, quiero %+v", borrados, quiere)
	}
}

// Tras el cambio de nombre, un fichero del nombre nuevo que usa la misma clave
// relativa (lo copió la fusión sin mover el objeto) la sigue usando: no se borra.
func TestLaClavePropiaEnUsoEnElNombreNuevoNoSeBorra(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	ctx := t.Context()
	admin := h.PoolSinRLS(t)
	st := store.New(h.Pool)
	sembrarCapturasDeDrive(t, admin, "acme", "ana", map[string]string{"f1": clavePropia})
	purgarLoMuertoDe(t, h, "acme", "ana", pg.DepartedErasure)
	cambio := uuid.New()
	for _, fase := range []string{"close", "complete"} {
		if err := h.Pool.InMergeTx(ctx, func(tx pgx.Tx) error {
			return pg.TransitionScopeAdmission(ctx, tx, cambio, "acme", "acme-sl", fase)
		}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := admin.Exec(ctx, `INSERT INTO cipher_blobs (tenant, owner_sub, product, id, storage_key, size_bytes, sha256)
	    VALUES ('acme-sl', 'bea', 'drive', 'AAAAAAAAAAAAAAAAAAAAAAAAAA', $1, 1, repeat('a', 64))`, clavePropia); err != nil {
		t.Fatal(err)
	}
	if borrados := barrer(t, st); len(borrados) != 0 {
		t.Fatalf("el barrido borró una clave que el nombre nuevo usa: %+v", borrados)
	}
	if got := candidatosEnCola(t, admin); len(got) != 0 {
		t.Fatalf("la clave en uso debía salir de la cola: %v", got)
	}
}

// Quien vuelve a usar una clave la olvida (OlvidarBlobCandidato) desde su propia
// transacción. De quién era se queda: si quien la reutilizó la suelta después
// —desde la papelera, sin personas—, la retención de quien la soltó primero la
// sigue frenando. Con la 0051 el barrido quitaba esas filas al olvidarla y, al
// volver la clave, la borraba sin preguntar por la retención.
func TestLaRetencionSigueMandandoTrasReutilizarLaClave(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	ctx := t.Context()
	admin := h.PoolSinRLS(t)
	st := store.New(h.Pool)
	sembrarCapturasDeDrive(t, admin, "acme", "ana", map[string]string{"f2": claveCompartida})
	purgarLoMuertoDe(t, h, "acme", "ana", pg.DepartedErasure)
	retencion := retener(t, admin, "acme", "ana")
	if borrados := barrer(t, st); len(borrados) != 0 {
		t.Fatalf("el barrido borró lo de una persona en retención: %+v", borrados)
	}

	// Bea sube los mismos bytes: la clave se olvida.
	if err := st.OlvidarBlobCandidato(ctx, claveCompartida); err != nil {
		t.Fatal(err)
	}
	if borrados := barrer(t, st); len(borrados) != 0 {
		t.Fatalf("el barrido borró algo que ya no estaba en la cola: %+v", borrados)
	}
	if got := personasEnCola(t, admin); !slices.Equal(got, []string{claveCompartida + " acme/ana"}) {
		t.Fatalf("de quién era debía quedarse: %v", got)
	}

	// Bea lo borra y la papelera vuelve a soltar la clave, sin personas.
	if err := st.AnotarBlobCandidato(ctx, claveCompartida); err != nil {
		t.Fatal(err)
	}
	if borrados := barrer(t, st); len(borrados) != 0 {
		t.Fatalf("la clave volvió desde la papelera y se borró con ana en retención: %+v", borrados)
	}

	levantar(t, admin, retencion)
	if borrados := barrer(t, st); !slices.Equal(borrados, []store.BlobCandidato{{Clave: claveCompartida}}) {
		t.Fatalf("levantada la retención, el barrido mandó borrar %+v", borrados)
	}
	if got := personasEnCola(t, admin); len(got) != 0 {
		t.Fatalf("borrado el objeto, de quién era sigue: %v", got)
	}
}
