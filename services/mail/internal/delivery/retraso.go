// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package delivery

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/services/mail/internal/domain"
)

// El aviso de retraso (ADR 0087, decisión D22).
//
// Con cinco días de reintentos (QUEUE_RETRY_WINDOW), quien escribe no sabía nada de
// un mensaje aplazado hasta que rebotaba: podía pasar casi una semana creyendo que
// la otra parte lo tenía. Como hace cualquier MTA (RFC 3464, «Action: delayed»), a
// las QUEUE_DELAY_NOTICE_AFTER (4 h) se le avisa UNA vez de que se sigue intentando
// y hasta cuándo. Una vez por fila, y una fila es el mensaje para los
// destinatarios de un dominio, así que es una vez por mensaje y destinatario; la
// reserva va en la base (delay_notified_at, migración 0046) para que ni dos workers
// ni un reinicio lo repitan.
//
// No se avisa:
//   - de un mensaje automático (AutoSubmitted, la respuesta de vacaciones): quien
//     lo recibiría no lo escribió, y sería un aviso de un aviso;
//   - de un mensaje sin copia en Enviados (MessageID nulo). Así son las respuestas
//     automáticas encoladas antes de la migración 0046, que no dicen que lo son
//     (auto_submitted nace false), y las que quien escribió ya ha borrado: en las
//     dos, callar es lo inofensivo. No se rellena auto_submitted en la migración
//     porque tocaría filas de cuentas congeladas para pasar a la bóveda, cuyo
//     guardián rechaza cualquier escritura: la migración fallaría y el servicio no
//     arrancaría;
//   - de un mensaje con remitente vacío (<>), que es como salen los avisos y los
//     rebotes; hoy la cola no tiene ninguno —los avisos van directos a la Entrada—
//     y notifySender lo descarta igual;
//   - a nadie de fuera: como el de no entrega, el aviso solo se deja en la Entrada
//     de una cuenta de esta instalación y nunca sale por SMTP (notifySender), así
//     que no puede convertirse en retrodispersión.

// tocaAvisarRetraso dice si el intento que acaba de fallar en temporal merece el
// aviso de retraso: el mensaje lleva al menos avisoRetraso sin entregarse, nadie
// ha avisado todavía y no es de los que no se avisan.
func (q *QueueWorker) tocaAvisarRetraso(it domain.OutboundMessage, ahora time.Time) bool {
	if q.avisoRetraso <= 0 || !it.DelayNotifiedAt.IsZero() || it.AutoSubmitted || it.MessageID == uuid.Nil ||
		remitenteVacio(it.From) || it.CreatedAt.IsZero() {
		return false
	}
	return ahora.Sub(it.CreatedAt) >= q.avisoRetraso
}

// plazoSoltarAviso acota soltar la reserva de un aviso de retraso que no salió.
// Va con su propio plazo y no con el del cierre: el aviso que no salió puede ser
// justo el que se comió ese plazo (S3 colgado), y sin soltar la reserva no se
// volvería a intentar nunca.
const plazoSoltarAviso = 10 * time.Second

// avisarRetraso manda el aviso de retraso si toca. Va después de apuntar el
// aplazamiento: si eso falla, el barrido recoge la fila y lo intentará entonces. La
// reserva va antes que el aviso, y si el aviso no sale se suelta, para que lo
// intente el siguiente aplazamiento en vez de perderse.
func (q *QueueWorker) avisarRetraso(ctx context.Context, it domain.OutboundMessage, f intentoFallido, ahora time.Time) {
	if !q.tocaAvisarRetraso(it, ahora) {
		return
	}
	marca, mia, err := q.cola.ReservarAvisoDeRetraso(ctx, it.Tenant, it.ID)
	if err != nil {
		q.logger.Error("queue: reservar el aviso de retraso", "id", it.ID, "error", err)
		return
	}
	if !mia {
		return
	}
	if f.quedan != nil {
		it.Recipients = f.quedan
	}
	a := aviso{
		causa:      avisoRetraso,
		motivo:     f.motivo,
		respuestas: f.respuestas,
		hasta:      it.CreatedAt.Add(q.plazoReintentos),
		boveda:     q.esperanLaBoveda(ctx, it.Recipients, f.respuestas),
	}
	if err := q.avisar(ctx, it, a); err != nil {
		soltar, cancelar := context.WithTimeout(context.WithoutCancel(ctx), plazoSoltarAviso)
		defer cancelar()
		if errSoltar := q.cola.SoltarAvisoDeRetraso(soltar, it.Tenant, it.ID, marca); errSoltar != nil {
			err = errors.Join(err, errSoltar)
		}
		q.logger.Error("queue: avisar del retraso", "id", it.ID, "error", err)
		return
	}
	q.logger.Info("queue: avisado el retraso de una entrega", "id", it.ID, "tenant", it.Tenant,
		"espera", ahora.Sub(it.CreatedAt).Round(time.Minute).String())
}

// causaAlVencer es por qué rebota una fila cuyo plazo se acabó (D23): porque quien
// lo iba a recibir espera a pasar su correo a la bóveda, o en general.
func (q *QueueWorker) causaAlVencer(ctx context.Context, destinatarios []string, respuestas []RechazoRCPT) causaDelAviso {
	if q.esperanLaBoveda(ctx, destinatarios, respuestas) {
		return avisoBovedaDestino
	}
	return avisoPlazo
}

// esperanLaBoveda: a todos los que quedan les ha contestado nuestro MX que su
// correo espera a pasar a la bóveda. Pregunta a la base si son de esta instalación
// solo cuando la respuesta es la de la bóveda, así que un aplazamiento cualquiera
// no cuesta ninguna consulta.
func (q *QueueWorker) esperanLaBoveda(ctx context.Context, destinatarios []string, respuestas []RechazoRCPT) bool {
	return todosEsperanLaBoveda(destinatarios, respuestas, func(d string) bool {
		_, err := q.store.LookupAddress(ctx, d)
		return err == nil
	})
}

// todosEsperanLaBoveda es esperanLaBoveda sin la base: esNuestra dice si una
// dirección es de esta instalación.
func todosEsperanLaBoveda(destinatarios []string, respuestas []RechazoRCPT, esNuestra func(string) bool) bool {
	if len(destinatarios) == 0 {
		return false
	}
	for _, d := range destinatarios {
		if !esAplazamientoDeLaBoveda(respuestaA(respuestas, d)) || !esNuestra(d) {
			return false
		}
	}
	return true
}
