// SPDX-License-Identifier: Apache-2.0
package store

import (
	"context"

	"github.com/jackc/pgx/v5"

	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/platform/pkg/pg"
)

// Release es «soltar la fuente» (ADR 0086, platform/pkg/soltarfuente): devuelve a
// legacy la fuente frozen/private de esta persona, en la misma transacción de dueño
// que su congelación, y sus fotos vuelven a escribirse por la API con los datos de
// antes de congelar. El servicio ya comprobó la confirmación y la reautenticación.
//
// En la misma sentencia se van el plan de la importación a Matrix de esa época y su
// inventario (migración 0019): sin ellos, una app nativa vieja no puede reanudar la
// importación que la persona acaba de abandonar.
func (p *PrivateSource) Release(ctx context.Context, scope storage.Scope, release pg.PrivateStorageRelease) error {
	return p.ownerTx(ctx, scope, func(tx pgx.Tx) error {
		_, err := pg.ReleasePrivateStorageState(ctx, tx, "photos_private_storage_states", scope.Tenant, scope.Subject, release)
		return err
	})
}
