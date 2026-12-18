// SPDX-License-Identifier: Apache-2.0
package pg

import (
	"context"
	"fmt"

	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
)

// LAS RETENCIONES LEGALES DE UNA BASE, VISTAS DESDE QUIEN BORRA FUERA DEL SERVICIO
// (2026-12-13).
//
// Drive, Notes y Mail guardan sus retenciones legales en su propia base
// (`legal_holds`: `subject` es la persona, NULL toda la organización; activa
// mientras `released_at` es NULL) y cada uno las evalúa en su punto de borrado. La
// purga de lo muerto de quien no vuelve también, dentro de su función
// (sytue_private_storage_purge_departed). Pero hay borrados y sueltas que decide
// Sytue ID por su cuenta, en la base del servicio: la purga de lo muerto de la
// fusión (PurgeDeadScopeBound) y la suelta por supresión RGPD. Esto es lo que
// leen, para que una retención mande también ahí: lo que retiene no se borra ni se
// suelta, se dice.
//
// Es de UNA base: una retención de Drive retiene lo de Drive, no lo de Calendar,
// que no tiene retenciones. Una base sin la tabla no retiene nada.
//
// La purga de un tenant entero (comprobarRetencionLegal) lee con lo mismo: se para
// con cualquiera, de la organización o de una persona (Any).

// LegalHolds son las retenciones legales activas de un tenant en una base.
type LegalHolds struct {
	// Tenant: hay una sobre toda la organización (subject NULL).
	Tenant bool
	// Subjects: las personas con una retención propia.
	Subjects map[string]bool
	// Activas: cuántas filas activas hay, para decirlo (la purga del tenant).
	Activas int
}

// Covers dice si alguna retención activa alcanza a `subject`.
func (h LegalHolds) Covers(subject string) bool { return h.Tenant || h.Subjects[subject] }

// Any dice si hay alguna retención activa.
func (h LegalHolds) Any() bool { return h.Tenant || len(h.Subjects) > 0 }

// ActiveLegalHolds lee en `q` (una transacción) las retenciones activas de `tenant`.
// Sin tabla `legal_holds`, ninguna.
//
// Mientras lee pone `app.tenant` en `tenant`, que es la política de aislamiento de
// `legal_holds` en las tres bases (la de fusión y la de mantenimiento no están en
// todas, y no hace falta abrir más), y lo deja como estaba. Por eso tiene que ir
// dentro de una transacción: con un pool, cada sentencia podría ir por otra
// conexión. Un error deja la transacción como la deje la base: quien llama falla
// cerrado, sin borrar ni soltar nada.
func ActiveLegalHolds(ctx context.Context, q Querier, tenant string) (holds LegalHolds, err error) {
	if !tenancy.ValidSlug(tenant) {
		return holds, ErrPrivateStorageScope
	}
	var hay bool
	if err := q.QueryRow(ctx, `SELECT to_regclass('legal_holds') IS NOT NULL`).Scan(&hay); err != nil {
		return holds, fmt.Errorf("pg: buscar las retenciones legales: %w", err)
	}
	if !hay {
		return holds, nil
	}
	var previo string
	if err := q.QueryRow(ctx, `SELECT coalesce(current_setting('app.tenant',true),'')`).Scan(&previo); err != nil {
		return holds, err
	}
	if _, err := q.Exec(ctx, `SELECT set_config('app.tenant',$1,true)`, tenant); err != nil {
		return holds, err
	}
	defer func() {
		if _, restaurar := q.Exec(ctx, `SELECT set_config('app.tenant',$1,true)`, previo); err == nil && restaurar != nil {
			err = restaurar
		}
	}()
	rows, err := q.Query(ctx, `SELECT subject FROM legal_holds WHERE tenant=$1 AND released_at IS NULL`, tenant)
	if err != nil {
		return holds, fmt.Errorf("pg: leer las retenciones legales: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var subject *string
		if err := rows.Scan(&subject); err != nil {
			return holds, err
		}
		holds.Activas++
		if subject == nil {
			holds.Tenant = true
			continue
		}
		if holds.Subjects == nil {
			holds.Subjects = map[string]bool{}
		}
		holds.Subjects[*subject] = true
	}
	if err := rows.Err(); err != nil {
		return holds, fmt.Errorf("pg: leer las retenciones legales: %w", err)
	}
	return holds, nil
}
