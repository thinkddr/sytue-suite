// SPDX-License-Identifier: Apache-2.0
package mail

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"slices"

	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

const ingestNamespace = "mail-private-ingest-v1"

type ingestIntent struct {
	Version        int                       `json:"v"`
	Scope          storage.Scope             `json:"scope"`
	Target         storage.PublicationTarget `json:"target"`
	ID             string                    `json:"id"`
	Operation      string                    `json:"operation"`
	Envelope       []byte                    `json:"envelope"`
	Size           int64                     `json:"size"`
	SHA256         string                    `json:"sha256"`
	Revision       string                    `json:"revision"`
	Parents        []storage.Reference       `json:"parents"`
	MessageParents []storage.Reference       `json:"message_parents"`
	File           *storage.Reference        `json:"file,omitempty"`
	MIME           *storage.Reference        `json:"mime,omitempty"`
}

type contextReaderAt struct {
	ctx    context.Context
	reader io.ReaderAt
}

func (r contextReaderAt) ReadAt(out []byte, offset int64) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.reader.ReadAt(out, offset)
}

func sourceDigest(ctx context.Context, source io.ReaderAt, size, limit int64) (string, error) {
	if source == nil || size < 0 || size > limit {
		return "", ErrRecord
	}
	reader := contextReaderAt{ctx: ctx, reader: source}
	hash := sha256.New()
	n, err := io.Copy(hash, io.NewSectionReader(reader, 0, size))
	if err != nil {
		return "", err
	}
	if n != size {
		return "", ErrRecord
	}
	var tail [1]byte
	nTail, err := reader.ReadAt(tail[:], size)
	if nTail != 0 || !errors.Is(err, io.EOF) {
		return "", ErrRecord
	}
	return hex.EncodeToString(hash.Sum(nil)), nil
}

// maxPadres son los que admite un commit (storage.ObjectCommit).
const maxPadres = 16

// versionReferences son los padres de lo siguiente que se publique de un objeto: su
// única cabeza. Si se guarda a propósito sobre algo eliminado, también las que quedaron
// sueltas a la vez que la eliminación: sin citarlas volverían como otra cabeza viva, y el
// borrador recién guardado sería un conflicto.
func (r *Repository) versionReferences(s storage.AtomicCatalogSnapshot, object string) ([]storage.Reference, error) {
	versions := heads(s, object)
	if len(versions) > 1 {
		return nil, ErrConflict
	}
	if len(versions) == 1 && versions[0].Commit.State == "deleted" {
		if todas := heads(r.catalogo, object); len(todas) > 1 {
			versions = todas[:min(len(todas), maxPadres)]
		}
	}
	refs := make([]storage.Reference, len(versions))
	for i, version := range versions {
		refs[i] = version.Reference
	}
	return refs, nil
}

// StoreMessage is the authorized-device ingress operation. operation is a
// stable worker/editor id, supplied before its first attempt. It retains a
// complete encrypted WAL before uploading MIME, uses the original room/device,
// and never calls the plaintext SMTP, JMAP or message-storage service.
type ingestMessage struct {
	ID        string `json:"id"`
	MailboxID string `json:"mailbox_id"`
	Size      int64  `json:"size"`
}

func (r *Repository) StoreMessage(parent context.Context, operation string, envelope []byte, source io.ReaderAt, size int64) error {
	if !storage.Identifier(operation) || len(envelope) > storage.MaxRecordBytes/2 {
		return ErrRecord
	}
	var message ingestMessage
	if json.Unmarshal(envelope, &message) != nil || message.ID == "" || message.MailboxID == "" || message.Size != size {
		return ErrRecord
	}
	envelope = bytes.Clone(envelope)
	defer clear(envelope)
	return r.run(parent, true, func(ctx context.Context, snapshot storage.AtomicCatalogSnapshot) error {
		// La persona ya lo eliminó del todo, desde aquí o desde otro dispositivo, y la cola
		// lo entrega otra vez porque se perdió el acuse: está recibido, y no vuelve.
		object := objectID("message", message.ID)
		if eliminado(snapshot, object) {
			return r.olvidarRecogida(ctx, operation)
		}
		err := r.placeMessage(ctx, snapshot, operation, message, envelope, source, size)
		if errors.Is(err, errEliminado) && eliminado(r.catalogo, object) {
			return nil // lo eliminaron mientras se guardaba
		}
		return err
	})
}

