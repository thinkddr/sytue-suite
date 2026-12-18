// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package store

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"git.sytue.eu/sytue/one/platform/pkg/log"
	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/platform/pkg/validation"
	"git.sytue.eu/sytue/one/services/mail/internal/domain"
	"git.sytue.eu/sytue/one/services/mail/internal/mime"
)

// Enqueue inserta una unidad de salida en la cola (sobre PostgreSQL; sin
// Redis/Valkey). Emite NOTIFY para despertar a los workers de inmediato.
func (s *Store) Enqueue(ctx context.Context, o *domain.OutboundMessage) error {
	return s.pool.InTenantTx(ctx, func(tx pgx.Tx) error {
		if err := enqueueTx(ctx, tx, tenantOf(ctx), o); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `SELECT pg_notify('sytue_mail_outbound', $1)`, o.ID.String()); err != nil {
			return fmt.Errorf("store: notify outbound: %w", err)
		}
		return nil
	})
}

// enqueueTx inserta una fila de ENTREGA (hold=”, liberable ya: next_retry_at
// por defecto now()) sobre una transacción existente. Lo reutilizan Enqueue (con
// NOTIFY) y la liberación de diferidos (PromoteDueHeld, dentro de su tx de
// mantenimiento). `tenant` debe estar fijado en la sesión (app.tenant) para RLS.
func enqueueTx(ctx context.Context, tx pgx.Tx, tenant string, o *domain.OutboundMessage) error {
	// El asunto va en la fila para que el aviso de no entrega (y el de retraso)
	// diga de qué mensaje habla: hasta ahora solo lo guardaban los programados, que
	// no llegan a entregarse como tales, y todos los avisos decían «(sin asunto)».
	row := tx.QueryRow(ctx, `
		INSERT INTO outbound (tenant, account_id, message_id, mail_from, recipients, blob_key, subject, auto_submitted, state)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, 'queued')
		RETURNING id, created_at, updated_at`,
		tenant, o.AccountID, nilUUID(o.MessageID), o.From, o.Recipients, o.BlobKey, o.Subject, o.AutoSubmitted)
	if err := row.Scan(&o.ID, &o.CreatedAt, &o.UpdatedAt); err != nil {
		return fmt.Errorf("store: enqueue: %w", err)
	}
	o.State = domain.OutQueued
	return nil
}

// EnqueueHeld encola una submission DIFERIDA (programado/deshacer): una fila
// 'queued' RETENIDA (hold != ”) cuya next_retry_at es el instante de liberación.
// NO se entrega directamente: el worker (PromoteDueHeld) la libera al vencer,
// creando la copia en Sent y las filas de entrega por dominio. message_id es NULL
// (aún no hay copia en Sent). Devuelve el id (para cancelar/editar/deshacer).
func (s *Store) EnqueueHeld(ctx context.Context, o *domain.OutboundMessage, releaseAt time.Time, hold string) (uuid.UUID, error) {
	var id uuid.UUID
	err := s.pool.InTenantTx(ctx, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `
			INSERT INTO outbound (tenant, account_id, mail_from, recipients, blob_key, subject, state, hold, next_retry_at)
			VALUES ($1, $2, $3, $4, $5, $6, 'queued', $7, $8)
			RETURNING id`,
			tenantOf(ctx), o.AccountID, o.From, o.Recipients, o.BlobKey, o.Subject, hold, releaseAt.UTC()).Scan(&id)
	})
	if err != nil {
		return uuid.Nil, fmt.Errorf("store: enqueue held: %w", err)
	}
	return id, nil
}

