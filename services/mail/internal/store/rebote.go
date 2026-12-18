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

	"git.sytue.eu/sytue/one/services/mail/internal/domain"
)

// ResultadoDelRebote es lo que hizo Rebotar con la fila.
type ResultadoDelRebote int

const (
	// ReboteAvisa: la fila se ha cerrado como rebotada y le toca avisar a quien
	// llama, de ella y de las hermanas que se ha llevado consigo (ReboteAgrupado).
	ReboteAvisa ResultadoDelRebote = iota
	// ReboteEspera: una hermana del mismo mensaje se está entregando, o se va a
	// intentar antes de que acabe la espera, y puede rebotar también. La fila espera
	// en 'deferred' con su aviso pendiente (bounce_pending) y la cola la vuelve a
	// reclamar pasada la espera: si la hermana rebota antes, la nombra en su aviso;
	// si no, rebota sola y avisa ella.
	ReboteEspera
	// ReboteYaAvisado: la fila ya estaba cerrada, porque la rebotó y la nombró en su
	// aviso una hermana mientras esperaba. No queda nada que hacer.
	ReboteYaAvisado
)

// ReboteAgrupado es lo que devuelve Rebotar.
type ReboteAgrupado struct {
	Resultado ResultadoDelRebote
	// Hermanas son las otras filas del mismo mensaje que rebotaron por lo mismo,
	// esperaban su aviso y se han cerrado con esta. De cada una: ID, Recipients,
	// LastError, Attempts (contando el que rebotó), UpdatedAt (el final de su último
	// intento) y Recoveries.
	Hermanas []domain.OutboundMessage
}

// errReboteSinCausa: sin causa, Rebotar se llevaría como hermanas a las filas que
// no esperan nada (bounce_pending vacío), que siguen reintentándose.
var errReboteSinCausa = errors.New("store: rebotar sin causa")

// margenDelRebote es lo que una fila que espera para avisar (bounce_pending) lleva
// de más en next_retry_at sobre su espera de verdad, para que la cola de la versión
// anterior (la v4.0.32, sin la 0051) no la reclame mientras conviva con esta en un
// despliegue.
//
// Esa versión no conoce bounce_pending: reclama por next_retry_at <= now(), y una
// fila en espera le parece un aplazamiento cualquiera. La volvía a entregar —otro
// 550 a quien ya lo rechazó, otro intento a un destino que no contesta, o tumbar la
// réplica otra vez si era envenenada— y, si a la vez una réplica nueva la cerraba
// como hermana, su MarkSent o su MarkBounced pisaba el cierre: un «no se entregó»
// de algo que llegó, o un segundo aviso. Con el margen, la versión anterior no la
// ve vencida hasta una hora después de que esta la deje esperando, y el cambio de
// pods dura minutos: el nuevo tiene como mucho unos 155 s para arrancar (su
// startupProbe) y el viejo se para con 30 s de gracia, con una réplica (el perfil
// de arranque) o con las que tenga el HPA (el completo), que las cambia de una en
// una. Esta la reclama a su hora (ClaimDue, quitando el margen) por el índice de
// las que esperan (Mail 0053).
//
// Es un margen y no «nunca» a propósito: si se vuelve atrás el código sin deshacer
// la 0051, la versión anterior las recoge pasada la hora y las vuelve a intentar,
// que es lo que hacía siempre. Con «nunca» se quedarían ahí, sin entregarse ni
// avisar, hasta que volviera esta versión.
const margenDelRebote = time.Hour

