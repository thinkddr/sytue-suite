// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package drive

// Eliminar definitivamente con el Drive cifrado (ADR 0086). Aquí se decide QUÉ se va; de
// que se vaya de verdad, y de que no se vaya nunca un commit de índice, se ocupa
// pqvault.EraseObjects. Es código que destruye datos: ante la duda no se borra nada y se
// devuelve un error.
//
// Los nombres, los tamaños y las fechas de antes se quedan, cifrados, en los commits de
// índice: sin ellos ningún cliente vuelve a abrir el catálogo.

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/pqvault"
)

// ErrPurged: el elemento, o la carpeta donde iba, se eliminó del todo desde otro
// dispositivo mientras se escribía. Es un ErrNotFound.
var ErrPurged = fmt.Errorf("%w: permanently deleted", ErrNotFound)

// contentEraser es el cifrado que además sabe borrar de verdad: la bóveda directa. Sobre
// Matrix no se borra nada del servidor, y el repositorio dice que no puede.
type contentEraser interface {
	Version(context.Context) (int64, error)
	EraseObjects(context.Context, int64, storage.AtomicCatalogSnapshot, []pqvault.EraseObject) error
	RecordStored(context.Context, storage.Reference) (bool, error)
}

var (
	_ api.DrivePurger      = (*Repository)(nil)
	_ api.DriveBatchPurger = (*Repository)(nil)
)

// PuedePurgar dice si este repositorio borra de verdad (api.Drive.PuedePurgar).
func (r *Repository) PuedePurgar() bool {
	_, ok := r.cfg.Crypto.(contentEraser)
	return ok
}

// Purge elimina del todo un elemento de la papelera; de una carpeta, todo su subárbol. Lo
// que ya no está en la papelera no se elimina: ErrNotFound.
func (r *Repository) Purge(parent context.Context, kind api.DriveKind, id string) error {
	_, err := r.purge(parent, []purgeRequest{{kind: resourceKind(kind), id: id}}, true)
	return err
}

// BatchPurge elimina del todo esos elementos de la papelera en una sola operación y dice
// cuántos ya no están, también si acaba en un error. Los que alguien restauró entretanto,
// o tienen un conflicto sin resolver dentro, se quedan como están.
func (r *Repository) BatchPurge(parent context.Context, files, folders []string) (api.DriveLote, error) {
	wanted := make([]purgeRequest, 0, len(files)+len(folders))
	for _, id := range files {
		wanted = append(wanted, purgeRequest{kind: "file", id: id})
	}
	for _, id := range folders {
		wanted = append(wanted, purgeRequest{kind: "folder", id: id})
	}
	return r.purge(parent, wanted, false)
}

type purgeRequest struct{ kind, id string }

func (r *Repository) purge(parent context.Context, wanted []purgeRequest, strict bool) (api.DriveLote, error) {
	if !r.PuedePurgar() {
		return api.DriveLote{}, api.ErrPrivateDriveOperation
	}
	for _, request := range wanted {
		if request.kind == "" || !storage.SourceCursorValid(storage.LegacySourceCursor{Kind: request.kind, ID: request.id}) {
			return api.DriveLote{}, ErrSource
		}
	}
	ctx, done, err := r.start(parent)
	if err != nil {
		return api.DriveLote{}, err
	}
	defer done()
	var lote api.DriveLote
	err = r.writeReady(ctx, func(ctx context.Context) error {
		err := r.erase(ctx, wanted, strict)
		for _, request := range wanted {
			switch {
			case !r.purged(objectID(request.kind, request.id)):
			case request.kind == "folder":
				lote.Carpetas++
			default:
				lote.Ficheros++
			}
		}
		r.forgetPurged(ctx)
		return err
	})
	return lote, err
}

const purgeAttempts = 3

