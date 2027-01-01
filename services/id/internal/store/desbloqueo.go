// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package store

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/services/id/internal/domain"
)

// Los sobres de la clave de desbloqueo (migración 0122, ADR 0084). El almacén no
// sabe abrirlos ni lo intenta: guarda el JSON que el navegador ya cerró, y lo único
// que comprueba es que todos los de una persona lleven la misma huella.

// MaxUnlockEnvelopes es el tope de sobres por persona: uno de contraseña y uno por
// passkey. Pasado el tope, guardar uno nuevo es ErrConflict.
const MaxUnlockEnvelopes = 16

// UnlockEnvelopeRow es un sobre tal como se guardó.
type UnlockEnvelopeRow struct {
	Kind         string
	CredentialID string
	Hint         string
	Envelope     []byte
	UpdatedAt    time.Time
	// Caducado: un sobre de contraseña cerrado con una contraseña que ya no es la de
	// la cuenta, porque se restableció sin volver a cerrarlo (mig 0135, fijarHash).
	// Sigue ahí, con su huella, pero no cuenta como forma de abrir la clave.
	Caducado bool
}

// VigenciaDeContrasena es con qué se comprueba, al guardar un sobre de contraseña, que
// lo cerró alguien que conocía la contraseña que la cuenta tiene AHORA. El servidor no
// puede abrir el sobre para saberlo; lo que sí sabe es si la contraseña cambió desde
// que llegó la petición.
type VigenciaDeContrasena struct {
	// Hash es el password_hash de la cuenta cuando llegó la petición (o el que acaba
	// de poner el cambio que manda el sobre).
	Hash string
	// SesionID es la sesión del navegador que lo manda; vacía si no la hay (el cambio
	// de contraseña por la API, con Bearer).
	SesionID string
}