// Rebotar cierra como rebotada la fila `it`, que el worker tiene reclamada, y con
// ella a las hermanas del MISMO mensaje que ya rebotaron por la misma `causa` y
// esperaban su aviso (D22). Una fila es el mensaje para las direcciones de un
// dominio: sin esto, un mensaje a cinco dominios que lo rechazan daba cinco avisos
// iguales en la Entrada de quien lo escribió. Es la misma idea que el aviso de
// retraso (ReservarAvisoDeRetraso), alrededor del cierre de la fila y en su misma
// transacción: no hay un momento en que la fila esté cerrada y su aviso no lo tenga
// nadie.
//
// Si una hermana sin cerrar se está entregando ('sending') o va a intentarse antes
// de que acabe la espera ('queued' sin retener, o 'deferred' con su reintento en
// `espera` o ya vencido), puede rebotar en la misma tanda, y entonces la fila no se
// cierra: se queda en 'deferred' con bounce_pending = causa, el motivo en
// last_error, sus destinatarios en `quedan` (si no está vacío) y la cola la vuelve
// a reclamar en `espera` (ReboteEspera). El worker no la entrega otra vez: la
// vuelve a rebotar. Así nadie la pierde, pase lo que pase con la hermana: si
// rebota, se la lleva en su aviso; si llega o se aplaza, esta rebota sola, con el
// suyo.
//
// En next_retry_at queda `espera` más margenDelRebote, para que la cola de la
// versión anterior no la reclame durante un despliegue; ClaimDue le quita el
// margen. Y delay_notified_at, si no lo tenía: la fila ya rebotó y de ella no debe
// salir un «se está retrasando». Los avisos de retraso de esta versión ya no la
// nombran, porque miran bounce_pending; la marca solo cuenta para un código que no
// lo mire y llegue a reclamarla, y eso es la v4.0.32 si se vuelve atrás para
// siempre y la reintenta pasado el margen: si ese reintento se aplaza, no avisa del
// retraso. Durante un despliegue no hace nada: el margen ya la deja fuera del
// alcance de la v4.0.32, cuyo aviso de retraso, además, no agrupa hermanas.
//
// Las aplazadas cuyo reintento ya ha llegado cuentan como en marcha porque es el
// caso más común, el del plazo agotado: las filas de un mensaje comparten
// created_at, así que el último reintento de todas cae en el mismo instante
// (siguienteIntento lo recorta al plazo), y con los workers ocupados se reclaman
// de una en una. Sin esperarlas, cada una rebotaba sola y un mensaje a cinco
// dominios que no contestan volvía a dar cinco avisos. ClaimDue reclama por
// next_retry_at, así que la hermana vencida sale antes que esta fila, que vuelve
// en `espera`. Las aplazadas más allá de la espera no se esperan: pueden seguir
// días, y cuando reboten tendrán su propio aviso.
//
// Cuánto puede esperar una fila: lo que tarde la hermana en acabar su intento, y
// otra espera si al volver hay otra a punto. Si la réplica que la entregaba murió,
// hasta que el barrido la recoge (plazoColgada, 30 min), y el aviso sale entonces.
//
// Las filas se bloquean en orden de id, como en ReservarAvisoDeRetraso: dos workers
// que rebotan a la vez dos filas del mismo mensaje se esperan en vez de cruzarse.
// El primero ve al segundo entregándose y espera; el segundo ve al primero
// esperando y se lo lleva. Si un worker reclama una fila que espera justo cuando
// otro se la lleva, la encuentra cerrada (ReboteYaAvisado).
//
// Sin copia en Enviados (MessageID nulo) no hay con qué reconocer a las hermanas, y
// la fila rebota sola, como siempre. Los intentos solo se cuentan al cerrar, uno
// por fila, no en cada espera.
//
// Corre en transacción de mantenimiento, como el resto del worker, pero nombra la
// organización y la cuenta: la fila es de quien la reclamó y viajan con ella.
func (s *Store) Rebotar(ctx context.Context, it domain.OutboundMessage, quedan []string, lastErr, causa string, espera time.Duration) (ReboteAgrupado, error) {
	if causa == "" {
		return ReboteAgrupado{}, errReboteSinCausa
	}
	if len(quedan) == 0 {
		quedan = nil // NULL: el COALESCE deja los que había
	}
	var r ReboteAgrupado
	err := s.pool.InMaintenanceTx(ctx, func(tx pgx.Tx) error {
		filas, ahora, err := filasDelRebote(ctx, tx, it)
		if err != nil {
			return err
		}
		propia, enMarcha, hermanas := clasificarParaRebotar(filas, it.ID, causa, ahora.Add(espera))
		switch {
		case propia == nil:
			return fmt.Errorf("store: rebotar: la fila %s no está en la cola de %s", it.ID, it.Tenant)
		case propia.State == domain.OutBounced:
			r.Resultado = ReboteYaAvisado
			return nil
		case enMarcha && espera > 0:
			if _, err := tx.Exec(ctx, `
				UPDATE outbound SET state = 'deferred', bounce_pending = $3, last_error = $4,
				       recipients = COALESCE($5::text[], recipients),
				       next_retry_at = now() + $6::interval + $7::interval,
				       delay_notified_at = COALESCE(delay_notified_at, now()), updated_at = now()
				WHERE tenant = $1 AND id = $2`,
				it.Tenant, it.ID, causa, truncErr(lastErr), quedan, espera.String(), margenDelRebote.String()); err != nil {
				return fmt.Errorf("store: rebotar: dejar el aviso pendiente: %w", err)
			}
			r.Resultado = ReboteEspera
			return nil
		}
		if _, err := tx.Exec(ctx, `
			UPDATE outbound SET state = 'bounced', attempts = attempts + 1, last_error = $3,
			       recipients = COALESCE($4::text[], recipients), subject = '', bounce_pending = '',
			       updated_at = now()
			WHERE tenant = $1 AND id = $2`,
			it.Tenant, it.ID, truncErr(lastErr), quedan); err != nil {
			return fmt.Errorf("store: rebotar: %w", err)
		}
		if err := cerrarHermanas(ctx, tx, it.Tenant, hermanas); err != nil {
			return err
		}
		r = ReboteAgrupado{Resultado: ReboteAvisa, Hermanas: hermanas}
		return nil
	})
	if err != nil {
		return ReboteAgrupado{}, err
	}
	return r, nil
}

