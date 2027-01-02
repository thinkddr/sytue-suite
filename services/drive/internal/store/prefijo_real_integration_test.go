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

// Migración 0052: lo que Drive aún no borraba del almacén tras una baja. El
// objeto de una clave propia se borra bajo la organización donde se subió, aunque
// una fusión haya movido sus filas; la misma clave relativa en dos organizaciones
// son dos candidatos; lo que no se sabe dónde está no se borra y se cuenta; y la
// baja que suelta una clave mientras el barrido la mira ya no pierde su anotación.
//
// Sin VISTO EN ROJO: necesitan PostgreSQL, que no había donde se escribieron.

const (
	claveMovida   = "files/3f1c2b9e-0000-4000-8000-000000000011/0123456789abcdef0123456789abcdef"
	claveRepetida = "files/3f1c2b9e-0000-4000-8000-000000000012/0123456789abcdef0123456789abcdef"
)

// ficheroEn crea en `tenant` un fichero con `clave` en su raíz y devuelve su id. La
// raíz se crea la primera vez y se reutiliza después: solo puede haber una por
// persona (folders_one_root_per_owner, aquí la de owner_sub vacío). Cada fichero
// lleva un nombre distinto, porque no puede haber dos iguales en una carpeta
// (files_unique_name_in_folder).
func ficheroEn(t *testing.T, admin *pg.Pool, tenant, clave string) string {
	t.Helper()
	ctx := t.Context()
	var raiz, id string
	err := admin.QueryRow(ctx, `SELECT id FROM folders WHERE tenant = $1 AND owner_sub = '' AND is_root`, tenant).Scan(&raiz)
	if errors.Is(err, pgx.ErrNoRows) {
		err = admin.QueryRow(ctx, `INSERT INTO folders (tenant, name, is_root) VALUES ($1, '', true) RETURNING id`, tenant).Scan(&raiz)
	}
	if err != nil {
		t.Fatal(err)
	}
	if err := admin.QueryRow(ctx, `INSERT INTO files (tenant, folder_id, name, storage_key)
		 VALUES ($1, $2, gen_random_uuid()::text || '.pdf', $3) RETURNING id`, tenant, raiz, clave).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

// fusionar hace lo que el motor de la fusión hace en la base de Drive: el gancho
// platform_merge_prepare y, después, las filas de ficheros y carpetas del origen al
// destino. Devuelve el resumen del gancho.
func fusionar(t *testing.T, h *pgtest.Harness, origen, destino string) string {
	t.Helper()
	ctx := t.Context()
	var resumen *string
	if err := h.Pool.InMergeTx(ctx, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT platform_merge_prepare($1, $2)`, origen, destino).Scan(&resumen); err != nil {
			return err
		}
		for _, tabla := range []string{"folders", "files"} {
			if _, err := tx.Exec(ctx, `UPDATE `+tabla+` SET tenant = $2 WHERE tenant = $1`, origen, destino); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if resumen == nil {
		return ""
	}
	return *resumen
}

// prefijosAnotados lee blobs_prefijo_real sin RLS: clave → organización («?» si NULL).
func prefijosAnotados(t *testing.T, admin *pg.Pool) map[string]string {
	t.Helper()
	return leerPares(t, admin, `SELECT storage_key, coalesce(organizacion, '?') FROM blobs_prefijo_real`)
}

// colaEntera lee la cola sin RLS como «clave organización», ordenada: la misma
// clave puede estar dos veces.
func colaEntera(t *testing.T, admin *pg.Pool) []string {
	t.Helper()
	rows, err := admin.Query(t.Context(), `SELECT storage_key || ' ' || coalesce(organizacion, '')
		 || CASE WHEN sin_almacen IS NULL THEN '' ELSE ' sin-almacen' END FROM blobs_candidatos ORDER BY 1`)
	if err != nil {
		t.Fatal(err)
	}
	out, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func borrarFichero(t *testing.T, admin *pg.Pool, id string) {
	t.Helper()
	if _, err := admin.Exec(t.Context(), `DELETE FROM files WHERE id = $1`, id); err != nil {
		t.Fatal(err)
	}
}

// El gancho de la fusión anota, antes de mover las filas, bajo qué organización
// está el objeto de cada clave propia del origen; la que también usa el destino
// queda dudosa; las compartidas y las externas no se anotan; y nada de eso sale en
// su resumen. Repetirlo (lo que renació en el origen) no vuelve dudosa una clave
// que la primera pasada movió.
func TestLaFusionAnotaDondeEstaCadaClavePropia(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	admin := h.PoolSinRLS(t)
	ficheroEn(t, admin, "acme", claveMovida)
	ficheroEn(t, admin, "acme", claveRepetida)
	ficheroEn(t, admin, "acme", claveCompartida)
	ficheroEn(t, admin, "acme", claveExterna)
	ficheroEn(t, admin, "globex", claveRepetida)

	// Lo anotado no sale en el resumen: el motor de la fusión lo registraría como
	// material descartado (platform.merge.discarded), y no se descarta nada. Las
	// raíces sí, como antes.
	resumen := fusionar(t, h, "acme", "globex")
	if strings.Contains(resumen, "clave") || !strings.Contains(resumen, "raíces personales colgadas de la del destino (1)") {
		t.Fatalf("resumen del gancho: %q", resumen)
	}
	quiere := map[string]string{claveMovida: "acme", claveRepetida: "?"}
	if got := prefijosAnotados(t, admin); !maps.Equal(got, quiere) {
		t.Fatalf("anotado: %v, quiero %v", got, quiere)
	}

	// Lo que renació en el origen durante la fusión: una copia de la clave movida
	// (las copias reutilizan la clave) y una subida nueva. La segunda pasada anota
	// la nueva y deja la movida con su prefijo, aunque el destino ya la use.
	ficheroEn(t, admin, "acme", claveMovida)
	nueva := "files/3f1c2b9e-0000-4000-8000-000000000013/0123456789abcdef0123456789abcdef"
	ficheroEn(t, admin, "acme", nueva)
	fusionar(t, h, "acme", "globex")
	quiere[nueva] = "acme"
	if got := prefijosAnotados(t, admin); !maps.Equal(got, quiere) {
		t.Fatalf("tras la segunda pasada: %v, quiero %v", got, quiere)
	}

	// Una cadena: globex se fusiona después en initech. La clave que llegó de acme
	// sigue bajo acme.
	fusionar(t, h, "globex", "initech")
	if got := prefijosAnotados(t, admin); got[claveMovida] != "acme" {
		t.Fatalf("tras la cadena, la clave movida dice %q", got[claveMovida])
	}
}

// Ni una transacción normal de la organización lee ni escribe dónde está cada
// objeto: solo la fusión y el barrido.
func TestUnaTransaccionNormalNoTocaElPrefijoReal(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	ctx := t.Context()
	admin := h.PoolSinRLS(t)
	ficheroEn(t, admin, "acme", claveMovida)
	fusionar(t, h, "acme", "globex")
	var vistas int
	err := h.Pool.InTx(ctx, func(tx pgx.Tx) error {
		if err := pg.SetTenant(ctx, tx, "globex"); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM blobs_prefijo_real`).Scan(&vistas); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `INSERT INTO blobs_prefijo_real (storage_key, organizacion) VALUES ('files/x', 'globex')`)
		return err
	})
	var pgErr *pgconn.PgError
	if vistas != 0 || !errors.As(err, &pgErr) || pgErr.Code != "42501" {
		t.Fatalf("una transacción normal ve %d prefijos y escribe: %v", vistas, err)
	}
}

