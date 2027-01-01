// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

package store_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"git.sytue.eu/sytue/one/services/drive/internal/domain"
	"git.sytue.eu/sytue/one/services/drive/internal/store"
)

// «Lo que sigue en el servidor» (ADR 0091, D7). Usa los ayudantes de
// private_storage_compartido_integration_test.go.

// Cuánto cuesta «Lo que sigue en el servidor» con un Drive grande y capturado
// entero: la consulta recorre todo lo personal de la persona y compara cada fila
// con su captura, y la web la pide cada vez que se entra en «Compartido» y tras
// cada «Dejar de compartir». 20.000 ficheros en 200 carpetas, una compartida.
// Registra los ms por petición; solo falla con un margen muy holgado, porque mide
// una máquina compartida. Las cifras medidas van en el comentario de
// servidorPropioSQL.
func TestServerItemsCoste(t *testing.T) {
	t.Parallel()
	medirServerItems(t, false)
}

// Lo mismo con la fase 2 de D7 encendida (PRIVATE_STORAGE_SKIP_SHARED): la carpeta
// compartida y sus 100 ficheros no se capturan, así que salen como «no están en la
// bóveda», y la lista sigue siendo esa carpeta sola (lo de dentro cuelga de ella).
// Registra también lo que tarda la captura, que con la fase 2 calcula además lo
// compartido.
func TestServerItemsCosteSinCompartido(t *testing.T) {
	t.Parallel()
	medirServerItems(t, true)
}

func medirServerItems(t *testing.T, sinCompartido bool) {
	t.Helper()
	if testing.Short() {
		t.Skip("medida")
	}
	const (
		carpetas   = 200
		porCadaUna = 100
		vueltas    = 5
		umbral     = 3 * time.Second
	)
	h, st, alicia, root, _ := privateDriveFixture(t)
	priv := h.PoolSinRLS(t)
	ctx := context.Background()
	for _, sql := range []string{
		`INSERT INTO folders (tenant, parent_id, name, is_root, owner_sub)
			SELECT 'acme', $1::uuid, 'c'||g, false, 'alice' FROM generate_series(1, ` + fmt.Sprint(carpetas) + `) g`,
		`INSERT INTO files (tenant, folder_id, name, storage_key, size_bytes, checksum, owner_sub)
			SELECT 'acme', d.id, 'f'||g||'.txt', 'files/'||d.id||'/'||g, g, md5(d.id::text||g), 'alice'
			  FROM folders d, generate_series(1, ` + fmt.Sprint(porCadaUna) + `) g
			 WHERE d.tenant = 'acme' AND d.parent_id = $1::uuid`,
	} {
		if _, err := priv.Exec(ctx, sql, root.ID); err != nil {
			t.Fatal("relleno:", err)
		}
	}
	var una domain.Folder
	if err := priv.QueryRow(ctx, `SELECT id FROM folders WHERE tenant='acme' AND name='c1'`).Scan(&una.ID); err != nil {
		t.Fatal(err)
	}
	compartir(alicia, t, st, &una.ID, nil, domain.PermWrite, nil)
	for _, tabla := range []string{"folders", "files", "shares"} {
		if _, err := priv.Exec(ctx, `ANALYZE `+tabla); err != nil {
			t.Fatal(err)
		}
	}
	st.CapturarSinCompartido(sinCompartido)
	inicio := time.Now()
	congelar(alicia, t, st)
	t.Logf("captura de %d ficheros (sin lo compartido: %t): %.1f ms",
		carpetas*porCadaUna, sinCompartido, float64(time.Since(inicio).Microseconds())/1000)
	if _, err := priv.Exec(ctx, `ANALYZE drive_private_storage_snapshot`); err != nil {
		t.Fatal(err)
	}

	var total time.Duration
	for range vueltas {
		inicio := time.Now()
		items, err := st.ServerItems(alicia)
		total += time.Since(inicio)
		if err != nil {
			t.Fatal(err)
		}
		if len(items) != 1 || items[0].ID != una.ID {
			t.Fatalf("con una carpeta compartida (sin lo compartido en la captura: %t), la lista es esa carpeta: %d elementos",
				sinCompartido, len(items))
		}
	}
	media := total / vueltas
	t.Logf("«Lo que sigue en el servidor» con %d ficheros (sin lo compartido: %t): %.1f ms por petición",
		carpetas*porCadaUna, sinCompartido, float64(media.Microseconds())/1000)
	if media > umbral {
		t.Fatalf("server-items cuesta %v por petición (umbral %v)", media, umbral)
	}
}