// erase elimina `wanted` y, de paso, lo que dejaran otros borrados: si por esa limpieza no
// se puede, se repite sin ella. Con el cerrojo de escritura (writeReady). La versión de la
// bóveda se lee antes que el catálogo: si alguien publica después, el servidor no borra
// nada y se vuelve a decidir con lo que haya.
func (r *Repository) erase(ctx context.Context, wanted []purgeRequest, strict bool) error {
	eraser, ok := r.cfg.Crypto.(contentEraser)
	if !ok {
		return api.ErrPrivateDriveOperation
	}
	sweep := true
	for attempt := 1; ; attempt++ {
		objects, swept, err := r.eraseOnce(ctx, eraser, wanted, strict, sweep)
		if err == nil && len(objects) == 0 {
			return nil
		}
		if errors.Is(err, pqvault.ErrChanged) && attempt < purgeAttempts {
			continue
		}
		if refreshed := r.refresh(ctx); refreshed != nil {
			return cmp.Or(err, refreshed)
		}
		// Se perdió la respuesta, pero el servidor lo hizo.
		if err != nil && len(objects) > 0 && !slices.ContainsFunc(objects, func(o pqvault.EraseObject) bool { return !r.purged(o.ObjectID) }) {
			return nil
		}
		if err != nil && swept > 0 && !errors.Is(err, pqvault.ErrChanged) && ctx.Err() == nil {
			sweep = false
			continue
		}
		return err
	}
}

// eraseOnce dice también cuántos de esos objetos eran solo limpieza.
func (r *Repository) eraseOnce(ctx context.Context, eraser contentEraser, wanted []purgeRequest, strict, sweep bool) ([]pqvault.EraseObject, int, error) {
	version, err := eraser.Version(ctx)
	if err != nil {
		return nil, 0, err
	}
	if err := r.refresh(ctx); err != nil {
		return nil, 0, err
	}
	ctx, release, err := r.temporaryObservation(ctx)
	if err != nil {
		return nil, 0, err
	}
	defer release()
	view, err := r.currentObservation(ctx)
	if err != nil {
		return nil, 0, err
	}
	objects, swept, err := r.planPurge(ctx, view.snapshot, wanted, strict, sweep)
	if err != nil || len(objects) == 0 {
		return nil, 0, err
	}
	return objects, swept, eraser.EraseObjects(ctx, version, view.snapshot, objects)
}

// planPurge decide qué objetos se eliminan: lo pedido con lo que cuelga de ello, y los
// contenidos que ya no use nada. Detrás, con `sweep`, lo que dejaran otros borrados; si
// eso no se puede leer, se queda para otro.
func (r *Repository) planPurge(ctx context.Context, snapshot storage.AtomicCatalogSnapshot, wanted []purgeRequest, strict, sweep bool) (objects []pqvault.EraseObject, swept int, err error) {
	tree, err := newPurgeTree(snapshot)
	if err != nil {
		return nil, 0, err
	}
	for _, request := range wanted {
		err := tree.add(request)
		if err != nil && (strict || !errors.Is(err, ErrNotFound) && !errors.Is(err, ErrConflict)) {
			return nil, 0, err
		}
	}
	tree.addGallery(func(object string) bool { return tree.erased[object] })
	bodies, err := r.unusedBodies(ctx, snapshot, tree, false)
	if err != nil {
		return nil, 0, err
	}
	if objects, err = tree.objects(tree.order, bodies); err != nil || !sweep {
		return objects, 0, err
	}
	asked := len(tree.order)
	tree.addLeftovers()
	leftovers, err := r.unusedBodies(ctx, snapshot, tree, true)
	if err != nil {
		return objects, 0, ctx.Err()
	}
	maps.DeleteFunc(leftovers, func(object string, _ bodySummary) bool { _, found := bodies[object]; return found })
	rest, err := tree.objects(tree.order[asked:], leftovers)
	return append(objects, rest...), len(rest), err
}

// purgedCommit lleva los metadatos del commit `deleted`: los mínimos con los que las apps
// ya publicadas siguen leyendo el catálogo. Sin nombre, sin huella, y sin la carpeta (las
// de 4.0 toman por un error una versión eliminada que diga de qué fichero es).
func purgedCommit(object string, metadata any) (pqvault.EraseObject, error) {
	raw, err := json.Marshal(metadata)
	return pqvault.EraseObject{ObjectID: object, Metadata: raw}, err
}

// purgeTree es el árbol con lo que se elimina: `order` va de dentro afuera.
type purgeTree struct {
	items    map[string]*purgeNode
	heads    map[string]int
	children map[string][]string
	erased   map[string]bool
	order    []string
}

type purgeNode struct {
	item     summary
	state    string
	conflict bool
}

func (node *purgeNode) deleted() bool { return node != nil && node.state == "deleted" }

