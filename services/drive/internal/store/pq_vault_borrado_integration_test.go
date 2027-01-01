// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

package store_test

import (
	"context"
	"encoding/json"
	"errors"
	"maps"
	"slices"
	"strings"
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

// El borrado definitivo en la bóveda (POST /pq-vault/{product}/erase, migración 0056).

func cuerpoPQ(n string) json.RawMessage {
	return json.RawMessage(`{"org.sytue.storage_pq":{"n":"` + n + `"}}`)
}

// bovedaDePersona crea una bóveda con dos registros y dos trozos de 60 y 40 bytes.
type bovedaDePersona struct {
	ctx       context.Context
	id        string
	registros []string
	trozos    []string
}

func nuevaBoveda(t *testing.T, st *store.Store, tenant, persona, letra string) bovedaDePersona {
	t.Helper()
	b := bovedaDePersona{ctx: store.WithOwner(tenantCtx(tenant), persona)}
	if _, err := st.EnsureQuota(b.ctx, 1<<30); err != nil {
		t.Fatal(err)
	}
	state, err := st.PutPQVaultKey(b.ctx, "drive", testPQWrapper(t, tenant, "drive", persona), true, nil)
	if err != nil {
		t.Fatal(err)
	}
	b.id = state.VaultID
	for _, tx := range []string{"tx-1", "tx-2"} {
		rec, err := st.AppendPQVaultRecord(b.ctx, "drive", b.id, tx, cuerpoPQ(tx))
		if err != nil {
			t.Fatal(err)
		}
		b.registros = append(b.registros, rec.EventID)
	}
	for i, bytes := range []int64{60, 40} {
		id := strings.Repeat(letra, 25) + string(rune('A'+i))
		clave := "cipher/" + persona + "/" + id
		if err := st.ReservarSubida(b.ctx, clave, bytes, time.Now().Add(time.Minute), true); err != nil {
			t.Fatal(err)
		}
		if _, err := st.CreateCipherBlob(b.ctx, domain.CipherBlob{ID: id, Product: "drive", SizeBytes: bytes, SHA256: strings.Repeat("a", 64), OwnerSub: persona, StorageKey: clave}); err != nil {
			t.Fatal(err)
		}
		b.trozos = append(b.trozos, id)
	}
	return b
}

func (b bovedaDePersona) version(t *testing.T, st *store.Store) int64 {
	t.Helper()
	state, err := st.GetPQVault(b.ctx, "drive")
	if err != nil {
		t.Fatal(err)
	}
	return state.Version
}

// entera comprueba que no se ha tocado nada de lo que creó nuevaBoveda.
func (b bovedaDePersona) entera(t *testing.T, st *store.Store, version int64) {
	t.Helper()
	if v := b.version(t, st); v != version {
		t.Errorf("la versión pasa de %d a %d", version, v)
	}
	for _, id := range b.registros {
		if _, err := st.GetPQVaultRecord(b.ctx, "drive", b.id, id); err != nil {
			t.Errorf("falta el registro %s: %v", id, err)
		}
	}
	for _, id := range b.trozos {
		if _, err := st.CipherBlob(b.ctx, "drive", id); err != nil {
			t.Errorf("falta el trozo %s: %v", id, err)
		}
	}
}

func usado(ctx context.Context, t *testing.T, st *store.Store) int64 {
	t.Helper()
	q, err := st.GetQuota(ctx)
	if err != nil {
		t.Fatal(err)
	}
	return q.UsedBytes
}

func TestErasePQVaultBorraYLiberaLaCuotaDespues(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	st := store.New(h.Pool)
	b := nuevaBoveda(t, st, "acme", "alice", "A")
	v := b.version(t, st)
	req := store.PQVaultErase{
		VaultID: b.id, Version: v,
		Commits: []store.PQVaultEraseCommit{{TransactionID: "tx-fuera", Payload: cuerpoPQ("fuera")}},
		Records: []string{b.registros[0], "$pqe_" + strings.Repeat("Z", 26)}, // el segundo ya no está
		Blobs:   []string{b.trozos[0], strings.Repeat("Z", 26)},
	}
	out, err := st.ErasePQVault(b.ctx, "drive", req)
	if err != nil {
		t.Fatal(err)
	}
	if out.Version != v+1 || out.Records != 1 || out.Blobs != 1 || len(out.Commits) != 1 || len(out.Trozos) != 1 || out.SourceRetained != 0 {
		t.Fatalf("%+v; quiero la versión %d, un registro, un trozo y un commit", out, v+1)
	}
	if v := b.version(t, st); v != out.Version {
		t.Fatalf("la bóveda está en la versión %d y la respuesta dice %d", v, out.Version)
	}
	if _, err := st.GetPQVaultRecord(b.ctx, "drive", b.id, b.registros[0]); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("el registro borrado sigue: %v", err)
	}
	if _, err := st.CipherBlob(b.ctx, "drive", b.trozos[0]); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("el trozo borrado se sigue leyendo: %v", err)
	}
	for _, id := range []string{b.registros[1], out.Commits[0].EventID} {
		if _, err := st.GetPQVaultRecord(b.ctx, "drive", b.id, id); err != nil {
			t.Fatalf("falta %s: %v", id, err)
		}
	}
	if _, err := st.CipherBlob(b.ctx, "drive", b.trozos[1]); err != nil {
		t.Fatal("se llevó el otro trozo", err)
	}

	// La respuesta se perdió y se repite la petición: ya no es la bóveda que se vio.
	if _, err := st.ErasePQVault(b.ctx, "drive", req); !errors.Is(err, domain.ErrPQVaultChanged) {
		t.Fatalf("repetida: %v; quiero ErrPQVaultChanged", err)
	}
	// Con la bóveda recargada, lo que ya se hizo no es un error, el commit no se
	// duplica y el trozo a medias vuelve para reintentar su baja sin contarse otra vez.
	req.Version = out.Version
	otra, err := st.ErasePQVault(b.ctx, "drive", req)
	if err != nil || otra.Records != 0 || otra.Blobs != 0 || len(otra.Trozos) != 1 || otra.Commits[0].EventID != out.Commits[0].EventID {
		t.Fatalf("recargada y repetida: %+v %v", otra, err)
	}

	// La cuota se libera cuando el objeto se fue, y una sola vez.
	if u := usado(b.ctx, t, st); u != 100 {
		t.Fatalf("usado=%d antes de borrar el objeto; quiero 100", u)
	}
	for vez, quiero := range []int{1, 0} {
		n, err := st.CompleteCipherBlobsDelete(b.ctx, "drive", out.Trozos)
		if err != nil || n != quiero {
			t.Fatalf("completar (vez %d): %d %v", vez, n, err)
		}
		if u := usado(b.ctx, t, st); u != 40 {
			t.Fatalf("usado=%d después de completar; quiero 40", u)
		}
	}
	// El identificador queda libre: subirlo otra vez es una subida nueva.
	clave := "cipher/alice/otra-vez"
	if err := st.ReservarSubida(b.ctx, clave, 60, time.Now().Add(time.Minute), true); err != nil {
		t.Fatal(err)
	}
	if _, err := st.CreateCipherBlob(b.ctx, domain.CipherBlob{ID: b.trozos[0], Product: "drive", SizeBytes: 60, SHA256: strings.Repeat("a", 64), OwnerSub: "alice", StorageKey: clave}); err != nil {
		t.Fatal(err)
	}
}