// ClaimDue reclama hasta `limit` mensajes drenables (queued/deferred con
// next_retry_at <= now) marcándolos 'sending' atómicamente. Usa FOR UPDATE SKIP
// LOCKED para reparto seguro entre workers concurrentes. Drena la cola de TODOS
// los tenants: corre en transacción de mantenimiento (app.maintenance='on') para
// habilitar el acceso cross-tenant vía la política PERMISSIVE (sin BYPASSRLS).
//
// Las filas que ya rebotaron y esperan para avisar (bounce_pending, Rebotar) se
// reclaman a su hora de verdad: next_retry_at menos margenDelRebote, el margen que
// las esconde de la cola de la versión anterior durante un despliegue. Van por su
// propio índice (outbound_rebote_en_espera_idx, Mail 0053), que solo tiene las que
// esperan, y no por el de la cola: buscarlas ahí recorrería en cada sondeo todo lo
// que se reintenta en la próxima hora. Las dos ramas se ordenan por cuándo
// vencieron, así que una que espera no se queda detrás de una cola larga. Lo que se
// bloquea en una rama y no se reclama se suelta al confirmar, enseguida.
func (s *Store) ClaimDue(ctx context.Context, limit int) ([]domain.OutboundMessage, error) {
	if limit <= 0 {
		limit = 10
	}
	var out []domain.OutboundMessage
	err := s.pool.InMaintenanceTx(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			WITH vencidas AS (
				SELECT id, next_retry_at AS turno FROM outbound
				WHERE state IN ('queued','deferred') AND hold = '' AND next_retry_at <= now()
                  AND NOT mail_private_storage_frozen_account(outbound.tenant,outbound.account_id)
				ORDER BY next_retry_at
				FOR UPDATE SKIP LOCKED
				LIMIT $1
			), en_espera AS (
				SELECT id, next_retry_at - $2::interval AS turno FROM outbound
				WHERE state = 'deferred' AND hold = '' AND bounce_pending <> ''
				  AND next_retry_at > now() AND next_retry_at <= now() + $2::interval
                  AND NOT mail_private_storage_frozen_account(outbound.tenant,outbound.account_id)
				ORDER BY next_retry_at
				FOR UPDATE SKIP LOCKED
				LIMIT $1
			), claimed AS (
				SELECT id FROM (SELECT id, turno FROM vencidas UNION ALL SELECT id, turno FROM en_espera) t
				ORDER BY turno
				LIMIT $1
			)
			UPDATE outbound o SET state = 'sending', updated_at = now()
			FROM claimed c WHERE o.id = c.id
			RETURNING o.id, o.tenant, o.account_id, o.message_id, o.mail_from,
			          o.recipients, o.blob_key, o.state, o.attempts, o.last_error,
			          o.next_retry_at, o.created_at, o.updated_at, o.subject,
			          o.auto_submitted, o.recoveries, o.delay_notified_at, o.bounce_pending`, limit, margenDelRebote.String())
		if err != nil {
			return fmt.Errorf("store: claim due: %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			o, err := scanOutbound(rows)
			if err != nil {
				return err
			}
			out = append(out, o)
		}
		return rows.Err()
	})
	return out, err
}

// RecuperarEnviosColgados reclama otra vez las filas que llevan en 'sending' más
// de `plazo` desde que se reclamaron, y las devuelve para que el worker las cierre
// como un intento fallido más. Es el barrido de las que se quedaron a medias:
// MarkSent o MarkDeferred fallaron, o el proceso murió entre el reclamo y el
// cierre. Sin él no se entregaban ni rebotaban nunca, y además impedían que su
// cuenta pasara a la bóveda (captureMetadata contesta ErrPrivateStorageBusy
// mientras haya una).
//
// Aquí no se decide qué pasa con ellas: lo decide el worker con la misma regla que
// a cualquier intento fallido (delivery.siguienteIntento), así que también rebotan,
// con su aviso, al agotar el plazo o el tope de intentos. Si las devolviera a la
// cola sin más, una que tumba el proceso al entregarse, o cuyo cierre falla
// siempre, daría vueltas para siempre, cada media hora y quizá duplicándose.
//
// Cada recogida suma uno a `recoveries` (migración 0046), y la fila vuelve con la
// cuenta ya sumada: con eso el worker rebota la que se ha quedado a medias
// QUEUE_MAX_RECOVERIES veces seguidas (delivery.QueueWorker.recuperarColgadas; un
// intento que acaba con normalidad la pone a cero, MarkDeferred), que es lo
// que hace un mensaje que tumba el proceso cada vez que se intenta entregar. Sin
// el contador, ese mensaje lo tumbaba cada media hora durante los cinco días del
// plazo, y con él a las entregas que estuvieran en curso en la misma réplica.
//
// El arriendo es updated_at: el reclamo lo escribe y nada más toca una fila en
// 'sending' (migración 0045). Volver a reclamarlas lo renueva, así que otro barrido
// (de otra réplica, a la vez) no las toma también, y si el worker no llega a
// cerrarlas, vuelven a salir en el siguiente cuando venza otra vez. `plazo` tiene
// que ser holgadamente mayor que lo que puede durar una entrega, o se devolvería
// una que sigue en curso; el worker acota la suya muy por debajo
// (delivery.plazoColgada).
//
// ES ENTREGA AL MENOS UNA VEZ: si el destino ya había aceptado el mensaje y lo
// que falló fue apuntarlo, el reintento se lo vuelve a dar. Se prefiere un
// duplicado a un correo que no sale ni avisa. Lo privado (BeginPrivateSubmission)
// decide lo contrario a propósito, y no pasa por aquí.
//
// Las cuentas congeladas se saltan, como en ClaimDue: su guardián rechaza
// cualquier escritura en sus filas, y una sola abortaría el barrido entero.
func (s *Store) RecuperarEnviosColgados(ctx context.Context, plazo time.Duration) ([]domain.OutboundMessage, error) {
	var out []domain.OutboundMessage
	err := s.pool.InMaintenanceTx(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			UPDATE outbound SET updated_at = now(), recoveries = recoveries + 1
			WHERE state = 'sending' AND updated_at < now() - $1::interval
			  AND NOT mail_private_storage_frozen_account(outbound.tenant, outbound.account_id)
			RETURNING id, tenant, account_id, message_id, mail_from,
			          recipients, blob_key, state, attempts, last_error,
			          next_retry_at, created_at, updated_at, subject,
			          auto_submitted, recoveries, delay_notified_at, bounce_pending`,
			plazo.String())
		if err != nil {
			return fmt.Errorf("store: recuperar envíos colgados: %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			o, err := scanOutbound(rows)
			if err != nil {
				return err
			}
			out = append(out, o)
		}
		return rows.Err()
	})
	return out, err
}

