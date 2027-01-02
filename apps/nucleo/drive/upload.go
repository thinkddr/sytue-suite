// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package drive

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"io"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/offline"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

const uploadSourceNamespace = "drive-private-upload-source-v1"

type uploadRequest struct {
	Folder      string             `json:"folder"`
	Name        string             `json:"name"`
	ContentType string             `json:"content_type"`
	SizeBytes   int64              `json:"size_bytes"`
	Expected    *uploadExpectation `json:"expected,omitempty"`
}

type uploadExpectation struct {
	ID       string `json:"id"`
	Version  int    `json:"version"`
	Checksum string `json:"checksum,omitempty"`
}

func (expected uploadExpectation) valid() bool {
	return storage.SourceCursorValid(storage.LegacySourceCursor{Kind: "file", ID: expected.ID}) && expected.Version > 0 && expected.Version < 0x7fffffff && (expected.Checksum == "" || validHash(expected.Checksum))
}

func sameUploadExpectation(a, b *uploadExpectation) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return a.valid() && b.valid() && *a == *b
}

func (request uploadRequest) identity() string {
	raw, _ := json.Marshal(request)
	return digest(raw)
}

// Upload accepts even non-seekable OS input. The existing encrypted store keeps
// a bounded-memory immutable source until the private cloud commit is verified.
// It never acknowledges a cache-only upload or removes the user's original.
func (r *Repository) Upload(parent context.Context, folder, name, contentType string, input io.Reader, size int64) (api.File, error) {
	return r.upload(parent, folder, name, contentType, input, size, nil)
}

// ReplaceFile binds the existing upload/WAL implementation to the original
// version observed by an editor. Unacknowledged attempts retain these exact
// expectations and parents when another device publishes in the meantime.
func (r *Repository) ReplaceFile(parent context.Context, original api.File, contentType string, input io.Reader, size int64) (api.File, error) {
	expected := uploadExpectation{ID: original.ID, Version: original.Version, Checksum: strings.ToLower(original.Checksum)}
	if !expected.valid() || original.DeletedAt != nil {
		return api.File{}, ErrSource
	}
	return r.upload(parent, original.FolderID, original.Name, contentType, input, size, &expected)
}

var _ api.DriveFileReplacer = (*Repository)(nil)

func (r *Repository) upload(parent context.Context, folder, name, contentType string, input io.Reader, size int64, expected *uploadExpectation) (api.File, error) {
	if !storage.ValidDriveName(name) {
		return api.File{}, ErrInvalidName
	}
	if input == nil || size < 0 || size > storage.MaxFileBytes || !storage.SourceCursorValid(storage.LegacySourceCursor{Kind: "folder", ID: folder}) {
		return api.File{}, ErrSource
	}
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	if len(contentType) > 1024 || strings.ContainsAny(contentType, "\r\n\x00") {
		return api.File{}, ErrSource
	}
	request := uploadRequest{Folder: folder, Name: strings.TrimSpace(name), ContentType: contentType, SizeBytes: size, Expected: expected}
	ctx, done, err := r.start(parent)
	if err != nil {
		return api.File{}, err
	}
	defer done()
	var result api.File
	err = r.writeReady(ctx, func(ctx context.Context) error {
		if err := r.liveFolder(ctx, request.Folder, ""); err != nil {
			return err
		}
		staged, err := r.cfg.Journal.StageFile(ctx, r.owner(), uploadSourceNamespace, input, size)
		if err != nil {
			return err
		}
		// A retry captures its input independently, then compares commitments. It
		// cannot cause retained SDK keys to encrypt different source bytes.
		retained := false
		defer func() {
			if !retained {
				_ = r.cfg.Journal.DeleteStagedFile(r.owner(), uploadSourceNamespace, staged)
			}
		}()
		var work rowWork
		key, err := r.uploadIntent(ctx, request, staged, &work)
		var same unchangedFile
		if errors.As(err, &same) {
			result = same.file
			return nil
		}
		// An atomic journal write can report an ambiguous filesystem error after
		// replacement. Keep the captured source whenever it may be referenced.
		if work.Creation != nil {
			defer clear(work.Creation.Raw)
			if work.Creation.Staged != nil {
				retained = work.Creation.Staged.ID == staged.ID
			}
		}
		if err != nil {
			return err
		}
		result, err = r.finishUpload(ctx, key, &work, request)
		if err = r.settle(ctx, objectID("file", work.SourceID), err); err == nil {
			result = r.landedFile(ctx, result, request.Folder)
		}
		return err
	})
	return result, err
}