// Lo que se dejó de compartir después de que alguien lo cambiara no desaparece de
// la vista: vuelve a estar vallado, pero la versión nueva solo está en el servidor.
// Y lo que subió Bob, que nunca estuvo en la bóveda, sale como raíz propia.
// VISTO EN ROJO (2026-12-07): con `cambiado` de los ficheros forzado a false a mano,
// plan.txt desaparecía de la lista; con `en_boveda` forzado a true, de-bob.txt salía
// como si estuviera en la bóveda.
func TestServerItemsListaLoQueCambioTrasDejarDeCompartir(t *testing.T) {
	t.Parallel()
	_, st, alicia, root, _ := privateDriveFixture(t)
	proyecto := carpeta(alicia, t, st, root.ID, "Proyecto")
	seedFile(alicia, t, st, proyecto.ID, "plan.txt", 4)
	sh := compartir(alicia, t, st, &proyecto.ID, nil, domain.PermWrite, nil)
	congelar(alicia, t, st)
	if _, err := st.CreateFile(alicia, store.NewFileRecord{FolderID: proyecto.ID, Name: "plan.txt", StorageKey: "files/plan-v2", SizeBytes: 9, Checksum: "otro", OwnerSub: "bob"}); err != nil {
		t.Fatal("la versión de Bob:", err)
	}
	if _, err := st.CreateFile(alicia, store.NewFileRecord{FolderID: proyecto.ID, Name: "de-bob.txt", StorageKey: "files/de-bob", SizeBytes: 3, OwnerSub: "bob"}); err != nil {
		t.Fatal("la subida de Bob:", err)
	}
	if _, err := st.RevokeShare(alicia, sh.ID); err != nil {
		t.Fatal("dejar de compartir:", err)
	}

	items, err := st.ServerItems(alicia)
	if err != nil {
		t.Fatal(err)
	}
	vistos := map[string]store.ServerItem{}
	for _, it := range items {
		vistos[it.Path] = it
	}
	if it, ok := vistos["/Proyecto/plan.txt"]; !ok || !it.EnBoveda || !it.Cambiado || it.Shared || len(it.Shares) != 0 {
		t.Errorf("la versión de Bob desapareció de la vista o salió mal: %+v", vistos)
	}
	if it, ok := vistos["/Proyecto/de-bob.txt"]; !ok || it.EnBoveda || it.Cambiado || it.Shared {
		t.Errorf("lo que subió Bob no está, o dice estar en la bóveda: %+v", vistos)
	}
	if _, ok := vistos["/Proyecto"]; ok || len(items) != 2 {
		t.Errorf("la carpeta sin cambios ni share no debería listarse: %+v", items)
	}
}

// Un share sobre la raíz no abre la valla (0047), pero sí deja leer todo el Drive
// del servidor a quien lo tiene. En la bóveda, esta lista es el único sitio desde
// el que la web lo puede retirar: tiene que salir, con su share, y dejar de salir
// cuando se revoca.
// VISTO EN ROJO (2026-12-07): sin la raíz en servidorPropioSQL la lista salía
// vacía.
func TestServerItemsListaElShareDeLaRaiz(t *testing.T) {
	t.Parallel()
	_, st, alicia, root, _ := privateDriveFixture(t)
	sh := compartir(alicia, t, st, &root.ID, nil, domain.PermRead, nil)
	congelar(alicia, t, st)

	items, err := st.ServerItems(alicia)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || items[0].ID != root.ID || items[0].Kind != "folder" || items[0].Path != "/" || !items[0].Shared ||
		!items[0].EnBoveda || items[0].Cambiado || len(items[0].Shares) != 1 || items[0].Shares[0].ID != sh.ID {
		t.Fatalf("el share de la raíz no sale para poder retirarlo: %+v", items)
	}
	if _, err := st.RevokeShare(alicia, sh.ID); err != nil {
		t.Fatal("dejar de compartir la raíz:", err)
	}
	if items, err := st.ServerItems(alicia); err != nil || len(items) != 0 {
		t.Fatal("la raíz sigue en la lista sin ningún share vivo:", items, err)
	}
}

// «Lo que sigue en el servidor» es de cada cual: corre con la RLS de quien llama, y
// en legacy no lista nada.
// VISTO EN ROJO (2026-12-07): con SET app.maintenance='on' en
// drive_private_compartidos, Bob veía desde su RLS dos filas de Alicia.
func TestServerItemsSoloLoPropio(t *testing.T) {
	t.Parallel()
	h, st, alicia, root, _ := privateDriveFixture(t)
	proyecto := carpeta(alicia, t, st, root.ID, "Proyecto")
	seedFile(alicia, t, st, proyecto.ID, "plan.txt", 4)
	sh := compartir(alicia, t, st, &proyecto.ID, nil, domain.PermWrite, nil)
	if items, err := st.ServerItems(alicia); err != nil || len(items) != 0 {
		t.Fatal("en legacy todo sigue en el servidor: la lista va vacía", items, err)
	}
	congelar(alicia, t, st)
	items, err := st.ServerItems(alicia)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || items[0].ID != proyecto.ID || items[0].Path != "/Proyecto" || !items[0].Shared || !items[0].EnBoveda ||
		items[0].Cambiado || len(items[0].Shares) != 1 || items[0].Shares[0].ID != sh.ID || items[0].Shares[0].Subject != "bob" {
		t.Fatalf("la raíz compartida no sale como raíz: %+v", items)
	}

	bob := store.WithOwner(tenantCtx("acme"), "bob")
	if _, err := st.EnsureRoot(bob); err != nil {
		t.Fatal(err)
	}
	congelar(bob, t, st)
	if items, err := st.ServerItems(bob); err != nil || len(items) != 0 {
		t.Fatal("Bob ve lo de Alicia en su lista:", items, err)
	}
	err = h.Pool.InTenantTx(bob, func(tx pgx.Tx) error {
		if _, err := tx.Exec(bob, `SELECT set_config('app.owner_sub','bob',true)`); err != nil {
			return err
		}
		var n int
		if err := tx.QueryRow(bob, `SELECT count(*) FROM drive_private_compartidos('acme','alice')`).Scan(&n); err != nil {
			return err
		}
		if n != 0 {
			return fmt.Errorf("drive_private_compartidos enseña %d filas de Alicia a Bob", n)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