// La persona se va de globex después de la fusión con una captura de un fichero que
// vino de acme: el barrido borra el objeto bajo acme, donde está, y no bajo globex;
// y, borrado, deja de anotar dónde estaba.
func TestElBarridoBorraLaClaveQueLlegoPorUnaFusionBajoElOrigen(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	admin := h.PoolSinRLS(t)
	st := store.New(h.Pool)
	id := ficheroEn(t, admin, "acme", claveMovida)
	fusionar(t, h, "acme", "globex")
	// Ana pasa a la bóveda en globex: su captura apunta al objeto y el fichero del
	// servidor se va.
	sembrarCapturasDeDrive(t, admin, "globex", "ana", map[string]string{"f1": claveMovida})
	borrarFichero(t, admin, id)

	purgarLoMuertoDe(t, h, "globex", "ana", pg.DepartedErasure)
	if got := colaEntera(t, admin); !slices.Equal(got, []string{claveMovida + " globex"}) {
		t.Fatalf("cola: %v", got)
	}
	quiere := []store.BlobCandidato{{Clave: claveMovida, Organizacion: "globex", Almacen: "acme"}}
	if borrados := barrer(t, st); !slices.Equal(borrados, quiere) {
		t.Fatalf("el barrido mandó borrar %+v, quiero %+v", borrados, quiere)
	}
	if got := colaEntera(t, admin); len(got) != 0 {
		t.Fatalf("lo borrado sigue en la cola: %v", got)
	}
	if got := prefijosAnotados(t, admin); len(got) != 0 {
		t.Fatalf("dónde estaba lo borrado sigue anotado: %v", got)
	}
}