// known dice si existe y se sabe qué es.
func (node *purgeNode) known() bool { return node != nil && !node.conflict && node.state != "deleted" }

func newPurgeTree(snapshot storage.AtomicCatalogSnapshot) (*purgeTree, error) {
	tree := &purgeTree{items: map[string]*purgeNode{}, heads: map[string]int{}, children: map[string][]string{}, erased: map[string]bool{}}
	// Todas las cabezas de cada objeto, también las que ya no cuentan porque otra es
	// `deleted` (storage.DeletedWins).
	for _, head := range storage.HeadsOf(snapshot.History) {
		tree.heads[head.ObjectID]++
	}
	for _, head := range snapshot.Heads {
		var header summary
		if json.Unmarshal(head.Commit.Metadata, &header) != nil {
			return nil, ErrSource
		}
		if header.Kind != itemKind || header.SourceKind != "folder" && !binaryKind(header.SourceKind) {
			continue
		}
		item, err := decodeSummary(head)
		if err != nil {
			return nil, err
		}
		if known := tree.items[head.ObjectID]; known != nil {
			known.conflict = true
		} else {
			// Lo que se cambió a la vez en otro sitio y no se pudo unir no se elimina.
			forked := tree.heads[head.ObjectID] > 1 && head.Commit.State != "deleted"
			tree.items[head.ObjectID] = &purgeNode{item: item, state: head.Commit.State, conflict: forked}
		}
		parent := "folder"
		if item.SourceKind == "version" {
			parent = "file"
		}
		parent = objectID(parent, item.ParentID)
		tree.children[parent] = append(tree.children[parent], head.ObjectID)
	}
	return tree, nil
}

// addLeftovers apunta lo que otros borrados dejaron: lo ya eliminado que otro dispositivo
// cambió a la vez (su commit `deleted` se vuelve a publicar sobre las dos ramas y se va el
// contenido que trajo la otra), y las miniaturas y las fichas de fotos ya eliminadas.
func (tree *purgeTree) addLeftovers() {
	for object, count := range tree.heads {
		if count > 1 && tree.items[object].deleted() {
			tree.take(object)
		}
	}
	tree.addGallery(func(object string) bool { return tree.items[object].deleted() })
}

// Las carpetas de la galería cifrada de Photos y la extensión de lo que guarda en cada una
// de cada foto (photos/galeriacifrada). Los álbumes son de la persona: no se tocan.
const (
	photosFolder  = "Fotos"
	galleryFolder = ".sytue-galeria"
)

var galleryFiles = map[string]string{"miniaturas": ".jpg", "indice": ".json"}

// addGallery apunta la miniatura y la ficha que la galería cifrada guarda de cada fichero
// que cumpla `gone`, estén o no en la papelera: solo dicen cosas de esa foto. Han de estar
// exactamente en su carpeta y llamarse exactamente como el id del fichero.
func (tree *purgeTree) addGallery(gone func(object string) bool) {
	for root, node := range tree.items {
		if !node.item.IsRoot || !node.known() {
			continue
		}
		for _, photos := range tree.folders(root, photosFolder) {
			for _, gallery := range tree.folders(photos, galleryFolder) {
				for folder, extension := range galleryFiles {
					for _, found := range tree.folders(gallery, folder) {
						tree.addNamed(found, extension, gone)
					}
				}
			}
		}
	}
}

func (tree *purgeTree) addNamed(folder, extension string, gone func(object string) bool) {
	for _, child := range slices.Clone(tree.children[folder]) {
		node := tree.items[child]
		id, named := strings.CutSuffix(node.item.Name, extension)
		if !named || node.item.SourceKind != "file" || !gone(objectID("file", id)) {
			continue
		}
		// Con un conflicto dentro no se sabe qué es: se queda.
		order, err := tree.subtree(child, map[string]bool{}, nil)
		if err != nil {
			continue
		}
		for _, object := range order {
			tree.take(object)
		}
	}
}

// folders son las carpetas con ese nombre dentro de otra: dos dispositivos pudieron crear
// la misma a la vez.
func (tree *purgeTree) folders(parent, name string) []string {
	var found []string
	for _, child := range tree.children[parent] {
		if node := tree.items[child]; node.known() && node.item.SourceKind == "folder" && node.item.Name == name {
			found = append(found, child)
		}
	}
	return found
}