func (r *Repository) uploadIntent(ctx context.Context, request uploadRequest, staged offline.StagedFile, work *rowWork) (string, error) {
	input := request.identity()
	key := "upload_" + input
	found, err := r.retained(key, work)
	if err != nil {
		return "", err
	}
	// Un fichero que cambió desde el corte y pesa lo mismo no es el que quedó a medias: se
	// sube el que la persona acaba de elegir, con claves nuevas.
	if found && work.Creation != nil && work.Creation.Staged != nil && work.Creation.Staged.SHA256 != staged.SHA256 {
		if err := r.abandon(key, *work); err != nil {
			return "", err
		}
		work.clear()
		*work, found = rowWork{}, false
	}
	if !found {
		if err := r.unchanged(ctx, request, staged); err != nil {
			return "", err
		}
		*work, err = r.newUploadIntent(ctx, request, input, staged)
		if err != nil {
			return "", err
		}
		if err := r.saveWork(ctx, key, *work); err != nil {
			return "", err
		}
	}
	intent := work.Creation
	if intent == nil || intent.Staged == nil || intent.InputSHA256 != input || intent.Staged.SHA256 != staged.SHA256 || intent.Staged.SizeBytes != staged.SizeBytes {
		return "", ErrSource
	}
	return key, nil
}

// PendingUpload describes an unfinished file upload retained in this device's
// encrypted journal. SizeBytes lets native Drive match or distinguish pending
// uploads that share a file name (mirroring web's SubidaPendiente), while
// SizeKnown separates a 0-byte file from an older or damaged journal entry
// whose size could not be read.
type PendingUpload struct {
	ID          string `json:"id"`
	Folder      string `json:"folder,omitempty"`
	Name        string `json:"name,omitempty"`
	ContentType string `json:"content_type,omitempty"`
	SizeBytes   int64  `json:"size_bytes"`
	SizeKnown   bool   `json:"size_known"`
}

// PendingUploadError associates a per-upload failure during ResumeUploads with
// the pending upload metadata (including file size) that remained in the journal.
// Unwrap preserves errors.Is and errors.As compatibility with existing callers.
type PendingUploadError struct {
	Upload PendingUpload
	Err    error
}

func (e *PendingUploadError) Error() string {
	if e == nil || e.Err == nil {
		return ""
	}
	return e.Err.Error()
}

func (e *PendingUploadError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Err
}

// PendingUploads lists unfinished uploads retained in this device's encrypted
// journal, including each file's size when known. Like Pending, it remains
// readable after Drain without acquiring a session write lease.
func (r *Repository) PendingUploads(ctx context.Context) ([]PendingUpload, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	rows, err := r.cfg.Journal.List(r.owner(), migrationNamespace)
	if err != nil {
		return nil, err
	}
	defer func() {
		for _, row := range rows {
			clear(row.Value)
		}
	}()
	out := make([]PendingUpload, 0, len(rows))
	for _, row := range rows {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if !strings.HasPrefix(row.ID, "upload_") {
			clear(row.Value)
			continue
		}
		entry, ok := pendingUploadFromRow(r.cfg.Scope, row.ID, row.Value)
		clear(row.Value)
		if ok {
			out = append(out, entry)
		}
	}
	slices.SortFunc(out, func(a, b PendingUpload) int { return strings.Compare(a.ID, b.ID) })
	return out, ctx.Err()
}

