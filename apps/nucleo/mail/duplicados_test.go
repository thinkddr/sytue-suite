// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/fallo"
	"git.sytue.eu/sytue/one/apps/nucleo/offline"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

// LO QUE PUBLICA UN SEGUNDO IMPORTADOR. Dos importadores de la misma época a la vez
// (dos dispositivos, un navegador y la app nativa, o uno que esperó el cerrojo del otro
// con una foto vieja del catálogo) publican el mismo archivo o la misma proyección
// cada uno con su revisión: dos cabezas del mismo objeto. Estas pruebas dejan el
// catálogo exactamente así, publicando otra vez lo que ya hay con una revisión nueva.

// cabezaDe es la única cabeza del documento typ/id.
func (f *importFixture) cabezaDe(t *testing.T, typ, id string) storage.ObjectVersion {
	t.Helper()
	snapshot, err := storage.LoadAtomicCatalog(t.Context(), f.crypto, testScope)
	if err != nil {
		t.Fatal(err)
	}
	versions := heads(snapshot, objectID(typ, id))
	if len(versions) != 1 {
		t.Fatalf("%s/%s tiene %d cabezas: la prueba no prueba nada", typ, id, len(versions))
	}
	return versions[0]
}

// cabezas cuenta las cabezas del documento typ/id.
func (f *importFixture) cabezas(t *testing.T, typ, id string) int {
	t.Helper()
	snapshot, err := storage.LoadAtomicCatalog(t.Context(), f.crypto, testScope)
	if err != nil {
		t.Fatal(err)
	}
	return len(heads(snapshot, objectID(typ, id)))
}

// otroPublica publica otra vez el documento de version, con una revisión propia y sin
// padres, como el importador que no vio la de antes. Con payload, ese contenido;
// sin él, el mismo. Devuelve la referencia de la cabeza nueva.
func (f *importFixture) otroPublica(t *testing.T, version storage.ObjectVersion, payload []byte) storage.Reference {
	t.Helper()
	c := f.crypto
	revision := "otro" + strconv.Itoa(len(c.records)+len(c.files))
	commit := storage.ObjectCommit{Kind: storage.ObjectKind, State: "live", Metadata: version.Commit.Metadata}
	pointer := version.Commit.Content
	switch pointer.Kind {
	case "record":
		if payload == nil {
			payload = c.records[pointer.Reference].Payload
		}
		content, err := c.PutStorageRecordAt(t.Context(), c.binding.Target, revision+"_content", storage.Record{Version: 1, Scope: testScope, ObjectID: version.ObjectID, RevisionID: revision, Role: "content", Payload: payload})
		if err != nil {
			t.Fatal(err)
		}
		commit.Content = &storage.ContentPointer{Kind: "record", RevisionID: revision, Reference: content}
	case "file":
		original := c.files[pointer.Reference]
		data := original.data
		if payload != nil {
			data = payload
		}
		request := original.request
		request.RevisionID = revision
		request.SizeBytes = int64(len(data))
		ref := storage.Reference{RoomID: c.binding.Target.RoomID, EventID: "$file-" + revision}
		c.files[ref] = fileFixture{request: request, data: append([]byte(nil), data...)}
		commit.Content = &storage.ContentPointer{Kind: "file", RevisionID: revision, Reference: ref}
	default:
		t.Fatal("contenido desconocido", pointer.Kind)
	}
	// No cuenta como escritura de la importación: perderIndiceEn sigue donde estaba.
	indices, perder := c.indices, c.perderIndiceEn
	c.perderIndiceEn = 0
	index, err := c.PutStorageObjectAt(t.Context(), c.binding.Target, revision+"_index", version.ObjectID, revision+"_index", commit)
	c.indices, c.perderIndiceEn = indices, perder
	if err != nil {
		t.Fatal(err)
	}
	return index.Reference
}

