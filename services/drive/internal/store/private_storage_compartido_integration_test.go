// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

package store_test

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"git.sytue.eu/sytue/one/platform/pkg/peticiones"
	"git.sytue.eu/sytue/one/platform/pkg/pgtest"
	"git.sytue.eu/sytue/one/services/drive/internal/domain"
	"git.sytue.eu/sytue/one/services/drive/internal/store"
)

// La valla por elemento (ADR 0091, D7; migración 0047): con el Drive de Alicia en
// la bóveda, lo que comparte sigue vivo para quien colabora y lo demás sigue
// retenido. Estas pruebas recorren las dos caras con la API del store, que es lo
// que hacen el servicio, WebDAV y la subida a lo compartido (SharedUpload sube con
// el contexto de quien compartió: store.WithOwner(alicia)).

func vallado(err error) bool {
	return errors.Is(store.PrivateStorageError(err), domain.ErrPrivateStorageFrozen)
}

func compartir(ctx context.Context, t *testing.T, st *store.Store, folder, file *uuid.UUID, perm domain.Permission, caduca *time.Time) domain.Share {
	t.Helper()
	sh, err := st.CreateShare(ctx, store.NewShareRecord{FolderID: folder, FileID: file, Kind: domain.ShareUser, Subject: "bob", Permission: perm, CreatedBy: "alice", ExpiresAt: caduca})
	if err != nil {
		t.Fatal("compartir:", err)
	}
	return sh
}

func carpeta(ctx context.Context, t *testing.T, st *store.Store, padre uuid.UUID, nombre string) domain.Folder {
	t.Helper()
	f, err := st.CreateFolder(ctx, padre, nombre, "alice", false)
	if err != nil {
		t.Fatal("carpeta:", err)
	}
	return f
}

func congelar(ctx context.Context, t *testing.T, st *store.Store) {
	t.Helper()
	if _, err := st.BeginPrivateStorageMigration(ctx, uuid.New()); err != nil {
		t.Fatal("empezar la bóveda:", err)
	}
}