// La clave que la fusión dejó dudosa no se borra en ningún sitio: se queda en la
// cola apartada, fuera de las pasadas, y se cuenta. Si la retención de quien la
// soltó llega después, sigue sin borrarse (nunca se borra sola).
func TestLaClaveDudosaNoSeBorraYSeCuenta(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	ctx := t.Context()
	admin := h.PoolSinRLS(t)
	st := store.New(h.Pool)
	deAcme := ficheroEn(t, admin, "acme", claveRepetida)
	deGlobex := ficheroEn(t, admin, "globex", claveRepetida)
	fusionar(t, h, "acme", "globex")
	sembrarCapturasDeDrive(t, admin, "globex", "ana", map[string]string{"f1": claveRepetida})
	borrarFichero(t, admin, deAcme)
	borrarFichero(t, admin, deGlobex)

	purgarLoMuertoDe(t, h, "globex", "ana", pg.DepartedErasure)
	for range 2 {
		if borrados := barrer(t, st); len(borrados) != 0 {
			t.Fatalf("el barrido borró una clave de la que no se sabe dónde está: %+v", borrados)
		}
	}
	if got := colaEntera(t, admin); !slices.Equal(got, []string{claveRepetida + " globex sin-almacen"}) {
		t.Fatalf("cola: %v", got)
	}
	if n, err := st.CandidatosSinAlmacen(ctx); err != nil || n != 1 {
		t.Fatalf("sin almacén: %d (%v)", n, err)
	}
	if got := personasEnCola(t, admin); !slices.Equal(got, []string{claveRepetida + " globex/ana"}) {
		t.Fatalf("de quién era debía seguir: %v", got)
	}
}

// La misma clave relativa soltada en dos organizaciones son dos objetos (bajo dos
// prefijos) y dos candidatos: antes la segunda no entraba en la cola.
func TestLaMismaClaveEnDosOrganizacionesSeBorraEnLasDos(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	admin := h.PoolSinRLS(t)
	st := store.New(h.Pool)
	sembrarCapturasDeDrive(t, admin, "acme", "ana", map[string]string{"f1": clavePropia})
	sembrarCapturasDeDrive(t, admin, "globex", "bea", map[string]string{"f1": clavePropia})
	purgarLoMuertoDe(t, h, "acme", "ana", pg.DepartedErasure)
	purgarLoMuertoDe(t, h, "globex", "bea", pg.DepartedAccountDeleted)
	if got, quiere := colaEntera(t, admin), []string{clavePropia + " acme", clavePropia + " globex"}; !slices.Equal(got, quiere) {
		t.Fatalf("cola: %v, quiero %v", got, quiere)
	}

	borrados := barrer(t, st)
	slices.SortFunc(borrados, func(a, b store.BlobCandidato) int { return strings.Compare(a.Organizacion, b.Organizacion) })
	quiere := []store.BlobCandidato{
		{Clave: clavePropia, Organizacion: "acme", Almacen: "acme"},
		{Clave: clavePropia, Organizacion: "globex", Almacen: "globex"},
	}
	if !slices.Equal(borrados, quiere) {
		t.Fatalf("el barrido mandó borrar %+v, quiero %+v", borrados, quiere)
	}
	if got, personas := colaEntera(t, admin), personasEnCola(t, admin); len(got) != 0 || len(personas) != 0 {
		t.Fatalf("lo borrado sigue en la cola: %v, %v", got, personas)
	}
}

