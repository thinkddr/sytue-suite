// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

package store_test

import (
	"context"
	"maps"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/platform/pkg/pgtest"
	"git.sytue.eu/sytue/one/services/drive/db"
	"git.sytue.eu/sytue/one/services/drive/internal/domain"
	"git.sytue.eu/sytue/one/services/drive/internal/store"
)

// La retirada de las capturas soltadas (D7, fase 2; migración 0053): lo que una
// captura retenía después de borrarse del Drive se va cuando la persona la suelta y
// pasa la retención de la papelera, salvo lo que alguien sigue usando y lo de quien
// está en retención legal.

// claveCompartidaRetirada es un fichero deduplicado (shared/drive/<org>/<hash>).
const claveCompartidaRetirada = "shared/drive/acme/fedcba9876543210fedcba9876543210fedcba9876543210fedcba9876543210"

// capturaSoltada deja a Alicia con una captura soltada que retiene dos objetos de
// ficheros ya purgados —uno propio y uno compartido— y uno de un fichero que sigue
// vivo. Lo compartido con Bob se puede tirar y purgar con la fuente congelada (la
// valla por elemento, 0047); lo demás no. Devuelve el fichero que sigue vivo y la
// clave propia purgada.
func capturaSoltada(t *testing.T) (*pgtest.Harness, *store.Store, context.Context, domain.File, string) {
	t.Helper()
	h, st, alicia, root, vivo := privateDriveFixture(t)
	proyecto := carpeta(alicia, t, st, root.ID, "Proyecto")
	plan := seedFile(alicia, t, st, proyecto.ID, "plan-retirada.txt", 4)
	dedup, err := st.CreateFile(alicia, store.NewFileRecord{FolderID: proyecto.ID, Name: "dedup.txt", StorageKey: claveCompartidaRetirada, SizeBytes: 6})
	if err != nil {
		t.Fatal(err)
	}
	compartir(alicia, t, st, &proyecto.ID, nil, domain.PermWrite, nil)
	epoch := uuid.New()
	if _, err := st.BeginPrivateStorageMigration(alicia, epoch); err != nil {
		t.Fatal("empezar la bóveda:", err)
	}
	for _, id := range []uuid.UUID{plan.ID, dedup.ID} {
		if _, err := st.DeleteFile(alicia, id); err != nil {
			t.Fatal(err)
		}
		df, err := st.PurgeFile(alicia, id)
		if err != nil {
			t.Fatal(err)
		}
		if df.BlobOrphaned {
			t.Fatalf("la purga con la captura viva suelta %q", df.StorageKey)
		}
	}
	// Lo que solo retiene la captura, la purga lo encola con la persona
	// (encolarRetenidasPorCaptura); con la captura viva, el barrido lo saca de la
	// cola sin borrarlo. Así la cola empieza vacía, como si hubiera pasado una ronda.
	admin := h.PoolSinRLS(t)
	if encoladas := leerPares(t, admin, `SELECT storage_key, coalesce(organizacion, '') FROM blobs_candidatos`); len(encoladas) != 2 {
		t.Fatalf("la purga con la captura viva no encola lo que solo retiene la captura: %v", encoladas)
	}
	if borrados := barrer(t, st); len(borrados) != 0 {
		t.Fatalf("el barrido borra lo que retiene una captura viva: %+v", borrados)
	}
	if encoladas := leerPares(t, admin, `SELECT storage_key, '' FROM blobs_candidatos`); len(encoladas) != 0 {
		t.Fatalf("el barrido deja en la cola lo que retiene una captura viva: %v", encoladas)
	}
	scope := storage.Scope{Tenant: "acme", Subject: "alice", Product: "drive"}
	if err := st.ReleasePrivateStorage(alicia, scope, pg.PrivateStorageRelease{Epoch: epoch, AuthTime: time.Now(), AMR: []string{"pwd"}}); err != nil {
		t.Fatal("soltar la fuente:", err)
	}
	return h, st, alicia, vivo, plan.StorageKey
}

func retirar(t *testing.T, st *store.Store, soltadasAntesDe time.Time) store.ResultadoDeLaRetirada {
	t.Helper()
	r, err := st.RetirarCapturasSoltadas(t.Context(), soltadasAntesDe, 10)
	if err != nil {
		t.Fatal("retirar:", err)
	}
	return r
}

