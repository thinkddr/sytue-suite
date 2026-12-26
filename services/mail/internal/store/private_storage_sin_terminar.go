// SPDX-License-Identifier: Apache-2.0
package store

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"git.sytue.eu/sytue/one/apps/nucleo/mail/model"
)

// PrivateStorageUnfinishedOutbound dice, de la captura retenida de la época epoch de
// owner, cuántas filas 'outbound' tiene y cuáles no estaban terminadas al congelar
// (model.EnvioTerminado).
//
// Es para «Del servidor, sin enviar» del dispositivo. Sin esto, el núcleo tenía que
// leer de la bóveda los metadatos de TODAS las filas 'outbound' para saber su estado,
// porque solo está ahí dentro, y services/mail nunca borra una fila de entrega: una
// cuenta con 5.000 envíos eran 5.000 peticiones, y en la web en cada sesión, porque su
// índice se borra al salir. Con esto lee solo las que se listan.
//
// Lo protege lo mismo que la lectura de la fuente (PrivateStorageSourcePage): la
// transacción fija el dueño (privateTx) y la política de fila solo deja leer las suyas;
// y la época tiene que ser la congelada (privateMailEpoch). El estado se saca en SQL y
// lo clasifica Go con la definición que comparte con el núcleo: un JSON que no se lea
// hace fallar la consulta, y entonces el núcleo lee todas, como antes.
func (s *Store) PrivateStorageUnfinishedOutbound(ctx context.Context, owner string, epoch uuid.UUID) (model.EnviosSinTerminar, error) {
	result := model.EnviosSinTerminar{Epoch: epoch.String(), IDs: []string{}}
	err := s.privateTx(ctx, owner, func(tx pgx.Tx) error {
		if err := privateMailEpoch(ctx, tx, tenantOf(ctx), owner, epoch); err != nil {
			return err
		}
		var err error
		result.Total, result.IDs, err = enviosDeLaCaptura(ctx, tx, tenantOf(ctx), owner, epoch)
		return err
	})
	if err != nil {
		return model.EnviosSinTerminar{}, err
	}
	// Lo que se contesta tiene que valer para quien lo pide: un id que no fuese un id de
	// fila haría que el núcleo descartase la respuesta entera.
	if err := result.Validate(epoch.String()); err != nil {
		return model.EnviosSinTerminar{}, err
	}
	return result, nil
}

// enviosDeLaCaptura cuenta las filas 'outbound' de la captura y dice cuáles no estaban
// terminadas, en orden. La retirada de la fuente (retirada_fuente.go) conserva esas.
func enviosDeLaCaptura(ctx context.Context, tx pgx.Tx, tenant, owner string, epoch uuid.UUID) (total int64, sinAcabar []string, err error) {
	sinAcabar = []string{}
	// Con account_id, la consulta va por la clave primaria de la captura entera.
	rows, err := tx.Query(ctx, `SELECT o.id,convert_from(o.payload,'UTF8')::jsonb->>'state'
 FROM mail_private_storage_source o JOIN mail_private_storage_states st
   ON st.tenant=o.tenant AND st.account_id=o.account_id AND st.owner_sub=o.owner_sub AND st.epoch=o.epoch
 WHERE st.tenant=$1 AND st.owner_sub=$2 AND st.epoch=$3 AND o.kind='outbound'
 ORDER BY o.id`, tenant, owner, epoch)
	if err != nil {
		return 0, nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		var state *string
		if err := rows.Scan(&id, &state); err != nil {
			return 0, nil, err
		}
		total++
		if sinTerminar(state) {
			sinAcabar = append(sinAcabar, id)
		}
	}
	return total, sinAcabar, rows.Err()
}

// sinTerminar: una fila sin estado (NULL) tampoco está terminada; el núcleo la lee y
// decide con sus propios bytes.
func sinTerminar(state *string) bool {
	return state == nil || !model.EnvioTerminado(*state)
}