// Lo compartido deja escribir a quien colabora; lo capturado sin compartir sigue
// dando PST01 por cualquier camino, incluido sacarlo hacia lo compartido o
// compartirlo ahora.
// VISTO EN ROJO (2026-12-07): sobre 0046 (sin 0047) los cuatro cambios en lo
// compartido daban PST01; con el predicado de la guarda invertido a mano (NOT
// drive_private_compartido) salían de la valla seis de los diez cambios retenidos.
func TestVallaPorElementoDejaColaborarYRetieneLoDemas(t *testing.T) {
	t.Parallel()
	_, st, alicia, root, suelto := privateDriveFixture(t)
	proyecto := carpeta(alicia, t, st, root.ID, "Proyecto")
	plan := seedFile(alicia, t, st, proyecto.ID, "plan.txt", 4)
	privado := carpeta(alicia, t, st, root.ID, "Privado")
	diario := seedFile(alicia, t, st, privado.ID, "diario.txt", 5)
	compartir(alicia, t, st, &proyecto.ID, nil, domain.PermWrite, nil)
	congelar(alicia, t, st)

	type paso struct {
		nombre string
		cambio func() error
	}
	// En orden: la versión nueva de plan.txt va antes de renombrarlo.
	colaborar := []paso{
		{"Bob sube un fichero nuevo", func() error {
			_, err := st.CreateFile(alicia, store.NewFileRecord{FolderID: proyecto.ID, Name: "de-bob.txt", StorageKey: "files/de-bob", SizeBytes: 3, OwnerSub: "bob"})
			return err
		}},
		{"Bob sube una versión nueva de lo capturado", func() error {
			_, err := st.CreateFile(alicia, store.NewFileRecord{FolderID: proyecto.ID, Name: "plan.txt", StorageKey: "files/plan-v2", SizeBytes: 6, OwnerSub: "bob"})
			return err
		}},
		{"crear una subcarpeta en lo compartido", func() error {
			_, err := st.CreateFolder(alicia, proyecto.ID, "actas", "alice", false)
			return err
		}},
		{"renombrar lo compartido", func() error { _, err := st.RenameFile(alicia, plan.ID, "plan final.txt"); return err }},
	}
	for _, p := range colaborar {
		if err := p.cambio(); err != nil {
			t.Errorf("%s: %v", p.nombre, err)
		}
	}

	retenido := []paso{
		{"renombrar lo capturado", func() error { _, err := st.RenameFile(alicia, diario.ID, "otro.txt"); return err }},
		{"subir a una carpeta sin compartir", func() error {
			_, err := st.CreateFile(alicia, store.NewFileRecord{FolderID: privado.ID, Name: "nuevo.txt", StorageKey: "files/nuevo", SizeBytes: 1})
			return err
		}},
		{"subir a la raíz", func() error {
			_, err := st.CreateFile(alicia, store.NewFileRecord{FolderID: root.ID, Name: "raiz.txt", StorageKey: "files/raiz", SizeBytes: 1})
			return err
		}},
		{"crear carpeta sin compartir", func() error { _, err := st.CreateFolder(alicia, privado.ID, "sub", "alice", false); return err }},
		{"sacarlo hacia lo compartido", func() error { _, err := st.MoveFile(alicia, diario.ID, proyecto.ID); return err }},
		{"meter lo compartido en lo privado", func() error { _, err := st.MoveFile(alicia, plan.ID, privado.ID); return err }},
		{"tocar lo suelto de la raíz", func() error { _, err := st.RenameFile(alicia, suelto.ID, "x.txt"); return err }},
		{"compartir ahora una carpeta capturada", func() error {
			_, err := st.CreateShare(alicia, store.NewShareRecord{FolderID: &privado.ID, Kind: domain.ShareUser, Subject: "bob", Permission: domain.PermRead, CreatedBy: "alice"})
			return err
		}},
		{"compartir ahora un fichero capturado", func() error {
			_, err := st.CreateShare(alicia, store.NewShareRecord{FileID: &diario.ID, Kind: domain.ShareLink, Token: strings.Repeat("t", 43), Permission: domain.PermRead, CreatedBy: "alice"})
			return err
		}},
		// La última: si saliera, el fichero ya no estaría para las demás.
		{"mandarlo a la papelera", func() error { _, err := st.DeleteFile(alicia, diario.ID); return err }},
	}
	for _, p := range retenido {
		if err := p.cambio(); !vallado(err) {
			t.Errorf("%s salió de la valla: %v", p.nombre, err)
		}
	}
}

// Dejar de compartir vuelve a vallar lo que había en la carpeta, también lo que
// subió Bob mientras estaba compartida (y que «Lo que sigue en el servidor» sigue
// enseñando: servidor_propio_integration_test.go).
// VISTO EN ROJO (2026-12-07): quitando a mano `s.revoked_at IS NULL` de
// drive_private_compartido, tras revocar la carpeta seguía abierta.
func TestVallaPorElementoDejarDeCompartirVuelveAVallar(t *testing.T) {
	t.Parallel()
	_, st, alicia, root, _ := privateDriveFixture(t)
	proyecto := carpeta(alicia, t, st, root.ID, "Proyecto")
	seedFile(alicia, t, st, proyecto.ID, "plan.txt", 4)
	sh := compartir(alicia, t, st, &proyecto.ID, nil, domain.PermWrite, nil)
	congelar(alicia, t, st)

	if _, err := st.CreateFile(alicia, store.NewFileRecord{FolderID: proyecto.ID, Name: "plan.txt", StorageKey: "files/plan-v2", SizeBytes: 9, Checksum: "otro", OwnerSub: "bob"}); err != nil {
		t.Fatal("la versión de Bob:", err)
	}
	nuevo, err := st.CreateFile(alicia, store.NewFileRecord{FolderID: proyecto.ID, Name: "de-bob.txt", StorageKey: "files/de-bob", SizeBytes: 3, OwnerSub: "bob"})
	if err != nil {
		t.Fatal("la subida de Bob:", err)
	}
	if _, err := st.RevokeShare(alicia, sh.ID); err != nil {
		t.Fatal("dejar de compartir:", err)
	}
	if _, err := st.CreateFile(alicia, store.NewFileRecord{FolderID: proyecto.ID, Name: "webdav.txt", StorageKey: "files/webdav", SizeBytes: 1}); !vallado(err) {
		t.Fatal("tras revocar, la carpeta sigue abierta:", err)
	}
	if _, err := st.RenameFile(alicia, nuevo.ID, "otro.txt"); !vallado(err) {
		t.Fatal("lo que subió Bob no volvió a la valla con su carpeta:", err)
	}
}