func retenida(t *testing.T, st *store.Store, clave string) bool {
	t.Helper()
	ref, err := st.BlobReferenciado(t.Context(), "acme", clave)
	if err != nil {
		t.Fatal(err)
	}
	return ref
}

// Recién soltada, retiene; pasada la retención de la papelera, se retira una vez:
// encola los dos objetos que nadie usa con la persona, deja el del fichero vivo, y
// el barrido los borra. Lo que se purga después ya no lo retiene la captura.
func TestLaRetiradaSueltaLoQueRetieneLaCapturaSoltada(t *testing.T) {
	t.Parallel()
	h, st, alicia, vivo, propia := capturaSoltada(t)
	admin := h.PoolSinRLS(t)

	if r := retirar(t, st, time.Now().Add(-time.Hour)); r.Retiradas != 0 || r.Claves != 0 {
		t.Fatalf("una captura soltada hace un momento se retira: %+v", r)
	}
	if !retenida(t, st, propia) {
		t.Fatal("la captura soltada deja de retener antes de su plazo")
	}

	if r := retirar(t, st, time.Now().Add(time.Hour)); r.Retiradas != 1 || r.Claves != 2 || r.Esperando != 0 {
		t.Fatalf("la retirada: %+v, quiero una captura y dos claves", r)
	}
	encoladas := leerPares(t, admin, `SELECT storage_key, coalesce(organizacion, '') FROM blobs_candidatos`)
	if quiere := map[string]string{propia: "acme", claveCompartidaRetirada: ""}; !maps.Equal(encoladas, quiere) {
		t.Fatalf("en la cola: %v, quiero %v (el del fichero vivo no)", encoladas, quiere)
	}
	personas := leerPares(t, admin, `SELECT storage_key, organizacion || '/' || persona FROM blobs_candidatos_personas`)
	if quiere := map[string]string{propia: "acme/alice", claveCompartidaRetirada: "acme/alice"}; !maps.Equal(personas, quiere) {
		t.Fatalf("de quién era: %v, quiero %v", personas, quiere)
	}
	if retenida(t, st, propia) {
		t.Fatal("la captura retirada sigue reteniendo")
	}
	if r := retirar(t, st, time.Now().Add(time.Hour)); r.Retiradas != 0 || r.Claves != 0 {
		t.Fatalf("la retirada se repite: %+v", r)
	}

	borrados := barrer(t, st)
	if len(borrados) != 2 || borrados[0].Clave != propia || borrados[0].Almacen != "acme" || borrados[1].Clave != claveCompartidaRetirada {
		t.Fatalf("el barrido borra %+v, quiero la propia (bajo acme) y la compartida", borrados)
	}

	// El fichero vivo, purgado ahora: la captura retirada ya no lo retiene.
	if _, err := st.DeleteFile(alicia, vivo.ID); err != nil {
		t.Fatal(err)
	}
	if df, err := st.PurgeFile(alicia, vivo.ID); err != nil || !df.BlobOrphaned {
		t.Fatalf("la purga tras la retirada no suelta el objeto: %+v %v", df, err)
	}
}

// Con una retención legal sobre la persona, o sobre toda su organización, la
// captura espera, retiene y no encola nada; levantada, se retira.
func TestLaRetiradaEsperaALaRetencionLegal(t *testing.T) {
	t.Parallel()
	for nombre, sujeto := range map[string]string{"de la persona": "alice", "de toda la organización": ""} {
		t.Run(nombre, func(t *testing.T) { retiradaConRetencion(t, sujeto) })
	}
}