// Con el barrido sacando de la cola una clave que vio en uso (tiene el cerrojo de
// la cola en exclusiva), la baja que suelta una clave espera a que termine y la
// anota después: no la pierde.
func TestLaBajaEsperaAlBarridoQueEstaSacando(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	ctx := t.Context()
	admin := h.PoolSinRLS(t)
	sembrarCapturasDeDrive(t, admin, "acme", "ana", map[string]string{"f1": clavePropia})

	conCerrojo, seguir, finBarrido := make(chan int32, 1), make(chan struct{}), make(chan error, 1)
	go func() {
		finBarrido <- h.Pool.InMaintenanceTx(ctx, func(tx pgx.Tx) error {
			var pid int32
			var libre bool
			if err := tx.QueryRow(ctx, `SELECT pg_backend_pid(), drive_blobs_candidatos_al_sacar()`).Scan(&pid, &libre); err != nil {
				return err
			}
			if !libre {
				return errors.New("el cerrojo de la cola no estaba libre")
			}
			conCerrojo <- pid
			<-seguir
			return nil
		})
	}()
	var barrido int32
	select {
	case barrido = <-conCerrojo:
	case err := <-finBarrido:
		t.Fatal(err)
	}

	enBaja, finBaja := make(chan int32, 1), make(chan error, 1)
	go func() {
		finBaja <- h.Pool.InTx(ctx, func(tx pgx.Tx) error {
			var pid int32
			if err := tx.QueryRow(ctx, `SELECT pg_backend_pid()`).Scan(&pid); err != nil {
				return err
			}
			enBaja <- pid
			_, err := pg.PurgeDepartedDeadPrivateStorage(ctx, tx, pg.DepartedPurge{
				Table: "drive_private_storage_states", Tenant: "acme", Owner: "ana", Reason: pg.DepartedErasure,
			})
			return err
		})
	}()
	baja := <-enBaja
	espera, cancelar := context.WithTimeout(ctx, 30*time.Second)
	defer cancelar()
	pgtest.WaitBlocked(espera, t, admin, baja, barrido)

	close(seguir)
	if err := <-finBarrido; err != nil {
		t.Fatal(err)
	}
	if err := <-finBaja; err != nil {
		t.Fatal(err)
	}
	if got := colaEntera(t, admin); !slices.Equal(got, []string{clavePropia + " acme"}) {
		t.Fatalf("cola tras la baja: %v", got)
	}
	if got := personasEnCola(t, admin); !slices.Equal(got, []string{clavePropia + " acme/ana"}) {
		t.Fatalf("de quién era: %v", got)
	}
}

