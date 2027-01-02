// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pqvault

import (
	"context"
	"encoding/base32"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/filesdk"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/pqvaulttest"
)

var (
	ambitoFicheros = storage.Scope{Tenant: "acme", Subject: "persona-1", Product: "drive"}
	eliminado      = json.RawMessage(`{"kind":"prueba"}`)
)

type bancoBorrado struct {
	t     *testing.T
	fake  *pqvaulttest.Fake
	vault *Vault
	cfg   Config
	n     int
}

func nuevoBancoBorrado(t *testing.T) *bancoBorrado {
	t.Helper()
	fake, cfg := newFake(t, ambitoFicheros)
	fake.Blobs.Data = map[string][]byte{}
	b := &bancoBorrado{t: t, fake: fake, cfg: cfg}
	b.vault = b.otra()
	return b
}

// otra abre la misma bóveda en otro dispositivo.
func (b *bancoBorrado) otra() *Vault {
	b.t.Helper()
	vault, err := Open(b.t.Context(), withKey(b.cfg, unlockKey(1)))
	if err != nil {
		b.t.Fatal(err)
	}
	b.t.Cleanup(vault.Close)
	return vault
}

func (b *bancoBorrado) registro(vault *Vault, object, revision, role string, payload []byte) storage.Reference {
	b.t.Helper()
	b.n++
	r := record(ambitoFicheros, object, revision, payload)
	r.Role = role
	ref, err := vault.Put(b.t.Context(), fmt.Sprintf("tx_%d", b.n), r)
	if err != nil {
		b.t.Fatal(err)
	}
	return ref
}

// publica guarda una revisión con ese contenido y la da por buena.
func (b *bancoBorrado) publica(vault *Vault, object, revision, state string, content *storage.ContentPointer, parents ...storage.Reference) storage.ObjectVersion {
	b.t.Helper()
	b.n++
	commit := storage.ObjectCommit{Kind: storage.ObjectKind, State: state, Metadata: []byte(`{}`), Content: content, Parents: parents}
	version, err := vault.PutStorageObjectWithFiles(b.t.Context(), vault.PublicationTarget(), fmt.Sprintf("tx_%d", b.n), object, revision, commit,
		func(context.Context, string, storage.ContentPointer) error { return nil })
	if err != nil {
		b.t.Fatal(err)
	}
	return version
}

func (b *bancoBorrado) documento(object, revision string, tamano int, parents ...storage.Reference) storage.ObjectVersion {
	b.t.Helper()
	ref := b.registro(b.vault, object, revision, "content", fmt.Appendf(nil, `{"n":%q}`, strings.Repeat("x", tamano)))
	return b.publica(b.vault, object, revision+"_i", "live", &storage.ContentPointer{Kind: "record", RevisionID: revision, Reference: ref}, parents...)
}

// fichero guarda un manifiesto de `trozos` bloques, con sus páginas, sin pasar por la red
// de bloques: los trozos son de mentira y solo importa cuáles quedan.
func (b *bancoBorrado) fichero(object, revision string, trozos int, parents ...storage.Reference) storage.ObjectVersion {
	b.t.Helper()
	size := int64(trozos) * storage.MaxCipherBlockBytes
	request := storage.FileRequest{ObjectID: object, RevisionID: revision, SizeBytes: size, Metadata: []byte(`{}`)}
	var pagina func(level, index int) filesdk.Page
	pagina = func(level, index int) filesdk.Page {
		page := filesdk.Page{Kind: filesdk.PageKind, Level: level, Index: index}
		paso := filesdk.PageSpan(level) / filesdk.Fanout
		for i := index * filesdk.PageSpan(level); i < min((index+1)*filesdk.PageSpan(level), trozos); i += paso {
			if level > 0 {
				hija, err := json.Marshal(pagina(level-1, i/paso))
				if err != nil {
					b.t.Fatal(err)
				}
				ref := b.registro(b.vault, object, revision, "manifest", hija)
				page.Nodes = append(page.Nodes, filesdk.Link{Event: &ref})
				continue
			}
			id := base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(fmt.Appendf(nil, "%-20.20s", fmt.Sprintf("%s%s%d", object, revision, i)))
			b.fake.Blobs.Data[id] = []byte("cifrado")
			receipt := storage.BlobReceipt{ID: id, Product: "drive", SizeBytes: 7, SHA256: strings.Repeat("a", 64)}
			page.Nodes = append(page.Nodes, filesdk.Link{Block: &filesdk.Descriptor{Blob: receipt, PlainSHA256: strings.Repeat("b", 64)}})
		}
		return page
	}
	raw, err := json.Marshal(filesdk.Manifest{Kind: filesdk.ManifestKind, Request: request, SHA256: strings.Repeat("c", 64), Root: pagina(filesdk.RootLevel(trozos), 0)})
	if err != nil {
		b.t.Fatal(err)
	}
	ref := b.registro(b.vault, object, revision, "manifest", raw)
	return b.publica(b.vault, object, revision+"_i", "live", &storage.ContentPointer{Kind: "file", RevisionID: revision, Reference: ref}, parents...)
}