func retiradaConRetencion(t *testing.T, sujeto string) {
	h, st, alicia, _, propia := capturaSoltada(t)
	admin := h.PoolSinRLS(t)
	hold, err := st.CreateHold(alicia, domain.LegalHold{Subject: sujeto, Case: "D7", CreatedBy: "admin-1"})
	if err != nil {
		t.Fatal(err)
	}

	if r := retirar(t, st, time.Now().Add(time.Hour)); r.Retiradas != 0 || r.Esperando != 1 {
		t.Fatalf("con retención: %+v, quiero una que espera", r)
	}
	if !retenida(t, st, propia) {
		t.Fatal("la captura de alguien en retención deja de retener")
	}
	if encoladas := leerPares(t, admin, `SELECT storage_key, '' FROM blobs_candidatos`); len(encoladas) != 0 {
		t.Fatalf("con retención se encola %v", encoladas)
	}

	if err := st.ReleaseHold(alicia, hold.ID, "admin-1"); err != nil {
		t.Fatal(err)
	}
	if r := retirar(t, st, time.Now().Add(time.Hour)); r.Retiradas != 1 || r.Claves != 2 {
		t.Fatalf("levantada la retención: %+v", r)
	}
}

// Deshacer la 0053 no pierde nada: las capturas retiradas vuelven a retener, y al
// subirla otra vez se retiran de nuevo.
func TestLaBajadaDeLaRetiradaNoSeNiega(t *testing.T) {
	t.Parallel()
	h, st, _, _, propia := capturaSoltada(t)
	if r := retirar(t, st, time.Now().Add(time.Hour)); r.Retiradas != 1 {
		t.Fatalf("la retirada: %+v", r)
	}
	migrador, err := pg.NewMigrator(db.Migrations, db.MigrationsDir, h.DSN)
	if err != nil {
		t.Fatal(err)
	}
	defer migrador.Close()
	for {
		v, sucia, err := migrador.Version()
		if err != nil || sucia {
			t.Fatalf("versión: %d sucia=%v %v", v, sucia, err)
		}
		if v <= 52 {
			break
		}
		if err := migrador.Steps(-1); err != nil {
			t.Fatalf("la bajada desde la %04d con una captura retirada: %v", v, err)
		}
	}
	if err := migrador.Up(); err != nil {
		t.Fatal(err)
	}
	if !retenida(t, st, propia) {
		t.Fatal("tras bajar y subir, la captura no vuelve a retener")
	}
	if r := retirar(t, st, time.Now().Add(time.Hour)); r.Retiradas != 1 {
		t.Fatalf("tras bajar y subir, la retirada no la apunta otra vez: %+v", r)
	}
}

// Una purga y una retirada a la vez no dejan el objeto para siempre. La purga del
// último fichero que usa una clave ve la captura sin retirar; la retirada, el
// fichero sin purgar. Ninguna espera a la otra —no hay cerrojo de las capturas— y
// la purga encola la clave que solo retiene la captura: cuando las dos confirman, el
// barrido la borra.
//
// Para que se crucen de verdad, la purga se para justo después de mirar: otra
// transacción tiene sin confirmar la misma clave en la cola, y el INSERT … ON
// CONFLICT de la purga espera a saber si entra. Mientras, la retirada corre entera,
// sin esperar a nadie, y no ve la purga.
func TestUnaPurgaYUnaRetiradaALaVezNoDejanElObjeto(t *testing.T) {
	t.Parallel()
	h, st, alicia, vivo, propia := capturaSoltada(t)
	admin := h.PoolSinRLS(t)
	ctx := t.Context()
	if _, err := st.DeleteFile(alicia, vivo.ID); err != nil {
		t.Fatal(err)
	}

	conn, err := admin.AcquireDirect(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Release()
	tapon, err := conn.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tapon.Rollback(context.WithoutCancel(ctx)) }()
	if _, err := tapon.Exec(ctx, `INSERT INTO blobs_candidatos (storage_key, organizacion) VALUES ($1, 'acme')`, vivo.StorageKey); err != nil {
		t.Fatal(err)
	}

	type purgado struct {
		df  store.DeletedFile
		err error
	}
	fin := make(chan purgado, 1)
	go func() {
		df, err := st.PurgeFile(alicia, vivo.ID)
		fin <- purgado{df, err}
	}()
	espera, cancelar := context.WithTimeout(ctx, 30*time.Second)
	defer cancelar()
	if ok, err := pgtest.EsperarUnBloqueo(espera, admin, nil); err != nil || !ok {
		t.Fatalf("la purga no llegó a encolar lo que solo retiene la captura: %v", err)
	}

	// La retirada no espera a la purga y no la ve: encola las dos claves de lo ya
	// purgado, no la del fichero que aún ve vivo.
	if r := retirar(t, st, time.Now().Add(time.Hour)); r.Retiradas != 1 || r.Claves != 2 {
		t.Fatalf("la retirada con la purga a medias: %+v, quiero una captura y dos claves", r)
	}
	if err := tapon.Rollback(ctx); err != nil {
		t.Fatal(err)
	}
	p := <-fin
	if p.err != nil {
		t.Fatal("la purga:", p.err)
	}
	if p.df.BlobOrphaned {
		t.Fatal("la purga borra el objeto que veía retenido por la captura")
	}

	encoladas := leerPares(t, admin, `SELECT storage_key, coalesce(organizacion, '') FROM blobs_candidatos`)
	if quiere := map[string]string{vivo.StorageKey: "acme", propia: "acme", claveCompartidaRetirada: ""}; !maps.Equal(encoladas, quiere) {
		t.Fatalf("en la cola: %v, quiero %v", encoladas, quiere)
	}
	if personas := leerPares(t, admin, `SELECT storage_key, organizacion || '/' || persona FROM blobs_candidatos_personas`); personas[vivo.StorageKey] != "acme/alice" {
		t.Fatalf("la purga encola sin la persona de la captura: %v", personas)
	}
	borrados := map[string]bool{}
	for _, c := range barrer(t, st) {
		borrados[c.Clave] = true
	}
	if !borrados[vivo.StorageKey] {
		t.Fatalf("el barrido no borra el objeto que nadie usa ni retiene: %v", borrados)
	}
}