// Quitar acceso nunca añade datos: revocar y rechazar pasan siempre, también lo
// que ya no pasaría la valla (un share sobre la raíz, uno caducado, la petición
// que quedó colgando). Y un share sobre la raíz o caducado no abre nada.
// VISTO EN ROJO (2026-12-07): sobre 0046 los tres RevokeShare y el rechazo de la
// petición daban PST01.
func TestVallaPorElementoQuitarAccesoPasaSiempre(t *testing.T) {
	t.Parallel()
	_, st, alicia, root, suelto := privateDriveFixture(t)
	viejo := time.Now().Add(-time.Hour)
	caducada := carpeta(alicia, t, st, root.ID, "Caducada")
	deRaiz := compartir(alicia, t, st, &root.ID, nil, domain.PermWrite, nil)
	caduco := compartir(alicia, t, st, &caducada.ID, nil, domain.PermWrite, &viejo)
	leer := compartir(alicia, t, st, nil, &suelto.ID, domain.PermRead, nil)
	if _, err := st.PedirEdicion(alicia, suelto.ID, peticiones.Peticion{Sujeto: "bob"}); err != nil {
		t.Fatal(err)
	}
	congelar(alicia, t, st)

	if _, err := st.CreateFile(alicia, store.NewFileRecord{FolderID: root.ID, Name: "por-la-raiz.txt", StorageKey: "files/r", SizeBytes: 1}); !vallado(err) {
		t.Fatal("un share sobre la raíz abrió la valla entera:", err)
	}
	if _, err := st.CreateFile(alicia, store.NewFileRecord{FolderID: caducada.ID, Name: "tarde.txt", StorageKey: "files/t", SizeBytes: 1}); !vallado(err) {
		t.Fatal("un share caducado abrió la valla:", err)
	}
	for nombre, id := range map[string]uuid.UUID{"de la raíz": deRaiz.ID, "caducado": caduco.ID, "de lectura": leer.ID} {
		if _, err := st.RevokeShare(alicia, id); err != nil {
			t.Errorf("revocar el share %s: %v", nombre, err)
		}
	}
	if err := st.ResolverPeticionEdicion(alicia, suelto.ID, "alice", "bob", false); err != nil {
		t.Fatal("rechazar la petición colgada:", err)
	}
}

// Una fusión de organizaciones no puede mover lo capturado aunque esté compartido:
// con app.merge la guarda es la de 0036, por persona, y el estado se queda en la
// organización vieja.
// VISTO EN ROJO (2026-12-07): sin la rama de app.merge en las dos guardas, la
// fusión movía el fichero capturado y compartido de organización y de dueño.
func TestVallaPorElementoUnaFusionNoMueveLoCompartidoCapturado(t *testing.T) {
	t.Parallel()
	h, st, alicia, root, _ := privateDriveFixture(t)
	proyecto := carpeta(alicia, t, st, root.ID, "Proyecto")
	plan := seedFile(alicia, t, st, proyecto.ID, "plan.txt", 4)
	compartir(alicia, t, st, &proyecto.ID, nil, domain.PermWrite, nil)
	congelar(alicia, t, st)
	for _, consulta := range []string{
		`UPDATE files SET tenant='other' WHERE tenant='acme' AND id=$1`,
		`UPDATE files SET owner_sub='bob' WHERE tenant='acme' AND id=$1`,
	} {
		err := h.Pool.InMergeTx(tenantCtx("other"), func(tx pgx.Tx) error {
			_, err := tx.Exec(context.Background(), consulta, plan.ID)
			return err
		})
		if !vallado(err) {
			t.Errorf("la fusión reescribió lo retenido (%s): %v", consulta, err)
		}
	}
}