// UploadRetained reports whether the encrypted journal currently retains an
// unfinished upload for this exact folder, name, content type, size, and optional
// replaced file expectation, without decrypting pending bodies.
func (r *Repository) UploadRetained(ctx context.Context, folder, name, contentType string, size int64, original *api.File) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	request := uploadRequest{Folder: folder, Name: strings.TrimSpace(name), ContentType: contentType, SizeBytes: size}
	if original != nil {
		request.Expected = &uploadExpectation{ID: original.ID, Version: original.Version, Checksum: strings.ToLower(original.Checksum)}
	}
	ids, err := r.cfg.Journal.RecordIDs(r.owner(), migrationNamespace)
	if err != nil {
		return false, err
	}
	return slices.Contains(ids, "upload_"+request.identity()), ctx.Err()
}

type pendingUploadDoc struct {
	Scope    storage.Scope `json:"scope"`
	Creation *struct {
		Item struct {
			ParentID    string `json:"parent_id"`
			Name        string `json:"name"`
			ContentType string `json:"content_type"`
			SizeBytes   *int64 `json:"size_bytes"`
		} `json:"item"`
		Raw    []byte `json:"raw"`
		Staged *struct {
			SizeBytes *int64 `json:"size_bytes"`
		} `json:"staged"`
	} `json:"creation"`
}

// pendingUploadFromRow extracts pending upload metadata from a raw journal entry.
// Older entries missing an explicit size field degrade gracefully (SizeKnown=false)
// or derive size from the staged file / raw payload when available.
func pendingUploadFromRow(scope storage.Scope, id string, raw []byte) (PendingUpload, bool) {
	var doc pendingUploadDoc
	if json.Unmarshal(raw, &doc) != nil || doc.Creation == nil {
		return PendingUpload{ID: id}, true
	}
	defer clear(doc.Creation.Raw)
	if doc.Scope != (storage.Scope{}) && doc.Scope != scope {
		return PendingUpload{}, false
	}
	entry := PendingUpload{
		ID:          id,
		Folder:      doc.Creation.Item.ParentID,
		Name:        doc.Creation.Item.Name,
		ContentType: doc.Creation.Item.ContentType,
	}
	switch {
	case doc.Creation.Staged != nil && doc.Creation.Staged.SizeBytes != nil && *doc.Creation.Staged.SizeBytes >= 0:
		entry.SizeBytes, entry.SizeKnown = *doc.Creation.Staged.SizeBytes, true
	case doc.Creation.Item.SizeBytes != nil && *doc.Creation.Item.SizeBytes >= 0:
		entry.SizeBytes, entry.SizeKnown = *doc.Creation.Item.SizeBytes, true
	case len(doc.Creation.Raw) > 0:
		var payload struct {
			SizeBytes *int64 `json:"size_bytes"`
		}
		if json.Unmarshal(doc.Creation.Raw, &payload) == nil && payload.SizeBytes != nil && *payload.SizeBytes >= 0 {
			entry.SizeBytes, entry.SizeKnown = *payload.SizeBytes, true
		}
	}
	return entry, true
}

// ResumeUploads needs only the retained encrypted input, not an open OS picker
// or the original path. The caller owns scheduling and cancellation with its
// verified device lifecycle. One invalid decoded intent does not block unrelated jobs;
// partial successes are returned alongside the accumulated errors.
func (r *Repository) ResumeUploads(parent context.Context) ([]api.File, error) {
	ctx, done, err := r.start(parent)
	if err != nil {
		return nil, err
	}
	defer done()
	completed := []api.File{}
	err = r.writeReady(ctx, func(ctx context.Context) error {
		var failures []error
		// Las que iban a una carpeta o a un fichero eliminados del todo no se van a poder
		// terminar nunca: se dice una vez y se olvidan.
		dropped, err := r.dropPurged(ctx)
		if err != nil {
			return err
		}
		if dropped > 0 {
			failures = append(failures, ErrPurged)
		}
		rows, err := r.cfg.Journal.List(r.owner(), migrationNamespace)
		if err != nil {
			return err
		}
		defer func() {
			for _, row := range rows {
				clear(row.Value)
			}
		}()
		for _, row := range rows {
			if err := ctx.Err(); err != nil {
				return errors.Join(append(failures, err)...)
			}
			if !strings.HasPrefix(row.ID, "upload_") {
				clear(row.Value)
				continue
			}
			file, done, err := r.resumeUpload(ctx, row)
			clear(row.Value)
			if err != nil {
				failures = append(failures, err)
				continue
			}
			if done {
				completed = append(completed, file)
			}
		}
		return errors.Join(failures...)
	})
	return completed, err
}

