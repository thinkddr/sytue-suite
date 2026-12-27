// SPDX-License-Identifier: Apache-2.0
package notes

import (
	"context"
	"errors"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/notas"
)

// The caller holds the existing cross-process sender lock and has finished older
// accepted requests, so a newer draft obtains its CAS input after their cleanup.
func (p *Pantalla) entregarEdicionPrivada(ctx context.Context, id string, draft borradorEdicion, send func(context.Context, borradorEdicion, func(context.Context, api.Note) error) (api.Note, error)) (api.Note, error) {
	work := p.vida().work
	delivery, err := work.BeginEditorDelivery(ctx, id, draft)
	if err != nil {
		return api.Note{}, err
	}
	acknowledged := false
	updated, err := send(ctx, draft, func(ctx context.Context, updated api.Note) error {
		if err := work.MarkEditorDelivery(ctx, delivery, updated); err != nil {
			return err
		}
		acknowledged = true
		return nil
	})
	if esConflicto(err) && !acknowledged {
		// Refused, not lost: the same request can never be applied. Keeping it would
		// replay the refusal before every later save of this note.
		return api.Note{}, errors.Join(err, work.DropEditorDelivery(ctx, delivery))
	}
	if err != nil {
		return api.Note{}, err
	}
	if !acknowledged {
		return api.Note{}, api.ErrPrivateNotesOperation
	}
	return updated, work.FinishEditorDelivery(ctx, delivery)
}

func (p *Pantalla) reanudarEntregaEdicion(ctx context.Context, delivery notas.EditorDelivery) error {
	draft := delivery.Draft
	if draft.Blocked {
		return api.ErrDatosCifradosNotas
	}
	if err := draft.Input.ValidarEnlacesCifrados(); err != nil {
		return err
	}
	if !draft.ExpectedUpdatedAt.IsZero() {
		expected := draft.ExpectedUpdatedAt
		draft.Input.ExpectedUpdatedAt = &expected
	}
	acknowledge := func(ctx context.Context, updated api.Note) error {
		return p.vida().work.MarkEditorDelivery(ctx, delivery, updated)
	}
	_, found, err := p.svc.ResumeNoteAcknowledged(ctx, draft.NoteID, draft.NotebookID, draft.Input, acknowledge)
	if err != nil {
		return err
	}
	if !found && delivery.AcceptedAt.IsZero() {
		_, err := p.svc.UpdateNoteAcknowledged(ctx, draft.NoteID, draft.NotebookID, draft.Input, acknowledge)
		if esConflicto(err) {
			// The note moved on without this request. Its source is still in the journal
			// and goes out below, against the current version or as a conflict to solve.
			return p.vida().work.DropEditorDelivery(ctx, delivery)
		}
		if err != nil {
			return err
		}
	}
	return p.vida().work.FinishEditorDelivery(ctx, delivery)
}
