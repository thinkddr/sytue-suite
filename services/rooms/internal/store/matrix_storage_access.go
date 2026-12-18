// SPDX-License-Identifier: Apache-2.0
package store

import (
	"context"

	"github.com/jackc/pgx/v5"

	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
	"git.sytue.eu/sytue/one/services/rooms/internal/domain"
)

// retirarDeOrganizacion son los pasos 2 y 3 de una retirada de organización: con
// la denegación ya escrita, cierra sus cuentas de almacenamiento de esa
// organización en Synapse y confirma. Devuelve si confirmó y cómo terminó la
// llamada, para deshacer la marca de una retirada síncrona que Synapse no aplicó.
//
// Antes de llamar se toman, y se sueltan, las filas de la identidad y de la
// organización en el orden en que las toma la puerta: así se espera a quien la
// tenga abierta (una cuenta de producto que se esté reanudando), y quien llegue
// después ya ve la denegación. Esta transacción nunca espera el cerrojo de un
// canal con la identidad tomada.
//
// La llamada a Synapse va después, con el cerrojo del ciclo y las filas solo
// sostenidas para las réplicas anteriores (filaParaLlamar, R2): la puerta y la
// vía sin espejo no la esperan, y una activación más nueva de la organización,
// que también toma el cerrojo, no se confirma mientras esta retirada sigue
// llamando. Un reintento tardío no bloquea una cuenta reactivada: con el cerrojo
// ya tomado se vuelve a decidir con la fila (llamarYConfirmarTx).
func (s *Store) retirarDeOrganizacion(ctx context.Context, espejo espejoCiclo, subject string, orden ordenCiclo, origen OrigenOrden) (bool, pasoLlamar) {
	tenant := tenancy.MustFrom(ctx)
	var paso pasoLlamar
	paso.err = s.pool.InMaintenanceTx(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `INSERT INTO matrix_identity_access(subject) VALUES($1) ON CONFLICT DO NOTHING`, subject); err != nil {
			return err
		}
		var locked string
		if err := tx.QueryRow(ctx, `SELECT subject FROM matrix_identity_access WHERE subject=$1 `+filaParaEscribir, subject).Scan(&locked); err != nil {
			return err
		}
		if err := pg.SetTenant(ctx, tx, tenant.Slug); err != nil {
			return err
		}
		_, err := espejo.filaTx(ctx, tx, filaParaEscribir)
		return err
	})
	if paso.err != nil {
		return false, paso
	}
	if s.matrixGate == nil {
		paso.err = domain.ErrMatrixUnavailable
		return false, paso
	}
	llamar := func(ctx context.Context) error {
		paso.llamo = true
		paso.remoto = s.matrixGate.RevokeStorageAccess(ctx, subject, tenant.Slug)
		return paso.remoto
	}
	confirmada := false
	paso.err = s.pool.InMaintenanceTx(ctx, func(tx pgx.Tx) error {
		// Las dos filas, sostenidas para las réplicas anteriores a R2 y en el
		// orden de la puerta (filaParaLlamar): su retirada y su activación de la
		// organización las tomaban con FOR UPDATE y esperan a que esta termine.
		// La de la identidad, la primera vez; la de la organización, cada vez.
		identidad := false
		leer := func(cerrojo string) (filaCiclo, error) {
			if !identidad {
				var locked string
				if err := tx.QueryRow(ctx, `SELECT subject FROM matrix_identity_access WHERE subject=$1 `+filaParaLlamar, subject).Scan(&locked); err != nil {
					return filaCiclo{}, err
				}
				if err := pg.SetTenant(ctx, tx, tenant.Slug); err != nil {
					return filaCiclo{}, err
				}
				identidad = true
			}
			return espejo.filaTx(ctx, tx, cerrojo)
		}
		var err error
		confirmada, err = llamarYConfirmarTx(ctx, tx, subject, orden, llamar, leer,
			func() error { return confirmarOrganizacionTx(ctx, tx, espejo, tenant.Slug, subject, orden) },
			func(f filaCiclo) error { return espejo.cederTx(ctx, tx, orden, origen, f) })
		return err
	})
	return confirmada, paso
}
