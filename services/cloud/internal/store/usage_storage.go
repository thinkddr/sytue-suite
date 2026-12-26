// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package store

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// StorageUnit es la unidad de lo que mide el controlador: GB × la parte del mes que
// estuvieron guardados, que es como se cobra (EUR/GB·mes).
const StorageUnit = "gb_month"

// sinVisitasSQL deja fuera el almacenamiento que se anotaba al abrir el panel (unidad 'gb',
// antes de la migración 0053): sumaba visitas, no espacio, y no hay forma de saber de ellas
// cuánto había guardado. Las filas se conservan para revisar las facturas que ya salieron
// (docs/operations.md), y una réplica anterior que siga escribiéndolas durante un
// despliegue tampoco cobra.
const sinVisitasSQL = `NOT (metric = 'storage_gb' AND unit = 'gb')`

// StorageBucket es un bucket pendiente de medir.
type StorageBucket struct {
	ServiceID uuid.UUID
	Bucket    string
	MeteredAt time.Time // hasta cuándo está cobrado
}

// ListBucketsToMeter devuelve, CROSS-TENANT, los buckets medidos por última vez antes de
// `cutoff`, los más atrasados primero. Un proyecto en pausa sale: apaga el cómputo, pero
// sus ficheros siguen ahí. Uno borrado no.
//
// No reclama nada: medir un bucket tarda y puede fallar, y avanzar metered_at antes
// perdería esa ventana. Quien cierra es RecordStorageUsage.
//
// ponytail: sin LIMIT; son unos bytes por bucket. Con cientos de miles, paginar.
func (s *Store) ListBucketsToMeter(ctx context.Context, cutoff time.Time) ([]StorageBucket, error) {
	var out []StorageBucket
	err := s.pool.InMaintenanceTx(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			SELECT m.id, m.config_json->>'bucket', m.metered_at
			FROM managed_services m
			JOIN projects p ON p.id = m.project_id AND p.tenant = m.tenant
			WHERE m.kind = 'storage' AND m.status = 'ready' AND m.deleted_at IS NULL
			  AND p.deleted_at IS NULL
			  AND coalesce(m.config_json->>'bucket', '') <> ''
			  AND m.metered_at <= $1
			ORDER BY m.metered_at`, cutoff)
		if err != nil {
			return fmtErr("listar buckets por medir", err)
		}
		defer rows.Close()
		for rows.Next() {
			var b StorageBucket
			if err := rows.Scan(&b.ServiceID, &b.Bucket, &b.MeteredAt); err != nil {
				return err
			}
			out = append(out, b)
		}
		return rows.Err()
	})
	return out, err
}

// StorageWindow es el consumo de un tramo, siempre dentro de un solo mes.
type StorageWindow struct {
	From, To time.Time
	GBMonth  float64
}

// RecordStorageUsage anota lo medido y avanza metered_at a `now`, en una transacción: o
// las dos cosas o ninguna. Solo si metered_at sigue donde se leyó; si no, ese tramo ya lo
// cobró otro (dos controladores durante un despliegue, un reintento) y devuelve false.
//
// La organización y el proyecto salen de la fila y no de lo que se leyó al listar: una
// fusión puede haberlos movido mientras se medía.
func (s *Store) RecordStorageUsage(ctx context.Context, b StorageBucket, now time.Time, tramos []StorageWindow) (bool, error) {
	anotado := false
	err := s.pool.InMaintenanceTx(ctx, func(tx pgx.Tx) error {
		var tenant string
		var projectID uuid.UUID
		rows, err := tx.Query(ctx, `
			UPDATE managed_services SET metered_at = $3
			WHERE id = $1 AND metered_at = $2 AND deleted_at IS NULL
			RETURNING tenant, project_id`, b.ServiceID, b.MeteredAt, now)
		if err != nil {
			return fmtErr("avanzar la medición del bucket", err)
		}
		for rows.Next() {
			if err := rows.Scan(&tenant, &projectID); err != nil {
				rows.Close()
				return err
			}
			anotado = true
		}
		if err := rows.Err(); err != nil {
			return fmtErr("avanzar la medición del bucket", err)
		}
		if !anotado {
			return nil
		}
		for _, t := range tramos {
			if _, err := tx.Exec(ctx, `
				INSERT INTO usage_records (tenant, project_id, metric, quantity, unit, period_from, period_to)
				VALUES ($1, $2, 'storage_gb', $3, $4, $5, $6)`,
				tenant, projectID, t.GBMonth, StorageUnit, t.From, t.To); err != nil {
				return fmtErr("registrar almacenamiento", err)
			}
		}
		return nil
	})
	return anotado && err == nil, err
}
