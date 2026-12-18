// SPDX-License-Identifier: Apache-2.0
package pg

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
)

// «SOLTAR LA FUENTE DE QUIEN SE VA» (D6, enmienda de la ADR 0091).
//
// La salida de una fuente frozen/private era solo de su dueña
// (ReleasePrivateStorageState). Quien sale de una organización o borra su cuenta
// ya no tiene token para ese tenant, y su fuente se quedaba de solo lectura para
// siempre y retenía la purga. Esto es la otra vía, la de Sytue ID: misma llave por
// época, misma fila limpia en legacy y una entrada más en `releases`, ahora con el
// motivo y quién la soltó (private_storage_release_departed_v1.sql).

//go:embed private_storage_release_departed_v1.sql
var privateStorageReleaseDepartedV1 []byte

const privateStorageReleaseDepartedMarkerV1 = "-- sytue:private-storage-release-departed-v1"

// Motivos de la suelta, la lista cerrada que también exige el SQL.
const (
	// DepartedAccountDeleted: la persona borró su cuenta y sus datos personales ya
	// se borraron en los servicios. No tiene vuelta.
	DepartedAccountDeleted = "account_deleted"
	// DepartedErasure: supresión física por una solicitud RGPD. No tiene vuelta.
	DepartedErasure = "erasure"
	// DepartedAccountClosed: baja por administración o plataforma con la ventana
	// de restauración ya vencida.
	DepartedAccountClosed = "account_closed"
	// DepartedMembershipRemoved: la cuenta sigue viva pero ya no es miembro de esa
	// organización.
	DepartedMembershipRemoved = "membership_removed"
	// DepartedTenantPurge: la purga del tenant entero (PurgarTenant).
	DepartedTenantPurge = "tenant_purge"
	// DepartedAdmin: «soltar» de administración desde la consola.
	DepartedAdmin = "admin"
)

var departedReasons = []string{
	DepartedAccountDeleted, DepartedErasure, DepartedAccountClosed,
	DepartedMembershipRemoved, DepartedTenantPurge, DepartedAdmin,
}

// DepartedRelease es una suelta de Sytue ID.
type DepartedRelease struct {
	Table, Tenant, Owner string
	Reason               string
	// Expected es la época vista. uuid.Nil suelta la que haya (la vía automática,
	// que comprueba la causa justo antes); con una época, PST03 si ya no es esa.
	Expected uuid.UUID
	// Actor, AuthTime y AMR solo con DepartedAdmin: quién en la consola y con qué
	// identificación reciente, como guarda la suelta de la dueña.
	Actor    string
	AuthTime time.Time
	AMR      []string
}

// departedStateTable valida el nombre de la tabla sin el tenant del contexto:
// Sytue ID no corre dentro del tenant de nadie. Mail queda fuera por nombre.
func departedStateTable(table string) (string, error) {
	if len(table) > 63 || !strings.HasSuffix(table, "_private_storage_states") || strings.HasPrefix(table, "_") ||
		!migrationTableName.MatchString(table) || table == "mail_private_storage_states" {
		return "", ErrPrivateStorageScope
	}
	return pgx.Identifier{"public", table}.Sanitize(), nil
}

func validDepartedOwner(owner string) bool {
	return owner != "" && len(owner) <= 1024 && utf8.ValidString(owner) && !strings.ContainsRune(owner, 0)
}

func (r DepartedRelease) validate() (string, error) {
	name, err := departedStateTable(r.Table)
	if err != nil || !tenancy.ValidSlug(r.Tenant) || !validDepartedOwner(r.Owner) || !slices.Contains(departedReasons, r.Reason) {
		return "", ErrPrivateStorageScope
	}
	admin := r.Reason == DepartedAdmin
	if admin != (r.Actor != "") || len(r.Actor) > 1024 || admin == r.AuthTime.IsZero() || (!admin && len(r.AMR) > 0) || len(r.AMR) > 16 {
		return "", ErrPrivateStorageScope
	}
	for _, method := range r.AMR {
		if method == "" || len(method) > 32 {
			return "", ErrPrivateStorageScope
		}
	}
	return name, nil
}

