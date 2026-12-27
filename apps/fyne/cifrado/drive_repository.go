// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cifrado

import (
	"context"

	privateDrive "git.sytue.eu/sytue/one/apps/nucleo/drive"
)

// PreparedDriveRepository preserves the existing Drive presenter contract while
// sharing its source plan with other native consumers of private Drive files.
type PreparedDriveRepository struct {
	*privateDrive.Repository
	ciclo        *RepositoryCycle[*privateDrive.Repository]
	retireSource func(context.Context) error
}

func (r *PreparedDriveRepository) Initialize(ctx context.Context) error { return r.ciclo.Open(ctx) }

//nolint:contextcheck // Detached cleanup joins cancelled presenter work; it never grants new write authority or deletes retained WAL.
func (r *PreparedDriveRepository) Close() {
	ctx := context.Background()
	if _, err := r.ciclo.RetirePreservingWork(ctx); err != nil {
		return
	}
	_ = r.retireSource(ctx)
}
