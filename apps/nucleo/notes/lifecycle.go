// SPDX-License-Identifier: Apache-2.0
package notes

import (
	"context"

	"git.sytue.eu/sytue/one/apps/nucleo/offline"
)

var _ offline.PrivateWork = (*Repository)(nil)

func (r *Repository) Pending(ctx context.Context) (offline.PendingWork, error) {
	if r.filas != nil {
		return r.pendienteDeFilas(), nil
	}
	return r.engine.Pending(ctx)
}

// Drain espera a lo que el motor tenga a medias; sobre filas no hay nada a medias.
func (r *Repository) Drain(ctx context.Context) error {
	if r.filas != nil {
		return nil
	}
	return r.engine.Drain(ctx)
}

func (r *Repository) Resume() error {
	if r.filas != nil {
		return nil
	}
	return r.engine.Resume()
}