// cerrarHermanas cierra como rebotadas, con su intento contado, las hermanas que
// esperaban su aviso y entran en el de quien cierra (clasificarParaRebotar).
func cerrarHermanas(ctx context.Context, tx pgx.Tx, tenant string, hermanas []domain.OutboundMessage) error {
	if len(hermanas) == 0 {
		return nil
	}
	ids := make([]uuid.UUID, 0, len(hermanas))
	for _, h := range hermanas {
		ids = append(ids, h.ID)
	}
	if _, err := tx.Exec(ctx, `
		UPDATE outbound SET state = 'bounced', attempts = attempts + 1, subject = '',
		       bounce_pending = '', updated_at = now()
		WHERE tenant = $1 AND id = ANY($2)`, tenant, ids); err != nil {
		return fmt.Errorf("store: rebotar las hermanas: %w", err)
	}
	return nil
}

// RebotarParte es Rebotar para cuando el destino rechaza (5xx) solo a parte de las
// direcciones de la fila `it`, que el worker tiene reclamada: a `rechazados`, por
// `causa`. Los demás ya lo tienen o siguen aplazados, así que la fila no se cierra
// aquí: la cierra quien llama después (MarkSent, o MarkDeferred con los que
// quedan). Lo que se agrupa es el aviso de los rechazados, como el de una fila
// entera (D22):
//
//   - si ninguna hermana del mismo mensaje está en marcha, el aviso es de quien
//     llama, y nombra a las hermanas que rebotaron por lo mismo y esperaban
//     (ReboteAvisa, con sus Hermanas). Aquí NO se cierran: las cierra quien llama
//     con CerrarHermanasAvisadas cuando su aviso ya está escrito. Si el aviso no
//     se puede dejar, o la réplica muere antes, siguen esperando con su aviso
//     pendiente y avisan ellas pasada la espera: un aviso de más en el peor caso,
//     nunca una dirección de la que no se avisa. Rebotar sí cierra a las hermanas
//     en su transacción, porque cierra también la fila que avisa; aquí la fila `it`
//     sigue en 'sending' hasta que quien llama la cierra, y eso basta para que
//     ninguna otra réplica se lleve a esas hermanas entretanto: quien rebota una
//     fila del mensaje ve a `it` en marcha y espera (clasificarParaRebotar);
//   - si alguna lo está, el aviso de los rechazados espera en una fila nueva del
//     mismo mensaje, solo para ellos, que nace ya rebotada y esperando, como la que
//     deja Rebotar (ReboteEspera). La fila `it` no puede esperar ella: tiene que
//     seguir con los aplazados. La nueva lleva el .eml, el remitente, el asunto y
//     el created_at de `it`, así que la hermana que rebote se la lleva, o rebota
//     sola pasada la espera, con su aviso;
//   - sin copia en Enviados (MessageID nulo) no hay hermanas, y el aviso es de quien
//     llama, solo.
//
// La fila nueva cuenta los intentos que llevaba `it` (Rebotar suma el del rechazo
// al cerrarla) y no se vuelve a entregar: el worker la rebota (bounce_pending).
func (s *Store) RebotarParte(ctx context.Context, it domain.OutboundMessage, rechazados []string, lastErr, causa string, espera time.Duration) (ReboteAgrupado, error) {
	if causa == "" {
		return ReboteAgrupado{}, errReboteSinCausa
	}
	if len(rechazados) == 0 {
		return ReboteAgrupado{}, errors.New("store: rebotar parte: sin rechazados")
	}
	var r ReboteAgrupado
	err := s.pool.InMaintenanceTx(ctx, func(tx pgx.Tx) error {
		filas, ahora, err := filasDelRebote(ctx, tx, it)
		if err != nil {
			return err
		}
		propia, enMarcha, hermanas := clasificarParaRebotar(filas, it.ID, causa, ahora.Add(espera))
		if propia == nil {
			return fmt.Errorf("store: rebotar parte: la fila %s no está en la cola de %s", it.ID, it.Tenant)
		}
		if enMarcha && espera > 0 {
			if _, err := tx.Exec(ctx, `
				INSERT INTO outbound (tenant, account_id, message_id, mail_from, recipients, blob_key, subject,
				                      auto_submitted, state, attempts, last_error, next_retry_at, created_at,
				                      delay_notified_at, bounce_pending)
				SELECT tenant, account_id, message_id, mail_from, $3::text[], blob_key, subject,
				       auto_submitted, 'deferred', attempts, $4, now() + $5::interval + $6::interval, created_at,
				       now(), $7
				FROM outbound WHERE tenant = $1 AND id = $2`,
				it.Tenant, it.ID, rechazados, truncErr(lastErr), espera.String(), margenDelRebote.String(), causa); err != nil {
				return fmt.Errorf("store: rebotar parte: dejar el aviso pendiente: %w", err)
			}
			r.Resultado = ReboteEspera
			return nil
		}
		r = ReboteAgrupado{Resultado: ReboteAvisa, Hermanas: hermanas}
		return nil
	})
	if err != nil {
		return ReboteAgrupado{}, err
	}
	return r, nil
}