func (b *bancoBorrado) leer(vault *Vault) (int64, storage.AtomicCatalogSnapshot) {
	b.t.Helper()
	version, err := vault.Version(b.t.Context())
	if err != nil {
		b.t.Fatal(err)
	}
	return version, b.catalogo(vault)
}

func (b *bancoBorrado) catalogo(vault *Vault) storage.AtomicCatalogSnapshot {
	b.t.Helper()
	catalogo, err := storage.LoadAtomicCatalog(b.t.Context(), vault, ambitoFicheros)
	if err != nil {
		b.t.Fatal("el catálogo no abre:", err)
	}
	return catalogo
}

func (b *bancoBorrado) borra(objetos ...string) error {
	b.t.Helper()
	version, catalogo := b.leer(b.vault)
	pedidos := make([]EraseObject, len(objetos))
	for i, objeto := range objetos {
		pedidos[i] = EraseObject{ObjectID: objeto, Metadata: eliminado}
	}
	return b.vault.EraseObjects(b.t.Context(), version, catalogo, pedidos)
}

// Se va el contenido de TODAS las revisiones —registros, los fragmentos de los grandes,
// manifiestos, páginas y trozos— y no se va ni un índice: otro dispositivo sin nada en
// memoria abre la historia completa.
func TestEraseObjectsBorraTodoElContenidoYNingunIndice(t *testing.T) {
	t.Parallel()
	b := nuevoBancoBorrado(t)
	b.documento("nota", "n1", 10)
	antes := b.fake.RecordCount()
	v1 := b.fichero("cuerpo", "c1", 20)
	b.fichero("cuerpo", "c2", 1, v1.Reference)
	d1 := b.documento("ficha", "f1", 29<<10) // No cabe en un sobre: va en fragmentos.
	b.documento("ficha", "f2", 10, d1.Reference)
	if añadidos := b.fake.RecordCount() - antes; añadidos < 12 {
		t.Fatalf("el banco no tiene páginas ni fragmentos: %d registros", añadidos)
	}
	if err := b.borra("ficha", "cuerpo"); err != nil {
		t.Fatal(err)
	}
	if len(b.fake.Blobs.Data) != 0 {
		t.Fatalf("quedan %d trozos", len(b.fake.Blobs.Data))
	}
	// La nota (contenido e índice), los cuatro índices de antes y los dos nuevos.
	if got := b.fake.RecordCount(); got != antes+4+2 {
		t.Fatalf("quedan %d registros y tenían que quedar %d", got, antes+6)
	}
	for nombre, vault := range map[string]*Vault{"el que borró": b.vault, "otro dispositivo": b.otra()} {
		catalogo := b.catalogo(vault)
		if len(catalogo.History) != 7 || len(catalogo.Heads) != 3 {
			t.Fatalf("%s: %d revisiones y %d cabezas", nombre, len(catalogo.History), len(catalogo.Heads))
		}
		for _, cabeza := range catalogo.Heads {
			if quiere := map[bool]string{true: "live", false: "deleted"}[cabeza.ObjectID == "nota"]; cabeza.Commit.State != quiere {
				t.Errorf("%s: %s quedó %s", nombre, cabeza.ObjectID, cabeza.Commit.State)
			}
		}
	}
	// Y el dispositivo que lo borró tampoco lo conserva en memoria.
	if _, err := b.vault.Read(t.Context(), d1.Commit.Content.Reference); !notStored(err) {
		t.Fatal("el contenido borrado se sigue sirviendo de memoria:", err)
	}
}

