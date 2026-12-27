// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pqvault

// El borrado definitivo en la bóveda (ADR 0086): el contenido de lo eliminado se va del
// servidor de verdad, no solo de la vista. Es código que destruye datos: ante la duda no
// se borra nada y se devuelve un error.
//
// Un commit de índice no se borra NUNCA: sin uno solo de ellos ningún cliente vuelve a
// abrir el catálogo (storage.CatalogHistory exige la historia completa), y el servidor no
// puede distinguirlos porque van cifrados. Por eso aquí no se reciben identificadores de
// registros: se reciben los OBJETOS que dejan de existir, y qué se borra sale del
// catálogo autenticado, se abre y se comprueba antes de pedir nada.
//
// Quien llama decide qué objetos: que estén en su papelera, que nada vivo use su
// contenido. Aquí no se sabe nada de ficheros, carpetas ni mensajes.

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"sync"

	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/filesdk"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/pqc"
)

// EraseObject, ErasePart y ErasePlan son los de storage: el núcleo de la web decide lo mismo
// sin llevar dentro el cliente del servidor (webport.Storage).
type (
	EraseObject = storage.EraseObject
	ErasePart   = storage.ErasePart
)

// ErasePlan es storage.ErasePlan.
func ErasePlan(catalog storage.AtomicCatalogSnapshot, objects []EraseObject) ([]ErasePart, error) {
	return storage.ErasePlan(catalog, objects)
}

// Version es la versión de la bóveda en el servidor. Se lee ANTES de cargar el catálogo
// con el que se decide qué borrar, y es la que se da a EraseObjects: si alguien publicó
// después de leerla, el servidor lo dice y no se borra nada.
func (v *Vault) Version(ctx context.Context) (int64, error) {
	if _, _, err := v.keys(); err != nil {
		return 0, err
	}
	state, err := v.server.PQVaultKeys(ctx, v.scope)
	if err != nil {
		return 0, err
	}
	if state.VaultID != v.vaultID {
		return 0, ErrIdentity
	}
	return state.Version, nil
}

// EraseObjects elimina del todo `objects`: borra del servidor los registros, fragmentos,
// manifiestos, páginas y trozos de todas sus revisiones y publica el commit `deleted` de
// cada uno. `version` se leyó con Version antes de cargar `catalog`
// (storage.LoadAtomicCatalog), que es con lo que se decidió.
//
// Todo en una petición, o todo o nada, si cabe en los topes de api.ErasePQVault. Si no,
// por tandas y EN EL ORDEN de `objects`: un objeto no se parte entre dos si cabe en una.
// Quien llama pone delante lo que usa a lo demás (el fichero antes que su contenido, lo
// de dentro antes que la carpeta) para que un corte entre dos tandas no deje nada visible
// sin su contenido.
//
// ErrChanged: la bóveda cambió; hay que leer otra vez versión y catálogo, volver a
// decidir y repetir. api.ErrPQVaultEraseUnavailable: el servidor aún no sabe borrar.
// Si se pierde la respuesta tampoco se repite a ciegas: se recarga y se vuelve a decidir.
func (v *Vault) EraseObjects(ctx context.Context, version int64, catalog storage.AtomicCatalogSnapshot, objects []EraseObject) error {
	_, owner, err := v.keys()
	if err != nil {
		return err
	}
	defer clear(owner)
	if catalog.Binding.Scope != v.scope || !slices.Equal(catalog.Binding.Rooms, []string{v.vaultID}) || len(objects) == 0 {
		return storage.ErrRecord
	}
	pieces, err := v.erasePieces(ctx, owner, catalog, objects)
	if err != nil {
		return err
	}
	for _, batch := range eraseBatches(pieces) {
		if !batch.used() {
			continue // Todo estaba ya eliminado y sin contenido.
		}
		if version, err = v.eraseBatch(ctx, version, batch); err != nil {
			return err
		}
	}
	return nil
}

// RecordStored dice si un registro sigue guardado en el servidor. Pregunta siempre al
// servidor: la memoria de esta bóveda no sabe lo que otro dispositivo borró del todo.
func (v *Vault) RecordStored(ctx context.Context, ref storage.Reference) (bool, error) {
	if _, _, err := v.keys(); err != nil {
		return false, err
	}
	_, err := v.fetch(ctx, ref)
	if notStored(err) {
		return false, nil
	}
	return err == nil, err
}