// placeMessage decide dónde va un correo que llega y lo guarda.
func (r *Repository) placeMessage(ctx context.Context, snapshot storage.AtomicCatalogSnapshot, operation string, message ingestMessage, envelope []byte, source io.ReaderAt, size int64) error {
	// Lo importado va a la carpeta que pidió, no al buzón de sistema que el
	// servidor puso de red (import_folder.go).
	placed, snapshot, err := r.placeImport(ctx, snapshot, operation, message.ID, envelope)
	if err != nil {
		return err
	}
	if placed == nil {
		// Lo que llega: su remitente y su asunto, y las reglas de la persona.
		if placed, err = r.placeReceived(ctx, snapshot, operation, message.ID, envelope, source, size); err != nil {
			return err
		}
	}
	if placed == nil {
		return r.storeMessage(ctx, snapshot, operation, message, envelope, source, size)
	}
	defer clear(placed)
	var probe importProbe
	if json.Unmarshal(placed, &probe) != nil {
		return ErrRecord
	}
	message.MailboxID = probe.MailboxID
	return r.storeMessage(ctx, snapshot, operation, message, placed, source, size)
}

// olvidarRecogida suelta lo que quedara a medias de guardar un mensaje ya eliminado: su
// intención y la subida de su MIME.
func (r *Repository) olvidarRecogida(ctx context.Context, operation string) error {
	owner := r.receiptOwner()
	return r.cfg.Journal.Exclusive(ctx, owner, ingestNamespace, operation, func() error {
		var work ingestIntent
		found, err := r.cfg.Journal.Read(owner, ingestNamespace, operation, &work)
		clear(work.Envelope)
		if err != nil || !found {
			return err
		}
		if err := r.soltarSubida(ctx, ingestJob(operation), work.MIME); err != nil {
			return err
		}
		return r.cfg.Journal.Delete(owner, ingestNamespace, operation)
	})
}

// soltarSubida retira del diario una subida que ya no va a terminar. Con su índice
// publicado basta con el acuse; sin él no hay nada que acusar.
func (r *Repository) soltarSubida(ctx context.Context, job string, index *storage.Reference) error {
	if index != nil {
		if err := r.cfg.Files.Acknowledge(ctx, job, *index); err == nil || errors.Is(err, storage.ErrUploadMissing) {
			return nil
		} else if ctx.Err() != nil {
			return ctx.Err()
		}
	}
	return r.cfg.Journal.Delete(r.receiptOwner(), storage.PendingUploadsNamespace, job)
}

func ingestJob(operation string) string { return "mail_mime_" + digest([]byte(operation)) }

// storeMessage requires the repository's admitted work and catalog lock. Editors
// and authorized ingress share the same retained MIME publication protocol.
func (r *Repository) storeMessage(ctx context.Context, snapshot storage.AtomicCatalogSnapshot, operation string, message ingestMessage, envelope []byte, source io.ReaderAt, size int64) error {
	if !storage.Identifier(operation) || len(envelope) > storage.MaxRecordBytes/2 {
		return ErrRecord
	}
	mailbox, err := r.document(ctx, snapshot, "mailbox", message.MailboxID)
	clear(mailbox)
	if errors.Is(err, ErrNotFound) {
		return ErrNotFound // no hay carpeta: no es que se eliminara el mensaje (errEliminado)
	}
	if err != nil {
		return err
	}
	checksum, err := sourceDigest(ctx, source, size, r.messageLimit())
	if err != nil {
		return err
	}
	owner := r.cfg.Scope.Tenant + "\x00" + r.cfg.Scope.Subject + "\x00mail"
	return r.cfg.Journal.Exclusive(ctx, owner, ingestNamespace, operation, func() error {
		work, done, err := r.loadIngestIntent(ctx, snapshot, owner, operation, message.ID, envelope, size, checksum)
		if err != nil || done {
			return err
		}
		defer clear(work.Envelope)
		if err := work.validate(r.cfg.Scope, message.ID, operation, envelope, size, checksum); err != nil {
			return err
		}
		return r.resumeIngest(ctx, owner, &work, source)
	})
}