// objects son esos elementos y contenidos como los quiere la bóveda. Los elementos van
// delante de los contenidos: si se parte en varias peticiones y se corta, lo que queda son
// contenidos que no se ven (se los lleva el siguiente borrado) y nunca un elemento a la
// vista sin el suyo.
func (tree *purgeTree) objects(items []string, bodies map[string]bodySummary) ([]pqvault.EraseObject, error) {
	now := time.Now().UTC()
	objects := make([]pqvault.EraseObject, 0, len(items)+len(bodies))
	for _, object := range items {
		item := tree.items[object].item
		erased, err := purgedCommit(object, summary{Kind: itemKind, SourceKind: item.SourceKind, SourceID: item.SourceID, RawSHA256: digest(nil), UpdatedAt: now})
		if err != nil {
			return nil, err
		}
		if item.Epoch != "" {
			erased.Source = &api.PQVaultEraseSource{Kind: item.SourceKind, ID: item.SourceID}
		}
		objects = append(objects, erased)
	}
	for _, object := range slices.Sorted(maps.Keys(bodies)) {
		body := bodies[object]
		erased, err := purgedCommit(object, bodySummary{Kind: bodyKind, SourceKind: body.SourceKind, SourceID: body.SourceID, Purpose: body.Purpose, SHA256: digest(nil)})
		if err != nil {
			return nil, err
		}
		objects = append(objects, erased)
	}
	return objects, nil
}

func (tree *purgeTree) take(object string) {
	tree.erased[object] = true
	tree.order = append(tree.order, object)
}

// add apunta un elemento de la papelera y todo lo que cuelga de él, o nada.
func (tree *purgeTree) add(request purgeRequest) error {
	object := objectID(request.kind, request.id)
	node := tree.items[object]
	switch {
	case node == nil:
		return ErrNotFound
	case node.deleted():
		return nil
	case node.conflict:
		return ErrConflict
	case node.item.IsRoot:
		return ErrRootImmutable
	case node.state != "trash":
		return ErrNotFound
	}
	found := map[string]bool{}
	order, err := tree.subtree(object, found, nil)
	if err != nil {
		return err
	}
	for _, object := range order {
		tree.take(object)
	}
	return nil
}

func (tree *purgeTree) subtree(object string, found map[string]bool, order []string) ([]string, error) {
	node := tree.items[object]
	if found[object] || tree.erased[object] || node.deleted() {
		return order, nil
	}
	if node.conflict {
		return nil, ErrConflict
	}
	if node.item.IsRoot {
		return nil, ErrSource
	}
	found[object] = true
	for _, child := range tree.children[object] {
		var err error
		if order, err = tree.subtree(child, found, order); err != nil {
			return nil, err
		}
	}
	return append(order, object), nil
}

// unusedBodies son los contenidos de lo que se elimina, y con `sweep` de lo que ya se
// había eliminado, que no usa nada más: una copia, o una versión de otro fichero, conserva
// el suyo entero. Si no se puede leer algo que quizá lo use, no se borra nada.
func (r *Repository) unusedBodies(ctx context.Context, snapshot storage.AtomicCatalogSnapshot, tree *purgeTree, sweep bool) (map[string]bodySummary, error) {
	bodies := tree.erasedBodies(snapshot, sweep)
	sums := bodySums(snapshot, bodies)
	for _, version := range snapshot.History {
		if len(bodies) == 0 || version.Commit.Content == nil || tree.erased[version.ObjectID] || tree.items[version.ObjectID].deleted() {
			continue
		}
		cites, err := citesBodies(version)
		if err != nil {
			return nil, err
		}
		if !cites {
			continue
		}
		item, err := decodeSummary(version)
		if err != nil {
			return nil, err
		}
		if known := sums[item.SizeBytes]; known == nil || item.Checksum != "" && !known[item.Checksum] {
			continue
		}
		record, err := r.readContent(ctx, version)
		if err != nil {
			return nil, err
		}
		var data entry
		invalid := json.Unmarshal(record.Payload, &data) != nil || !data.matches(item)
		clear(record.Payload)
		clear(data.Raw)
		if invalid {
			return nil, ErrSource
		}
		delete(bodies, data.Binary.ObjectID)
	}
	return bodies, nil
}