func (f *importFixture) buzonDeLaFuente(t *testing.T) {
	t.Helper()
	messages, _, err := f.repo.Messages(t.Context(), "inbox", "", 50)
	if err != nil || len(messages) != 1 || messages[0].ID != "live" {
		t.Fatalf("el buzón no es el de la fuente: %v %v (motivo %q)", messages, err, fallo.Motivo(err))
	}
	snapshot, err := storage.LoadAtomicCatalog(t.Context(), f.crypto, testScope)
	if err != nil {
		t.Fatal(err)
	}
	vistas := map[string]bool{}
	for _, head := range snapshot.Heads {
		if vistas[head.ObjectID] {
			t.Fatal("queda un objeto con dos cabezas", head.ObjectID)
		}
		vistas[head.ObjectID] = true
	}
}

// El primer código de producción (v4.0.12): la proyección de una fila que este diario
// aún no había apuntado ya tenía dos cabezas, y la importación se paraba en
// `proyecciones.contenido.conflicto` en cada apertura. Vista en rojo sin unirDuplicados.
func TestImportarConUnaProyeccionPublicadaDosVecesTermina(t *testing.T) {
	t.Parallel()
	for _, corte := range []int{13, 14, 15} {
		t.Run(strconv.Itoa(corte), func(t *testing.T) {
			f := setupImport(t)
			f.crypto.perderIndiceEn = corte // cortada en las proyecciones, la última sin acuse
			if err := f.repo.ImportRetainedSource(t.Context(), f.source); err == nil {
				t.Fatal("la importación cortada terminó")
			}
			// La proyección que se quedó sin acuse, publicada otra vez por otro.
			snapshot, err := storage.LoadAtomicCatalog(t.Context(), f.crypto, testScope)
			if err != nil {
				t.Fatal(err)
			}
			var ultima storage.ObjectVersion
			for _, head := range snapshot.Heads {
				h, err := decodeHeader(head)
				if err != nil {
					t.Fatal(err)
				}
				if h.Type != "source" && h.Type != "mime" && (ultima.Reference.EventID == "" || len(head.Reference.EventID) > len(ultima.Reference.EventID) || len(head.Reference.EventID) == len(ultima.Reference.EventID) && head.Reference.EventID > ultima.Reference.EventID) {
					ultima = head
				}
			}
			if ultima.Reference.EventID == "" {
				t.Fatal("no hay ninguna proyección publicada: la prueba no prueba nada")
			}
			f.otroPublica(t, ultima, nil)
			if err := f.reopen(t).ImportRetainedSource(t.Context(), f.source); err != nil {
				t.Fatalf("no se retomó: %v (motivo %q)", err, fallo.Motivo(err))
			}
			f.buzonDeLaFuente(t)
		})
	}
}

// El segundo código de producción (v4.0.12): con todas las proyecciones ya apuntadas
// en el diario, una cabeza de más —de una proyección o de un archivo— dejaba la
// importación en `cabezas.conflicto` para siempre. Vista en rojo sin unirDuplicados.
func TestImportarConCabezasDeMasDeOtroImportadorTermina(t *testing.T) {
	t.Parallel()
	casos := []struct{ nombre, typ, id string }{
		{"proyeccion", "mailbox", "inbox"},
		{"mensaje", "message", "live"},
		{"archivo_de_fila", "source", "mailbox\x00inbox"},
		{"archivo_mime", "mime", "live"},
	}
	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			f := setupImport(t)
			// Cortada en la última escritura, la del recibo: todo lo demás está
			// publicado y apuntado.
			f.crypto.perderIndiceEn = 16
			err := f.repo.ImportRetainedSource(t.Context(), f.source)
			if err == nil {
				t.Skip("el recibo no es la escritura 16: ajustar el corte")
			}
			typ, id := caso.typ, caso.id
			if strings.Contains(id, "\x00") {
				parts := strings.SplitN(id, "\x00", 2)
				typ, id = sourceArchive(storage.StreamSourceRow{Kind: parts[0], ID: parts[1]})
			} else if typ == "mime" {
				typ, id = sourceArchive(storage.StreamSourceRow{Kind: "mime_message", ID: id})
			}
			f.otroPublica(t, f.cabezaDe(t, typ, id), nil)
			if f.cabezas(t, typ, id) != 2 {
				t.Fatal("no quedaron dos cabezas")
			}
			if err := f.reopen(t).ImportRetainedSource(t.Context(), f.source); err != nil {
				t.Fatalf("no se retomó: %v (motivo %q)", err, fallo.Motivo(err))
			}
			f.buzonDeLaFuente(t)
			// Y en otro dispositivo, que valida el recibo entero, también abre.
			if err := f.conOtroDiario(t).ImportRetainedSource(t.Context(), f.source); err != nil {
				t.Fatalf("otro dispositivo no abrió: %v (motivo %q)", err, fallo.Motivo(err))
			}
			f.buzonDeLaFuente(t)
		})
	}
}

