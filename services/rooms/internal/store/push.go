// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package store

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
	"git.sytue.eu/sytue/one/services/rooms/internal/domain"
)

// SavePushSubscription hace UPSERT de una suscripción Web Push del usuario (Ola 18). La
// clave es (tenant, endpoint): re-suscribir el mismo endpoint (mismo o distinto usuario en
// ese navegador) actualiza el dueño y las claves. Estado PER-USUARIO, aislado por tenant
// vía RLS (mig. 0016).
func (s *Store) SavePushSubscription(ctx context.Context, subject string, sub domain.PushSubscription) error {
	t := tenancy.MustFrom(ctx)
	return s.pool.InTenantTx(ctx, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx,
			`INSERT INTO push_subscriptions (tenant, subject, endpoint, p256dh, auth_key)
			 VALUES ($1, $2, $3, $4, $5)
			 ON CONFLICT (tenant, endpoint)
			 DO UPDATE SET subject = EXCLUDED.subject, p256dh = EXCLUDED.p256dh, auth_key = EXCLUDED.auth_key`,
			t.Slug, subject, sub.Endpoint, sub.P256dh, sub.Auth)
		return err
	})
}

// ExternalPushTargets looks up only the signed-in owner's subscriptions.
// No internal channel or membership is created for a personal external DM.
func (s *Store) ExternalPushTargets(ctx context.Context, subject string) ([]domain.PushTarget, error) {
	var targets []domain.PushTarget
	t := tenancy.MustFrom(ctx)
	err := s.pool.InTenantTx(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT r.subject,r.endpoint,r.p256dh,r.auth_key FROM push_subscriptions r WHERE r.tenant=$1 AND r.subject=$2`+sinPausa, t.Slug, subject)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var target domain.PushTarget
			if err := rows.Scan(&target.Subject, &target.Endpoint, &target.P256dh, &target.Auth); err != nil {
				return err
			}
			targets = append(targets, target)
		}
		return rows.Err()
	})
	return targets, err
}

// DeletePushSubscription borra una suscripción por (subject, endpoint). La usan tanto el
// desuscribir del usuario como la limpieza del enviador cuando el servicio de push reporta
// la suscripción caduca (404/410). Idempotente (borrar lo inexistente no es error).
func (s *Store) DeletePushSubscription(ctx context.Context, subject, endpoint string) error {
	t := tenancy.MustFrom(ctx)
	return s.pool.InTenantTx(ctx, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx,
			`DELETE FROM push_subscriptions WHERE tenant = $1 AND subject = $2 AND endpoint = $3`,
			t.Slug, subject, endpoint)
		return err
	})
}

// destinatariosCTE resuelve a quién hay que avisar de un mensaje nuevo: los @mencionados
// y —si el canal es un DM— el otro miembro, excluyendo al autor, con el nivel de aviso del
// canal (Ola 13) aplicado BARATO en SQL. Vive en una constante porque lo usan los DOS
// caminos de aviso (Web Push y la bandeja del Hub) y deben decidir exactamente lo
// mismo. El despertar de iOS no lo usa: sigue al contador del widget
// (DespertablesForMessage).
// Lleva `externo`: la persona de otra organización (ADR 0040) tiene sus
// suscripciones en la suya, no en la del canal (suscripcionesDeExternos).
// Parámetros: $1 tenant, $2 canal, $3 autor, $4 menciones.
const destinatariosCTE = `WITH ch AS (
			     SELECT kind FROM channels WHERE tenant = $1 AND id = $2
			 ),
			 recipients AS (
			     SELECT subject, notify_level, externo, bool_or(mentioned) AS mentioned
			     FROM (
			         SELECT cm.subject, cm.notify_level, cm.externo, false AS mentioned
			         FROM channel_members cm, ch
			         WHERE cm.tenant = $1 AND cm.channel_id = $2
			           AND ch.kind = 'direct' AND cm.subject <> $3
			         UNION ALL
			         SELECT cm.subject, cm.notify_level, cm.externo, true AS mentioned
			         FROM channel_members cm
			         WHERE cm.tenant = $1 AND cm.channel_id = $2
			           AND cm.subject = ANY($4) AND cm.subject <> $3
			     ) u
			     GROUP BY subject, notify_level, externo
			 )`

// avisables filtra los destinatarios por su nivel de aviso: a un mencionado se le avisa
// salvo que tenga el canal silenciado; a un miembro de DM solo con el nivel por defecto.
// Va entre paréntesis para que lo que se le añada con AND valga para las dos ramas.
const avisables = ` WHERE ((r.mentioned AND r.notify_level <> 'none')
			    OR (NOT r.mentioned AND r.notify_level = 'all'))`

// sinPausa deja fuera a quien tiene «Pausar avisos» en curso (mig. 0061). A diferencia
// de la ventana «No molestar», `paused_until` es un instante absoluto y el servidor lo
// compara sin conocer la zona horaria de nadie. Solo la llevan las alertas AL SISTEMA
// (Web Push); el despertar de iOS no suena y no la mira. El del Hub no se filtra aquí:
// es también la entrada de su bandeja, que no debe perderse por una pausa; callar su
// notificación es cosa del Hub.
const sinPausa = `
			   AND NOT EXISTS (SELECT 1 FROM user_notify_prefs np
			       WHERE np.tenant = $1 AND np.subject = r.subject AND np.paused_until > now())`

// PushTargetsForMessage devuelve las suscripciones push a las que avisar de un mensaje
// nuevo (Ola 18): los usuarios @mencionados y —si el canal es un DM— el otro miembro,
// excluyendo al autor. Respeta el nivel de aviso del canal (Ola 13) BARATO en SQL: a un
// mencionado se le avisa salvo notify_level='none' (silenciado); a un miembro de DM solo
// con notify_level='all' (por defecto), igual que la política del cliente; y a nadie
// con «Pausar avisos» en curso (sinPausa). Una sola
// consulta indexada (channel_members PK + push_subscriptions_subject_idx), sin N+1.
//
// La persona de OTRA organización (ADR 0040) se suscribió desde la suya, con su token,
// así que sus suscripciones —y su pausa— no están en la organización del canal: se
// buscan aparte (suscripcionesDeExternos). Su nivel de aviso sí es el de su fila del
// canal, que vive aquí. Esas llevan su organización en Tenant, para poder limpiarlas.
func (s *Store) PushTargetsForMessage(ctx context.Context, channelID uuid.UUID, authorSub string, mentions []string) ([]domain.PushTarget, error) {
	t := tenancy.MustFrom(ctx)
	if mentions == nil {
		mentions = []string{}
	}
	var out []domain.PushTarget
	var externos []string
	err := s.pool.InTenantTx(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx,
			destinatariosCTE+`
			 SELECT r.subject, ps.endpoint, ps.p256dh, ps.auth_key
			 FROM recipients r
			 JOIN push_subscriptions ps ON ps.tenant = $1 AND ps.subject = r.subject`+avisables+sinPausa+`
			   AND NOT r.externo`,
			t.Slug, channelID, authorSub, mentions)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var pt domain.PushTarget
			if err := rows.Scan(&pt.Subject, &pt.Endpoint, &pt.P256dh, &pt.Auth); err != nil {
				return err
			}
			out = append(out, pt)
		}
		if err := rows.Err(); err != nil {
			return err
		}
		rows, err = tx.Query(ctx,
			destinatariosCTE+`
			 SELECT r.subject FROM recipients r`+avisables+`
			   AND r.externo`,
			t.Slug, channelID, authorSub, mentions)
		if err != nil {
			return err
		}
		externos, err = pgx.CollectRows(rows, pgx.RowTo[string])
		return err
	})
	if err != nil {
		return nil, err
	}
	if len(externos) > 0 {
		fuera, err := s.suscripcionesDeExternos(ctx, externos, t.Slug)
		if err != nil {
			return nil, err
		}
		out = append(out, fuera...)
	}
	return sinQuienesBloquean(ctx, s, authorSub, out, func(x domain.PushTarget) string { return x.Subject })
}

// maxSuscripcionesDeFuera acota lo que se lee de las organizaciones de las personas de
// fuera de un mensaje: es el pushMaxTargets del servicio, que no manda más.
const maxSuscripcionesDeFuera = 50

// suscripcionesDeExternos lee las suscripciones push de las personas de fuera de un
// canal en SUS organizaciones —cualquiera distinta de la del canal—, sin las que estén
// en «Pausar avisos» allí. Es una lectura entre organizaciones y va por la política de
// mantenimiento (mig 0082), que solo enseña suscripciones y pausas de quien está como
// externo en alguna conversación.
func (s *Store) suscripcionesDeExternos(ctx context.Context, subjects []string, canal string) ([]domain.PushTarget, error) {
	var out []domain.PushTarget
	err := s.pool.InMaintenanceTx(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx,
			`SELECT ps.tenant, ps.subject, ps.endpoint, ps.p256dh, ps.auth_key
			 FROM push_subscriptions ps
			 WHERE ps.subject = ANY($1) AND ps.tenant <> $2
			   AND NOT EXISTS (SELECT 1 FROM user_notify_prefs np
			       WHERE np.tenant = ps.tenant AND np.subject = ps.subject AND np.paused_until > now())
			 ORDER BY ps.subject, ps.tenant, ps.endpoint
			 LIMIT $3`, subjects, canal, maxSuscripcionesDeFuera)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var pt domain.PushTarget
			if err := rows.Scan(&pt.Tenant, &pt.Subject, &pt.Endpoint, &pt.P256dh, &pt.Auth); err != nil {
				return err
			}
			out = append(out, pt)
		}
		return rows.Err()
	})
	return out, err
}

// maxDespertables acota lo que se lee por mensaje: es el pushMaxTargets del servicio,
// que despierta como mucho a esos.
const maxDespertables = 50

// DespertablesForMessage devuelve a quién despertar la app de iOS por un mensaje nuevo:
// a quien le cambia el contador del widget de Rooms (api.PendientesRooms, la regla de
// la lista): los miembros del canal salvo el autor con el nivel por defecto (`all`), y
// con «menciones» solo los mencionados (todos con @channel, `mentionsAll`, que el
// contador cuenta como mención de cada uno). Silenciado (`none`) no suma y no despierta.
//
// NO es el criterio del Web Push, y a propósito: aquél es una ALERTA y solo va a los
// mencionados y al otro miembro de un DM; esto es un aviso VACÍO para que el contador
// del widget no se quede atrás, y el contador cuenta todo lo no leído de un canal con
// el nivel por defecto. Por lo mismo no mira «Pausar avisos» (sinPausa): la pausa calla
// alertas, y aquí no suena nada; ni los bloqueos (sinQuienesBloquean), porque lo no
// leído de un bloqueado también suma en el contador (Store.Unread no los mira) y el
// despertar no enseña nada de él. Primero los mencionados, para que el tope del
// servicio nunca deje fuera una mención; sin mirar si tienen aparato, que eso lo sabe
// el Hub (ADR 0039).
func (s *Store) DespertablesForMessage(ctx context.Context, channelID uuid.UUID, authorSub string, mentions []string, mentionsAll bool) ([]string, error) {
	t := tenancy.MustFrom(ctx)
	if mentions == nil {
		mentions = []string{}
	}
	var out []string
	err := s.pool.InTenantTx(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx,
			`SELECT cm.subject
			 FROM channel_members cm
			 WHERE cm.tenant = $1 AND cm.channel_id = $2 AND cm.subject <> $3
			   AND (cm.notify_level = 'all'
			        OR (cm.notify_level = 'mentions' AND ($6 OR cm.subject = ANY($4))))
			 ORDER BY (cm.subject = ANY($4)) DESC, cm.subject
			 LIMIT $5`,
			t.Slug, channelID, authorSub, mentions, maxDespertables, mentionsAll)
		if err != nil {
			return err
		}
		out, err = pgx.CollectRows(rows, pgx.RowTo[string])
		return err
	})
	return out, err
}

// DespertablesPorBorrado devuelve a quién despertar por un mensaje BORRADO: a quien le
// baja el contador del widget de Rooms. Es la regla de DespertablesForMessage con lo que
// guarda el propio mensaje (autor, menciones, @channel), más una condición que un mensaje
// nuevo no necesita: que no lo hubiera leído ya, porque entonces no le contaba (el
// contador es lo creado después de su `read_state`, Store.UnreadByChannel). Sin ella,
// borrar en un canal grande releería el widget de todos los que ya estaban al día.
//
// Una edición y una reacción no despiertan a nadie, y es a propósito: ni cambian el
// cuerpo que cuenta (EditMessage no recalcula las menciones) ni el widget enseña
// reacciones; lo que reciben los demás con la app abierta va por su WebSocket.
func (s *Store) DespertablesPorBorrado(ctx context.Context, messageID uuid.UUID) ([]string, error) {
	t := tenancy.MustFrom(ctx)
	var out []string
	err := s.pool.InTenantTx(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx,
			`SELECT cm.subject
			 FROM messages m
			 JOIN channel_members cm ON cm.tenant = m.tenant AND cm.channel_id = m.channel_id
			 LEFT JOIN read_state rs
			        ON rs.tenant = cm.tenant AND rs.channel_id = cm.channel_id AND rs.subject = cm.subject
			 WHERE m.tenant = $1 AND m.id = $2 AND m.deleted_at IS NOT NULL
			   AND cm.subject <> m.author_sub
			   AND m.created_at > COALESCE(rs.last_read_at, 'epoch'::timestamptz)
			   AND (cm.notify_level = 'all'
			        OR (cm.notify_level = 'mentions'
			            AND (m.mentions_all OR m.mentions @> ARRAY[cm.subject]::text[])))
			 ORDER BY (m.mentions @> ARRAY[cm.subject]::text[]) DESC, cm.subject
			 LIMIT $3`,
			t.Slug, messageID, maxDespertables)
		if err != nil {
			return err
		}
		out, err = pgx.CollectRows(rows, pgx.RowTo[string])
		return err
	})
	return out, err
}

// NotificationRecipientsForMessage devuelve los sujetos destinatarios a los que avisar de un mensaje
// nuevo (Ola 18/Hub): los usuarios @mencionados y —si el canal es un DM— el otro miembro,
// excluyendo al autor, aplicando las preferencias de notificación de canal.
func (s *Store) NotificationRecipientsForMessage(ctx context.Context, channelID uuid.UUID, authorSub string, mentions []string) ([]domain.NotificationRecipient, error) {
	t := tenancy.MustFrom(ctx)
	if mentions == nil {
		mentions = []string{}
	}
	var out []domain.NotificationRecipient
	err := s.pool.InTenantTx(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx,
			destinatariosCTE+`
			 SELECT r.subject, r.mentioned
			 FROM recipients r`+avisables,
			t.Slug, channelID, authorSub, mentions)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var nr domain.NotificationRecipient
			if err := rows.Scan(&nr.Subject, &nr.Mentioned); err != nil {
				return err
			}
			out = append(out, nr)
		}
		return rows.Err()
	})
	if err != nil {
		return nil, err
	}
	return sinQuienesBloquean(ctx, s, authorSub, out, func(x domain.NotificationRecipient) string { return x.Subject })
}
