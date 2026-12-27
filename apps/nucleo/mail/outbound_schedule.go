// SPDX-License-Identifier: Apache-2.0
package mail

import (
	"context"
	"errors"
	"slices"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

func (r *Repository) Scheduled(parent context.Context) ([]api.MailScheduled, error) {
	if err := r.DiscoverOutbound(parent); err != nil {
		return nil, err
	}
	var out []api.MailScheduled
	err := r.run(parent, true, func(ctx context.Context, s storage.AtomicCatalogSnapshot) error {
		// Lo que no vale se salta, como en PendingOutbound: no es un programado que se
		// pueda cancelar ni cambiar de hora, y no puede dejar sin lista a los demás. Lo
		// de otro catálogo tampoco sale de aquí: está en EnviosSaltados.
		_, _, err := r.recorrerEnvios(ctx, s, func(work outboundIntent) {
			if work.Canceled || work.Receipt != nil && work.Receipt.Accepted() {
				return
			}
			out = append(out, programado(work.Attempt.Operation, work.Input, work.Message, work.ReleaseAt))
		})
		if err != nil {
			return err
		}
		slices.SortFunc(out, func(a, b api.MailScheduled) int {
			if n := a.ReleaseAt.Compare(b.ReleaseAt); n != 0 {
				return n
			}
			return a.CreatedAt.Compare(b.CreatedAt)
		})
		return nil
	})
	return out, err
}

func (r *Repository) Reschedule(parent context.Context, id string, when time.Time) error {
	if !canonicalDraftUUID(id) || !when.After(time.Now()) {
		return ErrRecord
	}
	return r.run(parent, true, func(ctx context.Context, s storage.AtomicCatalogSnapshot) error {
		return r.cfg.Journal.Exclusive(ctx, r.outboundOwner(), outboundNamespace, id, func() error {
			work, err := r.loadOutbound(id)
			if errors.Is(err, ErrNotFound) {
				work, err = r.adoptSharedOutbound(ctx, s, id)
			}
			if err != nil {
				return err
			}
			defer clear(work.Envelope)
			if work.sinFuente() {
				if err := r.cfg.Journal.Delete(r.outboundOwner(), outboundNamespace, id); err != nil {
					return err
				}
				return ErrNotFound
			}
			return r.proposeOutboundControl(ctx, s, &work, when, false)
		})
	})
}

func (r *Repository) CancelOutbound(ctx context.Context, id string) error {
	return r.CancelPrivateOutbound(ctx, api.MailOutgoingAttempt{Scope: r.cfg.Scope, Epoch: r.cfg.MigrationState.Epoch, Operation: id})
}
