// SPDX-License-Identifier: Apache-2.0

package store

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/services/id/internal/domain"
)

// LO QUE SYTUE ID SABE DE LA DUEÑA DE UNA FUENTE RETENIDA (D6, enmienda de la
// ADR 0091).
//
// El barrido y el «soltar» de la consola deciden con esto si la fuente de alguien
// que se fue se puede soltar (merge.DecidirSuelta). Se lee en presente, justo
// antes de soltar y dentro de la misma transacción que la suelta espera: así una
// reinvitación o un «Restaurar» que llegan a la vez esperan a que termine, y lo
// que se decidió sigue siendo verdad cuando se suelta.

// SituacionDeDuena es la cuenta y su membresía en la organización del tenant.
type SituacionDeDuena struct {
	OrgID        string
	OrgExiste    bool
	CuentaExiste bool
	Miembro      bool
	// Rol en esa organización, si es miembro: una baja por administración y el
	// desaprovisionamiento SCIM conservan la membresía con su rol, y el «soltar» de
	// la consola no puede hacerle a un owner lo que adminMayManage no deja.
	Rol           domain.Role
	Estado        domain.Status
	BajaPropia    bool
	Supresion     bool
	CerradaEn     *time.Time
	DatosBorrados bool
	// Purgada: la ficha ya está anonimizada (purged_at). Ya no la recupera nadie.
	Purgada       bool
	Email, Nombre string
	// SalidaEn: cuándo se le quitó de esta organización, si no es miembro y la salida
	// se anotó (membership_departures, migración 0133). La gracia de D6 se cuenta
	// desde aquí.
	SalidaEn *time.Time
	// SalidasDesde: desde cuándo se anotan las salidas. Quien no es miembro y no tiene
	// SalidaEn se fue antes, sin fecha: su gracia se cuenta desde aquí (en la duda, se
	// espera).
	SalidasDesde *time.Time
}

// sqlSalida lee la salida anotada de una persona en una organización y desde cuándo
// se anotan. Las dos pueden ser NULL.
const sqlSalida = `SELECT (SELECT removed_at FROM membership_departures WHERE org_id=$1 AND user_id=$2),
	(SELECT since FROM membership_departures_since)`

// claveSueltaDeCuenta es el cerrojo consultivo que comparten la suelta de quien
// se va (compartido) y el alta de una membresía (exclusivo). No es la fila de
// `users`: un FOR NO KEY UPDATE sobre ella en UpsertMembership chocaría con quien
// ya la tiene actualizada en su transacción (aceptar una invitación) mientras un
// alta en lote espera el cerrojo de la organización, y eso es un interbloqueo que
// hoy no existe.
const claveSueltaDeCuenta = "sytue:departed-release:"

// claveDeSuelta es el cerrojo de UNA persona en UNA organización. La suelta solo
// depende de si es miembro de la organización del tenant, así que un alta o un
// cambio de rol en otra organización no tiene por qué esperar a que termine (y
// esperaba con el cerrojo de esa otra organización ya cogido, frenando sus altas).
func claveDeSuelta(orgID, userID string) string {
	return claveSueltaDeCuenta + orgID + ":" + userID
}

// columnasDeDuena es lo que se lee de `users` (y del rol) para decidir.
const columnasDeDuena = `u.status, coalesce(u.closed_by = u.id, false), u.erasure_request_id IS NOT NULL,
	u.closed_at, u.personal_data_erased_at IS NOT NULL, u.purged_at IS NOT NULL, u.email, u.name`

// SituacionDeDuena lee la situación de `subject` en el tenant `tenant`. Con
// `bloquear` (dentro de una transacción) deja la cuenta bloqueada hasta el
// final de esa transacción: FOR SHARE frente al UPDATE de «Restaurar», y el
// cerrojo de la suelta en esa organización frente a una membresía nueva en ella
// (UpsertMembership).
func (s *Store) SituacionDeDuena(ctx context.Context, q pg.Querier, tenant, subject string, bloquear bool) (SituacionDeDuena, error) {
	if q == nil {
		q = s.DB()
	}
	var st SituacionDeDuena
	err := q.QueryRow(ctx, `SELECT id::text FROM organizations WHERE slug=$1`, tenant).Scan(&st.OrgID)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
	case err != nil:
		return st, errf("SituacionDeDuena.org", err)
	default:
		st.OrgExiste = true
	}
	// Un owner_sub que no es un UUID no es una cuenta de Sytue ID (y no se puede
	// comparar con users.id sin un error de tipo).
	if !esUUID(subject) {
		return st, nil
	}
	if bloquear && st.OrgExiste {
		if _, err := q.Exec(ctx, `SELECT pg_advisory_xact_lock_shared(hashtextextended($1,0))`, claveDeSuelta(st.OrgID, subject)); err != nil {
			return st, errf("SituacionDeDuena.cerrojo", err)
		}
	}
	sql := `SELECT ` + columnasDeDuena + ` FROM users u WHERE u.id=$1`
	if bloquear {
		sql += ` FOR SHARE`
	}
	err = q.QueryRow(ctx, sql, subject).Scan(&st.Estado, &st.BajaPropia, &st.Supresion, &st.CerradaEn,
		&st.DatosBorrados, &st.Purgada, &st.Email, &st.Nombre)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return st, nil
	case err != nil:
		return st, errf("SituacionDeDuena.cuenta", err)
	}
	st.CuentaExiste = true
	if st.OrgExiste {
		err := q.QueryRow(ctx, `SELECT role FROM memberships WHERE org_id=$1 AND user_id=$2`, st.OrgID, subject).Scan(&st.Rol)
		switch {
		case errors.Is(err, pgx.ErrNoRows):
		case err != nil:
			return st, errf("SituacionDeDuena.membresia", err)
		default:
			st.Miembro = true
		}
		if !st.Miembro {
			if err := q.QueryRow(ctx, sqlSalida, st.OrgID, subject).Scan(&st.SalidaEn, &st.SalidasDesde); err != nil {
				return st, errf("SituacionDeDuena.salida", err)
			}
		}
	}
	return st, nil
}