// ReclamarPendientesAntesDeLaBoveda reclama (las pasa a 'sending') las entregas
// que la cola aún no ha hecho para la cuenta de `owner` —las 'queued' sin retener
// y las 'deferred'— para que el worker las cierre antes de que su correo se
// congele para pasar a la bóveda (delivery.QueueWorker.CerrarAntesDeLaBoveda).
//
// Congelada, la cola ya no puede tocarlas: ClaimDue y el barrido se saltan la
// cuenta y su guardián rechaza cualquier escritura. Y la bóveda no las reintenta:
// solo las retenidas sin intentar (programado, deshacer) pueden volver a salir,
// con un consentimiento nuevo. Sin esto se quedaban así para siempre, sin
// entregarse ni avisar, y con cinco días de reintentos es fácil que haya alguna:
// basta escribir a alguien que también espera a pasar a la bóveda.
//
// Las retenidas (con hold) no se tocan: esas sí las ofrece la bóveda. Si hay
// alguna entrega en vuelo ('sending') no se reclama nada y se contesta
// ErrPrivateStorageBusy, lo mismo que contestaría la congelación: así no se
// cierra ninguna para una migración que de todos modos no va a empezar.
func (s *Store) ReclamarPendientesAntesDeLaBoveda(ctx context.Context, owner string) ([]domain.OutboundMessage, error) {
	var out []domain.OutboundMessage
	err := s.pool.InTenantTx(ctx, func(tx pgx.Tx) error {
		var enVuelo bool
		if err := tx.QueryRow(ctx, `
			SELECT EXISTS(SELECT 1 FROM outbound o JOIN accounts a ON a.tenant = o.tenant AND a.id = o.account_id
			WHERE o.tenant = $1 AND a.tenant = $1 AND a.subject = $2 AND a.kind = 'user' AND o.state = 'sending')`,
			tenantOf(ctx), owner).Scan(&enVuelo); err != nil {
			return fmt.Errorf("store: entregas en vuelo: %w", err)
		}
		if enVuelo {
			return ErrPrivateStorageBusy
		}
		rows, err := tx.Query(ctx, `
			WITH pendientes AS (
				SELECT o.id FROM outbound o JOIN accounts a ON a.tenant = o.tenant AND a.id = o.account_id
				WHERE o.tenant = $1 AND a.tenant = $1 AND a.subject = $2 AND a.kind = 'user'
				  AND o.state IN ('queued','deferred') AND o.hold = ''
				  AND NOT mail_private_storage_frozen_account(o.tenant, o.account_id)
				FOR UPDATE OF o SKIP LOCKED
			)
			UPDATE outbound o SET state = 'sending', updated_at = now()
			FROM pendientes p WHERE o.tenant = $1 AND o.id = p.id
			RETURNING o.id, o.tenant, o.account_id, o.message_id, o.mail_from,
			          o.recipients, o.blob_key, o.state, o.attempts, o.last_error,
			          o.next_retry_at, o.created_at, o.updated_at, o.subject,
			          o.auto_submitted, o.recoveries, o.delay_notified_at, o.bounce_pending`,
			tenantOf(ctx), owner)
		if err != nil {
			return fmt.Errorf("store: reclamar entregas pendientes: %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			o, err := scanOutbound(rows)
			if err != nil {
				return err
			}
			out = append(out, o)
		}
		return rows.Err()
	})
	return out, err
}

// MarkSent marca una unidad de salida como entregada con éxito. Corre en
// transacción de mantenimiento (el worker es cross-tenant, sin BYPASSRLS).
//
// Borra el asunto: solo lo necesitan los avisos a quien escribió mientras la fila
// está pendiente, y las filas cerradas no se borran nunca. Guardado, sobrevivía a
// que la persona borrara el mensaje de Enviados y viajaba en la captura a la
// bóveda (private_storage.go). MarkBounced hace lo mismo; el aviso se compone con
// la fila que ya tiene el worker en memoria.
func (s *Store) MarkSent(ctx context.Context, id uuid.UUID) error {
	return s.pool.InMaintenanceTx(ctx, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
			UPDATE outbound SET state = 'sent', attempts = attempts + 1, last_error = '', subject = '', updated_at = now()
			WHERE id = $1`, id)
		return err
	})
}

// MarkDeferred reprograma una unidad para reintento en `cuando`, tras un fallo
// temporal (4xx SMTP, red). lastErr es el motivo. Cuándo y hasta cuándo se
// reintenta lo decide el worker (delivery.siguienteIntento); aquí solo se apunta.
//
// quedan, si no está vacío, son los únicos destinatarios que siguen pendientes: el
// destino aceptó a los demás y ya tienen el mensaje, así que la fila se queda solo
// con estos y el reintento no se lo vuelve a mandar a nadie. Vacío: los mismos.
//
// reiniciarRecogidas pone a cero `recoveries` (migración 0046): lo pide el worker
// cuando el intento acabó con normalidad, que es lo que nunca hace un mensaje que
// tumba el proceso; no lo pide cuando cierra una fila que recogió el barrido. Así
// QUEUE_MAX_RECOVERIES cuenta las veces que se queda a medias seguidas.
func (s *Store) MarkDeferred(ctx context.Context, id uuid.UUID, quedan []string, lastErr string, cuando time.Time, reiniciarRecogidas bool) error {
	if len(quedan) == 0 {
		quedan = nil // NULL: el COALESCE deja los que había
	}
	return s.pool.InMaintenanceTx(ctx, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
			UPDATE outbound SET state = 'deferred', attempts = attempts + 1, last_error = $2,
			       next_retry_at = $3, recipients = COALESCE($4::text[], recipients), updated_at = now(),
			       recoveries = CASE WHEN $5::boolean THEN 0 ELSE recoveries END
			WHERE id = $1`, id, truncErr(lastErr), cuando.UTC(), quedan, reiniciarRecogidas)
		return err
	})
}