func notStored(err error) bool {
	var response *api.Error
	return errors.As(err, &response) && response.Status == http.StatusNotFound
}

// Unreadable dice si ese registro no se va a poder leer nunca: el servidor no lo tiene, o lo
// que tiene no es lo que se selló. No poder ahora (sin red, sin entrar) no lo es, y quien
// pregunta no puede dar por perdido nada por eso.
func Unreadable(err error) bool {
	for _, known := range []error{storage.ErrRecord, ErrIdentity, pqc.ErrEnvelope, pqc.ErrIdentity} {
		if errors.Is(err, known) {
			return true
		}
	}
	return notStored(err)
}

// erasePiece es lo que se va con un objeto.
type erasePiece struct {
	commit         *api.PQVaultEraseCommit
	source         *api.PQVaultEraseSource
	records, blobs []string
}

// erasePieces junta lo de cada objeto y comprueba que nada de ello sea de otro.
func (v *Vault) erasePieces(ctx context.Context, owner []byte, catalog storage.AtomicCatalogSnapshot, objects []EraseObject) ([]erasePiece, error) {
	parts, err := ErasePlan(catalog, objects)
	if err != nil {
		return nil, err
	}
	erased, wanted := map[string]bool{}, map[string]bool{}
	for _, part := range parts {
		erased[part.ObjectID] = true
		for _, pointer := range part.Contents {
			wanted[pointer.Reference.EventID] = true
		}
	}
	kept := v.keptRecords(catalog)
	for _, revision := range catalog.History {
		// De un objeto que solo pierde lo viejo se queda lo que no se pidió.
		if pointer := revision.Commit.Content; pointer != nil && (!erased[revision.ObjectID] || !wanted[pointer.Reference.EventID]) {
			kept[pointer.Reference.EventID] = true
		}
	}
	gone := v.espejo.ausentes(wanted)
	// Vaciar una papelera es abrir varios registros por elemento, y uno detrás de otro
	// son minutos en los que cualquier cambio obliga a volver a empezar.
	pieces, failures := make([]erasePiece, len(parts)), make([]error, len(parts))
	turns := make(chan struct{}, eraseReaders)
	var group sync.WaitGroup
	for i, part := range parts {
		turns <- struct{}{}
		group.Go(func() {
			defer func() { <-turns }()
			part.Contents = slices.DeleteFunc(part.Contents, func(pointer storage.ContentPointer) bool { return gone[pointer.Reference.EventID] })
			pieces[i], failures[i] = v.erasePiece(ctx, owner, part, kept)
		})
	}
	group.Wait()
	for _, err := range failures {
		if err != nil {
			return nil, err
		}
	}
	return pieces, nil
}

const eraseReaders = 8

func (v *Vault) erasePiece(ctx context.Context, owner []byte, part ErasePart, kept map[string]bool) (erasePiece, error) {
	piece := erasePiece{source: part.Source}
	var err error
	if piece.records, piece.blobs, err = v.contents(ctx, part); err != nil {
		return erasePiece{}, err
	}
	// Contenido es, y de este objeto: ya se abrió y se comprobó. Esto cierra la puerta
	// aunque un catálogo diga otra cosa: ni un índice, ni una página de un lote, ni algo
	// que use un objeto que se queda.
	if slices.ContainsFunc(piece.records, func(id string) bool { return kept[id] }) {
		return erasePiece{}, storage.ErrRecord
	}
	if len(part.Parents) > 0 {
		piece.commit, err = v.deletedCommit(owner, part)
	}
	return piece, err
}

// keptRecords son los registros del catálogo, que no se borran nunca: cada índice (los de
// lo eliminado también), las páginas de sus lotes y los fragmentos de unos y otras.
func (v *Vault) keptRecords(catalog storage.AtomicCatalogSnapshot) map[string]bool {
	kept := make(map[string]bool, len(catalog.Entries)+len(catalog.Pages))
	for _, records := range []map[storage.Reference]storage.RecordEntry{catalog.Entries, catalog.Pages} {
		for ref := range records {
			kept[ref.EventID] = true
			for _, part := range v.fragmentsOf(ref.EventID) {
				kept[part] = true
			}
		}
	}
	return kept
}