// Cada importador sube su propio archivo de cada original. Si los dos publicaron el
// del mismo mensaje y cada uno su proyección, las proyecciones no son idénticas: cada
// una apunta a su archivo. Son la misma, y la importación termina con una sola.
func TestImportarConLaProyeccionYElArchivoDeOtroImportadorTermina(t *testing.T) {
	t.Parallel()
	f := setupImport(t)
	f.crypto.perderIndiceEn = 16
	if err := f.repo.ImportRetainedSource(t.Context(), f.source); err == nil {
		t.Skip("el recibo no es la escritura 16: ajustar el corte")
	}
	typ, id := sourceArchive(storage.StreamSourceRow{Kind: "mime_message", ID: "live"})
	otroArchivo := f.otroPublica(t, f.cabezaDe(t, typ, id), nil)
	mensaje := f.cabezaDe(t, "message", "live")
	var doc MessageDocument
	if err := json.Unmarshal(f.crypto.records[mensaje.Commit.Content.Reference].Payload, &doc); err != nil {
		t.Fatal(err)
	}
	doc.MIME = otroArchivo
	conOtroArchivo, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	f.otroPublica(t, mensaje, conOtroArchivo)
	if err := f.reopen(t).ImportRetainedSource(t.Context(), f.source); err != nil {
		t.Fatalf("no se retomó: %v (motivo %q)", err, fallo.Motivo(err))
	}
	f.buzonDeLaFuente(t)
	raw, err := f.repo.Raw(t.Context(), "live")
	if err != nil {
		t.Fatalf("el original no se lee: %v", err)
	}
	_ = raw.Close()
	if err := f.conOtroDiario(t).ImportRetainedSource(t.Context(), f.source); err != nil {
		t.Fatalf("otro dispositivo no abrió: %v (motivo %q)", err, fallo.Motivo(err))
	}
	f.buzonDeLaFuente(t)
}