// Ante la duda no se borra: cada rechazo deja la bóveda como estaba.
func TestErasePQVaultRechazaSinTocarNada(t *testing.T) {
	t.Parallel()
	for nombre, tc := range map[string]struct {
		prepara func(*testing.T, *store.Store, bovedaDePersona)
		cambia  func(*store.PQVaultErase, bovedaDePersona)
		quiero  error
	}{
		"versión cambiada":        {nil, func(r *store.PQVaultErase, _ bovedaDePersona) { r.Version-- }, domain.ErrPQVaultChanged},
		"otra bóveda":             {nil, func(r *store.PQVaultErase, _ bovedaDePersona) { r.VaultID = "!pqv_" + strings.Repeat("Z", 26) }, domain.ErrPQVaultChanged},
		"copia en curso":          {ponerMarca, nil, domain.ErrPQVaultCopyInProgress},
		"retención de la persona": {retencionSobre("alice"), nil, domain.ErrLegalHold},
		"retención de todos":      {retencionSobre(""), nil, domain.ErrLegalHold},
		"retención, solo registros": {
			retencionSobre("alice"),
			func(r *store.PQVaultErase, _ bovedaDePersona) { r.Blobs = nil },
			domain.ErrLegalHold,
		},
		"un commit que también se borra": {
			nil,
			// El commit repite uno ya publicado: su registro es el que se pide borrar.
			func(r *store.PQVaultErase, b bovedaDePersona) {
				r.Commits = []store.PQVaultEraseCommit{{TransactionID: "tx-1", Payload: cuerpoPQ("tx-1")}}
				r.Records = []string{b.registros[0]}
			},
			domain.ErrInvalidName,
		},
		"una transacción con otro cuerpo": {
			nil,
			func(r *store.PQVaultErase, _ bovedaDePersona) {
				r.Commits = []store.PQVaultEraseCommit{{TransactionID: "tx-1", Payload: cuerpoPQ("otro")}}
			},
			domain.ErrConflict,
		},
	} {
		t.Run(nombre, func(t *testing.T) {
			h := pgtest.New(t, db.Migrations, db.MigrationsDir)
			st := store.New(h.Pool)
			b := nuevaBoveda(t, st, "acme", "alice", "A")
			if tc.prepara != nil {
				tc.prepara(t, st, b)
			}
			v := b.version(t, st)
			req := store.PQVaultErase{
				VaultID: b.id, Version: v,
				Commits: []store.PQVaultEraseCommit{{TransactionID: "tx-fuera", Payload: cuerpoPQ("fuera")}},
				Records: b.registros, Blobs: b.trozos,
			}
			if tc.cambia != nil {
				tc.cambia(&req, b)
			}
			if out, err := st.ErasePQVault(b.ctx, "drive", req); !errors.Is(err, tc.quiero) || len(out.Trozos) != 0 {
				t.Fatalf("%+v %v; quiero %v", out, err, tc.quiero)
			}
			b.entera(t, st, v)
			if _, err := st.FindPQVaultRecord(b.ctx, "drive", b.id, "tx-fuera"); !errors.Is(err, domain.ErrNotFound) {
				t.Errorf("el commit se quedó: %v", err)
			}
		})
	}
}