// DiscardUpload olvida una subida que la persona canceló: su copia cifrada y su entrada
// del diario, para que ResumeUploads no la termine por su cuenta. Lo último que se publica
// de un fichero es su entrada, así que antes de eso nadie lo ve; si llegó a publicarse
// justo antes de parar, ya está subido: se termina y se dice con `subida`. `original` es
// el de ReplaceFile, o nil si fue Upload.
func (r *Repository) DiscardUpload(parent context.Context, folder, name, contentType string, size int64, original *api.File) (subida bool, err error) {
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	request := uploadRequest{Folder: folder, Name: strings.TrimSpace(name), ContentType: contentType, SizeBytes: size}
	if original != nil {
		request.Expected = &uploadExpectation{ID: original.ID, Version: original.Version, Checksum: strings.ToLower(original.Checksum)}
	}
	ctx, done, err := r.start(parent)
	if err != nil {
		return false, err
	}
	defer done()
	err = r.writeReady(ctx, func(ctx context.Context) error {
		input := request.identity()
		key := "upload_" + input
		var work rowWork
		defer func() {
			if work.Creation != nil {
				clear(work.Creation.Raw)
			}
		}()
		found, err := r.cfg.Journal.Read(r.owner(), migrationNamespace, key, &work)
		if err != nil || !found {
			return err
		}
		if work.Creation == nil || work.Creation.Staged == nil || work.Creation.InputSHA256 != input {
			return ErrSource
		}
		view, err := r.currentObservation(ctx)
		if err != nil {
			return err
		}
		object := objectID("file", work.SourceID)
		for _, head := range view.snapshot.Heads {
			if head.ObjectID == object && head.RevisionID == work.Revision+"_index" {
				subida = true
				_, err := r.finishUpload(ctx, key, &work, request)
				return err
			}
		}
		return r.abandon(key, work)
	})
	return subida, err
}

var _ api.DriveUploadDiscarder = (*Repository)(nil)

// resumeUpload termina una subida a medias. Dice `false` si no había nada que terminar: ya
// se había publicado, y después se cambió.
func (r *Repository) resumeUpload(ctx context.Context, row offline.Record) (api.File, bool, error) {
	pending, _ := pendingUploadFromRow(r.cfg.Scope, row.ID, row.Value)
	wrap := func(err error) error {
		if err == nil {
			return nil
		}
		return &PendingUploadError{Upload: pending, Err: err}
	}
	var work rowWork
	defer func() {
		if work.Creation != nil {
			clear(work.Creation.Raw)
		}
	}()
	if json.Unmarshal(row.Value, &work) != nil || work.Creation == nil || work.Creation.Staged == nil {
		return api.File{}, false, wrap(ErrSource)
	}
	item := work.Creation.Item
	request := uploadRequest{Folder: item.ParentID, Name: item.Name, ContentType: item.ContentType, SizeBytes: item.SizeBytes, Expected: work.Creation.Expected}
	input := request.identity()
	if row.ID != "upload_"+input || work.Creation.InputSHA256 != input {
		return api.File{}, false, wrap(ErrSource)
	}
	key := row.ID
	// Una versión nueva de un fichero que después cambió se publica junto a la otra, y la
	// escritura las une (forks.go): ni se pisa ni se queda para siempre.
	if work.Creation.From == (storage.Reference{}) {
		if r.superseded(work) {
			return api.File{}, false, wrap(r.abandon(key, work))
		}
		var err error
		if key, request, err = r.placeUpload(ctx, key, &work, request); err != nil {
			return api.File{}, false, wrap(err)
		}
		pending.ID, pending.Folder, pending.Name = key, request.Folder, request.Name
	}
	file, err := r.finishUpload(ctx, key, &work, request)
	if err != nil {
		return file, false, wrap(err)
	}
	return r.landedFile(ctx, file, request.Folder), true, nil
}