// Lo que NO es la misma publicación sigue siendo conflicto, y el motivo dice cuál:
// la importación nunca se mezcla con datos de otro ni elige entre dos versiones.
func TestImportarConOtroContenidoSigueSiendoConflicto(t *testing.T) {
	t.Parallel()
	casos := []struct {
		nombre, typ, id string
		payload         string
		motivo          string
	}{
		{"proyeccion_distinta", "mailbox", "inbox", `{"id":"inbox","name":"Otra","role":"inbox"}`, "proyecciones.contenido.cabezas_varias"},
		{"mensaje_con_otro_sobre", "message", "live", "", "proyecciones.contenido.cabezas_varias"},
		{"archivo_con_otros_bytes", "mime", "live", "ORIGINAL", "archivos.archivo_doble"},
	}
	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			f := setupImport(t)
			f.crypto.perderIndiceEn = 16
			if err := f.repo.ImportRetainedSource(t.Context(), f.source); err == nil {
				t.Skip("el recibo no es la escritura 16: ajustar el corte")
			}
			typ, id := caso.typ, caso.id
			if typ == "mime" {
				typ, id = sourceArchive(storage.StreamSourceRow{Kind: "mime_message", ID: id})
			}
			version := f.cabezaDe(t, typ, id)
			payload := []byte(caso.payload)
			if caso.nombre == "mensaje_con_otro_sobre" {
				var doc MessageDocument
				if err := json.Unmarshal(f.crypto.records[version.Commit.Content.Reference].Payload, &doc); err != nil {
					t.Fatal(err)
				}
				doc.Envelope = []byte(strings.Replace(string(doc.Envelope), "Private subject", "Otro asunto", 1))
				var err error
				if payload, err = json.Marshal(doc); err != nil {
					t.Fatal(err)
				}
			}
			f.otroPublica(t, version, payload)
			err := f.reopen(t).ImportRetainedSource(t.Context(), f.source)
			if !errors.Is(err, ErrConflict) {
				t.Fatalf("unió o adoptó lo que no es suyo: %v (motivo %q)", err, fallo.Motivo(err))
			}
			if got := fallo.Motivo(err); !strings.HasPrefix(got, caso.motivo) {
				t.Fatalf("motivo = %q, quería %s…", got, caso.motivo)
			}
			if f.cabezas(t, typ, id) != 2 {
				t.Fatal("tocó las cabezas de un conflicto de verdad")
			}
		})
	}
}

// Un importador que se quedó atrás publica lo suyo cuando otro ya terminó: el buzón
// en uso con un documento de dos cabezas, y cada listado era un conflicto. Al abrir
// se unen. Vista en rojo sin unirDuplicados en Initialize.
func TestAbrirUneLoQueUnImportadorAtrasadoPublicoDespues(t *testing.T) {
	t.Parallel()
	f := setupImport(t)
	if err := f.repo.ImportRetainedSource(t.Context(), f.source); err != nil {
		t.Fatal(err)
	}
	f.buzonDeLaFuente(t)
	f.otroPublica(t, f.cabezaDe(t, "message", "live"), nil)
	f.otroPublica(t, f.cabezaDe(t, "mailbox", "inbox"), nil)
	if err := f.reopen(t).ImportRetainedSource(t.Context(), f.source); err != nil {
		t.Fatalf("no abrió: %v (motivo %q)", err, fallo.Motivo(err))
	}
	f.buzonDeLaFuente(t)
	// Y lo que se cambió de verdad en otro dispositivo también queda en una sola versión, con
	// ese cambio (a_la_vez.go).
	f.otroPublica(t, f.cabezaDe(t, "mailbox", "inbox"), []byte(`{"id":"inbox","name":"Otra","role":"inbox"}`))
	repo := f.reopen(t)
	if err := repo.ImportRetainedSource(t.Context(), f.source); err != nil {
		t.Fatalf("abrir no debe fallar por un conflicto de edición: %v", err)
	}
	if _, err := repo.Mailboxes(t.Context()); err != nil {
		t.Fatal(err)
	}
	if f.cabezas(t, "mailbox", "inbox") != 1 {
		t.Fatal("dejó dos versiones distintas de un buzón, y así no se lista")
	}
}

// Unir es determinista: quien repite la unión publica exactamente lo mismo y no
// vuelve a bifurcar (dos dispositivos reparando a la vez).
func TestUnirDosVecesPublicaLoMismo(t *testing.T) {
	t.Parallel()
	f := setupImport(t)
	if err := f.repo.ImportRetainedSource(t.Context(), f.source); err != nil {
		t.Fatal(err)
	}
	version := f.cabezaDe(t, "mailbox", "inbox")
	f.otroPublica(t, version, nil)
	snapshot, err := storage.LoadAtomicCatalog(t.Context(), f.crypto, testScope)
	if err != nil {
		t.Fatal(err)
	}
	versions := heads(snapshot, version.ObjectID)
	antes := len(f.crypto.records)
	for range 2 {
		// Las dos veces con la misma foto, de antes de unir: como dos dispositivos.
		if err := f.repo.unirCabezas(t.Context(), snapshot.Binding.Target, versions, union{}); err != nil {
			t.Fatal(err)
		}
	}
	if len(f.crypto.records) != antes+1 {
		t.Fatalf("la segunda unión publicó %d registros más", len(f.crypto.records)-antes-1)
	}
	if f.cabezas(t, "mailbox", "inbox") != 1 {
		t.Fatal("no quedó una sola cabeza")
	}
}