// Un commit de índice no se puede borrar ni aunque el catálogo que llega diga que es el
// contenido de algo, y tampoco el contenido de un objeto que se queda.
func TestEraseObjectsNoAceptaUnIndice(t *testing.T) {
	t.Parallel()
	b := nuevoBancoBorrado(t)
	nota := b.documento("nota", "n1", 10)
	otra := b.documento("otra", "o1", 10)
	for nombre, ref := range map[string]storage.Reference{"su propio índice": nota.Reference, "el índice de otro": otra.Reference, "el contenido de otro": otra.Commit.Content.Reference} {
		version, catalogo := b.leer(b.vault)
		for i, revision := range catalogo.History {
			if revision.ObjectID == "nota" {
				catalogo.History[i].Commit.Content = &storage.ContentPointer{Kind: "record", RevisionID: "n1", Reference: ref}
			}
		}
		if err := b.vault.EraseObjects(t.Context(), version, catalogo, []EraseObject{{ObjectID: "nota", Metadata: eliminado}}); !errors.Is(err, storage.ErrRecord) {
			t.Errorf("%s: %v", nombre, err)
		}
	}
	// La última puerta, sin contar con lo que diga cada registro al abrirse.
	kept := b.vault.keptRecords(b.catalogo(b.vault))
	if !kept[nota.Reference.EventID] || !kept[otra.Reference.EventID] || kept[nota.Commit.Content.Reference.EventID] {
		t.Fatalf("lo que no se borra nunca no son los índices: %v", kept)
	}
	version, catalogo := b.leer(b.vault)
	for nombre, objetos := range map[string][]EraseObject{
		"ninguno": nil, "uno que no está": {{ObjectID: "nadie", Metadata: eliminado}},
		"repetido":              {{ObjectID: "nota", Metadata: eliminado}, {ObjectID: "nota", Metadata: eliminado}},
		"sin metadatos válidos": {{ObjectID: "nota", Metadata: json.RawMessage(`{`)}},
	} {
		if err := b.vault.EraseObjects(t.Context(), version, catalogo, objetos); !errors.Is(err, storage.ErrRecord) {
			t.Errorf("%s: %v", nombre, err)
		}
	}
	if len(b.fake.Erases) != 0 || b.fake.RecordCount() != 4 {
		t.Fatalf("se pidió borrar algo: %d peticiones, %d registros", len(b.fake.Erases), b.fake.RecordCount())
	}
}

func TestEraseObjectsSiLaBovedaCambioNoBorraNada(t *testing.T) {
	t.Parallel()
	b := nuevoBancoBorrado(t)
	b.fichero("cuerpo", "c1", 1)
	otro := b.otra()
	b.fake.BeforeErase = func(*pqvaulttest.Fake) {}
	version, catalogo := b.leer(b.vault)
	b.registro(otro, "nota", "n1", "content", []byte(`{}`))
	pedido := []EraseObject{{ObjectID: "cuerpo", Metadata: eliminado}}
	if err := b.vault.EraseObjects(t.Context(), version, catalogo, pedido); !errors.Is(err, ErrChanged) {
		t.Fatal(err)
	}
	b.fake.NoErase = true
	version, catalogo = b.leer(b.vault)
	if err := b.vault.EraseObjects(t.Context(), version, catalogo, pedido); !errors.Is(err, api.ErrPQVaultEraseUnavailable) {
		t.Fatal(err)
	}
	if len(b.fake.Blobs.Data) != 1 || b.fake.RecordCount() != 3 {
		t.Fatal("se borró algo")
	}
}

// Lo que ya estaba marcado como eliminado (el correo de antes) pierde su contenido sin
// publicar otro commit, y repetirlo no pide nada.
func TestEraseObjectsDeLoYaMarcadoComoEliminado(t *testing.T) {
	t.Parallel()
	b := nuevoBancoBorrado(t)
	nota := b.documento("nota", "n1", 10)
	b.publica(b.vault, "nota", "n2", "deleted", nil, nota.Reference)
	for range 2 {
		if err := b.borra("nota"); err != nil {
			t.Fatal(err)
		}
	}
	if len(b.fake.Erases) != 1 || len(b.fake.Erases[0].Commits) != 0 || b.fake.RecordCount() != 2 {
		t.Fatalf("%d peticiones y %d registros", len(b.fake.Erases), b.fake.RecordCount())
	}
	if ok, err := b.vault.RecordStored(t.Context(), nota.Commit.Content.Reference); ok || err != nil {
		t.Fatal("RecordStored", ok, err)
	}
	if ok, err := b.vault.RecordStored(t.Context(), nota.Reference); !ok || err != nil {
		t.Fatal("RecordStored del índice", ok, err)
	}
}

