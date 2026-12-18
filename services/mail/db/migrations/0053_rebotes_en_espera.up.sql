-- SPDX-License-Identifier: Apache-2.0
-- Copyright (c) 2026 Daniel Delgado Ramos

-- LAS FILAS QUE ESPERAN AL AVISO DE REBOTE DE SUS HERMANAS.
--
-- Una fila que rebota mientras otra fila del mismo mensaje sigue en marcha se
-- queda en 'deferred' con bounce_pending (la 0051). Hasta ahora volvía a mirarse
-- al minuto (next_retry_at = now() + 1 min), y eso la ponía al alcance del ClaimDue
-- de una réplica sin la 0051 en su código —la v4.0.32 reclama todo 'deferred' que
-- haya vencido— mientras conviven en el despliegue: el chart no fija `strategy`
-- (RollingUpdate), y el pod nuevo aplica las migraciones al arrancar mientras el
-- viejo sigue trabajando. Con el perfil de arranque de producción (una réplica, sin
-- HPA) son dos pods durante el cambio; con el completo (HPA de 2 a 8), más y
-- durante más rato. La vieja la tomaba por un aplazamiento corriente y la volvía a
-- ENTREGAR a quien ya la había rechazado.
--
-- Ahora la fila en espera lleva next_retry_at = now() + 1 min + margenDelRebote
-- (una hora, store/rebote.go), lejos del alcance del código viejo mientras dura el
-- despliegue, y el ClaimDue nuevo la reclama una hora ANTES de ese next_retry_at.
-- Si el código se revierte para siempre, la vieja la reintenta pasada esa hora: un
-- reintento de más, nunca una fila parada. El reclamo adelantado necesita su
-- índice, porque outbound_claim_idx va por next_retry_at <= now() y estas filas
-- están en el futuro; es parcial y casi vacío: solo las filas en espera.
--
-- CONCURRENTLY, y por eso solo en su fichero, por lo mismo que la 0038 y la 0045:
-- no bloquear las escrituras de `outbound` mientras se construye. Si se corta a
-- medias, la receta es la de la 0038 (indisvalid → DROP INDEX CONCURRENTLY →
-- migrate force a la versión anterior). Hasta que exista, el reclamo funciona
-- igual, más lento.
CREATE INDEX CONCURRENTLY IF NOT EXISTS outbound_rebote_en_espera_idx
    ON outbound (next_retry_at)
    WHERE state = 'deferred' AND bounce_pending <> '';