// espiaDelCerrojo mira, cada vez que la importación lee el catálogo, si el cerrojo
// de la importación está cogido: lo intenta coger desde otro diario abierto sobre los
// mismos ficheros (otra app de la suite) y, si no puede, es que lo está.
type espiaDelCerrojo struct {
	*cryptoFixture
	t       *testing.T
	otro    *offline.Store
	publico bool
	// leidoConCerrojo: hubo una lectura del catálogo con el cerrojo cogido ANTES de
	// la primera publicación.
	leidoConCerrojo bool
}

func (e *espiaDelCerrojo) StorageObjectHistory(ctx context.Context, room, cursor string, limit int) (storage.ObjectPage, error) {
	if !e.publico && cursor == "" {
		probe, cancel := context.WithTimeout(ctx, 150*time.Millisecond)
		owner := testScope.Tenant + "\x00" + testScope.Subject + "\x00mail"
		err := e.otro.Exclusive(probe, owner, importNamespace, testEpoch, func() error { return nil })
		cancel()
		if err != nil {
			e.leidoConCerrojo = true
		}
	}
	return e.cryptoFixture.StorageObjectHistory(ctx, room, cursor, limit)
}

func (e *espiaDelCerrojo) PutStorageRecordAt(ctx context.Context, target storage.PublicationTarget, transaction string, record storage.Record) (storage.Reference, error) {
	e.publico = true
	return e.cryptoFixture.PutStorageRecordAt(ctx, target, transaction, record)
}

func (e *espiaDelCerrojo) PutStorageObjectAt(ctx context.Context, target storage.PublicationTarget, transaction, object, revision string, commit storage.ObjectCommit) (storage.ObjectVersion, error) {
	e.publico = true
	return e.cryptoFixture.PutStorageObjectAt(ctx, target, transaction, object, revision, commit)
}

// El catálogo con el que decide la importación se lee con su cerrojo ya cogido. Leído
// fuera, un segundo importador del mismo dispositivo esperaba el cerrojo con la foto
// de antes de que el primero publicara, y al entrar publicaba lo mismo otra vez: así
// nacían las dos cabezas. Vista en rojo con la lectura fuera del cerrojo.
func TestLaImportacionLeeElCatalogoConElCerrojoCogido(t *testing.T) {
	t.Parallel()
	f := setupImport(t)
	f.repo.Close()
	otro, err := offline.OpenWithSecrets(f.path, f.secrets)
	if err != nil {
		t.Fatal(err)
	}
	espia := &espiaDelCerrojo{cryptoFixture: f.crypto, t: t, otro: otro}
	journal, err := offline.OpenWithSecrets(f.path, f.secrets)
	if err != nil {
		t.Fatal(err)
	}
	cfg := f.cfg
	cfg.Journal = journal
	cfg.Crypto = espia
	repo, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(repo.Close)
	if err := repo.ImportRetainedSource(t.Context(), f.source); err != nil {
		t.Fatalf("no importó: %v (motivo %q)", err, fallo.Motivo(err))
	}
	if !espia.publico {
		t.Fatal("no publicó nada: la prueba no prueba nada")
	}
	if !espia.leidoConCerrojo {
		t.Fatal("la importación decidió con un catálogo leído sin su cerrojo")
	}
}