// Con una baja a medias soltando una clave que ya estaba en la cola (la soltó otra
// persona antes), el barrido no la saca: la ve en uso por la fila que la baja está
// borrando, pero sin el cerrojo de la cola —lo tiene la baja— no puede saber si se
// está soltando, y sacarla perdería la clave y a la persona que la baja acaba de
// anotar. La deja en la cola (en espera) y la pasada siguiente, terminada la baja,
// la borra.
func TestElBarridoNoSacaLoQueUnaBajaEstaSoltando(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	ctx := t.Context()
	admin := h.PoolSinRLS(t)
	st := store.New(h.Pool)
	for _, p := range []string{"ana", "bea"} {
		sembrarCapturasDeDrive(t, admin, "acme", p, map[string]string{"f-" + p: clavePropia})
	}
	purgarLoMuertoDe(t, h, "acme", "bea", pg.DepartedAccountDeleted)

	soltada, seguir, fin := make(chan struct{}), make(chan struct{}), make(chan error, 1)
	go func() {
		fin <- h.Pool.InTx(ctx, func(tx pgx.Tx) error {
			if _, err := pg.PurgeDepartedDeadPrivateStorage(ctx, tx, pg.DepartedPurge{
				Table: "drive_private_storage_states", Tenant: "acme", Owner: "ana", Reason: pg.DepartedErasure,
			}); err != nil {
				return err
			}
			close(soltada)
			<-seguir
			return nil
		})
	}()
	select {
	case <-soltada:
	case err := <-fin:
		t.Fatal(err)
	}
	var borrados []store.BlobCandidato
	r, err := st.PurgarBlobsCandidatos(ctx, time.Now().Add(time.Minute), 100, store.AlmacenDelBarrido{
		Borrar: func(_ context.Context, c store.BlobCandidato) error { borrados = append(borrados, c); return nil },
	})
	if err != nil || len(borrados) != 0 || r.EnEspera != 1 {
		t.Fatalf("el barrido con una baja soltando: %+v, borrados %+v (%v)", r, borrados, err)
	}
	if got := colaEntera(t, admin); !slices.Equal(got, []string{clavePropia + " acme"}) {
		t.Fatalf("el barrido sacó de la cola la clave que se estaba soltando: %v", got)
	}
	close(seguir)
	if err := <-fin; err != nil {
		t.Fatal(err)
	}
	if got, quiere := personasEnCola(t, admin), []string{clavePropia + " acme/ana", clavePropia + " acme/bea"}; !slices.Equal(got, quiere) {
		t.Fatalf("de quién era: %v, quiero %v", got, quiere)
	}
	if borrados := barrer(t, st); !slices.Equal(borrados, []store.BlobCandidato{{Clave: clavePropia, Organizacion: "acme", Almacen: "acme"}}) {
		t.Fatalf("terminada la baja, el barrido mandó borrar %+v", borrados)
	}
}

// El barrido no tiene el cerrojo de la cola mientras borra del almacén: una baja
// que suelta claves con el barrido a mitad de un borrado lento no espera a que
// termine. Antes el barrido lo tenía la pasada entera, con sus borrados dentro, y
// una baja con lock_timeout (la purga de lo muerto de Sytue ID) podía fallar.
func TestLaBajaNoEsperaAUnBorradoDelAlmacen(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	ctx := t.Context()
	admin := h.PoolSinRLS(t)
	st := store.New(h.Pool)
	sembrarCapturasDeDrive(t, admin, "acme", "ana", map[string]string{"f1": clavePropia})
	purgarLoMuertoDe(t, h, "acme", "ana", pg.DepartedErasure)
	sembrarCapturasDeDrive(t, admin, "acme", "bea", map[string]string{"f2": claveMovida})

	borrando, seguir, fin := make(chan struct{}), make(chan struct{}), make(chan error, 1)
	go func() {
		_, err := st.PurgarBlobsCandidatos(ctx, time.Now().Add(time.Minute), 100, store.AlmacenDelBarrido{
			Borrar: func(context.Context, store.BlobCandidato) error {
				close(borrando)
				<-seguir
				return nil
			},
		})
		fin <- err
	}()
	select {
	case <-borrando:
	case err := <-fin:
		t.Fatalf("el barrido terminó sin borrar: %v", err)
	}
	baja, cancelar := context.WithTimeout(ctx, 10*time.Second)
	defer cancelar()
	err := h.Pool.InTx(baja, func(tx pgx.Tx) error {
		if _, err := tx.Exec(baja, `SET LOCAL lock_timeout = '2s'`); err != nil {
			return err
		}
		_, err := pg.PurgeDepartedDeadPrivateStorage(baja, tx, pg.DepartedPurge{
			Table: "drive_private_storage_states", Tenant: "acme", Owner: "bea", Reason: pg.DepartedErasure,
		})
		return err
	})
	close(seguir)
	if err != nil {
		t.Fatalf("la baja esperó al borrado del almacén: %v", err)
	}
	if err := <-fin; err != nil {
		t.Fatal(err)
	}
	if got := colaEntera(t, admin); !slices.Equal(got, []string{claveMovida + " acme"}) {
		t.Fatalf("cola: %v", got)
	}
}