func (r *Repository) loadIngestIntent(ctx context.Context, snapshot storage.AtomicCatalogSnapshot, owner, operation, id string, envelope []byte, size int64, checksum string) (ingestIntent, bool, error) {
	var work ingestIntent
	found, err := r.cfg.Journal.Read(owner, ingestNamespace, operation, &work)
	if err != nil || found {
		return work, false, err
	}
	done, err := r.alreadyStored(ctx, snapshot, id, operation, envelope, checksum)
	if err != nil || done {
		return work, done, err
	}
	parents, err := r.versionReferences(snapshot, objectID("mime", id))
	if err != nil {
		return work, false, err
	}
	messageParents, err := r.versionReferences(snapshot, objectID("message", id))
	if err != nil {
		return work, false, err
	}
	return ingestIntent{Version: 1, Scope: r.cfg.Scope, Target: snapshot.Binding.Target, ID: id, Operation: operation, Envelope: bytes.Clone(envelope), Size: size, SHA256: checksum, Revision: uuid.NewString(), Parents: parents, MessageParents: messageParents}, false, nil
}

func (w ingestIntent) validate(scope storage.Scope, id, operation string, envelope []byte, size int64, checksum string) error {
	if w.Version != 1 || w.Scope != scope || w.ID != id || w.Operation != operation || !bytes.Equal(w.Envelope, envelope) || w.Size != size || w.SHA256 != checksum || !storage.Identifier(w.Revision) || len(w.Parents) > maxPadres || len(w.MessageParents) > maxPadres {
		return ErrRecord
	}
	if w.File != nil && (!w.File.Valid() || w.File.RoomID != w.Target.RoomID) || w.MIME != nil && (!w.MIME.Valid() || w.MIME.RoomID != w.Target.RoomID) {
		return ErrRecord
	}
	return nil
}