func ponerMarca(t *testing.T, st *store.Store, b bovedaDePersona) {
	t.Helper()
	if _, err := st.ClaimPQVaultCopy(b.ctx, "drive", store.PQVaultCopyClaim{ID: strings.Repeat("a", 26), Holder: "native-linux", Kind: "matrix-copy", Epoch: "e", TTL: 5 * time.Minute}); err != nil {
		t.Fatal(err)
	}
}

func retencionSobre(sujeto string) func(*testing.T, *store.Store, bovedaDePersona) {
	return func(t *testing.T, st *store.Store, b bovedaDePersona) {
		t.Helper()
		if _, err := st.CreateHold(b.ctx, domain.LegalHold{Subject: sujeto, Case: "borrado", CreatedBy: "admin-1"}); err != nil {
			t.Fatal(err)
		}
	}
}

// Nadie borra lo de otra persona, ni de su organización ni de otra: con su bóveda se
// rechaza, y con sus identificadores no se encuentra nada.
func TestErasePQVaultNoTocaLoDeOtraPersona(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	st := store.New(h.Pool)
	alicia := nuevaBoveda(t, st, "acme", "alice", "A")
	v := alicia.version(t, st)
	for _, otra := range []bovedaDePersona{nuevaBoveda(t, st, "acme", "bob", "B"), nuevaBoveda(t, st, "globex", "alice", "C")} {
		req := store.PQVaultErase{VaultID: alicia.id, Version: v, Records: alicia.registros, Blobs: alicia.trozos}
		if _, err := st.ErasePQVault(otra.ctx, "drive", req); !errors.Is(err, domain.ErrPQVaultChanged) {
			t.Fatalf("con la bóveda de Alicia: %v", err)
		}
		req.VaultID, req.Version = otra.id, otra.version(t, st)
		if out, err := st.ErasePQVault(otra.ctx, "drive", req); err != nil || out.Records != 0 || out.Blobs != 0 || len(out.Trozos) != 0 {
			t.Fatalf("con los identificadores de Alicia: %+v %v", out, err)
		}
		alicia.entera(t, st, v)
	}
}