// La purga del tenant anota las compartidas entre organizaciones con el mismo
// cerrojo que la baja: con el barrido sacando una clave, espera y anota después.
func TestLaPurgaDelTenantEsperaAlBarridoQueEstaSacando(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	ctx := t.Context()
	admin := h.PoolSinRLS(t)
	ficheroEn(t, admin, "otra", claveCompartida)

	conCerrojo, seguir, finBarrido := make(chan int32, 1), make(chan struct{}), make(chan error, 1)
	go func() {
		finBarrido <- h.Pool.InMaintenanceTx(ctx, func(tx pgx.Tx) error {
			var pid int32
			var libre bool
			if err := tx.QueryRow(ctx, `SELECT pg_backend_pid(), drive_blobs_candidatos_al_sacar()`).Scan(&pid, &libre); err != nil {
				return err
			}
			if !libre {
				return errors.New("el cerrojo de la cola no estaba libre")
			}
			conCerrojo <- pid
			<-seguir
			return nil
		})
	}()
	var barrido int32
	select {
	case barrido = <-conCerrojo:
	case err := <-finBarrido:
		t.Fatal(err)
	}
	enPurga, finPurga := make(chan int32, 1), make(chan error, 1)
	go func() {
		finPurga <- h.Pool.InMergeTx(ctx, func(tx pgx.Tx) error {
			var pid int32
			if err := tx.QueryRow(ctx, `SELECT pg_backend_pid()`).Scan(&pid); err != nil {
				return err
			}
			enPurga <- pid
			_, err := tx.Exec(ctx, `SELECT platform_tenant_purge_prepare('otra')`)
			return err
		})
	}()
	purga := <-enPurga
	espera, cancelar := context.WithTimeout(ctx, 30*time.Second)
	defer cancelar()
	pgtest.WaitBlocked(espera, t, admin, purga, barrido)
	close(seguir)
	if err := <-finBarrido; err != nil {
		t.Fatal(err)
	}
	if err := <-finPurga; err != nil {
		t.Fatal(err)
	}
	if got := colaEntera(t, admin); !slices.Equal(got, []string{claveCompartida + " "}) {
		t.Fatalf("cola tras la purga del tenant: %q", got)
	}
}