// fragmentsOf son los fragmentos de un registro ya abierto; ninguno si iba entero.
func (v *Vault) fragmentsOf(id string) []string {
	parts, _ := v.fragmentos.Load(id)
	ids, _ := parts.([]string)
	return ids
}

// contents son los registros y los trozos de los contenidos de un objeto. Lo que ya no
// está en el servidor no hay que borrarlo: se salta.
func (v *Vault) contents(ctx context.Context, part ErasePart) (records, blobs []string, err error) {
	for _, pointer := range part.Contents {
		role := "content"
		if pointer.Kind == "file" {
			role = "manifest"
		}
		record, err := v.ReadStorageRecord(ctx, pointer.Reference, part.ObjectID, role)
		if notStored(err) {
			continue
		}
		if err != nil {
			return nil, nil, err
		}
		if record.RevisionID != pointer.RevisionID {
			clear(record.Payload)
			return nil, nil, storage.ErrRecord
		}
		// La raíz va la primera: si esto se parte en tandas, el contenido deja de poder
		// abrirse en la misma en que se publica su commit.
		records = append(records, pointer.Reference.EventID)
		records = append(records, v.fragmentsOf(pointer.Reference.EventID)...)
		if pointer.Kind == "file" {
			walk := fileWalk{vault: v, object: record.ObjectID, revision: record.RevisionID}
			err = walk.manifest(ctx, record.Payload)
			records, blobs = append(records, walk.records...), append(blobs, walk.blobs...)
		}
		clear(record.Payload)
		if err != nil {
			return nil, nil, err
		}
	}
	return records, blobs, nil
}

// fileWalk recorre un fichero: las páginas de su manifiesto y los trozos de cada una.
type fileWalk struct {
	vault            *Vault
	object, revision string
	request          storage.FileRequest
	records, blobs   []string
}

func (w *fileWalk) manifest(ctx context.Context, payload []byte) error {
	var manifest filesdk.Manifest
	if json.Unmarshal(payload, &manifest) != nil {
		return storage.ErrRecord
	}
	if err := manifest.Validate(w.vault.scope, w.object, w.revision); err != nil {
		return err
	}
	w.request = manifest.Request
	return w.page(ctx, manifest.Root)
}

// page recorre una página ya validada.
func (w *fileWalk) page(ctx context.Context, page filesdk.Page) error {
	for position, node := range page.Nodes {
		if page.Level == 0 {
			if !node.Block.Blob.Valid(w.vault.scope.Product, node.Block.Blob.ID) {
				return storage.ErrRecord
			}
			w.blobs = append(w.blobs, node.Block.Blob.ID)
			continue
		}
		record, err := w.vault.ReadStorageRecord(ctx, *node.Event, w.object, "manifest")
		if notStored(err) {
			continue
		}
		if err != nil {
			return err
		}
		var child filesdk.Page
		valid := record.RevisionID == w.revision && json.Unmarshal(record.Payload, &child) == nil
		clear(record.Payload)
		if !valid {
			return storage.ErrRecord
		}
		if err := filesdk.ValidatePage(child, w.request, page.Level-1, page.Index*filesdk.Fanout+position); err != nil {
			return err
		}
		w.records = append(w.records, node.Event.EventID)
		w.records = append(w.records, w.vault.fragmentsOf(node.Event.EventID)...)
		if err := w.page(ctx, child); err != nil {
			return err
		}
	}
	return nil
}

// deletedCommit sella el commit `deleted` de un objeto, con todas sus cabezas por padres.
func (v *Vault) deletedCommit(owner []byte, part ErasePart) (*api.PQVaultEraseCommit, error) {
	commit := storage.ObjectCommit{Kind: storage.ObjectKind, State: "deleted", Metadata: part.Metadata, Parents: part.Parents}
	previous := make([]string, len(part.Parents))
	for i, parent := range part.Parents {
		previous[i] = parent.EventID
	}
	if !commit.Valid() {
		return nil, storage.ErrRecord
	}
	payload, err := json.Marshal(commit)
	if err != nil {
		return nil, err
	}
	revision := uuid.NewString()
	envelope, proof, err := v.seal(owner, storage.Record{Version: 1, Scope: v.scope, ObjectID: part.ObjectID, RevisionID: revision, Role: rolIndice, Previous: previous, Payload: payload})
	if err != nil {
		return nil, err
	}
	clear(proof)
	if !pqc.StorageMessageFits(pqc.NewStorageMessage("record", envelope)) {
		return nil, storage.ErrRecord
	}
	raw, err := pqc.EncodeStorageMessage("record", envelope)
	if err != nil {
		return nil, err
	}
	return &api.PQVaultEraseCommit{TransactionID: revision, Payload: raw}, nil
}