// Las retiradas van de página en página por (soltada, organización, persona,
// época): con un límite de una, la captura que espera por una retención no tapa a
// la siguiente, y la vuelta termina.
func TestLaRetiradaPasaDePaginaSinQueLaRetenidaTapeALasDemas(t *testing.T) {
	t.Parallel()
	_, st, alicia, _, _ := capturaSoltada(t)
	carol := store.WithOwner(tenantCtx("acme"), "carol")
	raiz, err := st.EnsureRoot(carol)
	if err != nil {
		t.Fatal(err)
	}
	seedFile(carol, t, st, raiz.ID, "de-carol.txt", 3)
	epoch := uuid.New()
	if _, err := st.BeginPrivateStorageMigration(carol, epoch); err != nil {
		t.Fatal(err)
	}
	scope := storage.Scope{Tenant: "acme", Subject: "carol", Product: "drive"}
	if err := st.ReleasePrivateStorage(carol, scope, pg.PrivateStorageRelease{Epoch: epoch, AuthTime: time.Now(), AMR: []string{"pwd"}}); err != nil {
		t.Fatal("Carol suelta la fuente:", err)
	}
	// Alicia soltó antes: va primero, y espera.
	if _, err := st.CreateHold(alicia, domain.LegalHold{Subject: "alice", Case: "D7", CreatedBy: "admin-1"}); err != nil {
		t.Fatal(err)
	}
	r, err := st.RetirarCapturasSoltadas(t.Context(), time.Now().Add(time.Hour), 1)
	if err != nil {
		t.Fatal(err)
	}
	if r.Esperando != 1 || r.Retiradas != 1 {
		t.Fatalf("con páginas de una: %+v, quiero la de Alicia esperando y la de Carol retirada", r)
	}
}

// Con una fusión de la organización en curso la captura espera: no se sabe aún con
// qué nombre buscar la retención.
func TestLaRetiradaEsperaAUnaFusionEnCurso(t *testing.T) {
	t.Parallel()
	h, st, _, _, propia := capturaSoltada(t)
	ctx := t.Context()
	if err := h.Pool.InMergeTx(ctx, func(tx pgx.Tx) error {
		return pg.TransitionScopeAdmission(ctx, tx, uuid.New(), "acme", "acme-sl", "close")
	}); err != nil {
		t.Fatal(err)
	}
	if r := retirar(t, st, time.Now().Add(time.Hour)); r.Retiradas != 0 || r.Esperando != 1 {
		t.Fatalf("con la fusión en curso: %+v, quiero una que espera", r)
	}
	if !retenida(t, st, propia) {
		t.Fatal("con la fusión en curso, la captura deja de retener")
	}
}
