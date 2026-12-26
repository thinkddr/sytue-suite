// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package store

import (
	"context"

	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/services/id/internal/domain"
)

// SUSPENDER A ALGUIEN SOLO EN UNA ORGANIZACIÓN (migración 0137).
//
// La regla para no dejar una puerta abierta: lo que da ACCESO trata a la membresía
// suspendida como si no existiera, y es lo que hacen por defecto GetMembership,
// ListMembershipsForUser y ListOrgMembershipsForUser. Una vía nueva que pregunte «¿es
// miembro?» la deja fuera sin saber que existe. Lo que ADMINISTRA (la ficha, los grupos,
// el directorio que la suspendió) tiene que seguir viéndola, y lo pide por su nombre con
// las funciones «AunSuspendida» de aquí.
//
// Es distinto de `users.status`, que corta la cuenta en todas partes: eso sigue siendo
// suspender desde Sytue Admin o desde la plataforma.

// MembresiaAunSuspendida es GetMembership para administrar: también devuelve la
// suspendida, con Suspended puesto. No sirve para decidir un acceso.
func (s *Store) MembresiaAunSuspendida(ctx context.Context, orgID, userID string) (domain.Membership, error) {
	var m domain.Membership
	err := s.DB().QueryRow(ctx, `SELECT org_id, user_id, role, created_at, suspended_at IS NOT NULL
		FROM memberships WHERE org_id=$1 AND user_id=$2`, orgID, userID).
		Scan(&m.OrgID, &m.UserID, &m.Role, &m.CreatedAt, &m.Suspended)
	return m, errf("MembresiaAunSuspendida", err)
}

// MembresiasAunSuspendidas es ListMembershipsForUser con las suspendidas incluidas: para
// lo que hay que hacer en todas las organizaciones de alguien, no para dejarle entrar.
func (s *Store) MembresiasAunSuspendidas(ctx context.Context, userID string) ([]domain.Membership, error) {
	return s.membresiasDe(ctx, `SELECT org_id, user_id, role, created_at, suspended_at IS NOT NULL
		FROM memberships WHERE user_id = $1 ORDER BY created_at`, userID)
}

// SuspendidaEnTenant dice si la persona está suspendida en la organización de ese slug.
// Quien no es miembro no lo está: esta pregunta cierra lo ya abierto (una sesión, un
// token vivo), no decide quién es miembro.
func (s *Store) SuspendidaEnTenant(ctx context.Context, slug, userID string) (bool, error) {
	var si bool
	err := s.DB().QueryRow(ctx, `SELECT EXISTS (
		SELECT 1 FROM memberships m JOIN organizations o ON o.id = m.org_id
		 WHERE o.slug = $1 AND m.user_id = $2 AND m.suspended_at IS NOT NULL)`, slug, userID).Scan(&si)
	return si, errf("SuspendidaEnTenant", err)
}

// SuspendidasEnOrg son, de `userIDs`, quienes están suspendidos en esa organización.
func (s *Store) SuspendidasEnOrg(ctx context.Context, orgID string, userIDs []string) (map[string]bool, error) {
	out := map[string]bool{}
	if len(userIDs) == 0 {
		return out, nil
	}
	rows, err := s.DB().Query(ctx, `SELECT user_id::text FROM memberships
		WHERE org_id = $1 AND user_id = ANY($2::uuid[]) AND suspended_at IS NOT NULL`, orgID, userIDs)
	if err != nil {
		return nil, errf("SuspendidasEnOrg", err)
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, errf("SuspendidasEnOrg.scan", err)
		}
		out[id] = true
	}
	return out, errf("SuspendidasEnOrg.iter", rows.Err())
}

// SuspenderMembresia corta a la persona el acceso a UNA organización: Rooms, las sesiones
// abiertas en ella y sus refresh tokens. Lo demás —rol, grupos, buzón, contraseñas de
// aplicación— se queda, sin valer, hasta que se reactive. Falla cerrada, como suspender la
// cuenta: si Rooms no confirma, no cambia nada.
//
// Devuelve false si ya lo estaba, sin volver a llamar a Rooms: el directorio repite el
// estado en cada sincronización.
//
// No se pide al Hub que olvide sus avisos (olvidarBuzonesEnElHub): los borra, y esto se
// puede deshacer. Su siguiente token ya no trae las direcciones de aquí (BuzonesDeLaPersona).
func (s *Store) SuspenderMembresia(ctx context.Context, q pg.Querier, orgID, userID string) (bool, error) {
	if s.needsExternalAccessTransaction(q) {
		var cambiada bool
		err := s.InTx(ctx, func(tx pg.Querier) (err error) {
			cambiada, err = s.SuspenderMembresia(ctx, tx, orgID, userID)
			return err
		})
		return cambiada, err
	}
	// Antes el cerrojo de la organización y después la fila, el orden de todas
	// (removeExternalOrgAccess, UpsertMembership).
	if err := s.lockExternalOrgs(ctx, q, orgID); err != nil {
		return false, errf("SuspenderMembresia.lock", err)
	}
	var ya bool
	if err := q.QueryRow(ctx, `SELECT suspended_at IS NOT NULL FROM memberships
		WHERE org_id=$1 AND user_id=$2 FOR UPDATE`, orgID, userID).Scan(&ya); err != nil {
		return false, errf("SuspenderMembresia.fila", err)
	}
	if ya {
		return false, nil
	}
	if err := s.removeExternalOrgAccess(ctx, q, orgID, userID); err != nil {
		return false, err
	}
	if _, err := q.Exec(ctx, `UPDATE memberships SET suspended_at = now()
		WHERE org_id=$1 AND user_id=$2`, orgID, userID); err != nil {
		return false, errf("SuspenderMembresia", err)
	}
	// Solo las sesiones de aquí: en las demás organizaciones sigue dentro.
	if _, err := q.Exec(ctx, `UPDATE sessions SET revoked_at = now()
		WHERE org_id=$1 AND user_id=$2 AND revoked_at IS NULL`, orgID, userID); err != nil {
		return false, errf("SuspenderMembresia.sesiones", err)
	}
	return true, s.RevokeRefreshTokensForUserInOrg(ctx, q, userID, orgID)
}

// ReactivarMembresia deshace SuspenderMembresia. No reabre sesiones: vuelve a entrar.
// Devuelve false si no estaba suspendida aquí, que es lo normal al reactivar una cuenta.
func (s *Store) ReactivarMembresia(ctx context.Context, q pg.Querier, orgID, userID string) (bool, error) {
	if s.needsExternalAccessTransaction(q) {
		var cambiada bool
		err := s.InTx(ctx, func(tx pg.Querier) (err error) {
			cambiada, err = s.ReactivarMembresia(ctx, tx, orgID, userID)
			return err
		})
		return cambiada, err
	}
	if err := s.lockExternalOrgs(ctx, q, orgID); err != nil {
		return false, errf("ReactivarMembresia.lock", err)
	}
	tag, err := q.Exec(ctx, `UPDATE memberships SET suspended_at = NULL
		WHERE org_id=$1 AND user_id=$2 AND suspended_at IS NOT NULL`, orgID, userID)
	if err != nil {
		return false, errf("ReactivarMembresia", err)
	}
	if tag.RowsAffected() == 0 {
		return false, nil
	}
	return true, s.queueExternalActivation(ctx, q, userID, orgID)
}