// Una clave dudosa no se aparta sin más: el barrido pregunta al almacén si su
// objeto está bajo la organización de la fila o bajo algún nombre que se fusionó en
// ella, y la borra donde está si está en uno solo. Es el caso de las claves nativas
// de una organización que absorbió otra, que la 0052 marca todas como dudosas. Si
// está en los dos, o en ninguno, se aparta.
func TestElBarridoBuscaEnElAlmacenDondeEstaLaClaveDudosa(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		nombre  string
		objetos map[string]bool
		quiere  []store.BlobCandidato
		cola    []string
	}{
		{
			nombre:  "nativa",
			objetos: map[string]bool{"globex|" + clavePropia: true},
			quiere:  []store.BlobCandidato{{Clave: clavePropia, Organizacion: "globex", Almacen: "globex"}},
		},
		{
			nombre:  "del origen",
			objetos: map[string]bool{"acme|" + clavePropia: true},
			quiere:  []store.BlobCandidato{{Clave: clavePropia, Organizacion: "globex", Almacen: "acme"}},
		},
		{
			nombre:  "en los dos",
			objetos: map[string]bool{"acme|" + clavePropia: true, "globex|" + clavePropia: true},
			cola:    []string{clavePropia + " globex sin-almacen"},
		},
		{
			nombre:  "en ninguno",
			objetos: map[string]bool{},
			cola:    []string{clavePropia + " globex sin-almacen"},
		},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			h := pgtest.New(t, db.Migrations, db.MigrationsDir)
			ctx := t.Context()
			admin := h.PoolSinRLS(t)
			st := store.New(h.Pool)
			fusion := uuid.New()
			for _, fase := range []string{"close", "complete"} {
				if err := h.Pool.InMergeTx(ctx, func(tx pgx.Tx) error {
					return pg.TransitionScopeAdmission(ctx, tx, fusion, "acme", "globex", fase)
				}); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := admin.Exec(ctx, `INSERT INTO blobs_prefijo_real (storage_key, organizacion) VALUES ($1, NULL)`, clavePropia); err != nil {
				t.Fatal(err)
			}
			sembrarCapturasDeDrive(t, admin, "globex", "ana", map[string]string{"f1": clavePropia})
			purgarLoMuertoDe(t, h, "globex", "ana", pg.DepartedErasure)

			if got := barrerBuscando(t, st, c.objetos); !slices.Equal(got, c.quiere) {
				t.Fatalf("el barrido mandó borrar %+v, quiero %+v", got, c.quiere)
			}
			if got := colaEntera(t, admin); !slices.Equal(got, c.cola) {
				t.Fatalf("cola: %v, quiero %v", got, c.cola)
			}
		})
	}
}

// Lo que ya se había fusionado antes de la 0052 nadie lo anotó: la migración marca
// como dudosas las claves de las organizaciones que la admisión sabe que han
// absorbido otra (y las que ya esperan en la cola con su nombre), y no toca las
// demás. Y la bajada se niega mientras haya algo que perdería.
func TestLaMigracionMarcaLoYaFusionadoYLaBajadaSeNiega(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	ctx := t.Context()
	admin := h.PoolSinRLS(t)
	migrador, err := pg.NewMigrator(db.Migrations, db.MigrationsDir, h.DSN)
	if err != nil {
		t.Fatal(err)
	}
	defer migrador.Close()
	// Hasta la 0051, con lo que haya después: con una migración posterior (la
	// 0053), un solo paso atrás bajaba esa y no la 0052, y la prueba miraba la
	// migración equivocada.
	for {
		v, sucia, err := migrador.Version()
		if err != nil || sucia {
			t.Fatalf("versión: %d sucia=%v %v", v, sucia, err)
		}
		if v <= 51 {
			break
		}
		if err := migrador.Steps(-1); err != nil {
			t.Fatalf("la bajada desde la %04d sobre una base sin nada que perder: %v", v, err)
		}
	}

	fusion := uuid.New()
	for _, fase := range []string{"close", "complete"} {
		if err := h.Pool.InMergeTx(ctx, func(tx pgx.Tx) error {
			return pg.TransitionScopeAdmission(ctx, tx, fusion, "acme", "globex", fase)
		}); err != nil {
			t.Fatal(err)
		}
	}
	ficheroEn(t, admin, "globex", claveMovida)
	ficheroEn(t, admin, "globex", claveCompartida)
	ficheroEn(t, admin, "otra", claveRepetida)
	enCola := "files/3f1c2b9e-0000-4000-8000-000000000014/0123456789abcdef0123456789abcdef"
	if _, err := admin.Exec(ctx, `INSERT INTO blobs_candidatos (storage_key, organizacion) VALUES ($1, 'globex')`, enCola); err != nil {
		t.Fatal(err)
	}

	if err := migrador.Steps(1); err != nil {
		t.Fatal(err)
	}
	if got, quiere := prefijosAnotados(t, admin), map[string]string{claveMovida: "?", enCola: "?"}; !maps.Equal(got, quiere) {
		t.Fatalf("marcado: %v, quiero %v", got, quiere)
	}

	err = migrador.Steps(-1)
	if err == nil || !strings.Contains(err.Error(), "blobs_prefijo_real guarda 2 prefijo(s)") {
		t.Fatalf("la bajada debía negarse con lo anotado: %v", err)
	}
}
