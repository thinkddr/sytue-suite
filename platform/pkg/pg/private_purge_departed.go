// SPDX-License-Identifier: Apache-2.0
package pg

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sort"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
)

// LO MUERTO DE QUIEN NO VUELVE (D2, tanda 2, segunda parte; 2026-12-13).
//
// La purga de un tenant y la de una cuenta borrada seguían retenidas después de
// soltar (D6): la fila de estado ya en `legacy` no se podía borrar (23503) porque
// las capturas de la época soltada, inmutables, colgaban de ella. Esto las borra
// por la misma regla de lo muerto que la fusión (private_storage_merge_purge_v1.sql:
// sytue_merge_row_dead y el guardián v2), de UNA persona en UN tenant, con la fila
// de estado bloqueada y en `legacy`. Nunca suelta nada: lo vigente se suelta antes
// por su vía (ReleaseDepartedPrivateStorage), con su motivo y su registro.
//
// Quién está de verdad en purga lo decide Sytue ID antes de llamar, con la cuenta
// bloqueada: la base de un servicio no sabe si una cuenta se borró. La llave que
// arma la función solo ata el borrado a quien lo pide a propósito, como la de la
// suelta de quien se va.

// DepartedAccountPurged: la baja propia ya anonimizada (purged_at). Solo vale para
// la purga de lo muerto, no para soltar: a diferencia de DepartedAccountDeleted, ni
// el equipo de privacidad puede deshacerla, así que lo que `alive_if` daría por
// vivo (el plan aceptado de Photos) también se borra.
const DepartedAccountPurged = "account_purged"

// departedPurgeReasons son los motivos de la purga, una lista cerrada que también
// exige el SQL: la cuenta borrada por su titular, la misma ya anonimizada, la
// supresión RGPD y la purga del tenant. Una cuenta viva o restaurable no está,
// aunque ya no sea miembro.
var departedPurgeReasons = []string{DepartedAccountDeleted, DepartedAccountPurged, DepartedErasure, DepartedTenantPurge}

// departedNoReturnReasons son los motivos con los que nadie vuelve y el SQL no
// pregunta a `alive_if` (sytue_merge_row_dead).
var departedNoReturnReasons = []string{DepartedAccountPurged, DepartedErasure, DepartedTenantPurge}

// ErrPrivateStorageStillRetained: la fuente de esa persona sigue fuera de `legacy`.
// No se ha borrado nada; primero hay que soltarla.
var ErrPrivateStorageStillRetained = errors.New("pg: private storage source still retained")

// ErrPrivateStorageLegalHold: hay una retención legal activa sobre esa persona o
// sobre todo el tenant (`legal_holds`). No se ha borrado nada, y no se borra hasta
// que se libere.
var ErrPrivateStorageLegalHold = errors.New("pg: private storage purge under legal hold")

// DepartedPurge es la purga de lo muerto de una persona en un tenant.
type DepartedPurge struct {
	// Table es la tabla de estado (FuenteRetenida.Tabla); se borran las capturas
	// cuya regla cuelga de ella.
	Table, Tenant, Owner, Reason string
}

func (r DepartedPurge) validate() (string, error) {
	name, err := departedStateTable(r.Table)
	if err != nil || !tenancy.ValidSlug(r.Tenant) || !validDepartedOwner(r.Owner) || !slices.Contains(departedPurgeReasons, r.Reason) {
		return "", ErrPrivateStorageScope
	}
	return name, nil
}

const departedPurgeSignature = `sytue_private_storage_purge_departed(regclass,text,text,text)`

// PurgeDepartedDeadPrivateStorage borra en `tx` las capturas muertas de r.Owner en
// r.Tenant y dice cuántas filas por tabla (People siempre es 1). Sin fila de estado,
// nada. Con la fuente aún retenida, ErrPrivateStorageStillRetained y nada borrado;
// con una retención legal activa, ErrPrivateStorageLegalHold y nada borrado.
//
// Un error de SQL deja `tx` abortada: quien purga dentro de otra operación (la del
// tenant) lo hace en un SAVEPOINT.
func PurgeDepartedDeadPrivateStorage(ctx context.Context, tx pgx.Tx, r DepartedPurge) ([]PurgedRows, error) {
	name, err := r.validate()
	if err != nil || tx == nil {
		return nil, ErrPrivateStorageScope
	}
	if _, err := tx.Exec(ctx, `SELECT set_config('app.private_storage_departed','on',true)`); err != nil {
		return nil, fmt.Errorf("pg: arm departed purge: %w", err)
	}
	rows, err := tx.Query(ctx, `SELECT tabla,filas FROM sytue_private_storage_purge_departed($1::regclass,$2,$3,$4)`,
		name, r.Tenant, r.Owner, r.Reason)
	if err != nil {
		return nil, mapDepartedPurgeError(err)
	}
	purged, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (PurgedRows, error) {
		var p PurgedRows
		var n int64
		err := row.Scan(&p.Table, &n)
		p.People, p.Rows = 1, int(n)
		return p, err
	})
	if err != nil {
		return nil, mapDepartedPurgeError(err)
	}
	if _, err := tx.Exec(ctx, `SELECT set_config('app.private_storage_departed','',true)`); err != nil {
		return nil, fmt.Errorf("pg: disarm departed purge: %w", err)
	}
	sort.Slice(purged, func(a, b int) bool { return purged[a].Table < purged[b].Table })
	return purged, nil
}