// CerrarHermanasAvisadas cierra como rebotadas, con su intento contado, las
// hermanas `ids` de `tenant` que RebotarParte devolvió para el aviso de un rechazo
// parcial, una vez escrito ese aviso. Solo las que siguen esperando por `causa` en
// 'deferred' o 'sending' (reclamadas para rebotar): si otra se adelantó y la cerró
// —el cierre antes de la bóveda, que no espera a nadie—, la deja, sin contar su
// intento otra vez. Lo demás es cerrarHermanas.
//
// Corre en transacción de mantenimiento, como el resto del worker, pero nombra la
// organización: las filas son de quien las reclamó.
func (s *Store) CerrarHermanasAvisadas(ctx context.Context, tenant string, ids []uuid.UUID, causa string) error {
	if len(ids) == 0 {
		return nil
	}
	if causa == "" {
		return errReboteSinCausa
	}
	return s.pool.InMaintenanceTx(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `
			UPDATE outbound SET state = 'bounced', attempts = attempts + 1, subject = '',
			       bounce_pending = '', updated_at = now()
			WHERE tenant = $1 AND id = ANY($2) AND bounce_pending = $3
			  AND state IN ('deferred','sending')`, tenant, ids, causa); err != nil {
			return fmt.Errorf("store: cerrar las hermanas avisadas: %w", err)
		}
		return nil
	})
}

// RebotarReclamada cierra como rebotada la fila `id` de `tenant` solo si sigue en
// 'sending', sin agrupar con nadie, y dice si la ha cerrado. La usa el cierre antes
// de la bóveda (delivery.QueueWorker.CerrarAntesDeLaBoveda), que agrupa él las
// filas de cada mensaje y avisa de las que cierra.
//
// Por qué mirar el estado: entre que la bóveda reclama una fila que esperaba para
// avisar (bounce_pending) y que la cierra, una hermana del mismo mensaje que
// ClaimDue reclamó a la vez puede rebotar y llevársela en su aviso (Rebotar). Sin
// la guarda, la bóveda la volvía a cerrar, contaba su intento otra vez y la
// nombraba en un segundo aviso: dos «no se entregó» de la misma dirección. Con
// ella no la cierra, no la cuenta y no avisa de ella: ya avisó quien la cerró.
//
// Lo demás es MarkBounced: borra el asunto y el aviso pendiente.
func (s *Store) RebotarReclamada(ctx context.Context, tenant string, id uuid.UUID, lastErr string) (bool, error) {
	var cerrada bool
	err := s.pool.InMaintenanceTx(ctx, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `
			UPDATE outbound SET state = 'bounced', attempts = attempts + 1, last_error = $3,
			       subject = '', bounce_pending = '', updated_at = now()
			WHERE tenant = $1 AND id = $2 AND state = 'sending'`, tenant, id, truncErr(lastErr))
		if err != nil {
			return fmt.Errorf("store: rebotar antes de la bóveda: %w", err)
		}
		cerrada = tag.RowsAffected() > 0
		return nil
	})
	return cerrada, err
}