// ReleaseDepartedPrivateStorage suelta en `tx` la fuente de quien se va. Devuelve
// la época soltada, o uuid.Nil si no había nada retenido (y no se pidió época).
//
// No necesita el tenant del contexto ni la fusión: la función entra con los GUC
// del dueño y los devuelve como estaban. Un error de SQL deja `tx` abortada;
// quien suelta dentro de otra operación (la purga) lo hace en un SAVEPOINT.
func ReleaseDepartedPrivateStorage(ctx context.Context, tx pgx.Tx, r DepartedRelease) (uuid.UUID, error) {
	name, err := r.validate()
	if err != nil || tx == nil {
		return uuid.Nil, ErrPrivateStorageScope
	}
	var expected *uuid.UUID
	if r.Expected != uuid.Nil {
		expected = &r.Expected
	}
	var authTime *time.Time
	amr := []string{}
	if r.Reason == DepartedAdmin {
		at := r.AuthTime.UTC()
		authTime = &at
		amr = append(amr, r.AMR...)
	}
	if _, err := tx.Exec(ctx, `SELECT set_config('app.private_storage_departed','on',true)`); err != nil {
		return uuid.Nil, fmt.Errorf("pg: arm departed release: %w", err)
	}
	var released string
	err = tx.QueryRow(ctx, `SELECT coalesce(sytue_private_storage_release_departed($1::regclass,$2,$3,$4,$5,$6,$7,$8)::text,'')`,
		name, r.Tenant, r.Owner, expected, r.Reason, r.Actor, authTime, amr).Scan(&released)
	if err != nil {
		return uuid.Nil, mapReleaseError(err)
	}
	if _, err := tx.Exec(ctx, `SELECT set_config('app.private_storage_departed','',true)`); err != nil {
		return uuid.Nil, fmt.Errorf("pg: disarm departed release: %w", err)
	}
	if released == "" {
		return uuid.Nil, nil
	}
	return uuid.Parse(released)
}

// mapReleaseError traduce a ErrPrivateStorageReleaseStale SOLO el PST03 de una
// época vieja. La valla de admisión de ámbitos lanza también PST03 («scope
// admission closed or retired», scope_admission_v1.sql) mientras una fusión tiene
// cerrado el tenant: eso no es «la fuente cambió», es «reintenta después», y
// decir lo primero mandaría a la persona a recargar algo que no ha cambiado. Ese
// sale como ErrPrivateStorageAdmissionClosed, envolviendo el original; los demás
// PST03 de la valla (historia, pareja, generación) no son de quien suelta y
// siguen siendo errores.
func mapReleaseError(err error) error {
	var failure *pgconn.PgError
	switch {
	case !errors.As(err, &failure) || failure.Code != "PST03":
		return err
	case failure.Message == "private_storage_release_stale":
		return ErrPrivateStorageReleaseStale
	case failure.Message == admissionClosedMessage:
		return fmt.Errorf("%w: %w", ErrPrivateStorageAdmissionClosed, err)
	}
	return err
}

// admissionClosedMessage es el mensaje con el que scope_admission_v1.sql rechaza
// escribir en un tenant con la admisión cerrada.
const admissionClosedMessage = "scope admission closed or retired"

// IsPrivateStorageAdmissionClosed dice si err es la valla de admisión de ámbitos
// cerrada (una fusión tiene el tenant cerrado, o ya lo retiró): el PST03 «scope
// admission closed or retired» tal cual, envuelto, o ya traducido a
// ErrPrivateStorageAdmissionClosed.
//
// La valla no es solo de soltar: salta en CUALQUIER escritura en una tabla bajo
// scope_admission —la bóveda del Drive (pq_vaults, pq_vault_keys y
// pq_vault_records), los envíos y la entrada privada de Mail, el paso de una
// fuente fuera de legacy—, y ahí llegaba a la persona como un 500 genérico cuando
// basta con esperar a que acabe la fusión. Es la misma traducción que la de soltar
// (mapReleaseError): si cambia el mensaje de la valla, cambia para todos.
func IsPrivateStorageAdmissionClosed(err error) bool {
	return errors.Is(mapReleaseError(err), ErrPrivateStorageAdmissionClosed)
}

// RetainedPrivateStorage es una fuente frozen o private, tal como la ve Sytue ID.
type RetainedPrivateStorage struct {
	Tenant, Owner, Mode string
	Epoch               uuid.UUID
	StartedAt           time.Time
}

// RetainedFilter acota el listado. Vacíos, todos los tenants o todas las personas.
type RetainedFilter struct {
	Tenant, Owner string
	// Limit es obligatorio (1..10000): un barrido con tope no se queda colgado de
	// una tabla enorme.
	Limit int
	// Shuffle pide orden aleatorio: con un tope por pasada, unas pocas filas que no
	// se pueden soltar nunca no taparían a las demás.
	Shuffle bool
	// ExcludeOwners deja fuera a esas personas ya en la base: el listado de la
	// consola no enseña a los miembros activos, y leerlos para descartarlos después
	// tapaba con un tope a los que sí tenía que enseñar. Como mucho
	// maxExcludedOwners.
	ExcludeOwners []string
	// AfterOwner pide la página siguiente de UN tenant: las personas cuyo
	// owner_sub va después (por bytes, COLLATE "C") del último ya visto. Solo con
	// Tenant y sin Shuffle; así quien recorre un tenant entero llega al final
	// aunque tenga más personas que el tope.
	AfterOwner string
}