// drive_private_compartido (fila a fila, la de la guarda) y drive_private_compartidos
// (por conjuntos, la de «Lo que sigue en el servidor» y la de la fase 2) son la
// misma definición: shares vivos de cualquier tipo, heredados hacia abajo, sin la
// raíz. Se comparan en todas las filas de un árbol con shares vivos, revocados,
// caducados, de raíz y a media altura.
// VISTO EN ROJO (2026-12-07): contando la raíz en drive_private_compartidos (sin su
// NOT d.is_root), discrepaban las siete filas no compartidas.
func TestVallaPorElementoCompartidoYCompartidosCoinciden(t *testing.T) {
	t.Parallel()
	h, st, alicia, root, suelto := privateDriveFixture(t)
	viejo := time.Now().Add(-time.Hour)
	a := carpeta(alicia, t, st, root.ID, "A")
	a1 := carpeta(alicia, t, st, a.ID, "A1")
	fa := seedFile(alicia, t, st, a1.ID, "a.txt", 1)
	b := carpeta(alicia, t, st, root.ID, "B")
	fb := seedFile(alicia, t, st, b.ID, "b.txt", 1)
	c := carpeta(alicia, t, st, root.ID, "C")
	c1 := carpeta(alicia, t, st, c.ID, "C1")
	f := carpeta(alicia, t, st, root.ID, "F")
	f1 := carpeta(alicia, t, st, f.ID, "F1")
	ff := seedFile(alicia, t, st, f1.ID, "f.txt", 1)
	fd := seedFile(alicia, t, st, root.ID, "d.txt", 1)
	compartir(alicia, t, st, &a.ID, nil, domain.PermRead, nil)
	revocado := compartir(alicia, t, st, &b.ID, nil, domain.PermWrite, nil)
	if _, err := st.RevokeShare(alicia, revocado.ID); err != nil {
		t.Fatal(err)
	}
	compartir(alicia, t, st, &c.ID, nil, domain.PermWrite, &viejo)
	compartir(alicia, t, st, &f1.ID, nil, domain.PermWrite, nil)
	compartir(alicia, t, st, nil, &fd.ID, domain.PermRead, nil)
	compartir(alicia, t, st, &root.ID, nil, domain.PermRead, nil)
	esperado := map[uuid.UUID]bool{a.ID: true, a1.ID: true, fa.ID: true, f1.ID: true, ff.ID: true, fd.ID: true}

	err := h.Pool.InTenantTx(alicia, func(tx pgx.Tx) error {
		if _, err := tx.Exec(alicia, `SELECT set_config('app.owner_sub','alice',true)`); err != nil {
			return err
		}
		rows, err := tx.Query(alicia, `
			SELECT x.id, drive_private_compartido('acme', x.id),
			       EXISTS (SELECT 1 FROM drive_private_compartidos('acme','alice') c WHERE c.kind = x.kind AND c.id = x.id)
			  FROM (SELECT 'file' AS kind, id FROM files WHERE tenant='acme' AND owner_sub='alice'
			        UNION ALL SELECT 'folder', id FROM folders WHERE tenant='acme' AND owner_sub='alice') x`)
		if err != nil {
			return err
		}
		defer rows.Close()
		filas := 0
		for rows.Next() {
			var id uuid.UUID
			var fila, conjunto bool
			if err := rows.Scan(&id, &fila, &conjunto); err != nil {
				return err
			}
			filas++
			if fila != conjunto {
				t.Errorf("%s: fila a fila %v, por conjuntos %v", id, fila, conjunto)
			}
			if fila != esperado[id] {
				t.Errorf("%s: compartido=%v, se esperaba %v", id, fila, esperado[id])
			}
		}
		if filas != 13 {
			t.Errorf("se compararon %d filas, no las 13 del árbol", filas)
		}
		return rows.Err()
	})
	if err != nil {
		t.Fatal(err)
	}
	_, _, _ = fb, c1, suelto
}