// Republish deja escrito que de lo ya marcado como eliminado no queda contenido.
func TestEraseObjectsVuelveAPublicarLoYaMarcado(t *testing.T) {
	t.Parallel()
	b := nuevoBancoBorrado(t)
	nota := b.documento("nota", "n1", 10)
	b.publica(b.vault, "nota", "n2_index", "deleted", nil, nota.Reference)
	version, catalogo := b.leer(b.vault)
	if err := b.vault.EraseObjects(t.Context(), version, catalogo, []EraseObject{{ObjectID: "nota", Metadata: eliminado, Republish: true}}); err != nil {
		t.Fatal(err)
	}
	cabezas := b.catalogo(b.otra()).Heads
	if len(cabezas) != 1 || cabezas[0].Commit.State != "deleted" || cabezas[0].RevisionID == "n2_index" {
		t.Fatalf("no se publicó encima: %+v", cabezas)
	}
	if ok, err := b.vault.RecordStored(t.Context(), nota.Commit.Content.Reference); ok || err != nil {
		t.Fatal("RecordStored", ok, err)
	}
}

// Superseded se lleva las versiones viejas de algo que sigue vivo, y nada de la actual.
func TestEraseObjectsSoloLasVersionesAnteriores(t *testing.T) {
	t.Parallel()
	b := nuevoBancoBorrado(t)
	v1 := b.documento("plantillas", "p1", 10)
	v2 := b.documento("plantillas", "p2", 10, v1.Reference)
	// La actual vuelve a usar el contenido de la segunda: ese se queda.
	v3 := b.publica(b.vault, "plantillas", "p3_i", "live", v2.Commit.Content, v2.Reference)
	otra := b.documento("otra", "o1", 10)
	version, catalogo := b.leer(b.vault)
	pedido := []EraseObject{{ObjectID: "plantillas", Superseded: true}}
	if err := b.vault.EraseObjects(t.Context(), version, catalogo, pedido); err != nil {
		t.Fatal(err)
	}
	for nombre, caso := range map[string]struct {
		ref   storage.Reference
		queda bool
	}{"la vieja": {v1.Commit.Content.Reference, false}, "la actual": {v3.Commit.Content.Reference, true}, "la de otro": {otra.Commit.Content.Reference, true}} {
		if ok, err := b.vault.RecordStored(t.Context(), caso.ref); ok != caso.queda || err != nil {
			t.Errorf("%s: %v %v", nombre, ok, err)
		}
	}
	if len(b.fake.Erases) != 1 || len(b.fake.Erases[0].Commits) != 0 {
		t.Fatalf("no tenía que publicar nada: %+v", b.fake.Erases)
	}
	// Con dos cabezas, eliminado, o pidiendo a la vez lo del objeto entero: nada.
	b.documento("plantillas", "p4", 10, v1.Reference)
	b.publica(b.vault, "otra", "o2", "deleted", nil, otra.Reference)
	version, catalogo = b.leer(b.vault)
	for _, objeto := range []EraseObject{{ObjectID: "plantillas", Superseded: true}, {ObjectID: "otra", Superseded: true}, {ObjectID: "otra", Superseded: true, Metadata: eliminado}} {
		if err := b.vault.EraseObjects(t.Context(), version, catalogo, []EraseObject{objeto}); !errors.Is(err, storage.ErrRecord) {
			t.Errorf("%+v: %v", objeto, err)
		}
	}
	if len(b.fake.Erases) != 1 {
		t.Fatal("se pidió borrar algo")
	}
}