// mapDepartedPurgeError traduce los dos PST03 propios de esta purga: la fuente que
// sigue retenida y la retención legal. Los demás errores, como vienen.
func mapDepartedPurgeError(err error) error {
	failure, ok := errors.AsType[*pgconn.PgError](err)
	if !ok || failure.Code != "PST03" {
		return err
	}
	switch failure.Message {
	case "private_storage_purge_retained":
		return ErrPrivateStorageStillRetained
	case "private_storage_purge_held":
		return ErrPrivateStorageLegalHold
	}
	return err
}

// DeadPrivateStorageReport son las personas de UNA tabla de estado de UNA base que
// pueden tener capturas muertas: las filas en `legacy`.
type DeadPrivateStorageReport struct {
	// Missing: la tabla no existe en esta base.
	Missing bool
	// Purgeable: la base ya tiene sytue_private_storage_purge_departed. Sin ella se
	// lista igual, pero purgar daría 42883.
	Purgeable bool
	Rows      []RetainedPrivateStorage
}

// ListDeadPrivateStorage es DeadPrivateStorageIn en su propia transacción, sin
// poder escribir: con la fusión encendida (la única política que deja ver todos los
// tenants) y en READ ONLY, como ListRetainedPrivateStorage.
func ListDeadPrivateStorage(ctx context.Context, db Database, table string, filter RetainedFilter) (DeadPrivateStorageReport, error) {
	var report DeadPrivateStorageReport
	err := db.InMergeTx(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SET TRANSACTION READ ONLY`); err != nil {
			return err
		}
		var err error
		report, err = DeadPrivateStorageIn(ctx, tx, table, filter)
		return err
	})
	return report, err
}

// DeadPrivateStorageIn lista, en una transacción que ve todos los tenants (la de la
// purga, con la fusión encendida), las filas en `legacy`, filtradas por tenant o
// por persona: las únicas cuya purga de lo muerto puede borrar algo, y las únicas
// que la función acepta. No basta con mirar `releases`: el preflight de Photos se
// escribe ANTES de congelar, así que una persona que nunca soltó nada puede tener
// uno abandonado colgando de su fila de estado; y tampoco se puede preguntar a las
// capturas, porque ese preflight solo lo ve su dueña (no tiene política de fusión).
// Mismo filtro, mismos topes y mismo orden que RetainedPrivateStorageIn, sin
// ExcludeOwners: se borra lo muerto de todas o de una.
func DeadPrivateStorageIn(ctx context.Context, tx pgx.Tx, table string, filter RetainedFilter) (DeadPrivateStorageReport, error) {
	var report DeadPrivateStorageReport
	if len(filter.ExcludeOwners) > 0 {
		return report, ErrPrivateStorageScope
	}
	name, exists, err := openStateListing(ctx, tx, table, filter, departedPurgeSignature, &report.Purgeable)
	if err != nil || !exists {
		report.Missing = err == nil
		return report, err
	}
	rows, err := tx.Query(ctx, `SELECT tenant,owner_sub FROM `+name+`
		WHERE mode='legacy' AND ($1='' OR tenant=$1) AND ($2='' OR owner_sub=$2)
		AND ($4='' OR owner_sub COLLATE "C" > $4 COLLATE "C")
		ORDER BY `+filter.order()+` LIMIT $3`, filter.Tenant, filter.Owner, filter.Limit, filter.AfterOwner)
	if err != nil {
		return report, err
	}
	report.Rows, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (RetainedPrivateStorage, error) {
		r := RetainedPrivateStorage{Mode: "legacy"}
		return r, row.Scan(&r.Tenant, &r.Owner)
	})
	return report, err
}