// Una subida en curso cuando empieza la bóveda: el comienzo la espera (FOR UPDATE
// contra el FOR SHARE de la guarda) y la captura. Después, lo capturado y
// compartido sigue abierto y lo capturado sin compartir queda retenido.
func TestVallaPorElementoElComienzoEsperaALaSubida(t *testing.T) {
	t.Parallel()
	h, st, alicia, root, _ := privateDriveFixture(t)
	proyecto := carpeta(alicia, t, st, root.ID, "Proyecto")
	privado := carpeta(alicia, t, st, root.ID, "Privado")
	compartir(alicia, t, st, &proyecto.ID, nil, domain.PermWrite, nil)
	ctx, cancel := context.WithTimeout(alicia, 20*time.Second)
	defer cancel()
	dentro := make(chan struct{})
	soltar := make(chan struct{})
	subida := make(chan error, 1)
	go func() {
		subida <- h.Pool.InTenantTx(ctx, func(tx pgx.Tx) error {
			if _, err := tx.Exec(ctx, `SELECT set_config('app.owner_sub','alice',true)`); err != nil {
				return err
			}
			for _, destino := range []uuid.UUID{proyecto.ID, privado.ID} {
				if _, err := tx.Exec(ctx, `INSERT INTO files (tenant, folder_id, name, storage_key, size_bytes, owner_sub)
					VALUES ('acme', $1, 'en-curso.txt', $2, 3, 'alice')`, destino, "files/en-curso-"+destino.String()); err != nil {
					return err
				}
			}
			close(dentro)
			select {
			case <-soltar:
				return nil
			case <-ctx.Done():
				return ctx.Err()
			}
		})
	}()
	select {
	case <-dentro:
	case err := <-subida:
		t.Fatal(err)
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	empezada := make(chan error, 1)
	go func() { _, err := st.BeginPrivateStorageMigration(ctx, uuid.New()); empezada <- err }()
	if ok, err := pgtest.EsperarUnBloqueo(ctx, h.Pool, nil); err != nil || !ok {
		close(soltar)
		t.Fatal("el comienzo no esperó a la subida:", ok, err)
	}
	close(soltar)
	if err := <-subida; err != nil {
		t.Fatal(err)
	}
	if err := <-empezada; err != nil {
		t.Fatal(err)
	}
	if _, err := st.CreateFile(alicia, store.NewFileRecord{FolderID: proyecto.ID, Name: "en-curso.txt", StorageKey: "files/v2", SizeBytes: 4}); err != nil {
		t.Fatal("lo capturado y compartido quedó retenido:", err)
	}
	if _, err := st.CreateFile(alicia, store.NewFileRecord{FolderID: privado.ID, Name: "en-curso.txt", StorageKey: "files/v2b", SizeBytes: 4}); !vallado(err) {
		t.Fatal("lo capturado sin compartir salió de la valla:", err)
	}
}

// Lo que cuesta la guarda recursiva (A15): un árbol de 64 niveles con el share
// arriba y 500 subidas a la hoja, contra la misma carga de una dueña en legacy, que
// no recorre nada. Registra los ms por fila y el plan de la subida por la cadena; solo
// falla con un margen muy holgado, porque mide una máquina compartida.
func TestVallaPorElementoCosteDeLaGuardaRecursiva(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("medida")
	}
	h, st, _, _, _ := privateDriveFixture(t)
	const (
		niveles = 64
		subidas = 500
		umbral  = 20 * time.Millisecond
	)
	// Relleno ajeno, con estadísticas, para que el planificador no vea tablas de
	// juguete donde un Seq Scan o un hash de todos los shares es lo barato. Con el
	// rol privilegiado: ANALYZE solo lo hace el dueño de la tabla.
	priv := h.PoolSinRLS(t)
	for _, sql := range []string{
		`INSERT INTO folders (tenant, parent_id, name, is_root, owner_sub)
			SELECT 'acme', NULL, 'relleno-'||g, false, 'relleno-'||(g % 50) FROM generate_series(1, 4000) g`,
		`INSERT INTO shares (tenant, folder_id, kind, subject, permission, created_by)
			SELECT 'acme', id, 'user', 'nadie', 'read', owner_sub FROM folders WHERE tenant='acme' AND name LIKE 'relleno-%'`,
		`ANALYZE folders`, `ANALYZE files`, `ANALYZE shares`,
	} {
		if _, err := priv.Exec(context.Background(), sql); err != nil {
			t.Fatal("relleno:", err)
		}
	}
	medir := func(duena string, congelada bool) (time.Duration, uuid.UUID) {
		ctx := store.WithOwner(tenantCtx("acme"), duena)
		raiz, err := st.EnsureRoot(ctx)
		if err != nil {
			t.Fatal(err)
		}
		hoja := raiz.ID
		for i := range niveles {
			hoja = carpeta(ctx, t, st, hoja, fmt.Sprintf("n%02d", i)).ID
			if i == 0 {
				compartir(ctx, t, st, &hoja, nil, domain.PermWrite, nil)
			}
		}
		if congelada {
			congelar(ctx, t, st)
		}
		inicio := time.Now()
		for i := range subidas {
			if _, err := st.CreateFile(ctx, store.NewFileRecord{FolderID: hoja, Name: fmt.Sprintf("f%03d.txt", i), StorageKey: fmt.Sprintf("files/%s/%d", duena, i), SizeBytes: 1}); err != nil {
				t.Fatalf("%s, subida %d: %v", duena, i, err)
			}
		}
		return time.Since(inicio) / subidas, hoja
	}
	enLegacy, _ := medir("llana", false)
	congelada, hoja := medir("honda", true)
	t.Logf("guarda por elemento: %.2f ms por fila congelada (64 niveles) frente a %.2f ms en legacy",
		float64(congelada.Microseconds())/1000, float64(enLegacy.Microseconds())/1000)

	for _, tabla := range []string{"folders", "files", "shares"} {
		if _, err := priv.Exec(context.Background(), `ANALYZE `+tabla); err != nil {
			t.Fatal(err)
		}
	}
	if err := h.Pool.InMaintenanceTx(tenantCtx("acme"), func(tx pgx.Tx) error {
		var cuerpo string
		if err := tx.QueryRow(context.Background(), `SELECT prosrc FROM pg_proc WHERE proname = 'drive_private_compartido'`).Scan(&cuerpo); err != nil {
			return err
		}
		consulta := regexp.MustCompile(`\bt\b`).ReplaceAllString(cuerpo, "$$1")
		consulta = regexp.MustCompile(`\br\b`).ReplaceAllString(consulta, "$$2")
		rows, err := tx.Query(context.Background(), `EXPLAIN `+consulta, "acme", hoja)
		if err != nil {
			return err
		}
		defer rows.Close()
		var plan []string
		for rows.Next() {
			var linea string
			if err := rows.Scan(&linea); err != nil {
				return err
			}
			plan = append(plan, linea)
		}
		todo := strings.Join(plan, "\n")
		t.Logf("plan de drive_private_compartido:\n%s", todo)
		for _, tabla := range []string{"Seq Scan on folders", "Seq Scan on shares"} {
			if strings.Contains(todo, tabla) {
				t.Logf("AVISO: el plan lleva %q", tabla)
			}
		}
		return rows.Err()
	}); err != nil {
		t.Fatal(err)
	}
	if congelada > umbral {
		t.Fatalf("la guarda recursiva cuesta %v por fila (umbral %v)", congelada, umbral)
	}
}