// Lo que el historial entero ya no trae no se pide uno a uno al servidor.
func TestEraseObjectsNoPreguntaPorLoQueYaNoEsta(t *testing.T) {
	t.Parallel()
	b := nuevoBancoBorrado(t)
	nota := b.documento("nota", "n1", 10)
	otro := b.otra()
	b.catalogo(otro)
	if gone := otro.espejo.ausentes(map[string]bool{nota.Commit.Content.Reference.EventID: true, "inventado": true}); len(gone) != 1 || !gone["inventado"] {
		t.Fatal("con el historial entero:", gone)
	}
	if gone := b.vault.espejo.ausentes(map[string]bool{"inventado": true}); gone != nil {
		t.Fatal("sin haber recorrido el historial no se sabe:", gone)
	}
	if err := b.borra("nota"); err != nil {
		t.Fatal(err)
	}
	// Un dispositivo nuevo: el contenido ya no está y no lo pide.
	nuevo := b.otra()
	version, catalogo := b.leer(nuevo)
	b.fake.Lecturas = 0
	if err := nuevo.EraseObjects(t.Context(), version, catalogo, []EraseObject{{ObjectID: "nota", Metadata: eliminado}}); err != nil {
		t.Fatal(err)
	}
	if b.fake.Lecturas != 0 {
		t.Fatalf("pidió %d registros que ya no están", b.fake.Lecturas)
	}
}

func TestEraseBatchesCabenEnLosTopes(t *testing.T) {
	t.Parallel()
	muchos := func(n int) []string { return slices.Repeat([]string{"x"}, n) }
	commit := &api.PQVaultEraseCommit{TransactionID: "t"}
	piezas := slices.Repeat([]erasePiece{{commit: commit, records: muchos(1)}}, api.MaxPQVaultEraseCommits+1)
	piezas = append(piezas,
		erasePiece{commit: commit, records: muchos(3), blobs: muchos(api.MaxPQVaultEraseBlobs)},
		erasePiece{commit: commit, records: muchos(9), blobs: muchos(2*api.MaxPQVaultEraseBlobs + 5)},
		erasePiece{commit: commit, records: muchos(1)})
	var commits, records, blobs int
	for i, tanda := range eraseBatches(piezas) {
		if len(tanda.Commits) > api.MaxPQVaultEraseCommits || len(tanda.Records) > api.MaxPQVaultEraseRecords || len(tanda.Blobs) > api.MaxPQVaultEraseBlobs {
			t.Fatalf("la tanda %d no cabe", i)
		}
		if tanda.rest && len(tanda.Commits)+len(tanda.Records) != 0 {
			t.Fatalf("la tanda %d mezcla un resto con otro objeto", i)
		}
		commits, records, blobs = commits+len(tanda.Commits), records+len(tanda.Records), blobs+len(tanda.Blobs)
	}
	if commits != len(piezas) || records != api.MaxPQVaultEraseCommits+1+3+9+1 || blobs != 3*api.MaxPQVaultEraseBlobs+5 {
		t.Fatalf("se perdió algo al partir: %d commits, %d registros, %d trozos", commits, records, blobs)
	}
}

// Un resto que choca con otra publicación se vuelve a mandar: su objeto ya está eliminado
// y sin él esos trozos no se sabrían nunca.
func TestEraseBatchRepiteElResto(t *testing.T) {
	t.Parallel()
	b := nuevoBancoBorrado(t)
	b.fichero("cuerpo", "c1", 1)
	version, _ := b.leer(b.vault)
	id := ""
	for id = range b.fake.Blobs.Data {
	}
	b.registro(b.otra(), "nota", "n1", "content", []byte(`{}`))
	tanda := eraseRequest{rest: true}
	tanda.Blobs = []string{id}
	if _, err := b.vault.eraseBatch(t.Context(), version, tanda); err != nil || len(b.fake.Blobs.Data) != 0 {
		t.Fatal("el resto no se borró:", err)
	}
}

func TestEraseObjectsAnotaSourceRetained(t *testing.T) {
	t.Parallel()
	b := nuevoBancoBorrado(t)
	b.documento("nota", "n1", 10)
	b.fake.SourceRetained = 2
	version, catalogo := b.leer(b.vault)
	var resumen storage.EraseSummary
	ctx := storage.WithEraseSummary(t.Context(), &resumen)
	err := b.vault.EraseObjects(ctx, version, catalogo, []EraseObject{{
		ObjectID: "nota",
		Metadata: eliminado,
		Source:   &storage.EraseSource{Kind: "file", ID: "f1"},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if resumen.SourceRetained() != 2 {
		t.Fatalf("SourceRetained() = %d; quiero 2", resumen.SourceRetained())
	}
}