// validate comprueba el filtro sin tocar la base.
func (f RetainedFilter) validate() error {
	if f.Limit <= 0 || f.Limit > 10000 || len(f.ExcludeOwners) > maxExcludedOwners ||
		(f.Tenant != "" && !tenancy.ValidSlug(f.Tenant)) || (f.Owner != "" && !validDepartedOwner(f.Owner)) ||
		(f.AfterOwner != "" && (f.Tenant == "" || f.Shuffle || !validDepartedOwner(f.AfterOwner))) {
		return ErrPrivateStorageScope
	}
	for _, owner := range f.ExcludeOwners {
		if !validDepartedOwner(owner) {
			return ErrPrivateStorageScope
		}
	}
	return nil
}

// order es el ORDER BY del listado. Por bytes (COLLATE "C"), el mismo orden que
// sort.Strings: quien junta varias tablas con el mismo tope sabe así hasta dónde
// tiene a cada persona entera, y AfterOwner pagina sobre él.
func (f RetainedFilter) order() string {
	if f.Shuffle {
		return `random()`
	}
	return `tenant COLLATE "C",owner_sub COLLATE "C"`
}

// openStateListing es lo común a los listados de lo retenido y de lo muerto: valida
// el filtro y la tabla antes de tocar la transacción, y mira si la tabla existe y
// si la base ya tiene la función `signature` (en `hasFunction`). Devuelve el nombre
// saneado de la tabla.
func openStateListing(ctx context.Context, tx pgx.Tx, table string, filter RetainedFilter, signature string, hasFunction *bool) (string, bool, error) {
	name, err := departedStateTable(table)
	if err != nil || filter.validate() != nil {
		return "", false, ErrPrivateStorageScope
	}
	var exists bool
	if err := tx.QueryRow(ctx, `SELECT to_regclass($1) IS NOT NULL, to_regprocedure($2) IS NOT NULL`,
		"public."+table, signature).Scan(&exists, hasFunction); err != nil {
		return "", false, err
	}
	return name, exists, nil
}

// maxExcludedOwners acota ExcludeOwners: los miembros de una organización.
const maxExcludedOwners = 100000

// RetainedPrivateStorageReport es lo que hay retenido en UNA tabla de UNA base.
type RetainedPrivateStorageReport struct {
	// Missing: la tabla no existe en esta base (un servicio sin «soltar» todavía).
	Missing bool
	// Releasable: la base ya tiene sytue_private_storage_release_departed. Sin ella
	// se lista igual, pero soltar daría 42883.
	Releasable bool
	Rows       []RetainedPrivateStorage
}

const departedFunctionSignature = `sytue_private_storage_release_departed(regclass,text,text,uuid,text,text,timestamptz,text[])`

// ListRetainedPrivateStorage lee las fuentes retenidas de una tabla de estado
// entre tenants, sin poder escribir: con la fusión encendida (la única política
// que deja ver todos los tenants) y la transacción en READ ONLY.
func ListRetainedPrivateStorage(ctx context.Context, db Database, table string, filter RetainedFilter) (RetainedPrivateStorageReport, error) {
	var report RetainedPrivateStorageReport
	err := db.InMergeTx(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SET TRANSACTION READ ONLY`); err != nil {
			return err
		}
		var err error
		report, err = RetainedPrivateStorageIn(ctx, tx, table, filter)
		return err
	})
	return report, err
}

// RetainedPrivateStorageIn es ListRetainedPrivateStorage dentro de una transacción
// que ya ve todos los tenants (la purga, con la fusión encendida).
func RetainedPrivateStorageIn(ctx context.Context, tx pgx.Tx, table string, filter RetainedFilter) (RetainedPrivateStorageReport, error) {
	var report RetainedPrivateStorageReport
	name, exists, err := openStateListing(ctx, tx, table, filter, departedFunctionSignature, &report.Releasable)
	if err != nil || !exists {
		report.Missing = err == nil
		return report, err
	}
	excluded := append(make([]string, 0, len(filter.ExcludeOwners)), filter.ExcludeOwners...)
	rows, err := tx.Query(ctx, `SELECT tenant,owner_sub,mode,epoch,started_at FROM `+name+`
		WHERE mode IN ('frozen','private') AND ($1='' OR tenant=$1) AND ($2='' OR owner_sub=$2)
		AND NOT (owner_sub = ANY($4::text[])) AND ($5='' OR owner_sub COLLATE "C" > $5 COLLATE "C")
		ORDER BY `+filter.order()+` LIMIT $3`, filter.Tenant, filter.Owner, filter.Limit, excluded, filter.AfterOwner)
	if err != nil {
		return report, err
	}
	report.Rows, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (RetainedPrivateStorage, error) {
		// La época y el inicio pueden faltar en una fila rota o a medias: se lista
		// igual (con uuid.Nil), y soltarla fallará en su guarda en vez de tumbar
		// el listado entero.
		var r RetainedPrivateStorage
		var epoch *uuid.UUID
		var started *time.Time
		err := row.Scan(&r.Tenant, &r.Owner, &r.Mode, &epoch, &started)
		if epoch != nil {
			r.Epoch = *epoch
		}
		if started != nil {
			r.StartedAt = *started
		}
		return r, err
	})
	return report, err
}
