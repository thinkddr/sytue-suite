-- SPDX-License-Identifier: Apache-2.0
-- Copyright (c) 2026 Daniel Delgado Ramos

-- LO QUE LA COLA DE SALIDA NECESITA RECORDAR PARA AVISAR A QUIEN ESCRIBIÓ
-- (ADR 0087, enmienda del 2026-12-07 y decisiones D22 y D24).
--
-- recoveries: cuántas veces el barrido (Store.RecuperarEnviosColgados) ha
--   recogido esta fila de 'sending'. Una fila se queda ahí cuando el proceso
--   muere entregándola; si es el propio mensaje lo que lo tumba, sin este
--   contador volvía a la cola y lo tumbaba otra vez cada media hora durante los
--   cinco días del plazo. Al llegar a QUEUE_MAX_RECOVERIES (3) rebota con aviso.
--   Vuelve a cero cuando un intento acaba con normalidad, aunque sea aplazado
--   (Store.MarkDeferred con reiniciarRecogidas), que es lo que un mensaje que
--   tumba el proceso no hace nunca; el cierre del barrido no la toca. Así cuenta
--   las veces seguidas, y averías ajenas al mensaje repartidas en los cinco días
--   no rebotan uno inocente.
--
-- delay_notified_at: cuándo se avisó a quien escribió de que su mensaje sigue
--   sin entregarse (DSN con «Action: delayed», QUEUE_DELAY_NOTICE_AFTER, 4 h).
--   Se reserva con una sola sentencia (… WHERE delay_notified_at IS NULL), así
--   que sale una vez por fila, y una fila es un mensaje para los destinatarios de
--   un dominio: una vez por mensaje y destinatario.
--
-- auto_submitted: la fila es de un mensaje automático (la respuesta de
--   vacaciones, Outbound.SubmitAuto). No se avisa de su retraso: quien lo recibiría
--   no lo escribió. No se puede deducir de message_id nulo, que es lo que deja
--   SubmitAuto, porque message_id también se vuelve nulo cuando se borra la copia
--   de Enviados (ON DELETE SET NULL).
--
-- Con un DEFAULT constante, ADD COLUMN no reescribe la tabla (PostgreSQL ≥ 11):
-- el bloqueo dura lo que el cambio de catálogo. Los INSERT de la versión anterior,
-- que no mandan estas columnas, siguen valiendo durante el despliegue.
ALTER TABLE outbound
    ADD COLUMN recoveries        int         NOT NULL DEFAULT 0,
    ADD COLUMN delay_notified_at timestamptz,
    ADD COLUMN auto_submitted    boolean     NOT NULL DEFAULT false;