// Lo capturado y compartido se puede tirar y purgar —la purga de Docs
// (/internal/docs/files/{id}) no pasa por la puerta HTTP—, pero su blob no se
// suelta: la instantánea lo referencia (drive_private_storage_source_blobs) y la
// bóveda lo importa de ahí. Antes de 0047 esto no podía pasar —la valla por
// persona daba PST01—; con la valla por elemento, la purga marcaba huérfano el blob
// y el servicio lo borraba de S3, y la importación se quedaba sin su fichero.
// Cubre los tres sitios que deciden si un blob se borra: la purga de un fichero
// (blobReferenced), la de una carpeta (markOrphanedBlobs: aquí una copia por
// referencia en una unidad de equipo, porque la cascada de una carpeta personal
// congelada sigue dando PST01) y el barrido de los blobs compartidos
// (shared/drive/<org>/<hash>).
// VISTO EN ROJO (2026-12-07): sin drive_private_storage_source_blobs en las tres
// consultas, los tres blobs salían huérfanos y el barrido entregaba el compartido
// para borrarlo.
func TestVallaPorElementoLaPurgaNoSueltaElBlobRetenido(t *testing.T) {
	t.Parallel()
	_, st, alicia, root, _ := privateDriveFixture(t)
	proyecto := carpeta(alicia, t, st, root.ID, "Proyecto")
	plan := seedFile(alicia, t, st, proyecto.ID, "plan.txt", 4)
	informe := seedFile(alicia, t, st, proyecto.ID, "informe.txt", 5)
	const compartida = "shared/drive/acme/0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	dedup, err := st.CreateFile(alicia, store.NewFileRecord{FolderID: proyecto.ID, Name: "dedup.txt", StorageKey: compartida, SizeBytes: 6})
	if err != nil {
		t.Fatal(err)
	}
	unidad, err := st.CreateTeamDrive(alicia, "Legal", "alice")
	if err != nil {
		t.Fatal(err)
	}
	copias, err := st.TeamCreateFolder(alicia, unidad.ID, unidad.RootFolderID, "copias", "alice")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.TeamCreateFile(alicia, unidad.ID, store.NewFileRecord{FolderID: copias.ID, Name: "informe.txt", StorageKey: informe.StorageKey, SizeBytes: 5}); err != nil {
		t.Fatal("la copia por referencia:", err)
	}
	compartir(alicia, t, st, &proyecto.ID, nil, domain.PermWrite, nil)
	congelar(alicia, t, st)

	purgar := func(id uuid.UUID) store.DeletedFile {
		t.Helper()
		if _, err := st.DeleteFile(alicia, id); err != nil {
			t.Fatal("tirar lo capturado y compartido:", err)
		}
		df, err := st.PurgeFile(alicia, id)
		if err != nil {
			t.Fatal("purgar lo capturado y compartido:", err)
		}
		return df
	}
	// Un fichero, sin más copias.
	if df := purgar(plan.ID); df.BlobOrphaned {
		t.Errorf("la purga de un fichero capturado suelta su blob %q, que la bóveda aún tiene que importar", df.StorageKey)
	}
	// Una carpeta: el original ya no está y la copia de la unidad se va con su carpeta.
	purgar(informe.ID)
	if _, err := st.TeamDeleteFolder(alicia, unidad.ID, copias.ID); err != nil {
		t.Fatal("tirar la carpeta de la unidad:", err)
	}
	borrados, err := st.TeamPurgeFolder(alicia, unidad.ID, copias.ID)
	if err != nil {
		t.Fatal("purgar la carpeta de la unidad:", err)
	}
	if len(borrados) != 1 || borrados[0].StorageKey != informe.StorageKey || borrados[0].BlobOrphaned {
		t.Errorf("la purga de una carpeta suelta un blob retenido: %+v", borrados)
	}
	// Un blob compartido: la purga lo anota como candidato y el barrido decide.
	purgar(dedup.ID)
	if err := st.AnotarBlobCandidato(alicia, compartida); err != nil {
		t.Fatal(err)
	}
	var borrar []string
	if _, err := pasarBarrido(alicia, st, time.Now().Add(time.Hour), 10, func(_ context.Context, c store.BlobCandidato) error {
		borrar = append(borrar, c.Clave)
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if len(borrar) != 0 {
		t.Errorf("el barrido de los compartidos borra un blob retenido: %v", borrar)
	}
}