// placeUpload busca otro sitio a un fichero que esperaba si su carpeta ya no está o su
// nombre lo tiene otro: «Mi unidad», y un nombre libre. Lo ya cifrado sigue valiendo.
func (r *Repository) placeUpload(ctx context.Context, key string, work *rowWork, request uploadRequest) (string, uploadRequest, error) {
	intent := work.Creation
	folder, err := r.liveOrRoot(ctx, request.Folder)
	if err != nil {
		return "", request, err
	}
	name, err := r.freeSibling(ctx, intent.Item, folder)
	if err != nil || folder == request.Folder && name == request.Name {
		return key, request, err
	}
	raw, err := patchRaw(intent.Raw, map[string]any{"folder_id": folder, "name": name})
	if err != nil {
		return "", request, err
	}
	item, err := summarize(storage.LegacySourceRow{Kind: "file", ID: work.SourceID, Payload: raw}, "")
	if err != nil {
		clear(raw)
		return "", request, err
	}
	displaced := folder != request.Folder
	request.Folder, request.Name = folder, name
	clear(intent.Raw)
	intent.Raw, intent.Item, intent.InputSHA256 = raw, item, request.identity()
	// Lo de la entrada sería con el nombre de antes: se publica de nuevo, con otra revisión
	// si pudo llegar a salir algo.
	if intent.Binary != nil {
		work.Revision = uuid.NewString()
	}
	work.RawSHA256, work.Content, work.Catalog = item.RawSHA256, nil, nil
	delete(work.Bodies, "metadata")
	moved := "upload_" + intent.InputSHA256
	var other rowWork
	defer other.clear()
	if taken, err := r.cfg.Journal.Read(r.owner(), migrationNamespace, moved, &other); err != nil || taken {
		return "", request, cmp.Or(err, ErrConflict)
	}
	if err := r.saveWork(ctx, moved, *work); err != nil {
		return "", request, err
	}
	if err := r.cfg.Journal.Delete(r.owner(), migrationNamespace, key); err != nil {
		return "", request, err
	}
	if displaced {
		r.tellDisplaced()
	}
	return moved, request, nil
}

// unchangedFile dice que lo que se sube ya está ahí, byte a byte.
type unchangedFile struct{ file api.File }

func (unchangedFile) Error() string { return "drive: the same content is already there" }

// unchanged evita una versión nueva idéntica: repetir una subida cuya respuesta se perdió,
// o volver a soltar la misma carpeta, no cambia nada.
func (r *Repository) unchanged(ctx context.Context, request uploadRequest, staged offline.StagedFile) error {
	id, err := r.uploadDestination(ctx, request)
	if err != nil || id == "" || request.Expected != nil {
		return err
	}
	raw, err := r.readRaw(ctx, "file", id)
	defer clear(raw)
	if err != nil {
		return err
	}
	file, err := fileView(raw, id)
	if err != nil || file.Checksum != staged.SHA256 || file.SizeBytes != request.SizeBytes || file.ContentType != request.ContentType {
		return err
	}
	return unchangedFile{file}
}

func (r *Repository) newUploadIntent(ctx context.Context, request uploadRequest, input string, staged offline.StagedFile) (rowWork, error) {
	item, raw, base, err := r.uploadData(ctx, request, staged.SHA256)
	if err != nil {
		clear(raw)
		return rowWork{}, err
	}
	binding, err := r.cfg.Crypto.StorageBindings(ctx)
	if err != nil {
		clear(raw)
		return rowWork{}, err
	}
	if !binding.Valid() || binding.Scope != r.cfg.Scope {
		clear(raw)
		return rowWork{}, ErrSource
	}
	intent := &creationIntent{InputSHA256: input, Item: item, Raw: raw, Staged: &staged}
	if request.Expected != nil {
		expected := *request.Expected
		intent.Expected = &expected
	}
	work := rowWork{V: 1, Scope: r.cfg.Scope, Epoch: item.Epoch, SourceKind: "file", SourceID: item.SourceID, RawSHA256: item.RawSHA256, Revision: uuid.NewString(), Target: binding.Target, Bodies: map[string]*fileWork{}, ParentsSet: true, Creation: intent}
	if base != nil {
		intent.FromObject, intent.From = base.ObjectID, base.Reference
		work.Parents = []storage.Reference{base.Reference}
	}
	return work, nil
}