// SituacionesDeDuenas es SituacionDeDuena para muchas personas de un tenant, sin
// bloquear, en dos consultas: la del listado de la consola. Leerlas de una en una
// eran tres consultas por persona, miembros incluidos, en cada carga del panel.
func (s *Store) SituacionesDeDuenas(ctx context.Context, tenant string, subjects []string) (map[string]SituacionDeDuena, error) {
	out := make(map[string]SituacionDeDuena, len(subjects))
	var base SituacionDeDuena
	err := s.DB().QueryRow(ctx, `SELECT id::text FROM organizations WHERE slug=$1`, tenant).Scan(&base.OrgID)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
	case err != nil:
		return nil, errf("SituacionesDeDuenas.org", err)
	default:
		base.OrgExiste = true
	}
	ids := make([]string, 0, len(subjects))
	for _, sub := range subjects {
		out[sub] = base
		if esUUID(sub) {
			ids = append(ids, sub)
		}
	}
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := s.DB().Query(ctx, `SELECT u.id::text, `+columnasDeDuena+`, m.role, d.removed_at,
		(SELECT since FROM membership_departures_since)
		FROM users u LEFT JOIN memberships m ON m.user_id = u.id AND m.org_id = nullif($2,'')::uuid
		LEFT JOIN membership_departures d ON d.user_id = u.id AND d.org_id = nullif($2,'')::uuid
		WHERE u.id = ANY($1::uuid[])`, ids, base.OrgID)
	if err != nil {
		return nil, errf("SituacionesDeDuenas", err)
	}
	defer rows.Close()
	for rows.Next() {
		st := base
		var id string
		var rol *domain.Role
		var salidaEn, desde *time.Time
		if err := rows.Scan(&id, &st.Estado, &st.BajaPropia, &st.Supresion, &st.CerradaEn,
			&st.DatosBorrados, &st.Purgada, &st.Email, &st.Nombre, &rol, &salidaEn, &desde); err != nil {
			return nil, errf("SituacionesDeDuenas.scan", err)
		}
		st.CuentaExiste = true
		switch {
		case rol != nil:
			st.Miembro, st.Rol = true, *rol
		case base.OrgExiste:
			// Como SituacionDeDuena: la salida solo cuenta para quien no es miembro de
			// una organización que existe.
			st.SalidaEn, st.SalidasDesde = salidaEn, desde
		}
		out[id] = st
	}
	return out, errf("SituacionesDeDuenas.rows", rows.Err())
}

// MiembrosQueNoSeSueltan son los miembros de la organización con la cuenta activa
// o suspendida: lo suyo no se suelta desde la consola, así que el listado los deja
// fuera ya en la base de cada servicio en vez de leerlos para descartarlos.
func (s *Store) MiembrosQueNoSeSueltan(ctx context.Context, orgID string) ([]string, error) {
	rows, err := s.DB().Query(ctx, `SELECT m.user_id::text FROM memberships m JOIN users u ON u.id = m.user_id
		WHERE m.org_id = $1 AND u.status IN ('active','suspended')`, orgID)
	if err != nil {
		return nil, errf("MiembrosQueNoSeSueltan", err)
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[string])
	return ids, errf("MiembrosQueNoSeSueltan", err)
}

func esUUID(s string) bool { return uuid.Validate(s) == nil }

// cerrarSueltaDeCuenta toma en exclusiva el cerrojo de la suelta de esa cuenta en
// esa organización: una membresía nueva no se confirma mientras se suelta una
// fuente suya de ahí decidida con «no es miembro».
func cerrarSueltaDeCuenta(ctx context.Context, q pg.Querier, orgID, userID string) error {
	_, err := q.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1,0))`, claveDeSuelta(orgID, userID))
	return err
}

// CerrojoDeBarrido toma un cerrojo de sesión para que un barrido corra en una
// sola réplica a la vez. ok=false si ya lo tiene otra; liberar lo suelta.
func (s *Store) CerrojoDeBarrido(ctx context.Context, clave string) (liberar func(), ok bool, err error) {
	pool, esPool := s.db.(*pg.Pool)
	if !esPool {
		return nil, false, errors.New("store: el cerrojo de barrido necesita el pool de la base")
	}
	sesion, err := pg.TrySessionLock(ctx, pool, clave)
	if errors.Is(err, pg.ErrSessionLockBusy) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, errf("CerrojoDeBarrido", err)
	}
	return func() { _ = sesion.Close(context.WithoutCancel(ctx)) }, true, nil
}