// MarkBounced marca una unidad como rebotada definitivamente: un 5xx SMTP, o un
// aplazamiento que agotó su plazo. Corre en transacción de mantenimiento (worker
// cross-tenant, sin BYPASSRLS).
//
// quedan, como en MarkDeferred, son los destinatarios que de verdad no lo
// recibieron, si no son todos los de la fila: el aviso de no entrega nombra a esos.
// Borra el asunto, como MarkSent, y el aviso pendiente (bounce_pending, 0051): quien
// la cierra así avisa por ella, o no avisa nadie (un tenant inválido).
//
// No agrupa con las hermanas del mismo mensaje: eso es Rebotar, que es por donde
// rebota el worker. Ni mira el estado de la fila: el cierre antes de la bóveda, que
// sí lo necesita, usa RebotarReclamada.
func (s *Store) MarkBounced(ctx context.Context, id uuid.UUID, quedan []string, lastErr string) error {
	if len(quedan) == 0 {
		quedan = nil
	}
	return s.pool.InMaintenanceTx(ctx, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
			UPDATE outbound SET state = 'bounced', attempts = attempts + 1, last_error = $2,
			       recipients = COALESCE($3::text[], recipients), subject = '', bounce_pending = '',
			       updated_at = now()
			WHERE id = $1`, id, truncErr(lastErr), quedan)
		return err
	})
}

// ReservaDeRetraso es lo que reserva un aviso de retraso (ReservarAvisoDeRetraso):
// la marca que se puso en delay_notified_at, todas las filas que el aviso nombra
// y, de ellas, las que no son la que lo pidió.
type ReservaDeRetraso struct {
	Marca time.Time
	Filas []uuid.UUID
	// Hermanas son las otras filas del mismo mensaje que también esperan y entran en
	// este aviso, con lo que el aviso cuenta de ellas: ID, Recipients, LastError,
	// Attempts y UpdatedAt (el final de su último intento).
	Hermanas []domain.OutboundMessage
}

// ventanaDeHermanas acota en created_at la búsqueda de las filas de un mismo
// mensaje. Las filas de un mensaje se encolan juntas (Outbound.Submit, una tras
// otra; PromoteDueHeld, en la misma transacción), así que distan milisegundos; la
// ventana solo sirve para que la consulta vaya por outbound_tenant_idx (tenant,
// account_id, created_at) en vez de recorrer todo lo que la cuenta ha enviado
// nunca, que no se borra. El criterio es message_id.
const ventanaDeHermanas = time.Hour

// ReservarAvisoDeRetraso reserva el aviso de retraso de la fila `it` si nadie lo ha
// mandado todavía (delay_notified_at, migración 0046), y con él el de las demás
// filas del MISMO mensaje que también siguen aplazadas (D22, H4). Una fila es el
// mensaje para las direcciones de un dominio: sin esto, un mensaje a cinco
// dominios que se retrasan daba cinco avisos iguales.
//
// Devuelve true si la reserva es de quien llama, con su marca y las filas que
// nombra, para soltarlas si el aviso no llega a salir (SoltarAvisoDeRetraso).
// Devuelve false, sin reservar nada, si `it` ya estaba reservada (ya se avisó de
// ella, o la nombró el aviso de una hermana) o si le toca avisar a una hermana.
//
// Entran las hermanas en 'deferred' sin avisar: las que el destino ya ha aplazado
// al menos una vez. No entran las que nunca se han intentado ('queued'): si luego
// se aplazan, su propio aviso las nombra a ellas solas.
//
// Ni las que ya rebotaron y esperan para avisar (bounce_pending, 0051): están en
// 'deferred' pero no se van a volver a intentar, y su aviso dirá que no se entregan.
//
// Tampoco las que se están entregando ahora mismo ('sending'), que pueden llegar
// en este intento; pero mientras haya una, esta fila no avisa y le deja el aviso a
// ella. Las filas de un mensaje se encolan juntas y llevan el mismo backoff, así
// que lo normal es que se intenten en la misma tanda: sin esto, la primera en
// aplazarse avisaría sola y cada hermana, detrás, también, que es justo lo que se
// quería quitar. La última de la tanda en aplazarse ya no ve a ninguna entregándose
// y avisa por todas. Si la que se entregaba llega, o se queda a medias y la cierra
// el barrido (que no avisa), esta avisa en su siguiente aplazamiento: no se pierde.
// De cada fila se avisa una vez, aunque el proceso se reinicie: la reserva sigue
// siendo delay_notified_at de cada fila.
//
// Las filas se bloquean en orden de id antes de reservarlas: dos workers que
// aplazan a la vez dos filas del mismo mensaje se esperan en vez de cruzarse en un
// interbloqueo. El que llega segundo ve su fila ya reservada por el primero, que
// la ha nombrado, y no avisa.
//
// Corre en transacción de mantenimiento, como el resto del worker, pero nombra la
// organización y la cuenta: la fila es de quien la reclamó y viajan con ella.
func (s *Store) ReservarAvisoDeRetraso(ctx context.Context, it domain.OutboundMessage) (ReservaDeRetraso, bool, error) {
	var r ReservaDeRetraso
	mia := false
	err := s.pool.InMaintenanceTx(ctx, func(tx pgx.Tx) error {
		var otraEnMarcha bool
		if err := tx.QueryRow(ctx, `
			SELECT EXISTS (
				SELECT 1 FROM outbound
				WHERE tenant = $1 AND account_id = $2
				  AND created_at BETWEEN $4::timestamptz - $5::interval AND $4::timestamptz + $5::interval
				  AND message_id = $3 AND id <> $6
				  AND state = 'sending' AND delay_notified_at IS NULL AND bounce_pending = ''
			)`,
			it.Tenant, it.AccountID, nilUUID(it.MessageID), it.CreatedAt.UTC(), ventanaDeHermanas.String(), it.ID).Scan(&otraEnMarcha); err != nil {
			return fmt.Errorf("store: reservar el aviso de retraso: %w", err)
		}
		if otraEnMarcha {
			return nil
		}
		rows, err := tx.Query(ctx, `
			SELECT id, recipients, last_error, attempts, updated_at
			FROM outbound
			WHERE tenant = $1 AND account_id = $2
			  AND created_at BETWEEN $4::timestamptz - $5::interval AND $4::timestamptz + $5::interval
			  AND delay_notified_at IS NULL
			  AND (id = $6 OR (message_id = $3 AND state = 'deferred' AND bounce_pending = ''))
			ORDER BY id
			FOR UPDATE`,
			it.Tenant, it.AccountID, nilUUID(it.MessageID), it.CreatedAt.UTC(), ventanaDeHermanas.String(), it.ID)
		if err != nil {
			return fmt.Errorf("store: reservar el aviso de retraso: %w", err)
		}
		defer rows.Close()
		var filas []uuid.UUID
		var hermanas []domain.OutboundMessage
		for rows.Next() {
			var h domain.OutboundMessage
			if err := rows.Scan(&h.ID, &h.Recipients, &h.LastError, &h.Attempts, &h.UpdatedAt); err != nil {
				return fmt.Errorf("store: reservar el aviso de retraso: %w", err)
			}
			filas = append(filas, h.ID)
			if h.ID == it.ID {
				mia = true
				continue
			}
			hermanas = append(hermanas, h)
		}
		if err := rows.Err(); err != nil {
			return fmt.Errorf("store: reservar el aviso de retraso: %w", err)
		}
		rows.Close()
		if !mia {
			return nil
		}
		var marca time.Time
		if err := tx.QueryRow(ctx, `
			WITH reservadas AS (
				UPDATE outbound SET delay_notified_at = now()
				WHERE tenant = $1 AND id = ANY($2)
				RETURNING delay_notified_at
			)
			SELECT min(delay_notified_at) FROM reservadas`, it.Tenant, filas).Scan(&marca); err != nil {
			return fmt.Errorf("store: reservar el aviso de retraso: %w", err)
		}
		r = ReservaDeRetraso{Marca: marca, Filas: filas, Hermanas: hermanas}
		return nil
	})
	if err != nil {
		return ReservaDeRetraso{}, false, err
	}
	return r, mia, nil
}

// SoltarAvisoDeRetraso deshace la reserva `marca` de un aviso de retraso que no ha
// salido, en todas las filas que nombraba, para que el siguiente aplazamiento de
// cualquiera de ellas lo vuelva a intentar. Solo toca esa marca: si una fila tiene
// la de otra reserva, la deja.
func (s *Store) SoltarAvisoDeRetraso(ctx context.Context, tenant string, filas []uuid.UUID, marca time.Time) error {
	return s.pool.InMaintenanceTx(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `
			UPDATE outbound SET delay_notified_at = NULL
			WHERE tenant = $1 AND id = ANY($2) AND delay_notified_at = $3`, tenant, filas, marca); err != nil {
			return fmt.Errorf("store: soltar el aviso de retraso: %w", err)
		}
		return nil
	})
}

// ---------------------------------------------------------------------------
// Envío diferido: programados (vista/gestión) + liberación por el worker.
// Aislamiento por DUEÑO: RLS por tenant + predicado explícito account_id en todo
// listado/edición/cancelación (un usuario nunca toca los diferidos de otro).
// ---------------------------------------------------------------------------

// ListScheduled pagina por KEYSET (next_retry_at, id) los mensajes PROGRAMADOS
// pendientes de una cuenta (state='queued', hold='scheduled'), los más próximos
// primero. `before`/`beforeID` son el (next_retry_at, id) del último de la página
// previa (cero = primera página). Coste por página constante (outbound_scheduled_idx).
func (s *Store) ListScheduled(ctx context.Context, accountID uuid.UUID, limit int, before time.Time, beforeID uuid.UUID) ([]domain.OutboundMessage, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	q := `SELECT id, mail_from, recipients, subject, next_retry_at, created_at
		FROM outbound
		WHERE tenant = $1 AND account_id = $2 AND state = 'queued' AND hold = 'scheduled'`
	args := []any{tenantOf(ctx), accountID}
	if !before.IsZero() {
		// Keyset ASC: (release_at, id) estrictamente MAYORES que el último visto.
		q += fmt.Sprintf(" AND (next_retry_at, id) > ($%d, $%d)", len(args)+1, len(args)+2)
		args = append(args, before, beforeID)
	}
	q += fmt.Sprintf(" ORDER BY next_retry_at ASC, id ASC LIMIT $%d", len(args)+1)
	args = append(args, limit)
	var out []domain.OutboundMessage
	err := s.pool.InTenantTx(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, q, args...)
		if err != nil {
			return fmt.Errorf("store: list scheduled: %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			var o domain.OutboundMessage
			if err := rows.Scan(&o.ID, &o.From, &o.Recipients, &o.Subject, &o.NextRetryAt, &o.CreatedAt); err != nil {
				return err
			}
			o.State, o.Hold = domain.OutQueued, domain.HoldScheduled
			out = append(out, o)
		}
		return rows.Err()
	})
	return out, err
}

// RescheduleHeld cambia el instante de liberación de un PROGRAMADO del usuario.
// El guard state='queued' AND hold='scheduled' hace la operación atómica frente
// al worker: si ya se liberó (state<>'queued') no casa ninguna fila. account_id
// asegura que solo el dueño edita. ErrScheduleGone si ya no es editable.
func (s *Store) RescheduleHeld(ctx context.Context, id, accountID uuid.UUID, releaseAt time.Time) error {
	return s.pool.InTenantTx(ctx, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `
			UPDATE outbound SET next_retry_at = $4, updated_at = now()
			WHERE tenant = $1 AND id = $2 AND account_id = $3
			  AND state = 'queued' AND hold = 'scheduled'`,
			tenantOf(ctx), id, accountID, releaseAt.UTC())
		if err != nil {
			return fmt.Errorf("store: reschedule: %w", err)
		}
		if tag.RowsAffected() == 0 {
			return domain.ErrScheduleGone
		}
		return nil
	})
}

// CancelHeld cancela un diferido (programado o deshacer) del usuario y devuelve
// su blob_key + hold para que la capa superior lo reabra como borrador. Es la
// carrera clave con el worker: el UPDATE ... WHERE state='queued' toma el mismo
// bloqueo de fila que el claim de liberación (FOR UPDATE); gana quien commitea
// primero. Si el worker ya lo liberó (state<>'queued'), no casa nada y devuelve
// ErrScheduleGone (demasiado tarde) — nunca un doble efecto. account_id aísla por
// dueño. hold IN (scheduled,undo) evita cancelar una fila de entrega normal.
func (s *Store) CancelHeld(ctx context.Context, id, accountID uuid.UUID) (blobKey, hold string, err error) {
	err = s.pool.InTenantTx(ctx, func(tx pgx.Tx) error {
		e := tx.QueryRow(ctx, `
			UPDATE outbound SET state = 'cancelled', updated_at = now()
			WHERE tenant = $1 AND id = $2 AND account_id = $3
			  AND state = 'queued' AND hold IN ('scheduled','undo')
			RETURNING blob_key, hold`,
			tenantOf(ctx), id, accountID).Scan(&blobKey, &hold)
		if errors.Is(e, pgx.ErrNoRows) {
			return domain.ErrScheduleGone
		}
		return e
	})
	return blobKey, hold, err
}

// PromoteDueHeld LIBERA los diferidos vencidos (hold != ”, next_retry_at<=now):
// por cada uno crea la copia en Sent y encola su entrega por dominio, y borra la
// fila retenida — TODO en UNA transacción de mantenimiento (exactly-once, como el
// ClaimDueScheduled de Chat). FOR UPDATE SKIP LOCKED reparte entre réplicas sin
// doble liberación; si el commit falla, ni se envía ni se borra (reintento en el
// próximo tick, sin pérdida). Cross-tenant vía app.maintenance; app.tenant se fija
// por fila para que los INSERT en messages/outbound pasen su RLS. Devuelve cuántas
// filas liberó. getBlob baja el .eml firmado (S3); ver la nota ponytail.
//
// ponytail: se baja el blob de S3 DENTRO de la tx que sostiene el lock de la fila
// retenida. La liberación es de baja frecuencia (programados/deshacer, no la ruta
// caliente) y el lock es exclusivo de esa fila (SKIP LOCKED), así que la I/O en tx
// es aceptable. Si la tasa de liberación creciera, desnormalizar el sobre en la
// fila (to/cc/message_id/size) y crear la copia en Sent sin tocar S3.
//
//nolint:gocognit // barrido de la cola en UNA transacción: promover, reintentar y descartar comparten cursor y contadores.
func (s *Store) PromoteDueHeld(ctx context.Context, now time.Time, limit int, getBlob func(ctx context.Context, tenant, key string) ([]byte, error)) (int, error) {
	if limit <= 0 {
		limit = 10
	}
	type heldRow struct {
		id, accountID uuid.UUID
		tenant, from  string
		blobKey       string
		recipients    []string
	}
	var released int
	err := s.pool.InMaintenanceTx(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			SELECT id, tenant, account_id, mail_from, recipients, blob_key
			FROM outbound
			WHERE state = 'queued' AND hold <> '' AND next_retry_at <= $1
              AND NOT mail_private_storage_frozen_account(outbound.tenant,outbound.account_id)
			ORDER BY next_retry_at
			FOR UPDATE SKIP LOCKED
			LIMIT $2`, now.UTC(), limit)
		if err != nil {
			return fmt.Errorf("store: claim held: %w", err)
		}
		var due []heldRow
		for rows.Next() {
			var h heldRow
			if err := rows.Scan(&h.id, &h.tenant, &h.accountID, &h.from, &h.recipients, &h.blobKey); err != nil {
				rows.Close()
				return err
			}
			due = append(due, h)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return err
		}

		var doneIDs []uuid.UUID
		for _, h := range due {
			// app.tenant por fila: los INSERT en messages/outbound pasan su RLS por
			// tenant (esas tablas no tienen política de mantenimiento).
			if err := pg.SetTenant(ctx, tx, h.tenant); err != nil {
				return err
			}
			raw, err := getBlob(ctx, h.tenant, h.blobKey)
			if err != nil {
				// Transitorio (S3): abortar el lote; nada se commitea, reintento próximo tick.
				return fmt.Errorf("store: leer blob diferido %s: %w", h.blobKey, err)
			}
			parsed, perr := mime.Parse(bytes.NewReader(raw))
			if perr != nil {
				log.From(ctx).Warn("diferido descartado: .eml ilegible", "id", h.id, "error", perr)
				doneIDs = append(doneIDs, h.id)
				continue
			}
			var sentID uuid.UUID
			if e := tx.QueryRow(ctx, `SELECT id FROM mailboxes WHERE tenant = current_setting('app.tenant', true) AND account_id = $1 AND role = 'sent'`, h.accountID).Scan(&sentID); e != nil {
				if errors.Is(e, pgx.ErrNoRows) {
					log.From(ctx).Warn("diferido descartado: sin buzón Enviados", "id", h.id)
					doneIDs = append(doneIDs, h.id)
					continue
				}
				return e
			}
			env := parsed.Envelope
			env.AccountID = h.accountID
			env.MailboxID = sentID
			env.BlobKey = h.blobKey
			env.SizeBytes = int64(len(raw))
			env.Flags = []string{domain.FlagSeen}
			if e := insertMessageTx(ctx, tx, h.tenant, &env); e != nil {
				return e
			}
			for _, grp := range groupRecipientsByDomain(h.recipients) {
				o := &domain.OutboundMessage{AccountID: h.accountID, MessageID: env.ID, From: h.from, Recipients: grp, BlobKey: h.blobKey, Subject: env.Subject}
				if e := enqueueTx(ctx, tx, h.tenant, o); e != nil {
					return e
				}
			}
			doneIDs = append(doneIDs, h.id)
			released++
		}
		if len(doneIDs) > 0 {
			if _, err := tx.Exec(ctx, `DELETE FROM outbound WHERE id = ANY($1)`, doneIDs); err != nil {
				return err
			}
		}
		return nil
	})
	return released, err
}