// eraseRequest es una petición. `rest` dice que solo lleva lo que no cupo del último
// objeto de la anterior, que ya consta como eliminado y sin su raíz.
type eraseRequest struct {
	api.PQVaultErase

	rest bool
}

func eraseBatches(pieces []erasePiece) []eraseRequest {
	batches := []eraseRequest{{}}
	for _, piece := range pieces {
		last := &batches[len(batches)-1]
		if last.rest || !last.fits(piece) && last.used() {
			batches = append(batches, eraseRequest{})
		}
		for first := true; first || len(piece.records)+len(piece.blobs) > 0; first = false {
			if !first {
				batches = append(batches, eraseRequest{rest: true})
			}
			last = &batches[len(batches)-1]
			if first && piece.commit != nil {
				last.Commits = append(last.Commits, *piece.commit)
			}
			if first && piece.source != nil {
				last.Source = append(last.Source, *piece.source)
			}
			last.Records, piece.records = fill(last.Records, piece.records, api.MaxPQVaultEraseRecords)
			last.Blobs, piece.blobs = fill(last.Blobs, piece.blobs, api.MaxPQVaultEraseBlobs)
		}
	}
	return batches
}

func fill(into, from []string, limit int) (filled, left []string) {
	n := min(len(from), limit-len(into))
	return append(into, from[:n]...), from[n:]
}

func (b *eraseRequest) used() bool {
	return len(b.Commits)+len(b.Records)+len(b.Blobs)+len(b.Source) > 0
}

func (b *eraseRequest) fits(piece erasePiece) bool {
	return len(b.Commits) < api.MaxPQVaultEraseCommits && len(b.Source) < api.MaxPQVaultEraseSource &&
		len(b.Records)+len(piece.records) <= api.MaxPQVaultEraseRecords && len(b.Blobs)+len(piece.blobs) <= api.MaxPQVaultEraseBlobs
}

// eraseBatch manda una tanda y da la versión con la que queda la bóveda.
func (v *Vault) eraseBatch(ctx context.Context, version int64, batch eraseRequest) (int64, error) {
	batch.VaultID = v.vaultID
	for _, list := range []*[]string{&batch.Records, &batch.Blobs} {
		if *list == nil {
			*list = []string{}
		}
	}
	if batch.Commits == nil {
		batch.Commits = []api.PQVaultEraseCommit{}
	}
	for retry := 0; ; retry++ {
		if err := v.checkPublication(ctx); err != nil {
			return 0, err
		}
		batch.Version = version
		done, err := v.server.ErasePQVault(ctx, v.scope, batch.PQVaultErase)
		if err == nil {
			v.forget(batch.Records)
			storage.AddEraseSourceRetained(ctx, done.SourceRetained)
			return done.Version, nil
		}
		err = serverError(err)
		// El resto de algo que ya no se puede abrir ni volver a la vida se manda otra vez
		// con la versión nueva: volviendo a decidir ya no se sabría qué trozos quedaban.
		if !batch.rest || !errors.Is(err, ErrChanged) || retry == eraseRestRetries {
			return 0, err
		}
		if version, err = v.Version(ctx); err != nil {
			return 0, err
		}
	}
}

const eraseRestRetries = 3

// forget quita de la memoria de la bóveda, y de su copia en el dispositivo, los registros
// que ya no están en el servidor.
func (v *Vault) forget(records []string) {
	gone := make(map[string]bool, len(records))
	for _, id := range records {
		gone[id] = true
		v.fragmentos.Delete(id)
	}
	v.espejo.quitar(gone)
	v.guardarEspejo()
}