// Lo que el almacén no borró en la petición lo termina el barrido: con su cuota, con su
// margen, y esperando a la retención legal y a la fusión, que pueden llegar después.
func TestBarrerCifradosBorrados(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	st := store.New(h.Pool)
	b := nuevaBoveda(t, st, "acme", "alice", "A")
	if _, err := st.ErasePQVault(b.ctx, "drive", store.PQVaultErase{VaultID: b.id, Version: b.version(t, st), Blobs: b.trozos[:1]}); err != nil {
		t.Fatal(err)
	}
	var borradas []string
	var fallo error
	ronda := func(antesDe time.Time) store.ResultadoDeCifrados {
		t.Helper()
		borradas = nil
		r, err := st.BarrerCifradosBorrados(t.Context(), antesDe, 1, func(_ context.Context, org string, c store.CifradoBorrado) error {
			borradas = append(borradas, org+"/"+c.Blob.StorageKey)
			return fallo
		})
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	ya := time.Now().Add(time.Minute)

	if r := ronda(time.Now().Add(-time.Minute)); r != (store.ResultadoDeCifrados{}) || len(borradas) != 0 {
		t.Fatalf("dentro del margen: %+v %v", r, borradas)
	}
	fallo = errors.New("almacén caído")
	if r := ronda(ya); r != (store.ResultadoDeCifrados{Fallidos: 1}) || usado(b.ctx, t, st) != 100 {
		t.Fatalf("con el almacén caído: %+v", r)
	}
	fallo = nil
	hold, err := st.CreateHold(b.ctx, domain.LegalHold{Subject: "alice", Case: "borrado", CreatedBy: "admin-1"})
	if err != nil {
		t.Fatal(err)
	}
	if r := ronda(ya); r != (store.ResultadoDeCifrados{Esperando: 1}) || len(borradas) != 0 {
		t.Fatalf("con retención legal: %+v %v", r, borradas)
	}
	if err := st.ReleaseHold(b.ctx, hold.ID, "admin-1"); err != nil {
		t.Fatal(err)
	}
	if r := ronda(ya); r != (store.ResultadoDeCifrados{Borrados: 1}) || !slices.Equal(borradas, []string{"acme/cipher/alice/" + b.trozos[0]}) {
		t.Fatalf("levantada: %+v %v", r, borradas)
	}
	if u := usado(b.ctx, t, st); u != 40 {
		t.Fatalf("usado=%d; quiero 40", u)
	}
	// El que nadie borró sigue, y la ronda siguiente no tiene nada que hacer.
	if r := ronda(ya); r != (store.ResultadoDeCifrados{}) {
		t.Fatalf("otra ronda: %+v", r)
	}
	if _, err := st.CipherBlob(b.ctx, "drive", b.trozos[1]); err != nil {
		t.Fatal("el barrido se llevó un trozo vivo", err)
	}

	if _, err := st.DeleteCipherBlob(b.ctx, "drive", b.trozos[1]); err != nil {
		t.Fatal(err)
	}
	if err := h.Pool.InMergeTx(t.Context(), func(tx pgx.Tx) error {
		return pg.TransitionScopeAdmission(t.Context(), tx, uuid.New(), "acme", "acme-sl", "close")
	}); err != nil {
		t.Fatal(err)
	}
	if r := ronda(ya); r != (store.ResultadoDeCifrados{Esperando: 1}) || len(borradas) != 0 {
		t.Fatalf("con la fusión en curso: %+v %v", r, borradas)
	}
}

// Lo eliminado en la bóveda se va también de la copia que el servidor congeló: sus
// objetos, y su fila, para que soltar la fuente no lo devuelva. Lo que usa alguien más,
// lo que cambió después y lo que no se pidió se queda, y se dice cuánto.
func TestErasePQVaultBorraDeLaCopiaCongelada(t *testing.T) {
	t.Parallel()
	h, st, alicia, root, vivo := privateDriveFixture(t)
	admin := h.PoolSinRLS(t)

	// Una carpeta con dos versiones de un fichero y otra carpeta dentro.
	viaje := carpeta(alicia, t, st, root.ID, "Viaje")
	dentro := carpeta(alicia, t, st, viaje.ID, "Dentro")
	seedFile(alicia, t, st, dentro.ID, "fotos-v1.txt", 10)
	fotos, err := st.CreateFile(alicia, store.NewFileRecord{FolderID: dentro.ID, Name: "fotos-v1.txt", StorageKey: "files/fotos-v2.txt", SizeBytes: 20, ContentType: "image/png", Checksum: "suma"})
	if err != nil || fotos.Version != 2 {
		t.Fatal(fotos, err)
	}
	// Un fichero con copia: los dos comparten objeto, y solo se elimina uno.
	original := seedFile(alicia, t, st, viaje.ID, "original.txt", 5)
	copia, err := st.CopyFile(alicia, original.ID, root.ID, "alice")
	if err != nil {
		t.Fatal(err)
	}
	// Uno compartido con Bob, y otro que Bob cambia con el Drive ya en la bóveda.
	equipo := carpeta(alicia, t, st, root.ID, "Equipo")
	comun := seedFile(alicia, t, st, equipo.ID, "comun.txt", 6)
	compartir(alicia, t, st, &equipo.ID, nil, domain.PermWrite, nil)
	editada := carpeta(alicia, t, st, root.ID, "Editada")
	cambiado := seedFile(alicia, t, st, editada.ID, "cambiado.txt", 7)
	acceso := compartir(alicia, t, st, &editada.ID, nil, domain.PermWrite, nil)

	epoch := uuid.New()
	antes, err := st.BeginPrivateStorageMigration(alicia, epoch)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.CreateFile(alicia, store.NewFileRecord{FolderID: editada.ID, Name: "cambiado.txt", StorageKey: "files/cambiado-por-bob.txt", SizeBytes: 9}); err != nil {
		t.Fatal(err)
	}
	if _, err := admin.Exec(t.Context(), `UPDATE shares SET revoked_at=now() WHERE id=$1`, acceso.ID); err != nil {
		t.Fatal(err)
	}
	version := leerPares(t, admin, `SELECT id::text, storage_key FROM file_versions WHERE storage_key='files/fotos-v1.txt'`)
	if len(version) != 1 {
		t.Fatalf("versiones: %v", version)
	}
	versionID := slices.Collect(maps.Keys(version))[0]
	u := usado(alicia, t, st)

	b := nuevaBoveda(t, st, "acme", "alice", "A")
	u += 100 // sus dos trozos
	fuente := []store.PQVaultEraseSource{
		{Kind: "folder", ID: viaje.ID.String()},
		{Kind: "folder", ID: dentro.ID.String()},
		{Kind: "folder", ID: editada.ID.String()}, // no está vacía: se queda
		{Kind: "file", ID: fotos.ID.String()},
		{Kind: "version", ID: versionID},
		{Kind: "file", ID: original.ID.String()},
		{Kind: "file", ID: comun.ID.String()},    // compartido: se queda
		{Kind: "file", ID: cambiado.ID.String()}, // cambió después: se queda
		{Kind: "file", ID: uuid.NewString()},     // nunca estuvo
	}
	pedir := func(ctx context.Context, b bovedaDePersona) store.PQVaultErased {
		t.Helper()
		out, err := st.ErasePQVault(ctx, "drive", store.PQVaultErase{VaultID: b.id, Version: b.version(t, st), Source: fuente})
		if err != nil {
			t.Fatal(err)
		}
		return out
	}

	// Otra persona con los mismos identificadores no toca nada.
	pedir(store.WithOwner(tenantCtx("acme"), "bob"), nuevaBoveda(t, st, "acme", "bob", "B"))
	u += 100
	for _, f := range []uuid.UUID{fotos.ID, original.ID} {
		if _, err := st.GetFile(alicia, f); err != nil {
			t.Fatal("Bob se llevó un fichero de Alicia:", err)
		}
	}

	out := pedir(alicia, b)
	if out.SourceRetained != 3 || len(out.Externos) != 0 {
		t.Fatalf("%+v; quiero 3 retenidos: la carpeta con algo dentro, lo compartido y lo cambiado", out)
	}
	if q := usado(alicia, t, st); q != u-25 {
		t.Fatalf("usado=%d; quiero %d (los 20 de las fotos y los 5 del original)", q, u-25)
	}
	// Se borra lo de las fotos, con su miniatura, y no el objeto que la copia sigue usando.
	barridos := barrer(t, st)
	claves := make([]string, 0, len(barridos))
	for _, c := range barridos {
		claves = append(claves, c.Almacen+"/"+c.Clave)
	}
	if !slices.Equal(claves, []string{"acme/files/fotos-v1.txt", "acme/files/fotos-v2.txt", "acme/" + fotos.ClaveDeMiniatura()}) {
		t.Fatalf("el barrido borra %v; quiero las dos versiones de las fotos y su miniatura", claves)
	}
	// La captura cuadra con su recibo (la importación la compara al abrir), y de ella ya
	// no se lee lo eliminado.
	state, err := st.PrivateStorageState(alicia)
	if err != nil || state.Rows != antes.Rows || state.Blobs != antes.Blobs || state.Epoch != antes.Epoch {
		t.Fatalf("la captura cambia: %+v, era %+v (%v)", state, antes, err)
	}
	if n := len(privateRows(alicia, t, st, epoch, 5)); int64(n) != antes.Rows {
		t.Fatalf("la captura enseña %d filas de %d", n, antes.Rows)
	}
	for _, x := range [][2]string{{"file", fotos.ID.String()}, {"version", versionID}, {"file", original.ID.String()}} {
		if _, err := st.PrivateStorageSourceBlob(alicia, epoch, x[0], x[1]); !errors.Is(err, domain.ErrNotFound) {
			t.Errorf("%v se sigue leyendo de la copia congelada: %v", x, err)
		}
	}
	if _, err := st.PrivateStorageSourceBlob(alicia, epoch, "file", vivo.ID.String()); err != nil {
		t.Errorf("lo que no se eliminó no se lee: %v", err)
	}
	// Pedirlo otra vez no encuentra nada más que lo que se queda.
	if out := pedir(alicia, b); out.SourceRetained != 3 {
		t.Fatalf("repetido: %+v", out)
	}

	// Soltar la fuente devuelve el Drive de antes, sin lo eliminado.
	scope := storage.Scope{Tenant: "acme", Subject: "alice", Product: "drive"}
	if err := st.ReleasePrivateStorage(alicia, scope, pg.PrivateStorageRelease{Epoch: epoch, AuthTime: time.Now(), AMR: []string{"pwd"}}); err != nil {
		t.Fatal("soltar la fuente:", err)
	}
	for _, f := range []uuid.UUID{fotos.ID, original.ID} {
		if _, err := st.GetFile(alicia, f); !errors.Is(err, domain.ErrNotFound) {
			t.Errorf("soltar la fuente resucita %s: %v", f, err)
		}
	}
	for _, d := range []uuid.UUID{viaje.ID, dentro.ID} {
		if _, err := st.GetFolder(alicia, d); !errors.Is(err, domain.ErrNotFound) {
			t.Errorf("soltar la fuente resucita la carpeta %s: %v", d, err)
		}
	}
	for _, f := range []uuid.UUID{vivo.ID, copia.ID, comun.ID, cambiado.ID} {
		if _, err := st.GetFile(alicia, f); err != nil {
			t.Errorf("falta %s, que nadie eliminó: %v", f, err)
		}
	}
	if !retenida(t, st, original.StorageKey) {
		t.Error("el objeto de la copia deja de contar como usado")
	}
	// Con la fuente suelta, esas filas son otra vez el Drive vivo: no se tocan.
	fuente = []store.PQVaultEraseSource{{Kind: "file", ID: vivo.ID.String()}}
	if out := pedir(alicia, b); out.SourceRetained != 1 {
		t.Fatalf("con la fuente suelta: %+v", out)
	}
	if _, err := st.GetFile(alicia, vivo.ID); err != nil {
		t.Fatal("borró del Drive vivo", err)
	}
}

// Los apuntes no se pueden escribir para algo que la persona no tiene capturado: son lo
// que abre la valla.
func TestLosApuntesDeLoEliminadoSoloSonDeLoCapturado(t *testing.T) {
	t.Parallel()
	h, st, alicia, _, vivo := privateDriveFixture(t)
	apuntar := func(persona, id string) error {
		return h.Pool.InTenantTx(tenantCtx("acme"), func(tx pgx.Tx) error {
			if _, err := tx.Exec(t.Context(), `SELECT set_config('app.owner_sub',$1,true)`, persona); err != nil {
				return err
			}
			_, err := tx.Exec(t.Context(), `INSERT INTO drive_fuente_borrada (organizacion, persona, kind, id) VALUES ('acme', 'alice', 'file', $1)`, id)
			return err
		})
	}
	if apuntar("alice", vivo.ID.String()) == nil {
		t.Error("se apunta sin que haya captura")
	}
	congelar(alicia, t, st)
	if apuntar("alice", uuid.NewString()) == nil {
		t.Error("se apunta algo que no está en la captura")
	}
	if apuntar("bob", vivo.ID.String()) == nil {
		t.Error("Bob apunta por Alicia")
	}
	if err := apuntar("alice", vivo.ID.String()); err != nil {
		t.Errorf("lo capturado no se puede apuntar: %v", err)
	}
}

// Los trozos de una subida que nunca llegó a citarse se barren pasado el margen de
// gracia, liberando cuota y objeto. Los trozos ya citados (por un cliente anterior o
// por AppendPQVaultRecord con `blobs`), dentro del margen, con una copia activa, bajo
// retención legal, durante una fusión o referenciados por un fichero/captura NO se
// borran nunca.
func TestBarrerCifradosSinCitar(t *testing.T) {
	t.Parallel()
	h := pgtest.New(t, db.Migrations, db.MigrationsDir)
	st := store.New(h.Pool)
	b := nuevaBoveda(t, st, "acme", "alice", "A")
	subir := func(letra string, bytes int64, uncited bool) string {
		t.Helper()
		id := strings.Repeat(letra, 26)
		clave := "cipher/alice/" + id
		if err := st.ReservarSubida(b.ctx, clave, bytes, time.Now().Add(time.Minute), true); err != nil {
			t.Fatal(err)
		}
		if _, err := st.CreateCipherBlob(b.ctx, domain.CipherBlob{
			ID: id, Product: "drive", SizeBytes: bytes, SHA256: strings.Repeat("b", 64),
			OwnerSub: "alice", StorageKey: clave, Uncited: uncited,
		}); err != nil {
			t.Fatal(err)
		}
		return id
	}
	citadoPorRecord := subir("C", 30, true)
	huerfano := subir("D", 50, true)
	enEspera := subir("E", 70, true)
	// Cuota actual: 100 (b.trozos de nuevaBoveda, sin marca) + 30 + 50 + 70 = 250.

	// Citar atómicamente con AppendPQVaultRecord limpia sin_citar_desde.
	if _, err := st.AppendPQVaultRecord(store.WithPQVaultCitedBlobs(b.ctx, []string{citadoPorRecord}), "drive", b.id, "tx-cite", cuerpoPQ("cite")); err != nil {
		t.Fatal(err)
	}
	if got, err := st.CipherBlob(b.ctx, "drive", citadoPorRecord); err != nil || got.Uncited {
		t.Fatalf("el trozo citado sigue marcado como sin citar: %+v %v", got, err)
	}
	// Citar un trozo inexistente falla atómicamente sin publicar el registro.
	if _, err := st.AppendPQVaultRecord(store.WithPQVaultCitedBlobs(b.ctx, []string{strings.Repeat("Z", 26)}), "drive", b.id, "tx-missing", cuerpoPQ("missing")); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("citar un trozo ausente: %v; quiero ErrNotFound", err)
	}
	if _, err := st.FindPQVaultRecord(b.ctx, "drive", b.id, "tx-missing"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("la publicación fallida dejó el registro: %v", err)
	}

	var borradas []string
	var fallo error
	ronda := func(antesDe time.Time) store.ResultadoDeCifrados {
		t.Helper()
		borradas = nil
		r, err := st.BarrerCifradosSinCitar(t.Context(), antesDe, 1, nil, func(_ context.Context, org string, c store.CifradoBorrado) error {
			borradas = append(borradas, org+"/"+c.Blob.StorageKey)
			return fallo
		})
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	ya := time.Now().Add(time.Minute)

	// 1. Dentro del margen de gracia: no se barre nada.
	if r := ronda(time.Now().Add(-time.Minute)); r != (store.ResultadoDeCifrados{}) || len(borradas) != 0 {
		t.Fatalf("dentro del margen: %+v %v", r, borradas)
	}

	// 2. Con una copia activa en la bóveda: espera sin borrar nada.
	if _, err := st.ClaimPQVaultCopy(b.ctx, "drive", store.PQVaultCopyClaim{
		ID: strings.Repeat("c", 24), Holder: "dev", Kind: "matrix-copy", Epoch: uuid.NewString(), TTL: 5 * time.Minute,
	}); err != nil {
		t.Fatal(err)
	}
	if r := ronda(ya); r != (store.ResultadoDeCifrados{Esperando: 2}) || len(borradas) != 0 {
		t.Fatalf("con copia activa: %+v %v", r, borradas)
	}
	if _, err := st.ReleasePQVaultCopy(b.ctx, "drive", strings.Repeat("c", 24)); err != nil {
		t.Fatal(err)
	}

	// 3. Con retención legal activa: espera sin borrar nada.
	hold, err := st.CreateHold(b.ctx, domain.LegalHold{Subject: "alice", Case: "sin-citar", CreatedBy: "admin-1"})
	if err != nil {
		t.Fatal(err)
	}
	if r := ronda(ya); r != (store.ResultadoDeCifrados{Esperando: 2}) || len(borradas) != 0 {
		t.Fatalf("con retención legal: %+v %v", r, borradas)
	}
	if err := st.ReleaseHold(b.ctx, hold.ID, "admin-1"); err != nil {
		t.Fatal(err)
	}

	// 4. Libre: barre solo los dos huérfanos sin citar y libera sus 120 bytes de cuota;
	// los trozos legados (b.trozos) y el citado (citadoPorRecord) siguen intactos.
	if r := ronda(ya); r != (store.ResultadoDeCifrados{Borrados: 2}) ||
		!slices.Equal(borradas, []string{"acme/cipher/alice/" + huerfano, "acme/cipher/alice/" + enEspera}) {
		t.Fatalf("barrido libre: %+v %v", r, borradas)
	}
	if u := usado(b.ctx, t, st); u != 130 {
		t.Fatalf("usado=%d; quiero 130 (100 legados + 30 citado)", u)
	}
	for _, vivo := range append(slices.Clone(b.trozos), citadoPorRecord) {
		if _, err := st.CipherBlob(b.ctx, "drive", vivo); err != nil {
			t.Fatalf("el barrido borró un trozo vivo %s: %v", vivo, err)
		}
	}
	for _, ido := range []string{huerfano, enEspera} {
		if _, err := st.CipherBlob(b.ctx, "drive", ido); !errors.Is(err, domain.ErrNotFound) {
			t.Fatalf("el trozo huérfano %s sigue visible: %v", ido, err)
		}
	}

	// 5. Durante una fusión en curso: espera sin borrar nada.
	enFusion := subir("F", 20, true)
	if err := h.Pool.InMergeTx(t.Context(), func(tx pgx.Tx) error {
		return pg.TransitionScopeAdmission(t.Context(), tx, uuid.New(), "acme", "acme-sl", "close")
	}); err != nil {
		t.Fatal(err)
	}
	if r := ronda(ya); r != (store.ResultadoDeCifrados{Esperando: 1}) || len(borradas) != 0 {
		t.Fatalf("durante fusión: %+v %v", r, borradas)
	}
	if _, err := st.CipherBlob(b.ctx, "drive", enFusion); err != nil {
		t.Fatalf("el barrido tocó un trozo durante fusión: %v", err)
	}
}