func (r *Repository) resumeIngest(ctx context.Context, owner string, work *ingestIntent, source io.ReaderAt) error {
	if err := r.cfg.Crypto.CheckStoragePublicationTarget(work.Target); err != nil {
		return err
	}
	if err := r.cfg.Journal.Write(owner, ingestNamespace, work.Operation, work); err != nil {
		return err
	}
	job := ingestJob(work.Operation)
	if err := r.storeIngestFile(ctx, owner, job, work, source); err != nil {
		return err
	}
	index, err := r.storeIngestMIMEIndex(ctx, owner, job, work)
	if err != nil {
		return err
	}
	// Si lo eliminaron del todo mientras se guardaba, eliminado gana: se recoge lo que
	// quedaba a medias igual que si se hubiera guardado, y se dice.
	stored := r.storeIngestEnvelope(ctx, work, index.Reference)
	if stored != nil && !errors.Is(stored, errEliminado) {
		return stored
	}
	if err := r.cfg.Files.Acknowledge(ctx, job, index.Reference); err != nil && !errors.Is(err, storage.ErrUploadMissing) {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := r.cfg.Journal.Delete(owner, ingestNamespace, work.Operation); err != nil {
		return err
	}
	return stored
}

func (r *Repository) storeIngestFile(ctx context.Context, owner, job string, work *ingestIntent, source io.ReaderAt) error {
	if work.File == nil {
		ref, err := r.cfg.Files.Upload(ctx, job, work.Target, storage.FileRequest{ObjectID: objectID("mime", work.ID), RevisionID: work.Revision, SizeBytes: work.Size, Metadata: []byte(`{"kind":"org.sytue.mail.message.v1","content_type":"message/rfc822"}`)}, source)
		if err != nil {
			return err
		}
		if !ref.Valid() || ref.RoomID != work.Target.RoomID {
			return ErrRecord
		}
		work.File = &ref
		if err := r.cfg.Journal.Write(owner, ingestNamespace, work.Operation, work); err != nil {
			return err
		}
	}
	info, actualHash, err := r.cfg.Files.Commitment(ctx, *work.File, objectID("mime", work.ID), work.Revision)
	if err != nil {
		return err
	}
	if actualHash != work.SHA256 || info.ObjectID != objectID("mime", work.ID) || info.RevisionID != work.Revision || info.SizeBytes != work.Size {
		return ErrRecord
	}
	return nil
}

func (r *Repository) storeIngestMIMEIndex(ctx context.Context, owner, job string, work *ingestIntent) (storage.ObjectVersion, error) {
	metadata, _ := json.Marshal(header{Kind: kind, Type: "mime", ID: work.ID})
	commit := storage.ObjectCommit{Kind: storage.ObjectKind, State: "live", Metadata: metadata, Parents: slices.Clone(work.Parents), Content: &storage.ContentPointer{Kind: "file", RevisionID: work.Revision, Reference: *work.File}}
	index, err := r.cfg.Crypto.PutStorageObjectAt(ctx, work.Target, job+"_index", objectID("mime", work.ID), work.Revision+"_index", commit)
	if err != nil {
		return index, err
	}
	want, _ := json.Marshal(commit)
	actual, _ := json.Marshal(index.Commit)
	if index.ObjectID != objectID("mime", work.ID) || index.RevisionID != work.Revision+"_index" || !index.Reference.Valid() || index.Reference.RoomID != work.Target.RoomID || !bytes.Equal(want, actual) || work.MIME != nil && *work.MIME != index.Reference {
		return index, ErrRecord
	}
	work.MIME = &index.Reference
	return index, r.cfg.Journal.Write(owner, ingestNamespace, work.Operation, work)
}

func (r *Repository) storeIngestEnvelope(ctx context.Context, work *ingestIntent, mime storage.Reference) error {
	current, err := r.cargar(ctx)
	if err != nil {
		return err
	}
	if sinContenido(current, objectID("mime", work.ID))[mime] {
		return errEliminado // otro dispositivo limpió ese MIME: sin él no hay mensaje que guardar
	}
	currentParents, err := r.versionReferences(current, objectID("message", work.ID))
	if err != nil {
		return err
	}
	document := MessageDocument{Kind: messageKind, Envelope: bytes.Clone(work.Envelope), MIME: mime, Operation: work.Operation}
	payload, err := json.Marshal(document)
	clear(document.Envelope)
	if err != nil {
		return err
	}
	defer clear(payload)
	if !slices.Equal(currentParents, work.MessageParents) {
		existing, err := r.document(ctx, current, "message", work.ID)
		if err != nil {
			return err
		}
		equal := bytes.Equal(existing, payload)
		clear(existing)
		if !equal {
			return ErrConflict
		}
	}
	return r.writeDocument(ctx, current, "message", work.ID, payload, "live")
}

func (r *Repository) alreadyStored(ctx context.Context, snapshot storage.AtomicCatalogSnapshot, id, operation string, envelope []byte, checksum string) (bool, error) {
	raw, err := r.document(ctx, snapshot, "message", id)
	if errors.Is(err, ErrNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	defer clear(raw)
	_, document, err := decodeMessage(raw, id)
	defer clear(document.Envelope)
	if err != nil {
		return false, err
	}
	if document.Operation != operation {
		return false, nil
	}
	if !bytes.Equal(document.Envelope, envelope) {
		return false, ErrConflict
	}
	body, err := r.readMIMEVersion(snapshot, document.MIME, id)
	if err != nil {
		return false, err
	}
	pointer := body.Commit.Content
	if pointer == nil || pointer.Kind != "file" {
		return false, ErrRecord
	}
	_, actual, err := r.cfg.Files.Commitment(ctx, pointer.Reference, body.ObjectID, pointer.RevisionID)
	if err != nil {
		return false, err
	}
	if actual != checksum {
		return false, ErrConflict
	}
	return true, nil
}