func (r *Repository) uploadDestination(ctx context.Context, request uploadRequest) (string, error) {
	view, err := r.currentObservation(ctx)
	if err != nil {
		return "", err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	id := ""
	byObject := map[string][]storage.ObjectVersion{}
	for _, version := range view.snapshot.Heads {
		byObject[version.ObjectID] = append(byObject[version.ObjectID], version)
	}
	for _, heads := range byObject {
		for _, index := range heads {
			item, err := decodeSummary(index)
			if err != nil || item.SourceKind != "file" || item.ParentID != request.Folder || item.Name != request.Name || index.Commit.State != "live" {
				continue
			}
			if len(heads) != 1 || id != "" {
				return "", ErrConflict
			}
			id = item.SourceID
		}
	}
	return id, nil
}

func (r *Repository) uploadData(ctx context.Context, request uploadRequest, sum string) (summary, []byte, *storage.ObjectVersion, error) {
	id, err := r.uploadDestination(ctx, request)
	if err != nil {
		return summary{}, nil, nil, err
	}
	if request.Expected != nil && (!request.Expected.valid() || id != request.Expected.ID) {
		return summary{}, nil, nil, ErrConflict
	}
	now := time.Now().UTC()
	if id == "" {
		id = uuid.NewString()
		raw, err := json.Marshal(map[string]any{"id": id, "folder_id": request.Folder, "name": request.Name, "size_bytes": request.SizeBytes, "content_type": request.ContentType, "checksum": sum, "version": 1, "owner_sub": r.cfg.Scope.Subject, "created_at": now, "updated_at": now})
		if err != nil {
			return summary{}, nil, nil, err
		}
		item, err := summarize(storage.LegacySourceRow{Kind: "file", ID: id, Payload: raw}, "")
		return item, raw, nil, err
	}
	base, err := r.version(ctx, "file", id)
	if err != nil {
		return summary{}, nil, nil, err
	}
	prior, _, original, err := r.readEntry(ctx, base)
	defer clear(original)
	if err != nil {
		return summary{}, nil, nil, err
	}
	if prior.Version < 1 || prior.Version >= 0x7fffffff {
		return summary{}, nil, nil, ErrSource
	}
	if request.Expected != nil && (prior.Version != request.Expected.Version || prior.Checksum != request.Expected.Checksum) {
		return summary{}, nil, nil, ErrConflict
	}
	raw, err := patchRaw(original, map[string]any{"size_bytes": request.SizeBytes, "content_type": request.ContentType, "checksum": sum, "version": prior.Version + 1, "updated_at": now, "author_sub": r.cfg.Scope.Subject})
	if err != nil {
		return summary{}, nil, nil, err
	}
	item, err := summarize(storage.LegacySourceRow{Kind: "file", ID: id, Payload: raw}, prior.Epoch)
	item.Seed, item.BaselineSHA256 = false, prior.BaselineSHA256
	return item, raw, &base, err
}

func (work rowWork) matchesUpload(scope storage.Scope, request uploadRequest) bool {
	intent := work.Creation
	if intent == nil || intent.Staged == nil || !intent.matchesUploadInput(request) {
		return false
	}
	item := intent.Item
	return work.matches(scope, item) && work.SourceKind == "file" && work.Mutation == nil && intent.Restored == nil && work.validFileRevisionBase() && digest(intent.Raw) == work.RawSHA256 && item.ParentID == request.Folder && item.Name == request.Name && item.ContentType == request.ContentType && item.SizeBytes == request.SizeBytes && item.Checksum == intent.Staged.SHA256 && item.SizeBytes == intent.Staged.SizeBytes && validHash(item.Checksum)
}

func (intent *creationIntent) matchesUploadInput(request uploadRequest) bool {
	if intent == nil || !sameUploadExpectation(intent.Expected, request.Expected) || intent.InputSHA256 != request.identity() {
		return false
	}
	return intent.Expected == nil || intent.Expected.ID == intent.Item.SourceID && intent.Expected.Version == intent.Item.Version-1
}

func (work rowWork) validFileRevisionBase() bool {
	intent := work.Creation
	item := intent.Item
	if !work.ParentsSet || item.Seed || !item.validLineage() {
		return false
	}
	if intent.From == (storage.Reference{}) {
		return len(work.Parents) == 0 && intent.FromObject == "" && work.Epoch == "" && item.Version == 1
	}
	return intent.From.Valid() && intent.FromObject == objectID("file", work.SourceID) && slices.Equal(work.Parents, []storage.Reference{intent.From}) && item.Version > 1
}

func (r *Repository) checkFileRevisionBase(ctx context.Context, work rowWork) error {
	intent := work.Creation
	if intent.From == (storage.Reference{}) {
		return nil
	}
	prior, err := r.cfg.Crypto.StorageObject(ctx, intent.From, intent.FromObject)
	if err != nil {
		return err
	}
	base, _, raw, err := r.readEntry(ctx, prior)
	clear(raw)
	if err != nil {
		return err
	}
	item := intent.Item
	if intent.Expected != nil && (!intent.Expected.valid() || intent.Expected.ID != base.SourceID || intent.Expected.Version != base.Version || intent.Expected.Checksum != base.Checksum) {
		return ErrSource
	}
	if base.Version < 1 || base.Version >= 0x7fffffff || item.Version != base.Version+1 || base.ParentID != item.ParentID || base.Name != item.Name || base.Epoch != item.Epoch || base.BaselineSHA256 != item.BaselineSHA256 || base.DeletedAt != nil {
		return ErrSource
	}
	return nil
}

func (r *Repository) finishUpload(ctx context.Context, key string, work *rowWork, request uploadRequest) (api.File, error) {
	if !work.matchesUpload(r.cfg.Scope, request) {
		return api.File{}, ErrSource
	}
	intent := work.Creation
	if err := r.cfg.Crypto.CheckStoragePublicationTarget(work.Target); err != nil {
		return api.File{}, err
	}
	if err := verifyProjection(intent.Item, "live", intent.Raw); err != nil {
		return api.File{}, err
	}
	if intent.From == (storage.Reference{}) {
		if err := r.liveFolder(ctx, request.Folder, ""); err != nil {
			return api.File{}, err
		}
	}
	if err := r.checkFileRevisionBase(ctx, *work); err != nil {
		return api.File{}, err
	}
	if intent.Binary == nil {
		if err := r.uploadCapturedBody(ctx, key, work); err != nil {
			return api.File{}, err
		}
	}
	if _, err := intent.Binary.source(intent.Item, "binary"); err != nil || intent.Binary.Origin != (bodyOrigin{}) {
		return api.File{}, ErrSource
	}
	if _, _, err := r.contentReference(ctx, nil, intent.Item, *intent.Binary); err != nil {
		return api.File{}, err
	}
	raw, err := r.commitCreation(ctx, key, work)
	defer clear(raw)
	if err != nil {
		return api.File{}, err
	}
	file, err := fileView(raw, work.SourceID)
	if err != nil {
		return api.File{}, err
	}
	if err := ctx.Err(); err != nil {
		return api.File{}, err
	}
	if err := r.cfg.Journal.DeleteStagedFile(r.owner(), uploadSourceNamespace, *intent.Staged); err != nil {
		return api.File{}, err
	}
	if err := r.cfg.Journal.Delete(r.owner(), migrationNamespace, key); err != nil {
		return api.File{}, err
	}
	return file, nil
}

func (r *Repository) uploadCapturedBody(ctx context.Context, key string, work *rowWork) error {
	intent := work.Creation
	source, err := r.cfg.Journal.OpenStagedFile(ctx, r.owner(), uploadSourceNamespace, *intent.Staged)
	if err != nil {
		return err
	}
	defer func() { _ = source.Close() }()
	pointer, err := r.ensureBody(ctx, key, work, intent.Item, "binary", source, intent.Staged.SizeBytes, func() (string, error) { return intent.Staged.SHA256, nil })
	if err != nil {
		return err
	}
	intent.Binary = &pointer
	return r.saveWork(ctx, key, *work)
}