// sigueVigente dice si la contraseña de la cuenta sigue siendo la de `v` y la sesión
// que manda el sobre sigue viva. Toma la fila de la persona (FOR SHARE) y la retiene
// hasta el final de la transacción: un cambio de hash a la vez (fijarHash) espera a
// que el sobre esté guardado y lo marca él, o ya terminó y aquí se ve. Sin `v` (un
// sobre de passkey) no comprueba nada.
func sigueVigente(ctx context.Context, q pg.Querier, userID string, v *VigenciaDeContrasena) (bool, error) {
	if v == nil {
		return true, nil
	}
	var hash string
	if err := q.QueryRow(ctx, `SELECT coalesce(password_hash, '') FROM users WHERE id = $1 FOR SHARE`, userID).Scan(&hash); err != nil {
		return false, errf("PutUnlockEnvelope.vigencia", err)
	}
	viva := true
	if v.SesionID != "" {
		if err := q.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM sessions
			WHERE id = $1 AND user_id = $2 AND revoked_at IS NULL AND expires_at > now())`,
			v.SesionID, userID).Scan(&viva); err != nil {
			return false, errf("PutUnlockEnvelope.sesion", err)
		}
	}
	return viva && hash == v.Hash, nil
}

// UnlockExitsInfo reúne en una sola consulta lo que necesita GET /api/v1/me/unlock-exits:
// si la cuenta tiene contraseña, la huella de algún sobre/lápida y si tiene alguna passkey.
type UnlockExitsInfo struct {
	HasPassword bool
	Hint        string
	HasPasskeys bool
}

// UnlockExitsInfo lee en una sola transacción y consulta el resumen del candado nativo.
func (s *Store) UnlockExitsInfo(ctx context.Context, userID string) (UnlockExitsInfo, error) {
	var out UnlockExitsInfo
	err := s.DB().QueryRow(ctx, `SELECT
		coalesce(u.password_hash, '') <> '',
		coalesce((SELECT e.hint FROM e2e_unlock_envelopes e WHERE e.user_id = u.id ORDER BY e.kind, e.credential_id LIMIT 1), ''),
		EXISTS (SELECT 1 FROM webauthn_credentials w WHERE w.user_id = u.id)
		FROM users u WHERE u.id = $1`, userID).Scan(&out.HasPassword, &out.Hint, &out.HasPasskeys)
	if errors.Is(err, pgx.ErrNoRows) {
		return UnlockExitsInfo{}, domain.ErrNotFound
	}
	return out, errf("UnlockExitsInfo", err)
}

// UnlockEnvelopes devuelve los sobres de la persona.
func (s *Store) UnlockEnvelopes(ctx context.Context, userID string) ([]UnlockEnvelopeRow, error) {
	rows, err := s.DB().Query(ctx, `SELECT kind, credential_id, hint, envelope, updated_at, stale_at IS NOT NULL
		FROM e2e_unlock_envelopes WHERE user_id = $1 ORDER BY kind, credential_id`, userID)
	if err != nil {
		return nil, errf("UnlockEnvelopes", err)
	}
	defer rows.Close()
	var out []UnlockEnvelopeRow
	for rows.Next() {
		var r UnlockEnvelopeRow
		if err := rows.Scan(&r.Kind, &r.CredentialID, &r.Hint, &r.Envelope, &r.UpdatedAt, &r.Caducado); err != nil {
			return nil, errf("UnlockEnvelopes", err)
		}
		out = append(out, r)
	}
	return out, errf("UnlockEnvelopes", rows.Err())
}

// PutUnlockEnvelope guarda (o sustituye) el sobre de un factor. Un sobre con otra
// huella que los que ya hay es ErrConflict: sería otra clave de desbloqueo, y los
// envoltorios de Rooms cerrados con la de antes dejarían de abrirse en silencio.
// Solo `reset` (empezar de cero, que la persona confirma en la página) retira los
// demás en la misma transacción y deja este como el único.
//
// Un sobre de contraseña lleva su `vigencia` (obligatoria): se guarda sin la marca de
// caducado (mig 0135) solo si la contraseña de la cuenta sigue siendo la de cuando
// llegó la petición y la sesión que lo manda sigue viva. Si no, se guarda marcado.
// Sin esto había una carrera: un PUT que pasó la comprobación de sesión justo antes de
// «olvidé mi contraseña» o del reset de administración escribía después, con la marca
// quitada, un sobre cerrado con la contraseña de antes. Los de passkey no caducan.
//
// El orden de los cerrojos es el de quitar una passkey: primero la fila de la persona
// en `users` y después el de aviso de los sobres (BloquearFactores). Esa fila es la
// que bloquea fijarHash al cambiar el hash, así que un cambio en curso termina antes
// de comprobar nada —y las sentencias de después ya lo ven— o espera a que este
// sobre esté guardado, y entonces lo marca él.
func (s *Store) PutUnlockEnvelope(ctx context.Context, userID, kind, credentialID, hint string, envelope []byte, reset bool, vigencia *VigenciaDeContrasena) error {
	if userID == "" || hint == "" || len(envelope) == 0 || (kind != "password" && kind != "passkey") ||
		(kind == "password") != (credentialID == "") || (kind == "password") != (vigencia != nil) {
		return domain.ErrInvalidInput
	}
	// Solo la persona: la sesión que se comprueba es suya, y con el ámbito de una
	// organización la de otra no se vería y el sobre saldría marcado sin motivo.
	ctx = ConAmbitoSoloDePersona(ctx, userID)
	return s.InTx(ctx, func(q pg.Querier) error {
		vigente, err := sigueVigente(ctx, q, userID, vigencia)
		if err != nil {
			return err
		}
		// Serializa a la persona: dos dispositivos que crean su clave a la vez no
		// pueden acabar con dos huellas.
		if _, err := q.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('e2e_unlock_envelopes:'||$1, 0))`, userID); err != nil {
			return errf("PutUnlockEnvelope", err)
		}
		if reset {
			if _, err := q.Exec(ctx, `DELETE FROM e2e_unlock_envelopes WHERE user_id = $1`, userID); err != nil {
				return errf("PutUnlockEnvelope", err)
			}
		} else {
			var otras int
			if err := q.QueryRow(ctx, `SELECT count(*) FROM e2e_unlock_envelopes WHERE user_id = $1 AND hint <> $2`, userID, hint).Scan(&otras); err != nil {
				return errf("PutUnlockEnvelope", err)
			}
			if otras > 0 {
				return domain.ErrConflict
			}
		}
		// Vigente, sin marca; si no, marcado (y si ya lo estaba, desde cuando lo estaba).
		if _, err := q.Exec(ctx, `INSERT INTO e2e_unlock_envelopes (user_id, kind, credential_id, hint, envelope, updated_at, stale_at)
			VALUES ($1, $2, $3, $4, $5::jsonb, now(), CASE WHEN $6 THEN NULL ELSE now() END)
			ON CONFLICT (user_id, kind, credential_id) DO UPDATE
			SET hint = excluded.hint, envelope = excluded.envelope, updated_at = excluded.updated_at,
			    stale_at = CASE WHEN $6 THEN NULL ELSE coalesce(e2e_unlock_envelopes.stale_at, now()) END`,
			userID, kind, credentialID, hint, string(envelope), vigente); err != nil {
			return errf("PutUnlockEnvelope", err)
		}
		var total int
		if err := q.QueryRow(ctx, `SELECT count(*) FROM e2e_unlock_envelopes WHERE user_id = $1`, userID).Scan(&total); err != nil {
			return errf("PutUnlockEnvelope", err)
		}
		if total > MaxUnlockEnvelopes {
			return domain.ErrConflict
		}
		return nil
	})
}
