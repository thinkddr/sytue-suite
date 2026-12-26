// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package store

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

// RetirarAvisosDeCorreo borra los avisos «Nuevo correo de X» de `subject` en la
// organización del contexto, leídos o no, hasta `hasta`: guardan en claro el remitente y
// el asunto, y Mail acaba de retirar su copia (hubnotify.EventoCorreoRetirado). Los demás
// avisos de Mail (un buzón compartido, el correo que espera) no llevan nada de un mensaje
// y se quedan. Repetirlo no hace nada. Devuelve cuántos avisos borró.
//
// Están en tres sitios:
//   - `notifications`, aunque la fuente de One esté congelada: al soltarla no vuelven;
//   - las copias que esperan a que se suelte (`hub_private_notices`);
//   - la captura de una fuente congelada, también la de una ya soltada. Esa fila no se
//     borra: se vacía, y el recuento que se declaró al congelar sigue cuadrando (0022).
//
// Una entrega sellada para un aparato antes del corte de la ADR 0091 no se toca: está
// cifrada y el servidor no la puede leer.
func (s *Store) RetirarAvisosDeCorreo(ctx context.Context, subject string, hasta time.Time) (int64, error) {
	var n int64
	err := s.privateHubTx(ctx, subject, func(scope storage.Scope, tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT set_config('app.hub_correo_retirado', jsonb_build_array($1::text, $2::text)::text, true)`,
			scope.Tenant, scope.Subject); err != nil {
			return err
		}
		// Soltar la fuente toma esta fila FOR UPDATE y pasa las copias a `notifications`:
		// sin el cerrojo, una copia se escaparía entre los dos DELETE.
		if _, err := tx.Exec(ctx, `SELECT 1 FROM hub_private_storage_states WHERE tenant = $1 AND owner_sub = $2 FOR SHARE`,
			scope.Tenant, scope.Subject); err != nil {
			return err
		}
		for _, sql := range []string{
			`DELETE FROM notifications WHERE tenant = $1 AND subject = $2
			    AND source = 'mail' AND type = 'mail.message.received' AND created_at <= $3`,
			`DELETE FROM hub_private_notices WHERE tenant = $1 AND subject = $2
			    AND source = 'mail' AND type = 'mail.message.received' AND created_at <= $3`,
		} {
			tag, err := tx.Exec(ctx, sql, scope.Tenant, scope.Subject, hasta)
			if err != nil {
				return err
			}
			n += tag.RowsAffected()
		}
		if _, err := tx.Exec(ctx,
			`UPDATE hub_private_storage_snapshot SET payload = '{}'::bytea, updated_at = now()
			  WHERE tenant = $1 AND owner_sub = $2 AND kind = 'notification'
			    AND convert_from(payload, 'UTF8')::jsonb @> '{"source":"mail","type":"mail.message.received"}'
			    AND (convert_from(payload, 'UTF8')::jsonb->>'created_at')::timestamptz <= $3`,
			scope.Tenant, scope.Subject, hasta); err != nil {
			return err
		}
		if n == 0 {
			return nil
		}
		// La campana abierta recarga la lista y el contador.
		return senalAvisoRetenidoTx(ctx, tx, scope.Tenant, scope.Subject)
	})
	return n, err
}