// citesBodies dice si una revisión puede citar el contenido de un fichero. De un tipo que
// esta versión no conoce no se sabe, y entonces no se borra nada.
func citesBodies(version storage.ObjectVersion) (bool, error) {
	var header summary
	if json.Unmarshal(version.Commit.Metadata, &header) != nil {
		return false, ErrSource
	}
	switch header.Kind {
	case itemKind:
		if !sourceKind(header.SourceKind) {
			return false, ErrSource
		}
		return binaryKind(header.SourceKind), nil
	case bodyKind, migrationKind:
		return false, nil
	default:
		return false, ErrSource
	}
}

// erasedBodies son los contenidos que se subieron para algo que se elimina y, con `sweep`,
// para algo ya eliminado.
func (tree *purgeTree) erasedBodies(snapshot storage.AtomicCatalogSnapshot, sweep bool) map[string]bodySummary {
	bodies := map[string]bodySummary{}
	for _, head := range snapshot.Heads {
		var body bodySummary
		// Lo que no se entiende no se borra. Uno cuyo elemento aún no existe es de una
		// subida a medias.
		if json.Unmarshal(head.Commit.Metadata, &body) != nil || body.Kind != bodyKind || !validTransferBody(body, head.ObjectID) || head.Commit.State == "deleted" && tree.heads[head.ObjectID] == 1 {
			continue
		}
		if owner := objectID(body.SourceKind, body.SourceID); tree.erased[owner] || sweep && tree.items[owner].deleted() {
			bodies[head.ObjectID] = body
		}
	}
	return bodies
}

// bodySums son los tamaños y las huellas de esos contenidos, en todas sus revisiones. A
// un contenido solo lo puede citar algo de su mismo tamaño y con su misma huella, o sin
// huella (bodySummary.matches): basta con abrir esos.
func bodySums(snapshot storage.AtomicCatalogSnapshot, bodies map[string]bodySummary) map[int64]map[string]bool {
	sums := map[int64]map[string]bool{}
	for _, version := range snapshot.History {
		var body bodySummary
		if _, candidate := bodies[version.ObjectID]; !candidate {
			continue
		}
		if json.Unmarshal(version.Commit.Metadata, &body) != nil {
			delete(bodies, version.ObjectID) // Lo que no se entiende no se borra.
			continue
		}
		if sums[body.SizeBytes] == nil {
			sums[body.SizeBytes] = map[string]bool{}
		}
		sums[body.SizeBytes][body.SHA256] = true
	}
	return sums
}

// purged dice si un objeto está eliminado del todo en el último catálogo leído.
func (r *Repository) purged(object string) bool {
	versions := r.versions(object)
	return len(versions) == 1 && versions[0].Commit.State == "deleted"
}

// settle remata una escritura en `object`. Si otro dispositivo lo eliminó a la vez,
// «eliminado» gana: lo escrito se retira y se dice, en vez de darlo por hecho.
func (r *Repository) settle(ctx context.Context, object string, err error) error {
	if !r.purged(object) {
		return err
	}
	r.forgetPurged(ctx)
	if r.PuedePurgar() {
		// Lo que esta escritura dejó en el servidor. Si ahora no se puede, se lo lleva el
		// siguiente borrado: lo escrito no se ve de todas formas.
		_ = r.erase(ctx, nil, false)
	}
	return ErrPurged
}

// forgetPurged quita del diario de este dispositivo lo que quedara a medias sobre algo
// eliminado del todo: no se va a poder terminar nunca. Si no se puede ahora, lo hace la
// siguiente reanudación (ResumeUploads); lo eliminado, eliminado está.
func (r *Repository) forgetPurged(ctx context.Context) { _, _ = r.dropPurged(ctx) }

func (r *Repository) dropPurged(ctx context.Context) (uploads int, err error) {
	rows, err := r.cfg.Journal.List(r.owner(), migrationNamespace)
	if err != nil {
		return 0, err
	}
	for _, row := range rows {
		var work rowWork
		decoded := json.Unmarshal(row.Value, &work) == nil
		clear(row.Value)
		if err == nil && decoded && work.V == 1 && work.Scope == r.cfg.Scope && r.purgedWork(work) {
			if work.Creation != nil && work.Creation.Staged != nil {
				uploads++
			}
			if err = ctx.Err(); err == nil {
				err = r.abandon(row.ID, work)
			}
		}
		work.clear()
	}
	return uploads, err
}