// filasDelRebote bloquea, en orden de id, la fila `it` y las de su mismo mensaje, y
// dice qué hora es para la base (now(), la de la transacción): con ella se compara
// el reintento de las aplazadas, con el mismo reloj que ClaimDue. La ventana en
// created_at es la de ReservarAvisoDeRetraso (ventanaDeHermanas): lleva la consulta
// por outbound_tenant_idx en vez de por todo lo que la cuenta ha enviado nunca.
func filasDelRebote(ctx context.Context, tx pgx.Tx, it domain.OutboundMessage) ([]domain.OutboundMessage, time.Time, error) {
	var ahora time.Time
	rows, err := tx.Query(ctx, `
		SELECT id, state, hold, bounce_pending, recipients, last_error, attempts, updated_at,
		       recoveries, next_retry_at, now()
		FROM outbound
		WHERE tenant = $1 AND account_id = $2
		  AND created_at BETWEEN $4::timestamptz - $5::interval AND $4::timestamptz + $5::interval
		  AND (id = $6 OR message_id = $3)
		ORDER BY id
		FOR UPDATE`,
		it.Tenant, it.AccountID, nilUUID(it.MessageID), it.CreatedAt.UTC(), ventanaDeHermanas.String(), it.ID)
	if err != nil {
		return nil, ahora, fmt.Errorf("store: rebotar: %w", err)
	}
	defer rows.Close()
	var out []domain.OutboundMessage
	for rows.Next() {
		var f domain.OutboundMessage
		var state string
		if err := rows.Scan(&f.ID, &state, &f.Hold, &f.BouncePending, &f.Recipients, &f.LastError,
			&f.Attempts, &f.UpdatedAt, &f.Recoveries, &f.NextRetryAt, &ahora); err != nil {
			return nil, ahora, fmt.Errorf("store: rebotar: %w", err)
		}
		f.State = domain.OutboundState(state)
		out = append(out, f)
	}
	if err := rows.Err(); err != nil {
		return nil, ahora, fmt.Errorf("store: rebotar: %w", err)
	}
	return out, ahora, nil
}

// clasificarParaRebotar reparte las filas de un mensaje (filasDelRebote) para cerrar
// la fila `id` por `causa`: ella misma; si alguna hermana se está entregando o se va
// a intentar no más tarde de `hasta` (el final de la espera), y puede rebotar en la
// misma tanda; y las hermanas que rebotaron por la misma causa y esperan su aviso,
// con los intentos ya contados como quedarán al cerrarlas.
//
// En marcha cuenta lo que ClaimDue puede reclamar antes de que esta fila vuelva:
// 'sending', y 'queued' o 'deferred' sin retener con el reintento hasta `hasta`. Una
// aplazada más allá no se espera, ni una retenida (programada, deshacer), que no
// sale hasta que se libera.
//
// Una hermana que espera su aviso no cuenta como en marcha aunque esté en
// 'sending': la reclamaron para rebotarla, no para entregarla, y se la lleva quien
// cierre antes. Las que esperan por otra causa no se juntan: su aviso dice otra
// cosa, y rebotan solas.
func clasificarParaRebotar(filas []domain.OutboundMessage, id uuid.UUID, causa string, hasta time.Time) (propia *domain.OutboundMessage, enMarcha bool, hermanas []domain.OutboundMessage) {
	for i := range filas {
		f := filas[i]
		switch {
		case f.ID == id:
			propia = &filas[i]
		case f.BouncePending == "":
			enMarcha = enMarcha || enMarchaAntesDe(f, hasta)
		case f.BouncePending == causa && (f.State == domain.OutDeferred || f.State == domain.OutSending):
			f.Attempts++
			hermanas = append(hermanas, f)
		}
	}
	return propia, enMarcha, hermanas
}

// enMarchaAntesDe: la fila, que no espera ningún aviso, se está entregando o la
// cola la va a reclamar no más tarde de `hasta` (las condiciones de ClaimDue).
func enMarchaAntesDe(f domain.OutboundMessage, hasta time.Time) bool {
	switch f.State {
	case domain.OutSending:
		return true
	case domain.OutQueued, domain.OutDeferred:
		return f.Hold == "" && !f.NextRetryAt.After(hasta)
	case domain.OutSent, domain.OutBounced, domain.OutCancelled:
	}
	return false
}