// groupRecipientsByDomain agrupa destinatarios por dominio (un lote de entrega por
// dominio, como el groupByDomain de delivery: el sender resuelve el MX de uno).
func groupRecipientsByDomain(rcpts []string) map[string][]string {
	out := make(map[string][]string)
	for _, r := range rcpts {
		d := ""
		if at := strings.LastIndexByte(r, '@'); at >= 0 {
			d = strings.ToLower(r[at+1:])
		}
		out[d] = append(out[d], r)
	}
	return out
}

// ---------------------------------------------------------------------------
// Rate-limit de recepción por IP (ventana minuto a minuto sobre Postgres).
// ---------------------------------------------------------------------------

// HitInboundRate incrementa el contador de la IP en la ventana del minuto actual
// y devuelve el recuento resultante. El llamador compara contra el límite.
func (s *Store) HitInboundRate(ctx context.Context, ip string) (int, error) {
	var count int
	err := s.pool.QueryRow(ctx, `
		INSERT INTO inbound_rate (ip, window_min, count)
		VALUES ($1, date_trunc('minute', now()), 1)
		ON CONFLICT (ip, window_min) DO UPDATE SET count = inbound_rate.count + 1
		RETURNING count`, ip).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("store: hit inbound rate: %w", err)
	}
	return count, nil
}