func (work rowWork) clear() {
	if work.Creation != nil {
		clear(work.Creation.Raw)
	}
	if work.Mutation != nil {
		clear(work.Mutation.Raw)
	}
	if work.Favorite != nil {
		clear(work.Favorite.Raw)
	}
}

// purgedWork dice si una intención es sobre algo eliminado: el elemento, la carpeta
// adonde iba, el fichero que copiaba o el que marcaba como favorito.
func (r *Repository) purgedWork(work rowWork) bool {
	objects := []string{objectID(work.SourceKind, work.SourceID)}
	switch {
	case work.Creation != nil:
		objects = append(objects, objectID("folder", work.Creation.Item.ParentID), work.Creation.FromObject)
	case work.Mutation != nil:
		objects = append(objects, objectID("folder", work.Mutation.Item.ParentID))
	case work.Favorite != nil:
		var row favoriteRow
		if json.Unmarshal(work.Favorite.Raw, &row) == nil {
			objects = append(objects, objectID(row.target()))
		}
	}
	return slices.ContainsFunc(objects, r.purged)
}

// abandon olvida una intención: las claves de lo que llegó a subir, su copia cifrada en el
// dispositivo y su entrada del diario. Sin ellas ni entrada que lo nombre, en el servidor
// solo queda ruido.
func (r *Repository) abandon(key string, work rowWork) error {
	for purpose, body := range work.Bodies {
		if body == nil {
			continue
		}
		if err := r.cfg.Journal.Delete(r.owner(), storage.PendingUploadsNamespace, bodyJob(work, purpose, body.Revision)); err != nil {
			return err
		}
	}
	if work.Creation != nil && work.Creation.Staged != nil {
		if err := r.cfg.Journal.DeleteStagedFile(r.owner(), uploadSourceNamespace, *work.Creation.Staged); err != nil {
			return err
		}
	}
	return r.cfg.Journal.Delete(r.owner(), migrationNamespace, key)
}

// confirmCopy comprueba en el servidor, sin caché, que el contenido de una copia recién
// publicada sigue ahí: otro dispositivo pudo eliminar el original después de que este lo
// leyera. Un borrado posterior ya ve la copia y lo respeta. Si no está, la copia se retira.
func (r *Repository) confirmCopy(ctx context.Context, work rowWork) error {
	eraser, ok := r.cfg.Crypto.(contentEraser)
	if !ok {
		return nil
	}
	body, err := r.cfg.Crypto.StorageObject(ctx, work.Creation.Binary.Reference, work.Creation.Binary.ObjectID)
	if err != nil {
		return err
	}
	if body.Commit.Content == nil {
		return ErrSource
	}
	stored, err := eraser.RecordStored(ctx, body.Commit.Content.Reference)
	if err != nil || stored {
		return err
	}
	for attempt := 1; ; attempt++ {
		err = r.withdraw(ctx, eraser, work)
		if !errors.Is(err, pqvault.ErrChanged) || attempt == purgeAttempts {
			break
		}
	}
	if err != nil {
		return err
	}
	return ErrPurged
}

// withdraw deja como eliminado un fichero recién creado por este dispositivo.
func (r *Repository) withdraw(ctx context.Context, eraser contentEraser, work rowWork) error {
	version, err := eraser.Version(ctx)
	if err != nil {
		return err
	}
	if err := r.refresh(ctx); err != nil {
		return err
	}
	ctx, release, err := r.temporaryObservation(ctx)
	if err != nil {
		return err
	}
	defer release()
	view, err := r.currentObservation(ctx)
	if err != nil {
		return err
	}
	object := objectID(work.SourceKind, work.SourceID)
	erased, err := purgedCommit(object, summary{Kind: itemKind, SourceKind: work.SourceKind, SourceID: work.SourceID, RawSHA256: digest(nil), UpdatedAt: time.Now().UTC()})
	if err != nil {
		return err
	}
	if err := eraser.EraseObjects(ctx, version, view.snapshot, []pqvault.EraseObject{erased}); err != nil {
		return err
	}
	return r.refresh(ctx)
}
