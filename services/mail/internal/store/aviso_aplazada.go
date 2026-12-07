// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package store

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// El aviso de que el correo nuevo de una cuenta espera a pasar a la bóveda (tabla
// mail_deferred_notices, migración 0044; lo emite delivery/aplazar.go). El MX corre
// en todas las réplicas y cada reintento de cada remitente cae en una cualquiera: el
// «uno por cuenta y día» solo es exacto si se reserva aquí, en una sentencia.

// ReservarAvisoAplazada reserva el aviso a esta cuenta si nadie se lo ha mandado en la
// última `ventana`. Devuelve true si la reserva es de quien llama, con su marca para
// soltarla si el aviso no llega a salir. Una cuenta que no es de la organización del
// contexto no reserva nada.
func (s *Store) ReservarAvisoAplazada(ctx context.Context, cuenta uuid.UUID, ventana time.Duration) (time.Time, bool, error) {
	var marca time.Time
	err := s.pool.InTenantTx(ctx, func(tx pgx.Tx) error {
		// Sale de `accounts` para no apuntar una cuenta de otra organización (la
		// clave ajena no mira la RLS). Si ya hay fila y es reciente, el WHERE del DO
		// UPDATE no la toca y no vuelve nada: ErrNoRows, sin reserva. Dos réplicas a
		// la vez: la segunda espera a que la primera confirme y ve ya su marca.
		return tx.QueryRow(ctx, `
			INSERT INTO mail_deferred_notices AS d (account_id, tenant, notified_at)
			SELECT id, tenant, now() FROM accounts WHERE tenant = $1 AND id = $2
			ON CONFLICT (account_id) DO UPDATE SET notified_at = now()
			WHERE d.notified_at <= now() - make_interval(secs => $3)
			RETURNING d.notified_at`, tenantOf(ctx), cuenta, ventana.Seconds()).Scan(&marca)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return time.Time{}, false, nil
	}
	if err != nil {
		return time.Time{}, false, fmt.Errorf("store: reservar el aviso de correo aplazado: %w", err)
	}
	return marca, true, nil
}

// SoltarAvisoAplazada deshace la reserva `marca` de un aviso que no ha salido, para que
// el siguiente aplazamiento lo vuelva a intentar en vez de esperar a la ventana. Solo
// borra esa marca: si la fila ya es de otra reserva, no la toca.
func (s *Store) SoltarAvisoAplazada(ctx context.Context, cuenta uuid.UUID, marca time.Time) error {
	return s.pool.InTenantTx(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `DELETE FROM mail_deferred_notices WHERE tenant = $1 AND account_id = $2 AND notified_at = $3`,
			tenantOf(ctx), cuenta, marca); err != nil {
			return fmt.Errorf("store: soltar el aviso de correo aplazado: %w", err)
		}
		return nil
	})
}
