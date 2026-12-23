// SPDX-License-Identifier: Apache-2.0
package mail

import (
	"context"
	"io"

	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

// RetainedSourcePage lists authenticated encrypted originals, including domain
// rows which do not yet have a live projection. It never re-enumerates SQL.
func (r *Repository) RetainedSourcePage(parent context.Context, after storage.LegacySourceCursor, limit int) (storage.StreamSourcePage, error) {
	page := storage.StreamSourcePage{Scope: r.cfg.Scope, Epoch: r.cfg.MigrationState.Epoch, Rows: []storage.StreamSourceRow{}}
	if limit < 1 || limit > storage.MaxLegacySourceRows || after != (storage.LegacySourceCursor{}) && !storage.SourceCursorValid(after) {
		return page, ErrRecord
	}
	err := r.run(parent, true, func(ctx context.Context, s storage.AtomicCatalogSnapshot) error {
		receipt, err := r.retainedReceipt(ctx, s)
		if err != nil {
			return err
		}
		faltan := sinContenido(s, "")
		for _, item := range receipt.Sources {
			row := item.Source
			if row.Kind < after.Kind || row.Kind == after.Kind && row.ID <= after.ID {
				continue
			}
			if faltan[item.Archive] {
				continue // se eliminó del todo: ya no hay original que sacar
			}
			if len(page.Rows) == limit {
				last := page.Rows[len(page.Rows)-1]
				page.Next = &storage.LegacySourceCursor{Kind: last.Kind, ID: last.ID}
				break
			}
			page.Rows = append(page.Rows, row)
		}
		return nil
	})
	return page, err
}

func (r *Repository) retainedReceipt(ctx context.Context, s storage.AtomicCatalogSnapshot) (ImportReceipt, error) {
	receipt, err := r.loadImportReceipt(ctx, s)
	if err != nil {
		return receipt, err
	}
	return receipt, r.checkRetainedReceipt(receipt)
}

// checkRetainedReceipt comprueba un recibo ya leído: v2 y con un plan de fuentes que
// cuadra con la época. Va aparte para quien ya tiene el recibo y necesita saber antes
// si es v1 (retainedReceiptV2).
func (r *Repository) checkRetainedReceipt(receipt ImportReceipt) error {
	if receipt.Kind != migrationKindV2 {
		return ErrNotReady
	}
	items := make([]importItem, len(receipt.Sources))
	for index, item := range receipt.Sources {
		items[index].Source = item.Source
		if !item.Archive.Valid() {
			return ErrRecord
		}
	}
	return checkSourcePlan(r.cfg.MigrationState, items)
}

// OpenRetainedSource retains the actual repository work lease until the reader
// is closed. Descriptor, index, manifest length and full checksum must agree.
// It permits export/recovery of aliases, held MIME and exact policy originals
// without making them plaintext server data or implicitly resending anything.
func (r *Repository) OpenRetainedSource(parent context.Context, wanted storage.StreamSourceRow) (io.ReadCloser, error) {
	if !sourceKind(wanted.Kind) || wanted.Validate() != nil {
		return nil, ErrRecord
	}
	readerCtx, release, err := r.start(parent)
	if err != nil {
		return nil, err
	}
	adopted := false
	defer func() {
		if !adopted {
			release()
		}
	}()
	var out io.ReadCloser
	err = r.runAdmitted(readerCtx, true, func(ctx context.Context, s storage.AtomicCatalogSnapshot) error {
		receipt, err := r.retainedReceipt(ctx, s)
		if err != nil {
			return err
		}
		selected, err := selectRetainedSource(receipt, wanted)
		if err != nil {
			return err
		}
		version, err := r.resolveRetainedSourceVersion(s, wanted, selected)
		if err != nil {
			return err
		}
		reader, err := r.abrirFuenteResuelta(ctx, readerCtx, wanted, version)
		if err != nil {
			return err
		}
		r.retainBodyReader(readerCtx, reader, release)
		out = reader
		adopted = true
		return nil
	})
	return out, err
}

// abrirFuenteResuelta es lo que OpenRetainedSource hace con la versión de wanted ya
// resuelta en el catálogo (resolveRetainedSourceVersion): de un fichero, comprueba su
// compromiso (objeto, revisión, tamaño y SHA-256) y lo abre; de un registro, lo lee y
// lo compara entero (verifyArchiveVersion). No mira el catálogo, así que se puede
// llamar sin el repositorio cogido: los asuntos de lo retenido se resuelven todos con
// un catálogo y un recibo, y se leen fuera (retenidosPendientes).
//
// readerCtx es la vida del flujo de un MIME grande (openMIMEReader); quien lo abre lo
// cierra.
func (r *Repository) abrirFuenteResuelta(ctx, readerCtx context.Context, wanted storage.StreamSourceRow, version storage.ObjectVersion) (*bodyReader, error) {
	pointer := version.Commit.Content
	if pointer.Kind != "file" {
		data, err := r.verifyArchiveVersion(ctx, version, wanted)
		if err != nil {
			return nil, err
		}
		return newBodyReader(data), nil
	}
	info, checksum, err := r.cfg.Files.Commitment(ctx, pointer.Reference, version.ObjectID, pointer.RevisionID)
	if err != nil {
		return nil, err
	}
	if info.Validate(r.cfg.Scope) != nil || info.ObjectID != version.ObjectID || info.RevisionID != pointer.RevisionID || info.SizeBytes != wanted.Size || checksum != wanted.SHA256 {
		return nil, ErrRecord
	}
	return r.openMIMEReader(ctx, readerCtx, version, wanted.Size)
}

func selectRetainedSource(receipt ImportReceipt, wanted storage.StreamSourceRow) (*ImportedSource, error) {
	var selected *ImportedSource
	for index := range receipt.Sources {
		item := &receipt.Sources[index]
		if item.Source.Kind == wanted.Kind && item.Source.ID == wanted.ID {
			if selected != nil || item.Source != wanted {
				return nil, ErrRecord
			}
			selected = item
		}
	}
	if selected == nil {
		return nil, ErrNotFound
	}
	return selected, nil
}

func (r *Repository) resolveRetainedSourceVersion(s storage.AtomicCatalogSnapshot, wanted storage.StreamSourceRow, selected *ImportedSource) (storage.ObjectVersion, error) {
	entry, found := s.Entries[selected.Archive]
	if !found {
		return storage.ObjectVersion{}, ErrNotReady
	}
	version, found, err := storage.AcceptedAtomicObject(s, r.cfg.Scope, entry.Record.ObjectID, "", &selected.Archive)
	if err != nil || !found {
		return storage.ObjectVersion{}, ErrRecord
	}
	typ, id := sourceArchive(wanted)
	h, err := decodeHeader(version)
	if err != nil || h.Type != typ || h.ID != id || version.Commit.State != "live" || version.Commit.Content == nil {
		return storage.ObjectVersion{}, ErrRecord
	}
	if sinContenido(s, version.ObjectID)[version.Reference] {
		return storage.ObjectVersion{}, errEliminado
	}
	return version, nil
}