// HitAuthFailRate incrementa el contador de FALLOS DE AUTENTICACIÓN de la IP en
// la ventana del minuto actual y devuelve el recuento resultante. El llamador
// compara contra el límite.
//
// Aparte de HitInboundRate a propósito: aquello cuenta mensajes de otros MTA
// (donde 60/min es tráfico normal), esto cuenta contraseñas falladas por un
// cliente (donde 10/min ya es un ataque). Compartir contador haría que un pico
// de correo entrante cerrara el acceso a los buzones desde esa IP.
func (s *Store) HitAuthFailRate(ctx context.Context, ip string) (int, error) {
	var count int
	err := s.pool.QueryRow(ctx, `
		INSERT INTO auth_fail_rate (ip, window_min, count)
		VALUES ($1, date_trunc('minute', now()), 1)
		ON CONFLICT (ip, window_min) DO UPDATE SET count = auth_fail_rate.count + 1
		RETURNING count`, ip).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("store: hit auth fail rate: %w", err)
	}
	return count, nil
}

// AuthFailRate devuelve el recuento de fallos de la IP en el minuto actual SIN
// incrementarlo. Se consulta antes de validar la contraseña: si ya se pasó del
// límite, ni se molesta al IdP.
func (s *Store) AuthFailRate(ctx context.Context, ip string) (int, error) {
	var count int
	err := s.pool.QueryRow(ctx, `
		SELECT coalesce(max(count), 0) FROM auth_fail_rate
		WHERE ip = $1 AND window_min = date_trunc('minute', now())`, ip).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("store: auth fail rate: %w", err)
	}
	return count, nil
}

// GCAuthFailRate purga las ventanas de fallos de autenticación anteriores a olderThan.
func (s *Store) GCAuthFailRate(ctx context.Context, olderThan time.Duration) error {
	_, err := s.pool.Exec(ctx, `
		DELETE FROM auth_fail_rate WHERE window_min < now() - $1::interval`, olderThan.String())
	return err
}

// GCInboundRate purga las ventanas de rate-limit anteriores a olderThan.
func (s *Store) GCInboundRate(ctx context.Context, olderThan time.Duration) error {
	_, err := s.pool.Exec(ctx, `
		DELETE FROM inbound_rate WHERE window_min < now() - $1::interval`, olderThan.String())
	return err
}

func scanOutbound(s scanner) (domain.OutboundMessage, error) {
	var o domain.OutboundMessage
	var msgID *uuid.UUID
	var state string
	var avisadoRetraso *time.Time
	// `subject` viaja desnormalizado en la tabla (lo puso el panel de programados) y
	// aquí lo necesita el aviso de NO ENTREGA: decir «no salió tu mensaje» sin decir
	// cuál obliga a adivinar. Lo de detrás (migración 0046) es lo que el worker
	// recuerda para avisar: si es automático, cuántas veces la recogió el barrido,
	// si ya se avisó de su retraso y, de la 0051, si su rebote espera para avisar.
	err := s.Scan(&o.ID, &o.Tenant, &o.AccountID, &msgID, &o.From, &o.Recipients,
		&o.BlobKey, &state, &o.Attempts, &o.LastError, &o.NextRetryAt, &o.CreatedAt,
		&o.UpdatedAt, &o.Subject, &o.AutoSubmitted, &o.Recoveries, &avisadoRetraso, &o.BouncePending)
	if err != nil {
		return o, err
	}
	if msgID != nil {
		o.MessageID = *msgID
	}
	if avisadoRetraso != nil {
		o.DelayNotifiedAt = *avisadoRetraso
	}
	o.State = domain.OutboundState(state)
	return o, nil
}

func nilUUID(id uuid.UUID) any {
	if id == uuid.Nil {
		return nil
	}
	return id
}

// truncErr es el motivo tal como cabe en last_error: como mucho 1000 caracteres,
// sin partir ninguno, y sin lo que PostgreSQL no admite en un text (bytes que no
// son UTF-8, NUL). El motivo trae la respuesta de un servidor de fuera, que puede
// venir en cualquier codificación; si no se pudiera guardar, el cierre de la fila
// fallaría cada vez, la fila se quedaría en 'sending' y el barrido acabaría
// rebotándola como envenenada (D24) sin que el mensaje tuviera nada que ver.
func truncErr(s string) string {
	const maxRunas = 1000
	s = strings.ToValidUTF8(strings.ReplaceAll(s, "\x00", ""), "\uFFFD")
	return validation.TruncateRunes(s, maxRunas)
}
